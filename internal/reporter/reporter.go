package reporter

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"math"
	"net/http"
	"net/url"
	"sort"
	"strconv"
	"strings"
	"time"

	"github.com/Anubisx404/Extent/internal/baseline"
	"github.com/Anubisx404/Extent/internal/evidence"
	"github.com/Anubisx404/Extent/internal/frontend"
	"github.com/Anubisx404/Extent/internal/journey"
	"github.com/Anubisx404/Extent/internal/network"
	"github.com/Anubisx404/Extent/internal/observability"
	"github.com/Anubisx404/Extent/internal/recommendations"
	"github.com/Anubisx404/Extent/internal/smoke"
)

type Config struct {
	PrometheusURL   string
	LokiURL         string
	TempoURL        string
	IncludeEvidence bool
	BaselinePath    string
	ServiceName     string
	Window          string
	SoakDuration    time.Duration
	TargetURL       string
	Concurrency     int
	RateLimit       float64
	Method          string
	RequestTimeout  time.Duration
	SkipTelemetry   bool
	BrowserProbe    bool
	BrowserPath     string
	JourneyName     string
	JourneySteps    []journey.Step
	ApdexThreshold  time.Duration
}

type RouteMetric struct {
	Route     string  `json:"route"`
	Method    string  `json:"method,omitempty"`
	P50MS     float64 `json:"p50Ms,omitempty"`
	P95MS     float64 `json:"p95Ms"`
	P99MS     float64 `json:"p99Ms,omitempty"`
	DBP95MS   float64 `json:"dbP95Ms,omitempty"`
	RPS       float64 `json:"rps,omitempty"`
	Requests  int     `json:"requests,omitempty"`
	ErrorRate float64 `json:"errorRate,omitempty"`
	Source    string  `json:"source,omitempty"`
	Status    string  `json:"status"`
}

type Report struct {
	OK                 bool                   `json:"ok"`
	ServiceName        string                 `json:"serviceName"`
	Summary            string                 `json:"summary"`
	SlowestPath        string                 `json:"slowestPath,omitempty"`
	SlowestPathLatency float64                `json:"slowestPathLatency,omitempty"`
	DBLatency          float64                `json:"dbLatency,omitempty"`
	DBShare            float64                `json:"dbShare,omitempty"`
	ContainerCPU       float64                `json:"containerCpu,omitempty"`
	HostCPU            float64                `json:"hostCpu,omitempty"`
	Routes             []RouteMetric          `json:"routes,omitempty"`
	Evidence           evidence.Result        `json:"evidence,omitempty"`
	Recommendations    []recommendations.Item `json:"recommendations,omitempty"`
	Comparison         *baseline.Comparison   `json:"comparison,omitempty"`
	ApplicationData    any                    `json:"applicationData,omitempty"`
	Warnings           []string               `json:"warnings,omitempty"`
	Measurements       map[string]Measurement `json:"measurements,omitempty"`
	SoakResult         *smoke.Report          `json:"soakResult,omitempty"`
	Layers             *LayerMetrics          `json:"layers,omitempty"`
}

type Measurement struct {
	Status string  `json:"status"`
	Scope  string  `json:"scope"`
	Source string  `json:"source"`
	Unit   string  `json:"unit,omitempty"`
	Value  float64 `json:"value,omitempty"`
}

type sample struct {
	Metric map[string]string
	Value  float64
	Found  bool
}

