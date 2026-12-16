package localtelemetry

import (
	"encoding/json"
	"net/http"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"time"
)

var (
	serviceLabelPattern = regexp.MustCompile(`service_name="([^"]+)"`)
	tempoServicePattern = regexp.MustCompile(`service\.name\s*=\s*"([^"]+)"`)
	statusRegexPattern  = regexp.MustCompile(`(?:http_status_code|http_response_status_code)=~"([^"]+)"`)
	statusExactPattern  = regexp.MustCompile(`(?:http_status_code|http_response_status_code)="([^"]+)"`)
	stateLabelPattern   = regexp.MustCompile(`state="([^"]+)"`)
	quantilePattern     = regexp.MustCompile(`histogram_quantile\(\s*([0-9.]+)`)
	windowPattern       = regexp.MustCompile(`\[([0-9]+)(s|m|h|d)\]`)
)

type promSample struct {
	Metric map[string]string `json:"metric"`
	Value  []any             `json:"value"`
}

func NewPrometheusHandler(store *Store) http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("/-/ready", func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte("Prometheus local engine ready\n"))
	})
	mux.HandleFunc("/api/v1/query", func(w http.ResponseWriter, r *http.Request) {
		expr := strings.TrimSpace(r.URL.Query().Get("query"))
		samples := evalPromQL(store, expr)
		writePromResponse(w, samples)
	})
	return mux
}

func writePromResponse(w http.ResponseWriter, samples []promSample) {
	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(map[string]any{
		"status": "success",
		"data": map[string]any{
			"resultType": "vector",
			"result":     samples,
		},
	})
}

func sampleVal(metric map[string]string, val float64) promSample {
	if metric == nil {
		metric = map[string]string{}
	}
	return promSample{
		Metric: metric,
		Value:  []any{float64(time.Now().Unix()), strconv.FormatFloat(val, 'f', -1, 64)},
	}
}

func extractService(expr string) string {
	if m := serviceLabelPattern.FindStringSubmatch(expr); len(m) == 2 {
		return m[1]
	}
	return ""
}

func extractWindowSeconds(expr string) float64 {
	m := windowPattern.FindStringSubmatch(expr)
	if len(m) != 3 {
		return 60
	}
	n, err := strconv.ParseFloat(m[1], 64)
	if err != nil || n <= 0 {
		return 60
	}
	switch m[2] {
	case "m":
		return n * 60
	case "h":
		return n * 3600
	case "d":
		return n * 86400
	default:
		return n
	}
}

