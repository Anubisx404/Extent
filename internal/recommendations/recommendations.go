package recommendations

import (
	"fmt"
	"strings"
)

type Input struct {
	SlowestPath          string
	DBShare              float64
	RepeatedDBPatterns   int
	LogsMissingTraceID   int
	ContainerCPU         float64
	HostCPU              float64
	RateLimit429Count    float64
	DBPoolWaiting        float64
	QueueLag             float64
	MemoryGrowthBytesSec float64
	TraceExamples        []string
	SoakErrorRate        float64
	SoakP50MS            float64
	SoakP95MS            float64
	SoakP99MS            float64
	NetworkDNSMS         float64
	NetworkTLSMS         float64
	NetworkLossRatio     float64
	DBBufferHitRatio     float64
	DBLockWaits          float64
	CacheHitRatio        float64
	GCPauseP95MS         float64
	EventLoopLagMS       float64
	FrontendLCPMS        float64
	FrontendINPMS        float64
	FrontendCLS          float64
	FrontendTBTMS        float64
	FrontendHydrationMS  float64
	ApdexScore           float64
}

type Result struct {
	Items []Item `json:"items"`
}

type Item struct {
	Title      string `json:"title"`
	Evidence   string `json:"evidence"`
	Suggestion string `json:"suggestion"`
}

