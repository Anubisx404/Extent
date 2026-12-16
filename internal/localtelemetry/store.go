package localtelemetry

import (
	"math"
	"sort"
	"strings"
	"sync"
	"time"
)

const (
	maxStoredTraces  = 500
	maxStoredSpans   = 5000
	maxStoredLogs    = 2000
	maxObservations  = 5000
	maxMetricHistory = 1000
)

type StoredSpan struct {
	TraceID           string            `json:"traceId"`
	SpanID            string            `json:"spanId"`
	ParentSpanID      string            `json:"parentSpanId,omitempty"`
	ServiceName       string            `json:"serviceName"`
	Name              string            `json:"name"`
	Kind              string            `json:"kind"`
	StartTimeUnixNano string            `json:"startTimeUnixNano"`
	EndTimeUnixNano   string            `json:"endTimeUnixNano"`
	DurationMS        float64           `json:"durationMs"`
	Timestamp         time.Time         `json:"timestamp"`
	Attributes        map[string]string `json:"attributes,omitempty"`
}

type StoredLog struct {
	TimestampUnixNano string            `json:"timestampUnixNano"`
	Timestamp         time.Time         `json:"timestamp"`
	ServiceName       string            `json:"serviceName"`
	Severity          string            `json:"severity"`
	Body              string            `json:"body"`
	TraceID           string            `json:"traceId,omitempty"`
	SpanID            string            `json:"spanId,omitempty"`
	RequestID         string            `json:"requestId,omitempty"`
	Attributes        map[string]string `json:"attributes,omitempty"`
}

type StoredMetric struct {
	Name        string
	ServiceName string
	Labels      map[string]string
	Value       float64
	Timestamp   time.Time
}

type HTTPObservation struct {
	ServiceName string
	Route       string
	Method      string
	StatusCode  string
	DurationMS  float64
	Timestamp   time.Time
}

type DBObservation struct {
	ServiceName string
	System      string
	DurationMS  float64
	Timestamp   time.Time
}

type traceEntry struct {
	TraceID         string
	RootServiceName string
	RootTraceName   string
	DurationMS      float64
	Timestamp       time.Time
	Spans           []StoredSpan
}

type Store struct {
	mu              sync.RWMutex
	traces          map[string]*traceEntry
	traceOrder      []string
	totalSpans      int
	logs            []StoredLog
	metrics         map[string]StoredMetric
	rssHistory      map[string][]StoredMetric
	httpObs         []HTTPObservation
	dbObs           []DBObservation
	spansAccepted   int64
	metricsAccepted int64
	logsAccepted    int64
	hostCPURatio    float64
	processCPUCores float64
	services        map[string]bool
	routes          map[string]bool
}

func NewStore() *Store {
	return &Store{
		traces:       make(map[string]*traceEntry),
		metrics:      make(map[string]StoredMetric),
		rssHistory:   make(map[string][]StoredMetric),
		services:     make(map[string]bool),
		routes:       make(map[string]bool),
		hostCPURatio: 0.05,
	}
}

func (s *Store) SetHostCPURatio(ratio float64) {
	if math.IsNaN(ratio) || math.IsInf(ratio, 0) {
		return
	}
	if ratio < 0 {
		ratio = 0
	}
	if ratio > 1 {
		ratio = 1
	}
	s.mu.Lock()
	s.hostCPURatio = ratio
	s.mu.Unlock()
}

