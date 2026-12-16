package localtelemetry

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strconv"
	"strings"
	"time"
)

type otlpAnyValue struct {
	StringValue *string  `json:"stringValue,omitempty"`
	IntValue    any      `json:"intValue,omitempty"`
	DoubleValue *float64 `json:"doubleValue,omitempty"`
	BoolValue   *bool    `json:"boolValue,omitempty"`
}

type otlpKeyValue struct {
	Key   string       `json:"key"`
	Value otlpAnyValue `json:"value"`
}

type otlpResource struct {
	Attributes []otlpKeyValue `json:"attributes"`
}

func (v otlpAnyValue) asString() string {
	if v.StringValue != nil {
		return *v.StringValue
	}
	if v.DoubleValue != nil {
		return strconv.FormatFloat(*v.DoubleValue, 'f', -1, 64)
	}
	if v.BoolValue != nil {
		return strconv.FormatBool(*v.BoolValue)
	}
	if v.IntValue != nil {
		switch x := v.IntValue.(type) {
		case string:
			return x
		case float64:
			return strconv.FormatInt(int64(x), 10)
		case int64:
			return strconv.FormatInt(x, 10)
		case int:
			return strconv.Itoa(x)
		}
	}
	return ""
}

func attrsToMap(kvs []otlpKeyValue) map[string]string {
	if len(kvs) == 0 {
		return nil
	}
	out := make(map[string]string, len(kvs))
	for _, kv := range kvs {
		if kv.Key == "" {
			continue
		}
		val := kv.Value.asString()
		if val != "" {
			out[kv.Key] = val
		}
	}
	return out
}

func parseNanoString(raw any) (string, int64) {
	switch v := raw.(type) {
	case string:
		n, err := strconv.ParseInt(strings.TrimSpace(v), 10, 64)
		if err != nil {
			return "0", 0
		}
		return strconv.FormatInt(n, 10), n
	case float64:
		n := int64(v)
		return strconv.FormatInt(n, 10), n
	case int64:
		return strconv.FormatInt(v, 10), v
	default:
		return "0", 0
	}
}

func normalizeSpanKind(raw any) string {
	switch v := raw.(type) {
	case string:
		lower := strings.ToLower(strings.TrimPrefix(v, "SPAN_KIND_"))
		if lower != "" {
			return lower
		}
	case float64:
		switch int(v) {
		case 1:
			return "internal"
		case 2:
			return "server"
		case 3:
			return "client"
		case 4:
			return "producer"
		case 5:
			return "consumer"
		}
	}
	return "internal"
}