func Build(config Config) Report {
	if config.PrometheusURL == "" {
		config.PrometheusURL = "http://localhost:9090"
	}
	if config.Window == "" {
		config.Window = "30m"
	}
	duration, durationErr := time.ParseDuration(config.Window)
	if strings.TrimSpace(config.ServiceName) == "" {
		return Report{OK: false, Summary: "A service name is required for target-scoped reporting.", Warnings: []string{"service name is required"}}
	}
	if durationErr != nil || duration <= 0 || duration > 30*24*time.Hour {
		return Report{OK: false, Summary: "The requested reporting window is invalid.", Warnings: []string{"invalid report window: " + config.Window}}
	}
	window := strconv.FormatInt(int64(duration.Seconds()), 10) + "s"
	service := strconv.Quote(config.ServiceName)
	client := &http.Client{Timeout: 5 * time.Second}
	var warnings []string

	var soakRes *smoke.Report
	soakErrorRate := 0.0
	if config.SoakDuration > 0 && config.TargetURL != "" {
		res := smoke.Run(smoke.Config{
			URL:            config.TargetURL,
			Method:         config.Method,
			RequestTimeout: config.RequestTimeout,
			SkipTelemetry:  true,
			ServiceName:    config.ServiceName,
			Duration:       config.SoakDuration,
			Concurrency:    config.Concurrency,
			RateLimit:      config.RateLimit,
		})
		soakRes = &res
		if !res.OK {
			warnings = append(warnings, "soak test traffic generation encountered failures")
		}
		errCount := res.FailedRequests
		for code, count := range res.StatusDistribution {
			if code >= 400 {
				errCount += count
			}
		}
		denom := res.TotalRequests + res.FailedRequests
		if denom > 0 {
			soakErrorRate = float64(errCount) / float64(denom)
		}
	}

	var netRes *network.Result
	if config.TargetURL != "" {
		nr := network.Probe(context.Background(), network.Config{
			URL:            config.TargetURL,
			Method:         config.Method,
			Samples:        3,
			RequestTimeout: config.RequestTimeout,
		})
		netRes = &nr
	}

	var frontendRes *frontend.Result
	if config.BrowserProbe && config.TargetURL != "" {
		fr := frontend.Probe(context.Background(), frontend.Config{
			URL:         config.TargetURL,
			BrowserPath: config.BrowserPath,
		})
		frontendRes = &fr
		if fr.Status != "measured" && fr.Error != "" {
			warnings = append(warnings, "browser web vitals probe unavailable: "+fr.Error)
		}
	}

	apdexThresholdMS := float64(config.ApdexThreshold.Milliseconds())
	if apdexThresholdMS <= 0 {
		apdexThresholdMS = 500
	}
	var e2eLayer *EndToEndLayer
	if len(config.JourneySteps) > 0 {
		jr := journey.Run(context.Background(), journey.Config{
			Name:           config.JourneyName,
			Steps:          config.JourneySteps,
			ApdexThreshold: time.Duration(apdexThresholdMS) * time.Millisecond,
			RequestTimeout: config.RequestTimeout,
		})
		e2eLayer = &EndToEndLayer{
			Status:            jr.Status,
			JourneyName:       jr.Name,
			JourneyDurationMS: jr.TotalDurationMS,
			TraceID:           jr.TraceID,
			Steps:             jr.Steps,
			Waterfall:         jr.Waterfall,
			Apdex:             jr.Apdex,
		}
		if !jr.OK {
			warnings = append(warnings, "end-to-end journey encountered step failures")
		}
	} else if soakRes != nil && len(soakRes.RawLatenciesMS) > 0 {
		apdex := journey.ComputeApdex(soakRes.RawLatenciesMS, apdexThresholdMS)
		e2eLayer = &EndToEndLayer{
			Status: "measured",
			Apdex:  &apdex,
		}
	}

	var report Report
	if config.SkipTelemetry {
		path := "/"
		if parsed, err := url.Parse(config.TargetURL); err == nil && parsed.Path != "" {
			path = parsed.Path
		}
		measurements := map[string]Measurement{}
		slowestLatency := 0.0
		summary := "No soak benchmark was run."
		if soakRes != nil {
			measurements["soakThroughput"] = Measurement{Status: "measured", Scope: "target", Source: "smoke", Unit: "rps", Value: soakRes.RPS}
			measurements["soakTotalRequests"] = Measurement{Status: "measured", Scope: "target", Source: "smoke", Unit: "requests", Value: float64(soakRes.TotalRequests)}
			measurements["soakErrorRate"] = Measurement{Status: "measured", Scope: "target", Source: "smoke", Unit: "ratio", Value: soakErrorRate}
			if soakRes.Latency != nil {
				slowestLatency = soakRes.Latency.P95MS
				measurements["httpP95"] = Measurement{Status: "measured", Scope: "target", Source: "soak", Unit: "milliseconds", Value: soakRes.Latency.P95MS}
				measurements["soakP50"] = Measurement{Status: "measured", Scope: "target", Source: "soak", Unit: "milliseconds", Value: soakRes.Latency.P50MS}
				measurements["soakP95"] = Measurement{Status: "measured", Scope: "target", Source: "soak", Unit: "milliseconds", Value: soakRes.Latency.P95MS}
				measurements["soakP99"] = Measurement{Status: "measured", Scope: "target", Source: "soak", Unit: "milliseconds", Value: soakRes.Latency.P99MS}
				summary = fmt.Sprintf("Local HTTP benchmark for %s (%s): p50 %.1f ms, p95 %.1f ms, p99 %.1f ms at %.1f RPS (%.2f%% error rate).",
					config.ServiceName, path, soakRes.Latency.P50MS, soakRes.Latency.P95MS, soakRes.Latency.P99MS, soakRes.RPS, soakErrorRate*100)
			} else {
				summary = fmt.Sprintf("Local HTTP benchmark for %s (%s): %d requests at %.1f RPS (%.2f%% error rate).",
					config.ServiceName, path, soakRes.TotalRequests, soakRes.RPS, soakErrorRate*100)
			}
		} else if frontendRes != nil && frontendRes.Status == "measured" {
			summary = fmt.Sprintf("Browser Web Vitals for %s (%s): LCP %.0f ms, INP %.0f ms, CLS %.3f, TTFB %.0f ms, TBT %.0f ms.",
				config.ServiceName, path, frontendRes.LCPMS, frontendRes.INPMS, frontendRes.CLS, frontendRes.TTFBMS, frontendRes.TBTMS)
		}
		apiLayer := &APILayer{Status: "missing"}
		if soakRes != nil {
			apiLayer.Status = "measured"
			apiLayer.RPS = soakRes.RPS
			apiLayer.ErrorRatePct = soakErrorRate * 100
			if soakRes.Latency != nil {
				apiLayer.P50MS = soakRes.Latency.P50MS
				apiLayer.P95MS = soakRes.Latency.P95MS
				apiLayer.P99MS = soakRes.Latency.P99MS
			}
		}
		layers := &LayerMetrics{
			NetworkEdge: netRes,
			APIEndpoint: apiLayer,
			Frontend:    frontendRes,
			EndToEnd:    e2eLayer,
		}
		attachLayerMeasurements(measurements, layers)
		report = Report{
			ServiceName:        config.ServiceName,
			Summary:            summary,
			SlowestPath:        path,
			SlowestPathLatency: slowestLatency,
			Routes:             buildLocalRoutes(path, soakRes, soakErrorRate, e2eLayer),
			Warnings:           warnings,
			Measurements:       measurements,
			SoakResult:         soakRes,
			Layers:             layers,
		}
	} else {
		slowest, latencyErr := queryFirst(client, config.PrometheusURL, `topk(1, histogram_quantile(0.95, sum(rate(http_server_duration_milliseconds_bucket{service_name=`+service+`}[`+window+`])) by (le, http_route, route, path, url_path, http_target)) and on(http_route, route, path, url_path, http_target) sum(increase(http_server_duration_milliseconds_count{service_name=`+service+`}[`+window+`])) by (http_route, route, path, url_path, http_target) >= 5)`)
		if latencyErr == nil && !slowest.Found {
			slowest, latencyErr = queryFirst(client, config.PrometheusURL, `topk(1, histogram_quantile(0.95, sum(rate(http_server_duration_milliseconds_bucket{service_name=`+service+`}[`+window+`])) by (le, http_route, route, path, url_path, http_target)))`)
		}
		if latencyErr == nil && !slowest.Found {
			modern, modernErr := queryFirst(client, config.PrometheusURL, `topk(1, histogram_quantile(0.95, sum(rate(http_server_request_duration_seconds_bucket{service_name=`+service+`}[`+window+`])) by (le, http_route, route, path, url_path, http_target))) * 1000`)
			if modernErr == nil && modern.Found {
				slowest = modern
			}
		}
		if latencyErr != nil {
			warnings = append(warnings, "app latency query failed: "+latencyErr.Error())
		}
		db, dbErr := queryFirst(client, config.PrometheusURL, `histogram_quantile(0.95, sum(rate(db_client_operation_duration_seconds_bucket{service_name=`+service+`}[`+window+`])) by (le))`)
		if dbErr == nil && !db.Found {
			dbMS, dbMSErr := queryFirst(client, config.PrometheusURL, `histogram_quantile(0.95, sum(rate(db_client_operation_duration_milliseconds_bucket{service_name=`+service+`}[`+window+`])) by (le)) / 1000`)
			if dbMSErr == nil && dbMS.Found {
				db = dbMS
			}
		}
		if dbErr != nil {
			warnings = append(warnings, "db latency query failed: "+dbErr.Error())
		}
		containerScope := "target"
		containerCPU, containerErr := queryFirst(client, config.PrometheusURL, `sum(rate(container_cpu_usage_seconds_total{name=~".*`+config.ServiceName+`.*"}[`+window+`]))`)
		if containerErr == nil && !containerCPU.Found {
			containerScope = "global"
			containerCPU, containerErr = queryFirst(client, config.PrometheusURL, `sum(rate(container_cpu_usage_seconds_total{name!=""}[`+window+`]))`)
		}
		if containerErr != nil {
			warnings = append(warnings, "container cpu query failed: "+containerErr.Error())
		}
		hostCPU, hostErr := queryFirst(client, config.PrometheusURL, `1 - avg(rate(node_cpu_seconds_total{mode="idle"}[`+window+`]))`)
		if hostErr != nil {
			warnings = append(warnings, "host cpu query failed: "+hostErr.Error())
		}

		if latencyErr == nil && !slowest.Found {
			warnings = append(warnings, "service HTTP latency metric is missing; expected http_server_duration_milliseconds_bucket for the target service")
		}
		path := firstNonEmpty(slowest.Metric["route"], slowest.Metric["path"], slowest.Metric["http_route"], slowest.Metric["url_path"], slowest.Metric["http_target"])
		dbShare := 0.0
		layers := collectLiveLayers(client, config.PrometheusURL, service, window, containerCPU.Value, hostCPU.Value, slowest.Value, db.Value, slowest.Found, db.Found)
		if netRes != nil {
			layers.NetworkEdge = netRes
		} else if promNet := collectPrometheusNetworkEdge(client, config.PrometheusURL, service, window); promNet != nil {
			layers.NetworkEdge = promNet
		}
		if frontendRes != nil {
			layers.Frontend = frontendRes
		} else if promFront := collectPrometheusFrontendRUM(client, config.PrometheusURL, service, window); promFront != nil {
			layers.Frontend = promFront
		}
		if e2eLayer != nil {
			layers.EndToEnd = e2eLayer
		} else if promE2E := collectPrometheusApdex(client, config.PrometheusURL, service, window, apdexThresholdMS); promE2E != nil {
			layers.EndToEnd = promE2E
		}
		effectiveContainerRatio := containerCPU.Value
		if layers.Infrastructure != nil && layers.Infrastructure.ContainerCPUUtilPct > 0 {
			effectiveContainerRatio = layers.Infrastructure.ContainerCPUUtilPct / 100.0
		}
		summary := summarize(path, slowest.Value, dbShare, effectiveContainerRatio, hostCPU.Value)
		measurements := map[string]Measurement{
			"httpP95":      measurement(slowest, latencyErr, "target", "milliseconds"),
			"dbP95":        measurement(db, dbErr, "target", "seconds"),
			"containerCPU": measurement(containerCPU, containerErr, containerScope, "cores"),
			"hostCPU":      measurement(hostCPU, hostErr, "global", "ratio"),
		}
		if soakRes != nil {
			measurements["soakThroughput"] = Measurement{Status: "measured", Scope: "target", Source: "smoke", Unit: "rps", Value: soakRes.RPS}
			measurements["soakTotalRequests"] = Measurement{Status: "measured", Scope: "target", Source: "smoke", Unit: "requests", Value: float64(soakRes.TotalRequests)}
			measurements["soakErrorRate"] = Measurement{Status: "measured", Scope: "target", Source: "smoke", Unit: "ratio", Value: soakErrorRate}
			if soakRes.Latency != nil {
				measurements["soakP50"] = Measurement{Status: "measured", Scope: "target", Source: "soak", Unit: "milliseconds", Value: soakRes.Latency.P50MS}
				measurements["soakP95"] = Measurement{Status: "measured", Scope: "target", Source: "soak", Unit: "milliseconds", Value: soakRes.Latency.P95MS}
				measurements["soakP99"] = Measurement{Status: "measured", Scope: "target", Source: "soak", Unit: "milliseconds", Value: soakRes.Latency.P99MS}
			}
		}
		report = Report{
			ServiceName:        config.ServiceName,
			Summary:            summary,
			SlowestPath:        path,
			SlowestPathLatency: slowest.Value,
			DBLatency:          db.Value,
			DBShare:            dbShare,
			ContainerCPU:       containerCPU.Value,
			HostCPU:            hostCPU.Value,
			Warnings:           warnings,
			Measurements:       measurements,
			SoakResult:         soakRes,
			Layers:             layers,
		}
		if config.IncludeEvidence || config.LokiURL != "" || config.TempoURL != "" {
			report.Evidence = evidence.Collect(evidence.Config{PrometheusURL: config.PrometheusURL, LokiURL: config.LokiURL, TempoURL: config.TempoURL, Window: config.Window, ServiceName: config.ServiceName})
			report.Warnings = append(report.Warnings, report.Evidence.Warnings...)
			traceDBShare := computeDBShare(report.Evidence, 0, 0)
			if traceDBShare > 0 {
				report.DBShare = traceDBShare
				report.Summary = summarize(path, slowest.Value, traceDBShare, effectiveContainerRatio, hostCPU.Value)
			}
		}
		if report.Layers != nil && report.Layers.DatabaseStorage != nil {
			report.Layers.DatabaseStorage.DBShare = report.DBShare
			report.Layers.DatabaseStorage.NPlusOneFindingsCount = repeatedDBPatternCount(report)
			if report.DBShare > 0 && report.Layers.DatabaseStorage.Status == "missing" {
				report.Layers.DatabaseStorage.Status = "measured"
			}
		}
		report.Routes = collectLiveRoutes(client, config.PrometheusURL, service, window, report.DBLatency*1000, soakRes, e2eLayer)
		attachLayerMeasurements(report.Measurements, report.Layers)
	}

	var rateLimit429, dbPoolWaiting, queueLag, memoryGrowth float64
	if report.Evidence.Saturation != nil {
		rateLimit429 = report.Evidence.Saturation.RateLimit429Count
		dbPoolWaiting = report.Evidence.Saturation.DBPoolWaiting
		queueLag = report.Evidence.Saturation.QueueLag
		memoryGrowth = report.Evidence.Saturation.MemoryGrowthBytesSec
	}
	var soakP50, soakP95, soakP99 float64
	if soakRes != nil && soakRes.Latency != nil {
		soakP50 = soakRes.Latency.P50MS
		soakP95 = soakRes.Latency.P95MS
		soakP99 = soakRes.Latency.P99MS
	}
	containerRatio := report.ContainerCPU
	if report.Layers != nil && report.Layers.Infrastructure != nil && report.Layers.Infrastructure.ContainerCPUUtilPct > 0 {
		containerRatio = report.Layers.Infrastructure.ContainerCPUUtilPct / 100.0
	} else if containerRatio > 1.0 {
		containerRatio = 0
	}
	recInput := recommendations.Input{
		SlowestPath:          report.SlowestPath,
		DBShare:              report.DBShare,
		RepeatedDBPatterns:   repeatedDBPatternCount(report),
		LogsMissingTraceID:   missingTraceLogs(report.Evidence),
		ContainerCPU:         containerRatio,
		HostCPU:              report.HostCPU,
		RateLimit429Count:    rateLimit429,
		DBPoolWaiting:        dbPoolWaiting,
		QueueLag:             queueLag,
		MemoryGrowthBytesSec: memoryGrowth,
		SoakErrorRate:        soakErrorRate,
		SoakP50MS:            soakP50,
		SoakP95MS:            soakP95,
		SoakP99MS:            soakP99,
	}
	if report.Layers != nil {
		if report.Layers.NetworkEdge != nil {
			recInput.NetworkDNSMS = report.Layers.NetworkEdge.DNSLookupMS
			recInput.NetworkTLSMS = report.Layers.NetworkEdge.TLSHandshakeMS
			recInput.NetworkLossRatio = report.Layers.NetworkEdge.PacketLossRatio
		}
		if report.Layers.DatabaseStorage != nil {
			recInput.DBBufferHitRatio = report.Layers.DatabaseStorage.BufferHitRatio
			recInput.DBLockWaits = report.Layers.DatabaseStorage.LockWaits
		}
		if report.Layers.CacheMessaging != nil {
			recInput.CacheHitRatio = report.Layers.CacheMessaging.CacheHitRatio
		}
		if report.Layers.ApplicationRuntime != nil {
			recInput.GCPauseP95MS = report.Layers.ApplicationRuntime.GCPauseP95MS
			recInput.EventLoopLagMS = report.Layers.ApplicationRuntime.EventLoopLagMS
		}
		if report.Layers.Frontend != nil && report.Layers.Frontend.Status == "measured" {
			recInput.FrontendLCPMS = report.Layers.Frontend.LCPMS
			recInput.FrontendINPMS = report.Layers.Frontend.INPMS
			recInput.FrontendCLS = report.Layers.Frontend.CLS
			recInput.FrontendTBTMS = report.Layers.Frontend.TBTMS
			recInput.FrontendHydrationMS = report.Layers.Frontend.HydrationMS
		}
		if report.Layers.EndToEnd != nil && report.Layers.EndToEnd.Apdex != nil {
			recInput.ApdexScore = report.Layers.EndToEnd.Apdex.Score
		}
	}
	report.Recommendations = recommendations.Synthesize(recInput).Items

	if config.BaselinePath != "" {
		if before, err := baseline.Load(config.BaselinePath); err == nil {
			after := SnapshotFromReport(report)
			comparison := baseline.Compare(before, after)
			report.Comparison = &comparison
		} else {
			report.Warnings = append(report.Warnings, "baseline compare failed: "+err.Error())
		}
	}

	if !config.SkipTelemetry && report.SlowestPath == "" && len(report.Evidence.Traces) > 0 {
		report.Summary = fmt.Sprintf("Telemetry contains %d target-service trace(s) and %d span(s), but the service HTTP latency metric is unavailable; verify the Collector Prometheus exporter and metric family.", len(report.Evidence.Traces), len(report.Evidence.Spans))
	}
	report.OK = len(report.Warnings) == 0
	return report
}