func evalPromQL(store *Store, expr string) []promSample {
	if expr == "" {
		return []promSample{}
	}
	store.mu.RLock()
	defer store.mu.RUnlock()

	if expr == "up" {
		return []promSample{sampleVal(map[string]string{"job": "extent-local"}, 1)}
	}
	if strings.Contains(expr, `up{job=~"cadvisor|node-exporter"}`) {
		return []promSample{sampleVal(map[string]string{"job": "node-exporter"}, 1)}
	}
	if strings.Contains(expr, "otelcol_receiver_accepted_spans") {
		if store.spansAccepted > 0 {
			return []promSample{sampleVal(map[string]string{"job": "otel-collector"}, float64(store.spansAccepted))}
		}
		return []promSample{}
	}
	if strings.Contains(expr, "otelcol_receiver_accepted_metric_points") {
		if store.metricsAccepted > 0 {
			return []promSample{sampleVal(map[string]string{"job": "otel-collector"}, float64(store.metricsAccepted))}
		}
		return []promSample{}
	}
	if strings.Contains(expr, "otelcol_receiver_accepted_log_records") {
		if store.logsAccepted > 0 {
			return []promSample{sampleVal(map[string]string{"job": "otel-collector"}, float64(store.logsAccepted))}
		}
		return []promSample{}
	}

	if strings.Contains(expr, `count(node_cpu_seconds_total{mode="idle"})`) {
		return []promSample{sampleVal(nil, float64(hostCPUCount()))}
	}
	if strings.Contains(expr, `node_cpu_seconds_total{mode="idle"}`) && strings.Contains(expr, "1 -") {
		return []promSample{sampleVal(nil, store.hostCPURatio)}
	}
	if strings.Contains(expr, "container_cpu_usage_seconds_total") {
		if store.processCPUCores > 0 {
			return []promSample{sampleVal(nil, store.processCPUCores)}
		}
		return []promSample{}
	}

	svc := extractService(expr)

	if strings.Contains(expr, "http_server_duration_milliseconds") || strings.Contains(expr, "http_server_request_duration_seconds") {
		isSeconds := strings.Contains(expr, "http_server_request_duration_seconds") && !strings.Contains(expr, "* 1000")
		if strings.Contains(expr, "histogram_quantile") {
			q := 0.95
			if m := quantilePattern.FindStringSubmatch(expr); len(m) == 2 {
				if parsed, err := strconv.ParseFloat(m[1], 64); err == nil {
					q = parsed
				}
			}
			byRoute := strings.Contains(expr, "http_route") || strings.Contains(expr, "route") || strings.Contains(expr, "path")
			if byRoute {
				grouped := map[string][]float64{}
				methods := map[string]string{}
				for _, obs := range store.httpObs {
					if svc != "" && obs.ServiceName != svc {
						continue
					}
					r := obs.Route
					if r == "" {
						r = "/"
					}
					grouped[r] = append(grouped[r], obs.DurationMS)
					if obs.Method != "" {
						methods[r] = obs.Method
					}
				}
				if len(grouped) == 0 {
					return []promSample{}
				}
				var out []promSample
				for r, vals := range grouped {
					v := percentile(vals, q)
					if isSeconds {
						v = v / 1000.0
					}
					out = append(out, sampleVal(map[string]string{
						"service_name": svc,
						"http_route":   r,
						"route":        r,
						"path":         r,
						"http_method":  methods[r],
					}, v))
				}
				sort.Slice(out, func(i, j int) bool {
					vi, _ := strconv.ParseFloat(out[i].Value[1].(string), 64)
					vj, _ := strconv.ParseFloat(out[j].Value[1].(string), 64)
					return vi > vj
				})
				if strings.Contains(expr, "topk(1,") && len(out) > 1 {
					return out[:1]
				}
				return out
			}
			var all []float64
			for _, obs := range store.httpObs {
				if svc != "" && obs.ServiceName != svc {
					continue
				}
				all = append(all, obs.DurationMS)
			}
			if len(all) == 0 {
				return []promSample{}
			}
			v := percentile(all, q)
			if isSeconds {
				v = v / 1000.0
			}
			return []promSample{sampleVal(map[string]string{"service_name": svc}, v)}
		}

		statusRe := ""
		if m := statusRegexPattern.FindStringSubmatch(expr); len(m) == 2 {
			statusRe = m[1]
		} else if m := statusExactPattern.FindStringSubmatch(expr); len(m) == 2 {
			statusRe = "^" + regexp.QuoteMeta(m[1]) + "$"
		}
		var matcher *regexp.Regexp
		if statusRe != "" {
			matcher, _ = regexp.Compile("^" + statusRe + "$")
		}

		totalCount := 0
		matchedCount := 0
		byRoute := strings.Contains(expr, "by (http_route") || strings.Contains(expr, "by(http_route")
		routeMatched := map[string]int{}
		var earliest, latest time.Time
		for _, obs := range store.httpObs {
			if svc != "" && obs.ServiceName != svc {
				continue
			}
			if earliest.IsZero() || obs.Timestamp.Before(earliest) {
				earliest = obs.Timestamp
			}
			if latest.IsZero() || obs.Timestamp.After(latest) {
				latest = obs.Timestamp
			}
			totalCount++
			if matcher == nil || matcher.MatchString(obs.StatusCode) {
				matchedCount++
				routeMatched[obs.Route]++
			}
		}
		if totalCount == 0 {
			return []promSample{}
		}
		elapsedSec := latest.Sub(earliest).Seconds()
		if elapsedSec < 1 {
			elapsedSec = extractWindowSeconds(expr)
			if elapsedSec > 10 {
				elapsedSec = 10
			}
		}

		if strings.Contains(expr, "> 0") {
			if matchedCount > 0 {
				return []promSample{sampleVal(map[string]string{"service_name": svc}, 1)}
			}
			return []promSample{}
		}
		if strings.Contains(expr, "/") && strings.Contains(expr, "clamp_min") {
			pct := (float64(matchedCount) / float64(totalCount)) * 100.0
			return []promSample{sampleVal(map[string]string{"service_name": svc}, pct)}
		}
		if byRoute {
			var out []promSample
			for r, cnt := range routeMatched {
				val := float64(cnt)
				if strings.Contains(expr, "rate(") {
					val = float64(cnt) / elapsedSec
				}
				out = append(out, sampleVal(map[string]string{
					"service_name": svc,
					"http_route":   r,
				}, val))
			}
			return out
		}
		if strings.Contains(expr, "rate(") {
			return []promSample{sampleVal(map[string]string{"service_name": svc}, float64(matchedCount)/elapsedSec)}
		}
		return []promSample{sampleVal(map[string]string{"service_name": svc}, float64(matchedCount))}
	}

	if strings.Contains(expr, "db_client_operation_duration") {
		q := 0.95
		if m := quantilePattern.FindStringSubmatch(expr); len(m) == 2 {
			if parsed, err := strconv.ParseFloat(m[1], 64); err == nil {
				q = parsed
			}
		}
		var vals []float64
		for _, obs := range store.dbObs {
			if svc != "" && obs.ServiceName != svc {
				continue
			}
			vals = append(vals, obs.DurationMS)
		}
		if len(vals) == 0 {
			return []promSample{}
		}
		v := percentile(vals, q)
		if strings.Contains(expr, "db_client_operation_duration_seconds_bucket") && !strings.Contains(expr, "* 1000") {
			v = v / 1000.0
		}
		return []promSample{sampleVal(map[string]string{"service_name": svc}, v)}
	}

	if strings.Contains(expr, "db_client_connections_usage") {
		state := ""
		if m := stateLabelPattern.FindStringSubmatch(expr); len(m) == 2 {
			state = m[1]
		}
		return lookupStoredMetricSum(store, "db_client_connections_usage", svc, "state", state)
	}
	if strings.Contains(expr, "db_client_connections_max") {
		return lookupStoredMetricSum(store, "db_client_connections_max", svc, "", "")
	}
	if strings.Contains(expr, "messaging_client_backlog_messages") {
		return lookupStoredMetricSum(store, "messaging_client_backlog_messages", svc, "", "")
	}
	if strings.Contains(expr, "deriv(process_resident_memory_bytes") {
		hist := store.rssHistory[svc]
		if len(hist) >= 2 {
			first := hist[0]
			last := hist[len(hist)-1]
			dt := last.Timestamp.Sub(first.Timestamp).Seconds()
			if dt > 0 {
				return []promSample{sampleVal(map[string]string{"service_name": svc}, (last.Value-first.Value)/dt)}
			}
		}
		if len(hist) == 1 {
			return []promSample{sampleVal(map[string]string{"service_name": svc}, 0)}
		}
		return []promSample{}
	}
	if strings.Contains(expr, "process_resident_memory_bytes") {
		return lookupStoredMetricSum(store, "process_resident_memory_bytes", svc, "", "")
	}
	if strings.Contains(expr, "runtime_gc_pause_ms") {
		return lookupStoredMetricSum(store, "runtime_gc_pause_ms", svc, "", "")
	}
	if strings.Contains(expr, "runtime_heap_used_bytes") {
		return lookupStoredMetricSum(store, "runtime_heap_used_bytes", svc, "", "")
	}
	if strings.Contains(expr, "runtime_worker_pool_utilization_ratio") {
		mult := 1.0
		if strings.Contains(expr, "* 100") {
			mult = 100.0
		}
		res := lookupStoredMetricSum(store, "runtime_worker_pool_utilization_ratio", svc, "", "")
		if len(res) > 0 && mult != 1.0 {
			v, _ := strconv.ParseFloat(res[0].Value[1].(string), 64)
			res[0] = sampleVal(res[0].Metric, v*mult)
		}
		return res
	}
	if strings.Contains(expr, "http_server_response_body_size") {
		return lookupStoredMetricSum(store, "http_server_response_body_size", svc, "", "")
	}

	return []promSample{}
}