func NewOTLPHandler(store *Store) http.Handler {
	mux := http.NewServeMux()

	mux.HandleFunc("/v1/traces", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
			return
		}
		body, err := io.ReadAll(io.LimitReader(r.Body, 8<<20))
		if err != nil {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}
		var payload struct {
			ResourceSpans []struct {
				Resource   otlpResource `json:"resource"`
				ScopeSpans []struct {
					Spans []struct {
						TraceID           string         `json:"traceId"`
						SpanID            string         `json:"spanId"`
						ParentSpanID      string         `json:"parentSpanId"`
						Name              string         `json:"name"`
						Kind              any            `json:"kind"`
						StartTimeUnixNano any            `json:"startTimeUnixNano"`
						EndTimeUnixNano   any            `json:"endTimeUnixNano"`
						Attributes        []otlpKeyValue `json:"attributes"`
					} `json:"spans"`
				} `json:"scopeSpans"`
			} `json:"resourceSpans"`
		}
		if err := json.Unmarshal(body, &payload); err != nil {
			http.Error(w, "invalid OTLP trace JSON", http.StatusBadRequest)
			return
		}

		var spans []StoredSpan
		var httpObs []HTTPObservation
		var dbObs []DBObservation

		for _, rs := range payload.ResourceSpans {
			resAttrs := attrsToMap(rs.Resource.Attributes)
			serviceName := resAttrs["service.name"]
			if serviceName == "" {
				serviceName = "unknown"
			}
			for _, ss := range rs.ScopeSpans {
				for _, sp := range ss.Spans {
					attrs := attrsToMap(sp.Attributes)
					startStr, startNS := parseNanoString(sp.StartTimeUnixNano)
					endStr, endNS := parseNanoString(sp.EndTimeUnixNano)
					durMS := float64(endNS-startNS) / 1e6
					if durMS < 0 {
						durMS = 0
					}
					ts := time.Now()
					if endNS > 0 {
						ts = time.Unix(0, endNS)
					} else if startNS > 0 {
						ts = time.Unix(0, startNS)
					}
					kind := normalizeSpanKind(sp.Kind)
					spans = append(spans, StoredSpan{
						TraceID:           strings.TrimSpace(sp.TraceID),
						SpanID:            strings.TrimSpace(sp.SpanID),
						ParentSpanID:      strings.TrimSpace(sp.ParentSpanID),
						ServiceName:       serviceName,
						Name:              sp.Name,
						Kind:              kind,
						StartTimeUnixNano: startStr,
						EndTimeUnixNano:   endStr,
						DurationMS:        durMS,
						Timestamp:         ts,
						Attributes:        attrs,
					})

					route := firstAttr(attrs, "http.route", "url.path", "http.target")
					if kind == "server" || route != "" {
						if route == "" {
							route = sp.Name
						}
						method := firstAttr(attrs, "http.request.method", "http.method")
						if method == "" {
							method = "GET"
						}
						statusCode := firstAttr(attrs, "http.response.status_code", "http.status_code")
						if statusCode == "" {
							statusCode = "200"
						}
						httpObs = append(httpObs, HTTPObservation{
							ServiceName: serviceName,
							Route:       route,
							Method:      method,
							StatusCode:  statusCode,
							DurationMS:  durMS,
							Timestamp:   ts,
						})
					}

					dbSys := firstAttr(attrs, "db.system")
					dbStmt := firstAttr(attrs, "db.statement", "db.query.text")
					if dbSys != "" || dbStmt != "" {
						if dbSys == "" {
							dbSys = "sql"
						}
						dbObs = append(dbObs, DBObservation{
							ServiceName: serviceName,
							System:      dbSys,
							DurationMS:  durMS,
							Timestamp:   ts,
						})
					}
				}
			}
		}

		store.AddSpans(spans, httpObs, dbObs)
		writeEmptyJSON(w, http.StatusOK)
	})

	mux.HandleFunc("/v1/metrics", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
			return
		}
		body, err := io.ReadAll(io.LimitReader(r.Body, 8<<20))
		if err != nil {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}
		var payload struct {
			ResourceMetrics []struct {
				Resource     otlpResource `json:"resource"`
				ScopeMetrics []struct {
					Metrics []struct {
						Name  string `json:"name"`
						Gauge *struct {
							DataPoints []otlpNumberPoint `json:"dataPoints"`
						} `json:"gauge,omitempty"`
						Sum *struct {
							DataPoints []otlpNumberPoint `json:"dataPoints"`
						} `json:"sum,omitempty"`
						Histogram *struct {
							DataPoints []struct {
								Attributes []otlpKeyValue `json:"attributes"`
								Count      any            `json:"count"`
								Sum        *float64       `json:"sum,omitempty"`
							} `json:"dataPoints"`
						} `json:"histogram,omitempty"`
					} `json:"metrics"`
				} `json:"scopeMetrics"`
			} `json:"resourceMetrics"`
		}
		if err := json.Unmarshal(body, &payload); err != nil {
			http.Error(w, "invalid OTLP metrics JSON", http.StatusBadRequest)
			return
		}

		var out []StoredMetric
		now := time.Now()
		for _, rm := range payload.ResourceMetrics {
			resAttrs := attrsToMap(rm.Resource.Attributes)
			serviceName := resAttrs["service.name"]
			if serviceName == "" {
				serviceName = "unknown"
			}
			for _, sm := range rm.ScopeMetrics {
				for _, m := range sm.Metrics {
					if m.Gauge != nil {
						for _, dp := range m.Gauge.DataPoints {
							out = append(out, StoredMetric{
								Name:        m.Name,
								ServiceName: serviceName,
								Labels:      attrsToMap(dp.Attributes),
								Value:       dp.floatValue(),
								Timestamp:   now,
							})
						}
					}
					if m.Sum != nil {
						for _, dp := range m.Sum.DataPoints {
							out = append(out, StoredMetric{
								Name:        m.Name,
								ServiceName: serviceName,
								Labels:      attrsToMap(dp.Attributes),
								Value:       dp.floatValue(),
								Timestamp:   now,
							})
						}
					}
					if m.Histogram != nil {
						for _, dp := range m.Histogram.DataPoints {
							val := 0.0
							if dp.Sum != nil {
								val = *dp.Sum
							}
							out = append(out, StoredMetric{
								Name:        m.Name,
								ServiceName: serviceName,
								Labels:      attrsToMap(dp.Attributes),
								Value:       val,
								Timestamp:   now,
							})
						}
					}
				}
			}
		}

		store.AddMetrics(out)
		writeEmptyJSON(w, http.StatusOK)
	})

	mux.HandleFunc("/v1/logs", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
			return
		}
		body, err := io.ReadAll(io.LimitReader(r.Body, 8<<20))
		if err != nil {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}
		var payload struct {
			ResourceLogs []struct {
				Resource  otlpResource `json:"resource"`
				ScopeLogs []struct {
					LogRecords []struct {
						TimeUnixNano any            `json:"timeUnixNano"`
						SeverityText string         `json:"severityText"`
						Body         otlpAnyValue   `json:"body"`
						TraceID      string         `json:"traceId"`
						SpanID       string         `json:"spanId"`
						Attributes   []otlpKeyValue `json:"attributes"`
					} `json:"logRecords"`
				} `json:"scopeLogs"`
			} `json:"resourceLogs"`
		}
		if err := json.Unmarshal(body, &payload); err != nil {
			http.Error(w, "invalid OTLP logs JSON", http.StatusBadRequest)
			return
		}

		var out []StoredLog
		for _, rl := range payload.ResourceLogs {
			resAttrs := attrsToMap(rl.Resource.Attributes)
			serviceName := resAttrs["service.name"]
			if serviceName == "" {
				serviceName = "unknown"
			}
			for _, sl := range rl.ScopeLogs {
				for _, lr := range sl.LogRecords {
					attrs := attrsToMap(lr.Attributes)
					tsStr, tsNS := parseNanoString(lr.TimeUnixNano)
					ts := time.Now()
					if tsNS > 0 {
						ts = time.Unix(0, tsNS)
					} else {
						tsStr = strconv.FormatInt(ts.UnixNano(), 10)
					}
					sev := strings.TrimSpace(lr.SeverityText)
					if sev == "" {
						sev = firstAttr(attrs, "level", "severity")
					}
					if sev == "" {
						sev = "INFO"
					}
					traceID := strings.TrimSpace(lr.TraceID)
					if traceID == "" {
						traceID = firstAttr(attrs, "trace_id", "traceId")
					}
					spanID := strings.TrimSpace(lr.SpanID)
					if spanID == "" {
						spanID = firstAttr(attrs, "span_id", "spanId")
					}
					reqID := firstAttr(attrs, "http.request.header.x_request_id", "http_request_header_x_request_id", "request_id")
					out = append(out, StoredLog{
						TimestampUnixNano: tsStr,
						Timestamp:         ts,
						ServiceName:       serviceName,
						Severity:          sev,
						Body:              lr.Body.asString(),
						TraceID:           traceID,
						SpanID:            spanID,
						RequestID:         reqID,
						Attributes:        attrs,
					})
				}
			}
		}

		store.AddLogs(out)
		writeEmptyJSON(w, http.StatusOK)
	})

	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		writeEmptyJSON(w, http.StatusOK)
	})

	return mux
}

type otlpNumberPoint struct {
	Attributes []otlpKeyValue `json:"attributes"`
	AsDouble   *float64       `json:"asDouble,omitempty"`
	AsInt      any            `json:"asInt,omitempty"`
}

func (p otlpNumberPoint) floatValue() float64 {
	if p.AsDouble != nil {
		return *p.AsDouble
	}
	if p.AsInt != nil {
		s := otlpAnyValue{IntValue: p.AsInt}.asString()
		if v, err := strconv.ParseFloat(s, 64); err == nil {
			return v
		}
	}
	return 0
}

func firstAttr(attrs map[string]string, keys ...string) string {
	for _, k := range keys {
		if v := strings.TrimSpace(attrs[k]); v != "" {
			return v
		}
	}
	return ""
}

func writeEmptyJSON(w http.ResponseWriter, status int) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_, _ = fmt.Fprint(w, "{}")
}