func measurement(value sample, err error, scope, unit string) Measurement {
	status := "measured"
	if err != nil {
		status = "unavailable"
	} else if !value.Found {
		status = "missing"
	}
	return Measurement{Status: status, Scope: scope, Source: "prometheus", Unit: unit, Value: value.Value}
}

func summarize(path string, latency, dbShare, containerCPU, hostCPU float64) string {
	if path == "" {
		path = "unknown path"
	}
	switch {
	case dbShare >= 0.5:
		return fmt.Sprintf("Slowest path is %s; it appears database dominated (%.0f%% of observed latency), while container CPU is %.0f%% and host CPU is %.0f%%.", path, dbShare*100, containerCPU*100, hostCPU*100)
	case containerCPU >= 0.8:
		return fmt.Sprintf("Slowest path is %s; container CPU pressure is high at %.0f%%, so investigate application CPU work before database tuning.", path, containerCPU*100)
	case hostCPU >= 0.8:
		return fmt.Sprintf("Slowest path is %s; host CPU pressure is high at %.0f%%, so the bottleneck may be infrastructure saturation.", path, hostCPU*100)
	case latency > 0:
		return fmt.Sprintf("Slowest path is %s; no dominant DB or CPU bottleneck is obvious from the current Prometheus signals.", path)
	default:
		return "No application latency samples were found yet. Generate traffic and rerun the report."
	}
}