func lookupStoredMetricSum(store *Store, name, svc, labelKey, labelVal string) []promSample {
	total := 0.0
	found := false
	for _, m := range store.metrics {
		if m.Name != name {
			continue
		}
		if svc != "" && m.ServiceName != svc {
			continue
		}
		if labelKey != "" && m.Labels[labelKey] != labelVal {
			continue
		}
		total += m.Value
		found = true
	}
	if !found {
		return []promSample{}
	}
	return []promSample{sampleVal(map[string]string{"service_name": svc}, total)}
}

func NewTempoHandler(store *Store) http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("/ready", func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte("ready\n"))
	})
	mux.HandleFunc("/api/search", func(w http.ResponseWriter, r *http.Request) {
		q := r.URL.Query().Get("q")
		svc := ""
		if m := tempoServicePattern.FindStringSubmatch(q); len(m) == 2 {
			svc = m[1]
		}
		limit := 20
		if rawLim := r.URL.Query().Get("limit"); rawLim != "" {
			if n, err := strconv.Atoi(rawLim); err == nil && n > 0 {
				limit = n
			}
		}

		store.mu.RLock()
		type hit struct {
			TraceID         string  `json:"traceID"`
			RootServiceName string  `json:"rootServiceName"`
			RootTraceName   string  `json:"rootTraceName"`
			DurationMS      float64 `json:"durationMs"`
		}
		var hits []hit
		for _, entry := range store.traces {
			if svc != "" && entry.RootServiceName != svc {
				continue
			}
			hits = append(hits, hit{
				TraceID:         entry.TraceID,
				RootServiceName: entry.RootServiceName,
				RootTraceName:   entry.RootTraceName,
				DurationMS:      entry.DurationMS,
			})
		}
		store.mu.RUnlock()

		sort.Slice(hits, func(i, j int) bool {
			return hits[i].DurationMS > hits[j].DurationMS
		})
		if len(hits) > limit {
			diverse := make([]hit, 0, limit)
			seenOps := map[string]bool{}
			usedIdx := map[int]bool{}
			for i, h := range hits {
				if !seenOps[h.RootTraceName] {
					seenOps[h.RootTraceName] = true
					usedIdx[i] = true
					diverse = append(diverse, h)
					if len(diverse) >= limit {
						break
					}
				}
			}
			for i, h := range hits {
				if len(diverse) >= limit {
					break
				}
				if !usedIdx[i] {
					diverse = append(diverse, h)
				}
			}
			hits = diverse
		}
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(map[string]any{"traces": hits})
	})

	mux.HandleFunc("/api/traces/", func(w http.ResponseWriter, r *http.Request) {
		traceID := strings.TrimPrefix(r.URL.Path, "/api/traces/")
		traceID = strings.TrimSpace(traceID)
		store.mu.RLock()
		entry, ok := store.traces[traceID]
		var spansCopy []StoredSpan
		if ok {
			spansCopy = append([]StoredSpan(nil), entry.Spans...)
		}
		store.mu.RUnlock()

		if !ok {
			http.NotFound(w, r)
			return
		}

		type kv struct {
			Key   string `json:"key"`
			Value struct {
				StringValue string `json:"stringValue"`
			} `json:"value"`
		}
		type outSpan struct {
			TraceID           string  `json:"traceID"`
			SpanID            string  `json:"spanID"`
			ParentSpanID      string  `json:"parentSpanId,omitempty"`
			Name              string  `json:"name"`
			Kind              string  `json:"kind"`
			DurationNanos     float64 `json:"durationNanos"`
			StartTimeUnixNano string  `json:"startTimeUnixNano"`
			EndTimeUnixNano   string  `json:"endTimeUnixNano"`
			Attributes        []kv    `json:"attributes,omitempty"`
		}

		outSpans := make([]outSpan, 0, len(spansCopy))
		for _, sp := range spansCopy {
			attrs := make([]kv, 0, len(sp.Attributes))
			for k, v := range sp.Attributes {
				item := kv{Key: k}
				item.Value.StringValue = v
				attrs = append(attrs, item)
			}
			outSpans = append(outSpans, outSpan{
				TraceID:           sp.TraceID,
				SpanID:            sp.SpanID,
				ParentSpanID:      sp.ParentSpanID,
				Name:              sp.Name,
				Kind:              sp.Kind,
				DurationNanos:     sp.DurationMS * 1_000_000,
				StartTimeUnixNano: sp.StartTimeUnixNano,
				EndTimeUnixNano:   sp.EndTimeUnixNano,
				Attributes:        attrs,
			})
		}

		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(map[string]any{
			"batches": []map[string]any{
				{
					"scopeSpans": []map[string]any{
						{"spans": outSpans},
					},
				},
			},
		})
	})

	return mux
}