func (s *Store) AddSpans(spans []StoredSpan, httpList []HTTPObservation, dbList []DBObservation) {
	if len(spans) == 0 && len(httpList) == 0 && len(dbList) == 0 {
		return
	}
	s.mu.Lock()
	defer s.mu.Unlock()

	for _, sp := range spans {
		s.spansAccepted++
		if sp.ServiceName != "" {
			s.services[sp.ServiceName] = true
		}
		tid := sp.TraceID
		if tid == "" {
			continue
		}
		entry, exists := s.traces[tid]
		if !exists {
			if len(s.traceOrder) >= maxStoredTraces {
				oldest := s.traceOrder[0]
				s.traceOrder = s.traceOrder[1:]
				if oldEntry, ok := s.traces[oldest]; ok {
					s.totalSpans -= len(oldEntry.Spans)
					delete(s.traces, oldest)
				}
			}
			entry = &traceEntry{
				TraceID:         tid,
				RootServiceName: sp.ServiceName,
				RootTraceName:   sp.Name,
				DurationMS:      sp.DurationMS,
				Timestamp:       sp.Timestamp,
			}
			s.traces[tid] = entry
			s.traceOrder = append(s.traceOrder, tid)
		}
		entry.Spans = append(entry.Spans, sp)
		s.totalSpans++
		if sp.ParentSpanID == "" || sp.DurationMS >= entry.DurationMS {
			if sp.ParentSpanID == "" {
				entry.RootTraceName = sp.Name
				entry.RootServiceName = sp.ServiceName
				entry.DurationMS = sp.DurationMS
			} else if sp.DurationMS > entry.DurationMS {
				entry.DurationMS = sp.DurationMS
			}
		}
		if sp.Timestamp.After(entry.Timestamp) {
			entry.Timestamp = sp.Timestamp
		}
		for s.totalSpans > maxStoredSpans && len(s.traceOrder) > 1 {
			oldest := s.traceOrder[0]
			s.traceOrder = s.traceOrder[1:]
			if oldEntry, ok := s.traces[oldest]; ok {
				s.totalSpans -= len(oldEntry.Spans)
				delete(s.traces, oldest)
			}
		}
	}

	for _, obs := range httpList {
		if obs.Route != "" {
			s.routes[obs.Route] = true
		}
		if obs.ServiceName != "" {
			s.services[obs.ServiceName] = true
		}
		s.httpObs = append(s.httpObs, obs)
	}
	if len(s.httpObs) > maxObservations {
		s.httpObs = s.httpObs[len(s.httpObs)-maxObservations:]
	}

	for _, obs := range dbList {
		if obs.ServiceName != "" {
			s.services[obs.ServiceName] = true
		}
		s.dbObs = append(s.dbObs, obs)
	}
	if len(s.dbObs) > maxObservations {
		s.dbObs = s.dbObs[len(s.dbObs)-maxObservations:]
	}
}

func (s *Store) AddLogs(logs []StoredLog) {
	if len(logs) == 0 {
		return
	}
	s.mu.Lock()
	defer s.mu.Unlock()

	for _, l := range logs {
		s.logsAccepted++
		if l.ServiceName != "" {
			s.services[l.ServiceName] = true
		}
		s.logs = append(s.logs, l)
	}
	if len(s.logs) > maxStoredLogs {
		s.logs = s.logs[len(s.logs)-maxStoredLogs:]
	}
}

func metricKey(name, service string, labels map[string]string) string {
	keys := make([]string, 0, len(labels))
	for k := range labels {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	var b strings.Builder
	b.WriteString(name)
	b.WriteByte('|')
	b.WriteString(service)
	for _, k := range keys {
		b.WriteByte('|')
		b.WriteString(k)
		b.WriteByte('=')
		b.WriteString(labels[k])
	}
	return b.String()
}

func (s *Store) AddMetrics(metrics []StoredMetric) {
	if len(metrics) == 0 {
		return
	}
	s.mu.Lock()
	defer s.mu.Unlock()

	for _, m := range metrics {
		s.metricsAccepted++
		if m.ServiceName != "" {
			s.services[m.ServiceName] = true
		}
		if math.IsNaN(m.Value) || math.IsInf(m.Value, 0) {
			continue
		}
		k := metricKey(m.Name, m.ServiceName, m.Labels)
		s.metrics[k] = m
		if m.Name == "process_resident_memory_bytes" && m.ServiceName != "" {
			hist := append(s.rssHistory[m.ServiceName], m)
			if len(hist) > maxMetricHistory {
				hist = hist[len(hist)-maxMetricHistory:]
			}
			s.rssHistory[m.ServiceName] = hist
		}
		if m.Name == "process_cpu_cores" && m.Value >= 0 {
			s.processCPUCores = m.Value
		}
	}
}

func (s *Store) SnapshotCounts() (spans, metrics, logs int64, hostRatio float64, services, routes []string) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	services = make([]string, 0, len(s.services))
	for k := range s.services {
		services = append(services, k)
	}
	sort.Strings(services)

	routes = make([]string, 0, len(s.routes))
	for k := range s.routes {
		routes = append(routes, k)
	}
	sort.Strings(routes)

	return s.spansAccepted, s.metricsAccepted, s.logsAccepted, s.hostCPURatio, services, routes
}

func percentile(vals []float64, q float64) float64 {
	if len(vals) == 0 {
		return 0
	}
	cp := make([]float64, len(vals))
	copy(cp, vals)
	sort.Float64s(cp)
	if q <= 0 {
		return cp[0]
	}
	if q >= 1 {
		return cp[len(cp)-1]
	}
	idx := q * float64(len(cp)-1)
	lo := int(math.Floor(idx))
	hi := int(math.Ceil(idx))
	if lo == hi {
		return cp[lo]
	}
	frac := idx - float64(lo)
	return cp[lo]*(1-frac) + cp[hi]*frac
}