func suggestions(report Report) []string {
	switch {
	case report.DBShare >= 0.6:
		return []string{
			"Inspect the slowest traces for repeated normalized SQL statements and possible N+1 query patterns.",
			"Batch repeated lookups, add missing indexes, or move expensive DB work out of the request path.",
		}
	case report.ContainerCPU >= 0.8:
		return []string{
			"Profile CPU-heavy code paths in the app container before tuning database queries.",
			"Check hot loops, JSON serialization, crypto/compression work, and runtime garbage collection pressure.",
		}
	case report.HostCPU >= 0.8:
		return []string{
			"Reduce local stack pressure or move the target app to a less saturated host.",
			"Compare container CPU with host CPU to separate app bottlenecks from machine saturation.",
		}
	case report.SlowestPathLatency > 0:
		return []string{
			"Open the slowest Tempo traces and compare HTTP server time, DB spans, outbound HTTP spans, and logs.",
			"Add deeper spans around expensive business functions if the trace has unattributed gaps.",
		}
	default:
		return []string{
			"Generate representative traffic, rerun `extent smoke`, then rerun this report.",
			"Confirm the app exports OTLP to the Collector and that Prometheus is scraping the Collector exporter.",
		}
	}
}

func repeatedDBPatternCount(report Report) int {
	total := 0
	for _, finding := range report.Evidence.DBFindings {
		if finding.RepeatCount > 1 {
			total += finding.RepeatCount
		}
	}
	return total
}

