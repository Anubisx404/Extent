package localtelemetry

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"testing"
	"time"

	"github.com/Anubisx404/Extent/internal/evidence"
	"github.com/Anubisx404/Extent/internal/scorer"
)

func TestManagerIngestsOTLPAndServesScorerAndEvidence(t *testing.T) {
	mgr := NewManager(Config{
		Host:      "127.0.0.1",
		OTLPPort:  0,
		PromPort:  0,
		TempoPort: 0,
		LokiPort:  0,
	})
	if err := mgr.Start(context.Background()); err != nil {
		t.Fatalf("start manager: %v", err)
	}
	defer func() { _ = mgr.Stop() }()

	st := mgr.Status()
	if !st.Running {
		t.Fatalf("expected running status")
	}

	nowNS := time.Now().UnixNano()
	traceID := "0123456789abcdef0123456789abcdef"

	tracesPayload := map[string]any{
		"resourceSpans": []map[string]any{
			{
				"resource": map[string]any{
					"attributes": []map[string]any{
						{"key": "service.name", "value": map[string]any{"stringValue": "py-svc"}},
					},
				},
				"scopeSpans": []map[string]any{
					{
						"spans": []map[string]any{
							{
								"traceId":           traceID,
								"spanId":            "1111111111111111",
								"name":              "GET /api/tasks",
								"kind":              2,
								"startTimeUnixNano": nowNS - 80_000_000,
								"endTimeUnixNano":   nowNS,
								"attributes": []map[string]any{
									{"key": "http.route", "value": map[string]any{"stringValue": "/api/tasks"}},
									{"key": "http.request.method", "value": map[string]any{"stringValue": "GET"}},
									{"key": "http.response.status_code", "value": map[string]any{"intValue": 200}},
								},
							},
							{
								"traceId":           traceID,
								"spanId":            "2222222222222222",
								"parentSpanId":      "1111111111111111",
								"name":              "SELECT tasks",
								"kind":              3,
								"startTimeUnixNano": nowNS - 50_000_000,
								"endTimeUnixNano":   nowNS - 30_000_000,
								"attributes": []map[string]any{
									{"key": "db.system", "value": map[string]any{"stringValue": "sqlite"}},
									{"key": "db.statement", "value": map[string]any{"stringValue": "SELECT * FROM tasks WHERE id = 1"}},
								},
							},
							{
								"traceId":           traceID,
								"spanId":            "3333333333333333",
								"parentSpanId":      "1111111111111111",
								"name":              "SELECT tasks",
								"kind":              3,
								"startTimeUnixNano": nowNS - 25_000_000,
								"endTimeUnixNano":   nowNS - 10_000_000,
								"attributes": []map[string]any{
									{"key": "db.system", "value": map[string]any{"stringValue": "sqlite"}},
									{"key": "db.statement", "value": map[string]any{"stringValue": "SELECT * FROM tasks WHERE id = 2"}},
								},
							},
						},
					},
				},
			},
		},
	}

	metricsPayload := map[string]any{
		"resourceMetrics": []map[string]any{
			{
				"resource": map[string]any{
					"attributes": []map[string]any{
						{"key": "service.name", "value": map[string]any{"stringValue": "py-svc"}},
					},
				},
				"scopeMetrics": []map[string]any{
					{
						"metrics": []map[string]any{
							{
								"name": "process_resident_memory_bytes",
								"gauge": map[string]any{
									"dataPoints": []map[string]any{{"asDouble": 42000000}},
								},
							},
							{
								"name": "db_client_connections_usage",
								"gauge": map[string]any{
									"dataPoints": []map[string]any{
										{"asDouble": 2, "attributes": []map[string]any{{"key": "state", "value": map[string]any{"stringValue": "used"}}}},
										{"asDouble": 6, "attributes": []map[string]any{{"key": "state", "value": map[string]any{"stringValue": "idle"}}}},
									},
								},
							},
						},
					},
				},
			},
		},
	}

	logsPayload := map[string]any{
		"resourceLogs": []map[string]any{
			{
				"resource": map[string]any{
					"attributes": []map[string]any{
						{"key": "service.name", "value": map[string]any{"stringValue": "py-svc"}},
					},
				},
				"scopeLogs": []map[string]any{
					{
						"logRecords": []map[string]any{
							{
								"timeUnixNano": nowNS,
								"severityText": "INFO",
								"body":         map[string]any{"stringValue": "GET /api/tasks 200"},
								"traceId":      traceID,
								"spanId":       "1111111111111111",
								"attributes": []map[string]any{
									{"key": "http.request.header.x_request_id", "value": map[string]any{"stringValue": "req-123"}},
								},
							},
						},
					},
				},
			},
		},
	}

	postJSON(t, st.OTLPURL+"/v1/traces", tracesPayload)
	postJSON(t, st.OTLPURL+"/v1/metrics", metricsPayload)
	postJSON(t, st.OTLPURL+"/v1/logs", logsPayload)

	sc := scorer.Build(scorer.Config{
		PrometheusURL: st.PrometheusURL,
		TempoURL:      st.TempoURL,
		LokiURL:       st.LokiURL,
		ServiceName:   "py-svc",
		Lookback:      "15m",
	})
	if sc.Total != 100 || !sc.Complete {
		t.Fatalf("expected 100/100 complete score, got total=%d complete=%v summary=%s dims=%+v", sc.Total, sc.Complete, sc.Summary, sc.Dimensions)
	}

	ev := evidence.Collect(evidence.Config{
		PrometheusURL: st.PrometheusURL,
		TempoURL:      st.TempoURL,
		LokiURL:       st.LokiURL,
		ServiceName:   "py-svc",
		Window:        "15m",
	})
	if len(ev.Traces) != 1 {
		t.Fatalf("expected 1 trace, got %d (warnings=%v)", len(ev.Traces), ev.Warnings)
	}
	if len(ev.DBFindings) != 1 || ev.DBFindings[0].RepeatCount != 2 {
		t.Fatalf("expected N+1 DBFinding with repeatCount=2, got %+v", ev.DBFindings)
	}
	if len(ev.Logs) != 1 {
		t.Fatalf("expected 1 log event, got %d", len(ev.Logs))
	}
	if ev.Saturation == nil || ev.Saturation.DBPoolActive != 2 {
		t.Fatalf("expected DBPoolActive=2, got %+v", ev.Saturation)
	}
	if len(ev.ExternalHTTP) != 0 {
		t.Fatalf("expected 0 external HTTP findings for server span, got %+v", ev.ExternalHTTP)
	}
	if len(ev.Spans) == 0 || ev.Spans[0].DurationMS <= 0 {
		t.Fatalf("expected non-zero span durations, got %+v", ev.Spans)
	}
}

func postJSON(t *testing.T, url string, body any) {
	t.Helper()
	raw, err := json.Marshal(body)
	if err != nil {
		t.Fatalf("marshal: %v", err)
	}
	resp, err := http.Post(url, "application/json", bytes.NewReader(raw))
	if err != nil {
		t.Fatalf("post %s: %v", url, err)
	}
	_ = resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("post %s status %d", url, resp.StatusCode)
	}
}