func NewLokiHandler(store *Store) http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("/ready", func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte("ready\n"))
	})
	mux.HandleFunc("/loki/api/v1/labels", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(map[string]any{
			"status": "success",
			"data":   []string{"service_name", "level", "trace_id", "span_id"},
		})
	})
	mux.HandleFunc("/loki/api/v1/query_range", func(w http.ResponseWriter, r *http.Request) {
		query := r.URL.Query().Get("query")
		svc := extractService(query)
		needTraceID := strings.Contains(query, `trace_id != ""`)
		needReqID := strings.Contains(query, `http_request_header_x_request_id != ""`)
		limit := 20
		if rawLim := r.URL.Query().Get("limit"); rawLim != "" {
			if n, err := strconv.Atoi(rawLim); err == nil && n > 0 {
				limit = n
			}
		}

		store.mu.RLock()
		var candidates []StoredLog
		for i := len(store.logs) - 1; i >= 0; i-- {
			l := store.logs[i]
			if svc != "" && l.ServiceName != svc {
				continue
			}
			if needTraceID && strings.TrimSpace(l.TraceID) == "" {
				continue
			}
			if needReqID && strings.TrimSpace(l.RequestID) == "" {
				continue
			}
			candidates = append(candidates, l)
		}
		store.mu.RUnlock()

		var matched []StoredLog
		if len(candidates) <= limit {
			matched = candidates
		} else {
			used := map[int]bool{}
			seenKey := map[string]bool{}
			for i, l := range candidates {
				sev := strings.ToLower(l.Severity)
				if sev != "error" && sev != "warn" && sev != "warning" {
					continue
				}
				routeKey := sev + "|" + l.Body
				if !seenKey[routeKey] {
					seenKey[routeKey] = true
					used[i] = true
					matched = append(matched, l)
					if len(matched) >= limit {
						break
					}
				}
			}
			for i, l := range candidates {
				if len(matched) >= limit {
					break
				}
				if used[i] {
					continue
				}
				routeKey := strings.ToLower(l.Severity) + "|" + l.Body
				if !seenKey[routeKey] {
					seenKey[routeKey] = true
					used[i] = true
					matched = append(matched, l)
				}
			}
			for i, l := range candidates {
				if len(matched) >= limit {
					break
				}
				if !used[i] {
					matched = append(matched, l)
				}
			}
		}

		type lokiStream struct {
			Stream map[string]string `json:"stream"`
			Values [][]string        `json:"values"`
		}
		var results []lokiStream
		for _, l := range matched {
			lineBytes, _ := json.Marshal(map[string]string{
				"message":                          l.Body,
				"severity_text":                    l.Severity,
				"trace_id":                         l.TraceID,
				"span_id":                          l.SpanID,
				"http_request_header_x_request_id": l.RequestID,
			})
			results = append(results, lokiStream{
				Stream: map[string]string{
					"service_name":                     l.ServiceName,
					"level":                            strings.ToLower(l.Severity),
					"trace_id":                         l.TraceID,
					"span_id":                          l.SpanID,
					"http_request_header_x_request_id": l.RequestID,
				},
				Values: [][]string{{l.TimestampUnixNano, string(lineBytes)}},
			})
		}

		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(map[string]any{
			"status": "success",
			"data": map[string]any{
				"resultType": "streams",
				"result":     results,
			},
		})
	})
	return mux
}