func missingTraceLogs(result evidence.Result) int {
	count := 0
	for _, anomaly := range result.LogAnomalies {
		if anomaly.TraceID == "" {
			count++
		}
	}
	return count
}

func SnapshotFromReport(report Report) baseline.Snapshot {
	measurements := map[string]baseline.Measurement{}
	for name, m := range report.Measurements {
		if m.Status == "measured" && m.Unit != "" {
			measurements[name] = baseline.Measurement{Status: "measured", Value: m.Value, Unit: m.Unit}
		}
	}
	tempoStatus := evidenceStatus(report.Evidence, "tempo")
	if tempoStatus != "unavailable" && tempoStatus != "unknown" {
		measurements["traceCount"] = baseline.Measurement{Status: "measured", Value: float64(len(report.Evidence.Traces)), Unit: "count"}
	}
	lokiStatus := evidenceStatus(report.Evidence, "loki")
	if lokiStatus != "unavailable" && lokiStatus != "unknown" {
		measurements["logCount"] = baseline.Measurement{Status: "measured", Value: float64(len(report.Evidence.LogAnomalies)), Unit: "count"}
		if len(report.Evidence.LogAnomalies) == 0 {
			measurements["logCorrelation"] = baseline.Measurement{Status: "unknown", Unit: "ratio"}
		} else {
			correlated := 0
			for _, anomaly := range report.Evidence.LogAnomalies {
				if anomaly.TraceID != "" {
					correlated++
				}
			}
			measurements["logCorrelation"] = baseline.Measurement{Status: "measured", Value: float64(correlated) / float64(len(report.Evidence.LogAnomalies)), Unit: "ratio"}
		}
	}
	dbSpans := 0
	for _, span := range report.Evidence.Spans {
		if span.Attributes["db.system"] != "" || span.Attributes["db.system.name"] != "" {
			dbSpans++
		}
	}
	if tempoStatus != "unavailable" && tempoStatus != "unknown" {
		measurements["dbSpanCount"] = baseline.Measurement{Status: "measured", Value: float64(dbSpans), Unit: "count"}
		measurements["slowDBOperations"] = baseline.Measurement{Status: "measured", Value: float64(len(report.Evidence.DBFindings)), Unit: "count"}
		measurements["nPlusOneFindings"] = baseline.Measurement{Status: "measured", Value: float64(repeatedDBPatternCount(report)), Unit: "count"}
	}
	snapshot := baseline.Snapshot{
		ServiceName:  report.ServiceName,
		Measurements: measurements,
	}
	if report.SoakResult != nil && (report.SoakResult.TotalRequests > 0 || report.SoakResult.FailedRequests > 0) {
		errCount := report.SoakResult.FailedRequests
		for code, count := range report.SoakResult.StatusDistribution {
			if code >= 400 {
				errCount += count
			}
		}
		denom := report.SoakResult.TotalRequests + report.SoakResult.FailedRequests
		errorRate := 0.0
		if denom > 0 {
			errorRate = float64(errCount) / float64(denom)
		}
		concurrency := report.SoakResult.Concurrency
		if concurrency <= 0 {
			concurrency = 1
		}
		var p50, p95, p99 float64
		p99 = report.SlowestPathLatency
		if report.SoakResult.Latency != nil {
			p50 = report.SoakResult.Latency.P50MS
			p95 = report.SoakResult.Latency.P95MS
			if report.SoakResult.Latency.P99MS > 0 {
				p99 = report.SoakResult.Latency.P99MS
			}
		}
		snapshot.LoadProfile = &baseline.LoadProfile{
			DurationSeconds: report.SoakResult.DurationElapsed.Seconds(),
			Concurrency:     concurrency,
			ThroughputRPS:   report.SoakResult.RPS,
			TotalRequests:   report.SoakResult.TotalRequests,
			ErrorRate:       errorRate,
			P50LatencyMS:    p50,
			P95LatencyMS:    p95,
			P99LatencyMS:    p99,
		}
	}
	return snapshot
}