func Synthesize(input Input) Result {
	var items []Item
	path := input.SlowestPath
	if path == "" {
		path = "the slowest route"
	}
	if input.DBShare >= 0.6 {
		items = append(items, Item{
			Title:      "Database-bound request path",
			Evidence:   path + " spends most observed time in PostgreSQL/database spans.",
			Suggestion: "Inspect query plans, add missing indexes, and batch repeated lookups before scaling app CPU.",
		})
	}
	if input.RepeatedDBPatterns > 0 {
		items = append(items, Item{
			Title:      "Possible N+1 query pattern",
			Evidence:   "The same normalized database statement pattern repeated many times in request traces.",
			Suggestion: "Replace per-row queries with a single WHERE id IN (...) lookup or preloaded relation.",
		})
	}
	if input.LogsMissingTraceID > 0 {
		items = append(items, Item{
			Title:      "Log correlation gap",
			Evidence:   "Some error logs are missing trace_id/span_id fields.",
			Suggestion: "Patch logger bindings so every request/job log includes trace_id, span_id, service.name, and environment.",
		})
	}
	if input.ContainerCPU < 0.6 && input.HostCPU < 0.6 && input.DBShare >= 0.6 {
		items = append(items, Item{
			Title:      "CPU is not the primary bottleneck",
			Evidence:   "Container and host CPU are below saturation while DB span share is high.",
			Suggestion: "Prioritize query batching/indexing over increasing CPU limits.",
		})
	}
	if input.RateLimit429Count > 0 {
		items = append(items, Item{
			Title:      "Rate limiting / HTTP 429 throttling detected",
			Evidence:   fmt.Sprintf("%.0f throttled HTTP 429 responses observed under load.", input.RateLimit429Count),
			Suggestion: "Increase API rate limits, implement backoff/jitter on clients, or scale horizontal replica count.",
		})
	}
	if input.DBPoolWaiting > 0 {
		items = append(items, Item{
			Title:      "Database connection pool exhaustion",
			Evidence:   fmt.Sprintf("%.0f requests/clients waiting for available database connections.", input.DBPoolWaiting),
			Suggestion: "Increase database pool max connections, optimize connection lease durations, or add read replicas.",
		})
	}
	if input.QueueLag > 0 {
		items = append(items, Item{
			Title:      "Queue consumer starvation / backpressure",
			Evidence:   fmt.Sprintf("Queue message backlog detected (%.0f messages waiting).", input.QueueLag),
			Suggestion: "Scale queue worker concurrency, increase consumer batch sizes, or partition high-traffic topics.",
		})
	}
	if input.MemoryGrowthBytesSec > 0 {
		items = append(items, Item{
			Title:      "Potential memory leak detected",
			Evidence:   fmt.Sprintf("Positive memory growth slope (%.0f bytes/sec) observed during observation window.", input.MemoryGrowthBytesSec),
			Suggestion: "Profile heap allocations with pprof, check for unbounded cache growth or unclosed connection handles.",
		})
	}
	if input.SoakErrorRate > 0.01 {
		items = append(items, Item{
			Title:      "Elevated HTTP error rate under load",
			Evidence:   fmt.Sprintf("%.1f%% of synthetic requests failed or returned HTTP >= 400.", input.SoakErrorRate*100),
			Suggestion: "Inspect error logs and handler panic/timeout paths before increasing concurrency.",
		})
	}
	if input.SoakP95MS >= 500 {
		items = append(items, Item{
			Title:      "High endpoint latency under load",
			Evidence:   fmt.Sprintf("Client-observed p95 latency reached %.1f ms under load.", input.SoakP95MS),
			Suggestion: "Profile hot request handlers, downstream calls, and connection pool contention.",
		})
	}
	if input.SoakP50MS > 0 && input.SoakP99MS >= input.SoakP50MS*4 && input.SoakP99MS >= 50 {
		items = append(items, Item{
			Title:      "Tail latency amplification (p99/p50 skew)",
			Evidence:   fmt.Sprintf("p99 latency (%.1f ms) is %.1fx p50 (%.1f ms).", input.SoakP99MS, input.SoakP99MS/input.SoakP50MS, input.SoakP50MS),
			Suggestion: "Check GC pauses, lock contention, or queueing delays under concurrent load.",
		})
	}
	if input.NetworkLossRatio > 0 || input.NetworkTLSMS >= 150 {
		items = append(items, Item{
			Title:      "Network or TLS handshake overhead",
			Evidence:   fmt.Sprintf("Network probe measured %.1f ms TLS handshake and %.1f%% packet/request loss.", input.NetworkTLSMS, input.NetworkLossRatio*100),
			Suggestion: "Enable HTTP/2 or HTTP/3 connection reuse, TLS session resumption, and check upstream edge health.",
		})
	}
	if input.DBBufferHitRatio > 0 && input.DBBufferHitRatio < 0.99 {
		items = append(items, Item{
			Title:      "Low database buffer cache hit ratio",
			Evidence:   fmt.Sprintf("Database buffer hit ratio is %.2f%% (target >99%%).", input.DBBufferHitRatio*100),
			Suggestion: "Increase shared_buffers/RAM or reduce full table scans with covering indexes.",
		})
	}
	if input.DBLockWaits > 0 {
		items = append(items, Item{
			Title:      "Database lock contention detected",
			Evidence:   fmt.Sprintf("%.0f exclusive lock waits observed in the database layer.", input.DBLockWaits),
			Suggestion: "Shorten transaction scope, acquire row locks in consistent order, and avoid long-running DDL.",
		})
	}
	if input.CacheHitRatio > 0 && input.CacheHitRatio < 0.80 {
		items = append(items, Item{
			Title:      "Low cache hit ratio",
			Evidence:   fmt.Sprintf("Cache hit ratio is %.1f%%, sending excessive reads to primary storage.", input.CacheHitRatio*100),
			Suggestion: "Review cache key TTLs, warm hot keys on startup, and prevent cache stampedes.",
		})
	}
	if input.EventLoopLagMS >= 50 || input.GCPauseP95MS >= 50 {
		items = append(items, Item{
			Title:      "Application runtime stall (GC / event loop lag)",
			Evidence:   fmt.Sprintf("Observed %.1f ms event loop lag and %.1f ms p95 GC pause.", input.EventLoopLagMS, input.GCPauseP95MS),
			Suggestion: "Move CPU-heavy parsing or crypto off the main thread/goroutine hot path and reduce short-lived allocations.",
		})
	}
	if input.FrontendLCPMS >= 2500 {
		items = append(items, Item{
			Title:      "Largest Contentful Paint (LCP) exceeds 2.5s budget",
			Evidence:   fmt.Sprintf("Measured browser LCP is %.0f ms (target < 2500 ms).", input.FrontendLCPMS),
			Suggestion: "Preload hero images/fonts, reduce server TTFB, and inline critical CSS.",
		})
	}
	if input.FrontendINPMS >= 200 {
		items = append(items, Item{
			Title:      "Interaction to Next Paint (INP) exceeds 200ms budget",
			Evidence:   fmt.Sprintf("Measured browser INP is %.0f ms (target < 200 ms).", input.FrontendINPMS),
			Suggestion: "Break up long synchronous event handlers and defer non-urgent DOM updates.",
		})
	}
	if input.FrontendCLS >= 0.1 {
		items = append(items, Item{
			Title:      "Cumulative Layout Shift (CLS) exceeds 0.1 budget",
			Evidence:   fmt.Sprintf("Measured browser CLS is %.3f (target < 0.1).", input.FrontendCLS),
			Suggestion: "Reserve explicit width/height dimensions on dynamic banners, images, and async slots.",
		})
	}
	if input.FrontendTBTMS >= 200 || input.FrontendHydrationMS >= 500 {
		items = append(items, Item{
			Title:      "Main-thread blocking or slow SSR hydration",
			Evidence:   fmt.Sprintf("Measured %.0f ms Total Blocking Time and %.0f ms hydration.", input.FrontendTBTMS, input.FrontendHydrationMS),
			Suggestion: "Code-split large client bundles and defer non-critical third-party scripts.",
		})
	}
	if input.ApdexScore > 0 && input.ApdexScore < 0.70 {
		items = append(items, Item{
			Title:      "Low end-to-end Apdex score",
			Evidence:   fmt.Sprintf("End-to-end Apdex score is %.2f (below 0.70 Fair threshold).", input.ApdexScore),
			Suggestion: "Inspect the trace waterfall and slowest journey steps to eliminate high-variance tail delays.",
		})
	}
	if len(items) == 0 {
		items = append(items, Item{
			Title:      "Need more telemetry evidence",
			Evidence:   "No dominant bottleneck was identified from the current signals.",
			Suggestion: "Run `extent verify --url`, generate realistic traffic, then rerun `extent report --format markdown`.",
		})
	}
	return Result{Items: items}
}

func (r Result) Markdown() string {
	var b strings.Builder
	for _, item := range r.Items {
		b.WriteString("- " + item.Title + ": " + item.Evidence + " " + item.Suggestion + "\n")
	}
	return b.String()
}
