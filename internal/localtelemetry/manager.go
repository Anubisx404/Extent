package localtelemetry

import (
	"context"
	"errors"
	"fmt"
	"net"
	"net/http"
	"sync"
	"time"
)

type Config struct {
	Host      string
	OTLPPort  int
	PromPort  int
	TempoPort int
	LokiPort  int
}

func DefaultConfig() Config {
	return Config{
		Host:      "127.0.0.1",
		OTLPPort:  4318,
		PromPort:  9090,
		TempoPort: 3200,
		LokiPort:  3100,
	}
}

type Status struct {
	Running         bool     `json:"running"`
	StartedAt       string   `json:"startedAt,omitempty"`
	OTLPURL         string   `json:"otlpUrl"`
	PrometheusURL   string   `json:"prometheusUrl"`
	TempoURL        string   `json:"tempoUrl"`
	LokiURL         string   `json:"lokiUrl"`
	SpansAccepted   int64    `json:"spansAccepted"`
	MetricsAccepted int64    `json:"metricsAccepted"`
	LogsAccepted    int64    `json:"logsAccepted"`
	HostCPUPct      float64  `json:"hostCpuPct"`
	Services        []string `json:"services"`
	Routes          []string `json:"routes"`
	Error           string   `json:"error,omitempty"`
}

type Manager struct {
	cfg     Config
	store   *Store
	sampler *hostSampler

	mu        sync.Mutex
	running   bool
	startedAt string
	lastErr   string
	servers   []*http.Server
	addrs     [4]string
	cancel    context.CancelFunc
}

func NewManager(cfg Config) *Manager {
	if cfg.Host == "" {
		cfg.Host = "127.0.0.1"
	}
	return &Manager{
		cfg:     cfg,
		store:   NewStore(),
		sampler: &hostSampler{},
	}
}

func (m *Manager) Store() *Store {
	return m.store
}

func (m *Manager) Start(parent context.Context) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	if m.running {
		return nil
	}

	ports := [4]int{m.cfg.OTLPPort, m.cfg.PromPort, m.cfg.TempoPort, m.cfg.LokiPort}
	handlers := [4]http.Handler{
		NewOTLPHandler(m.store),
		NewPrometheusHandler(m.store),
		NewTempoHandler(m.store),
		NewLokiHandler(m.store),
	}

	listeners := make([]net.Listener, 0, 4)
	var addrs [4]string
	for i, p := range ports {
		ln, err := net.Listen("tcp", fmt.Sprintf("%s:%d", m.cfg.Host, p))
		if err != nil {
			for _, openLn := range listeners {
				_ = openLn.Close()
			}
			m.lastErr = err.Error()
			return err
		}
		listeners = append(listeners, ln)
		addrs[i] = ln.Addr().String()
	}

	m.store.SetHostCPURatio(m.sampler.sampleCPURatio())
	ctx, cancel := context.WithCancel(parent)
	servers := make([]*http.Server, 4)
	for i := range listeners {
		srv := &http.Server{
			Handler:           handlers[i],
			ReadHeaderTimeout: 10 * time.Second,
		}
		servers[i] = srv
		ln := listeners[i]
		go func() {
			err := srv.Serve(ln)
			if err != nil && !errors.Is(err, http.ErrServerClosed) {
				m.mu.Lock()
				m.lastErr = err.Error()
				m.mu.Unlock()
			}
		}()
	}

	go func() {
		ticker := time.NewTicker(2 * time.Second)
		defer ticker.Stop()
		for {
			select {
			case <-ctx.Done():
				return
			case <-ticker.C:
				m.store.SetHostCPURatio(m.sampler.sampleCPURatio())
			}
		}
	}()

	m.servers = servers
	m.addrs = addrs
	m.cancel = cancel
	m.running = true
	m.startedAt = time.Now().UTC().Format(time.RFC3339)
	m.lastErr = ""
	return nil
}

func (m *Manager) Stop() error {
	m.mu.Lock()
	if !m.running {
		m.mu.Unlock()
		return nil
	}
	cancel := m.cancel
	servers := m.servers
	m.running = false
	m.servers = nil
	m.cancel = nil
	m.mu.Unlock()

	if cancel != nil {
		cancel()
	}
	shutCtx, shutCancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer shutCancel()
	for _, srv := range servers {
		if srv != nil {
			_ = srv.Shutdown(shutCtx)
		}
	}
	return nil
}

func (m *Manager) Status() Status {
	m.mu.Lock()
	running := m.running
	startedAt := m.startedAt
	lastErr := m.lastErr
	addrs := m.addrs
	m.mu.Unlock()

	otlpURL := fmt.Sprintf("http://%s:%d", m.cfg.Host, m.cfg.OTLPPort)
	promURL := fmt.Sprintf("http://%s:%d", m.cfg.Host, m.cfg.PromPort)
	tempoURL := fmt.Sprintf("http://%s:%d", m.cfg.Host, m.cfg.TempoPort)
	lokiURL := fmt.Sprintf("http://%s:%d", m.cfg.Host, m.cfg.LokiPort)
	if running {
		if addrs[0] != "" {
			otlpURL = "http://" + addrs[0]
		}
		if addrs[1] != "" {
			promURL = "http://" + addrs[1]
		}
		if addrs[2] != "" {
			tempoURL = "http://" + addrs[2]
		}
		if addrs[3] != "" {
			lokiURL = "http://" + addrs[3]
		}
	}

	spans, metrics, logs, hostRatio, services, routes := m.store.SnapshotCounts()
	if services == nil {
		services = []string{}
	}
	if routes == nil {
		routes = []string{}
	}

	return Status{
		Running:         running,
		StartedAt:       startedAt,
		OTLPURL:         otlpURL,
		PrometheusURL:   promURL,
		TempoURL:        tempoURL,
		LokiURL:         lokiURL,
		SpansAccepted:   spans,
		MetricsAccepted: metrics,
		LogsAccepted:    logs,
		HostCPUPct:      hostRatio * 100,
		Services:        services,
		Routes:          routes,
		Error:           lastErr,
	}
}