func evidenceStatus(result evidence.Result, source string) string {
	for _, item := range result.Provenance {
		if item.Source == source {
			return item.Status
		}
	}
	return "unknown"
}

func queryFirst(client *http.Client, baseURL, expr string) (sample, error) {
	items, err := queryVector(client, baseURL, expr)
	if err != nil || len(items) == 0 {
		return sample{}, err
	}
	return items[0], nil
}

func queryVector(client *http.Client, baseURL, expr string) ([]sample, error) {
	endpoint, err := observability.ValidateURL(baseURL)
	if err != nil {
		return nil, err
	}
	values := make(url.Values)
	values.Set("query", expr)
	bounded := &observability.Client{HTTP: client, BodyLimit: observability.DefaultBodyLimit}
	resp, err := bounded.Do(context.Background(), http.MethodGet, endpoint, "/api/v1/query", values, nil)
	if err != nil {
		return nil, err
	}
	var payload struct {
		Status string `json:"status"`
		Data   struct {
			Result []struct {
				Metric map[string]string `json:"metric"`
				Value  []any             `json:"value"`
			} `json:"result"`
		} `json:"data"`
	}
	if err := json.NewDecoder(bytes.NewReader(resp.Body)).Decode(&payload); err != nil {
		return nil, err
	}
	if payload.Status != "success" || len(payload.Data.Result) == 0 {
		return nil, nil
	}
	out := make([]sample, 0, len(payload.Data.Result))
	for _, r := range payload.Data.Result {
		if len(r.Value) < 2 {
			continue
		}
		raw, ok := r.Value[1].(string)
		if !ok {
			continue
		}
		value, parseErr := strconv.ParseFloat(raw, 64)
		if parseErr != nil || math.IsNaN(value) || math.IsInf(value, 0) {
			continue
		}
		out = append(out, sample{Metric: r.Metric, Value: value, Found: true})
	}
	return out, nil
}

