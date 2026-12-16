package reporter

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/Anubisx404/Extent/internal/evidence"
	"github.com/Anubisx404/Extent/internal/frontend"
	"github.com/Anubisx404/Extent/internal/journey"
)

func TestBuildFullEightLayersAndNaNFiltering(t *testing.T) {
	prom := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		q := r.URL.Query().Get("query")
		w.Header().Set("Content-Type", "application/json")
		val := `"0"`
		metricJSON := `{}`
		switch {
		case strings.Contains(q, "http_server_duration_milliseconds_bucket") && strings.Contains(q, "0.95"):
			val = `"120"`
			metricJSON = `{"http_route":"/api/orders"}`
		case strings.Contains(q, "http_server_duration_milliseconds_bucket") && strings.Contains(q, "0.50"):
			val = `"35"`
		case strings.Contains(q, "http_server_duration_milliseconds_bucket") && strings.Contains(q, "0.99"):
			val = `"240"`
		case strings.Contains(q, "http_server_duration_milliseconds_count") && strings.Contains(q, "5.."):
			val = `"0.5"`
		case strings.Contains(q, "http_server_duration_milliseconds_count"):
			val = `"45"`
		case strings.Contains(q, "db_client_operation_duration_seconds_bucket") && strings.Contains(q, "0.95"):
			val = `"0.08"`
		case strings.Contains(q, "db_client_operation_duration_seconds_sum"):
			val = `"1.8"`
		case strings.Contains(q, "http_server_request_duration_seconds_sum") || strings.Contains(q, "http_server_duration_milliseconds_sum"):
			val = `"3.0"`
		case strings.Contains(q, "node_cpu_seconds_total{mode=\"idle\"}"):
			val = `"0.6"`
		case strings.Contains(q, "node_cpu_seconds_total{mode=\"steal\"}"):
			val = `"0.01"`
		case strings.Contains(q, "node_load1"):
			val = `"1.25"`
		case strings.Contains(q, "pg_stat_database_blks_hit"):
			val = `"0.992"`
		case strings.Contains(q, "redis_keyspace_hits_total"):
			val = `"0.94"`
		case strings.Contains(q, "nodejs_eventloop_lag_ms"):
			val = `"18.5"`
		case strings.Contains(q, "runtime_gc_pause_ms"):
			val = `"NaN"`
		default:
			_, _ = w.Write([]byte(`{"status":"success","data":{"result":[]}}`))
			return
		}
		_, _ = w.Write([]byte(`{"status":"success","data":{"result":[{"metric":` + metricJSON + `,"value":[1,` + val + `]}]}}`))
	}))
	defer prom.Close()

	target := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("CF-Cache-Status", "HIT")
		w.Header().Set("Content-Type", "text/html")
		_, _ = w.Write([]byte(`<!doctype html><html><body><h1>Orders</h1><button id="go" onclick="this.textContent='done'">Go</button><script>performance.mark("__extent_hydration_end")</script></body></html>`))
	}))
	defer target.Close()

	_, browserErr := frontend.FindBrowser()
	runBrowser := browserErr == nil

	rep := Build(Config{
		PrometheusURL:  prom.URL,
		ServiceName:    "orders",
		TargetURL:      target.URL,
		SoakDuration:   300 * time.Millisecond,
		BrowserProbe:   runBrowser,
		ApdexThreshold: 200 * time.Millisecond,
		JourneyName:    "orders-flow",
		JourneySteps: []journey.Step{
			{Name: "home", Method: "GET", URL: target.URL, ExpectedStatus: 200},
		},
	})

	if rep.Layers == nil {
		t.Fatalf("expected Layers to be populated")
	}
	if rep.Layers.Infrastructure == nil || rep.Layers.Infrastructure.Status != "measured" || rep.Layers.Infrastructure.LoadAvg1m != 1.25 {
		t.Fatalf("unexpected Infrastructure layer: %#v", rep.Layers.Infrastructure)
	}
	if rep.Layers.NetworkEdge == nil || rep.Layers.NetworkEdge.Status != "measured" || rep.Layers.NetworkEdge.EdgeCacheHitRatio != 1.0 {
		t.Fatalf("unexpected NetworkEdge layer: %#v", rep.Layers.NetworkEdge)
	}
	if rep.Layers.DatabaseStorage == nil || rep.Layers.DatabaseStorage.BufferHitRatio != 0.992 {
		t.Fatalf("unexpected DatabaseStorage layer: %#v", rep.Layers.DatabaseStorage)
	}
	if rep.Layers.CacheMessaging == nil || rep.Layers.CacheMessaging.CacheHitRatio != 0.94 {
		t.Fatalf("unexpected CacheMessaging layer: %#v", rep.Layers.CacheMessaging)
	}
	if rep.Layers.ApplicationRuntime == nil || rep.Layers.ApplicationRuntime.EventLoopLagMS != 18.5 || rep.Layers.ApplicationRuntime.GCPauseP95MS != 0 {
		t.Fatalf("unexpected ApplicationRuntime layer (NaN must be filtered): %#v", rep.Layers.ApplicationRuntime)
	}
	if rep.Layers.APIEndpoint == nil || rep.Layers.APIEndpoint.RPS != 45 || rep.Layers.APIEndpoint.P99MS != 240 {
		t.Fatalf("unexpected APIEndpoint layer: %#v", rep.Layers.APIEndpoint)
	}
	if rep.Layers.EndToEnd == nil || rep.Layers.EndToEnd.Apdex == nil || rep.Layers.EndToEnd.Apdex.Score <= 0 {
		t.Fatalf("unexpected EndToEnd layer: %#v", rep.Layers.EndToEnd)
	}
	if runBrowser {
		if rep.Layers.Frontend == nil || rep.Layers.Frontend.Status != "measured" || rep.Layers.Frontend.LCPMS <= 0 {
			t.Fatalf("unexpected Frontend layer: %#v", rep.Layers.Frontend)
		}
		md := RenderMarkdown(rep, "30m")
		if !strings.Contains(md, "Browser Core Web Vitals (Layer 7)") || !strings.Contains(md, "Network & Edge") {
			t.Fatalf("markdown missing 8-layer sections:\n%s", md)
		}
		htm := RenderHTML(rep, "30m")
		if !strings.Contains(htm, "Layer 7 Web Vitals") || !strings.Contains(htm, "Layer 2 Network") {
			t.Fatalf("html missing 8-layer sections")
		}
	}
}