func collectLiveRoutes(client *http.Client, promURL, service, window string, defaultDBMS float64, soakRes *smoke.Report, e2e *EndToEndLayer) []RouteMetric {
	byRoute := map[string]*RouteMetric{}
	p95Vec, err := queryVector(client, promURL, `histogram_quantile(0.95, sum(rate(http_server_duration_milliseconds_bucket{service_name=`+service+`}[`+window+`])) by (le, http_route, route, path, url_path, http_target, http_method))`)
	if err == nil && len(p95Vec) == 0 {
		p95Vec, _ = queryVector(client, promURL, `histogram_quantile(0.95, sum(rate(http_server_request_duration_seconds_bucket{service_name=`+service+`}[`+window+`])) by (le, http_route, route, path, url_path, http_target, http_method)) * 1000`)
	}
	for _, s := range p95Vec {
		r := firstNonEmpty(s.Metric["http_route"], s.Metric["route"], s.Metric["path"], s.Metric["url_path"], s.Metric["http_target"])
		if r == "" {
			continue
		}
		byRoute[r] = &RouteMetric{
			Route:   r,
			Method:  s.Metric["http_method"],
			P95MS:   s.Value,
			DBP95MS: defaultDBMS,
			Source:  "prometheus",
			Status:  "measured",
		}
	}
	p50Vec, _ := queryVector(client, promURL, `histogram_quantile(0.50, sum(rate(http_server_duration_milliseconds_bucket{service_name=`+service+`}[`+window+`])) by (le, http_route, route, path, url_path, http_target, http_method))`)
	for _, s := range p50Vec {
		r := firstNonEmpty(s.Metric["http_route"], s.Metric["route"], s.Metric["path"], s.Metric["url_path"], s.Metric["http_target"])
		if rm, ok := byRoute[r]; ok {
			rm.P50MS = s.Value
		}
	}
	p99Vec, _ := queryVector(client, promURL, `histogram_quantile(0.99, sum(rate(http_server_duration_milliseconds_bucket{service_name=`+service+`}[`+window+`])) by (le, http_route, route, path, url_path, http_target, http_method))`)
	for _, s := range p99Vec {
		r := firstNonEmpty(s.Metric["http_route"], s.Metric["route"], s.Metric["path"], s.Metric["url_path"], s.Metric["http_target"])
		if rm, ok := byRoute[r]; ok {
			rm.P99MS = s.Value
		}
	}
	rpsVec, _ := queryVector(client, promURL, `sum(rate(http_server_duration_milliseconds_count{service_name=`+service+`}[`+window+`])) by (http_route)`)
	for _, s := range rpsVec {
		r := firstNonEmpty(s.Metric["http_route"], s.Metric["route"], s.Metric["path"])
		if rm, ok := byRoute[r]; ok {
			rm.RPS = s.Value
		}
	}
	cntVec, _ := queryVector(client, promURL, `sum(increase(http_server_duration_milliseconds_count{service_name=`+service+`}[`+window+`])) by (http_route)`)
	for _, s := range cntVec {
		r := firstNonEmpty(s.Metric["http_route"], s.Metric["route"], s.Metric["path"])
		if rm, ok := byRoute[r]; ok {
			rm.Requests = int(math.Round(s.Value))
		}
	}
	if e2e != nil {
		for _, step := range e2e.Steps {
			r := step.URL
			if parsed, err := url.Parse(step.URL); err == nil && parsed.Path != "" {
				r = parsed.Path
			}
			if _, exists := byRoute[r]; !exists {
				st := "measured"
				if !step.OK {
					st = "unavailable"
				}
				byRoute[r] = &RouteMetric{
					Route:    r,
					Method:   step.Method,
					P50MS:    step.DurationMS,
					P95MS:    step.DurationMS,
					P99MS:    step.DurationMS,
					Requests: 1,
					Source:   "journey",
					Status:   st,
				}
			}
		}
	}
	if soakRes != nil && soakRes.Latency != nil && len(byRoute) == 0 {
		return buildLocalRoutes("/", soakRes, 0, e2e)
	}
	out := make([]RouteMetric, 0, len(byRoute))
	for _, rm := range byRoute {
		out = append(out, *rm)
	}
	sort.Slice(out, func(i, j int) bool {
		return out[i].P95MS > out[j].P95MS
	})
	return out
}

func buildLocalRoutes(soakPath string, soakRes *smoke.Report, soakErrorRate float64, e2e *EndToEndLayer) []RouteMetric {
	byRoute := map[string]RouteMetric{}
	if soakRes != nil && soakRes.Latency != nil {
		if soakPath == "" {
			soakPath = "/"
		}
		byRoute[soakPath] = RouteMetric{
			Route:     soakPath,
			P50MS:     soakRes.Latency.P50MS,
			P95MS:     soakRes.Latency.P95MS,
			P99MS:     soakRes.Latency.P99MS,
			RPS:       soakRes.RPS,
			Requests:  soakRes.TotalRequests,
			ErrorRate: soakErrorRate * 100,
			Source:    "soak",
			Status:    "measured",
		}
	}
	if e2e != nil {
		for _, step := range e2e.Steps {
			r := step.URL
			if parsed, err := url.Parse(step.URL); err == nil && parsed.Path != "" {
				r = parsed.Path
			}
			if existing, exists := byRoute[r]; exists {
				if step.Method != "" && existing.Method == "" {
					existing.Method = step.Method
					byRoute[r] = existing
				}
				continue
			}
			st := "measured"
			if !step.OK {
				st = "unavailable"
			}
			byRoute[r] = RouteMetric{
				Route:    r,
				Method:   step.Method,
				P50MS:    step.DurationMS,
				P95MS:    step.DurationMS,
				P99MS:    step.DurationMS,
				Requests: 1,
				Source:   "journey",
				Status:   st,
			}
		}
	}
	out := make([]RouteMetric, 0, len(byRoute))
	for _, rm := range byRoute {
		out = append(out, rm)
	}
	sort.Slice(out, func(i, j int) bool {
		return out[i].P95MS > out[j].P95MS
	})
	return out
}

func firstNonEmpty(values ...string) string {
	for _, value := range values {
		if strings.TrimSpace(value) != "" {
			return value
		}
	}
	return ""
}