func TestComputeDBShareFromTraces(t *testing.T) {
	ev := evidence.Result{
		Traces: []evidence.TraceExample{{TraceID: "t1", DurationMS: 100}},
		Spans: []evidence.SpanEvidence{
			{TraceID: "t1", Kind: "database", DurationMS: 45},
			{TraceID: "t1", Kind: "database", DurationMS: 25},
		},
	}
	if got := computeDBShare(ev, 0, 0); got != 0.7 {
		t.Fatalf("computeDBShare = %v, want 0.7", got)
	}
}

func TestBuildPrometheusFallbacksForAllRemainingSubMetrics(t *testing.T) {
	prom := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		q := r.URL.Query().Get("query")
		w.Header().Set("Content-Type", "application/json")
		val := ""
		metricJSON := `{}`
		switch {
		case strings.Contains(q, "http_server_duration_milliseconds_bucket") && strings.Contains(q, "by (le, http_route"):
			val = `"95"`
			metricJSON = `{"url_path":"/graphql"}`
		case strings.Contains(q, `http_server_duration_milliseconds_bucket{service_name="web",le="500"}`):
			val = `"90"`
		case strings.Contains(q, `http_server_duration_milliseconds_bucket{service_name="web",le="2000"}`):
			val = `"98"`
		case strings.Contains(q, `http_server_duration_milliseconds_count{service_name="web"}`):
			val = `"100"`
		case strings.Contains(q, "container_cpu_usage_seconds_total"):
			val = `"1.6"`
		case strings.Contains(q, "container_spec_cpu_quota"):
			val = `"2"`
		case strings.Contains(q, "pg_stat_statements_total_plan_time_seconds"):
			val = `"4"`
		case strings.Contains(q, "pg_stat_statements_total_exec_time_seconds"):
			val = `"21"`
		case strings.Contains(q, "s3_client_bytes_total"):
			val = `"5"`
		case strings.Contains(q, "runtime_worker_pool_utilization_ratio"):
			val = `"42"`
		case strings.Contains(q, "rpc_server_duration_milliseconds_bucket"):
			val = `"19"`
		case strings.Contains(q, "graphql_operation_duration_milliseconds_bucket"):
			val = `"44"`
		case strings.Contains(q, "ws_messages_total"):
			val = `"120"`
		case strings.Contains(q, "http_server_serialization_duration_seconds_bucket"):
			val = `"6"`
		case strings.Contains(q, "edge_dns_lookup_ms"):
			val = `"3.5"`
		case strings.Contains(q, "browser_web_vital_lcp_ms_bucket"):
			val = `"1250"`
		case strings.Contains(q, "browser_web_vital_inp_ms_bucket"):
			val = `"65"`
		case strings.Contains(q, "browser_web_vital_cls_bucket"):
			val = `"0.03"`
		default:
			_, _ = w.Write([]byte(`{"status":"success","data":{"result":[]}}`))
			return
		}
		_, _ = w.Write([]byte(`{"status":"success","data":{"result":[{"metric":` + metricJSON + `,"value":[1,` + val + `]}]}}`))
	}))
	defer prom.Close()

	rep := Build(Config{PrometheusURL: prom.URL, ServiceName: "web", Window: "30m"})
	if rep.SlowestPath != "/graphql" {
		t.Fatalf("SlowestPath = %q, want /graphql", rep.SlowestPath)
	}
	if rep.Layers.Infrastructure == nil || rep.Layers.Infrastructure.ContainerCPUUtilPct != 80 {
		t.Fatalf("ContainerCPUUtilPct = %#v, want 80", rep.Layers.Infrastructure)
	}
	if !strings.Contains(rep.Summary, "container CPU pressure is high at 80%") {
		t.Fatalf("expected normalized container CPU summary, got %q", rep.Summary)
	}
	if rep.Layers.NetworkEdge == nil || rep.Layers.NetworkEdge.Source != "prometheus" || rep.Layers.NetworkEdge.DNSLookupMS != 3.5 {
		t.Fatalf("unexpected Prometheus NetworkEdge: %#v", rep.Layers.NetworkEdge)
	}
	if rep.Layers.DatabaseStorage == nil || rep.Layers.DatabaseStorage.PlanTimeMS != 4 || rep.Layers.DatabaseStorage.ExecTimeMS != 21 || rep.Layers.DatabaseStorage.ObjectStorageMBs != 5 {
		t.Fatalf("unexpected DB sub-metrics: %#v", rep.Layers.DatabaseStorage)
	}
	if rep.Layers.ApplicationRuntime == nil || rep.Layers.ApplicationRuntime.WorkerPoolUtilPct != 42 {
		t.Fatalf("unexpected WorkerPoolUtilPct: %#v", rep.Layers.ApplicationRuntime)
	}
	if rep.Layers.APIEndpoint == nil || rep.Layers.APIEndpoint.GRPCP95MS != 19 || rep.Layers.APIEndpoint.GraphQLP95MS != 44 || rep.Layers.APIEndpoint.WebSocketMsgRate != 120 || rep.Layers.APIEndpoint.SerializationMS != 6 {
		t.Fatalf("unexpected API sub-metrics: %#v", rep.Layers.APIEndpoint)
	}
	if rep.Layers.Frontend == nil || rep.Layers.Frontend.Source != "prometheus-rum" || rep.Layers.Frontend.LCPMS != 1250 || rep.Layers.Frontend.Budgets["lcp"] != "good" {
		t.Fatalf("unexpected Prometheus RUM Frontend: %#v", rep.Layers.Frontend)
	}
	if rep.Layers.EndToEnd == nil || rep.Layers.EndToEnd.Apdex == nil || rep.Layers.EndToEnd.Apdex.Score != 0.94 || rep.Layers.EndToEnd.Apdex.Rating != "Excellent" {
		t.Fatalf("unexpected Prometheus Apdex: %#v", rep.Layers.EndToEnd)
	}
}
