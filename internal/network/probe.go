package network

import (
	"context"
	"crypto/tls"
	"io"
	"math"
	"net/http"
	"net/http/httptrace"
	"sort"
	"strconv"
	"strings"
	"time"
)

type Config struct {
	URL            string
	Method         string
	Samples        int
	RequestTimeout time.Duration
	TLSConfig      *tls.Config
}

type Result struct {
	Status                   string  `json:"status"`
	Source                   string  `json:"source"`
	Protocol                 string  `json:"protocol,omitempty"`
	Samples                  int     `json:"samples"`
	DNSLookupMS              float64 `json:"dnsLookupMs"`
	TCPConnectMS             float64 `json:"tcpConnectMs"`
	TLSHandshakeMS           float64 `json:"tlsHandshakeMs"`
	TTFBMS                   float64 `json:"ttfbMs"`
	DNSLookupP95MS           float64 `json:"dnsLookupP95Ms"`
	TCPConnectP95MS          float64 `json:"tcpConnectP95Ms"`
	TLSHandshakeP95MS        float64 `json:"tlsHandshakeP95Ms"`
	TTFBP95MS                float64 `json:"ttfbP95Ms"`
	EdgeCacheHitRatio        float64 `json:"edgeCacheHitRatio"`
	EdgeCacheHeadersObserved bool    `json:"edgeCacheHeadersObserved"`
	PacketLossRatio          float64 `json:"packetLossRatio"`
	JitterMS                 float64 `json:"jitterMs"`
}

func Probe(ctx context.Context, cfg Config) Result {
	if strings.TrimSpace(cfg.URL) == "" {
		return Result{Status: "missing", Source: "httptrace"}
	}
	samples := cfg.Samples
	if samples <= 0 {
		samples = 5
	}
	method := strings.ToUpper(strings.TrimSpace(cfg.Method))
	if method == "" {
		method = http.MethodGet
	}
	timeout := cfg.RequestTimeout
	if timeout <= 0 {
		timeout = 5 * time.Second
	}

	var dnsSamples, tcpSamples, tlsSamples, ttfbSamples, rttSamples []float64
	var cacheHits, cacheObserved, failures int
	var protocol string

	for i := 0; i < samples; i++ {
		tr := &http.Transport{
			DisableKeepAlives: true,
			TLSClientConfig:   cfg.TLSConfig,
		}
		client := &http.Client{Transport: tr, Timeout: timeout}

		var dnsStart, tcpStart, tlsStart, ttfbStart, reqStart time.Time
		var dnsMS, tcpMS, tlsMS, ttfbMS float64

		reqStart = time.Now()
		trace := &httptrace.ClientTrace{
			DNSStart: func(_ httptrace.DNSStartInfo) {
				dnsStart = time.Now()
			},
			DNSDone: func(_ httptrace.DNSDoneInfo) {
				if !dnsStart.IsZero() {
					dnsMS = float64(time.Since(dnsStart).Microseconds()) / 1000.0
				}
			},
			ConnectStart: func(_, _ string) {
				tcpStart = time.Now()
			},
			ConnectDone: func(_, _ string, err error) {
				if err == nil && !tcpStart.IsZero() {
					tcpMS = float64(time.Since(tcpStart).Microseconds()) / 1000.0
				}
			},
			TLSHandshakeStart: func() {
				tlsStart = time.Now()
			},
			TLSHandshakeDone: func(_ tls.ConnectionState, err error) {
				if err == nil && !tlsStart.IsZero() {
					tlsMS = float64(time.Since(tlsStart).Microseconds()) / 1000.0
				}
			},
			WroteRequest: func(_ httptrace.WroteRequestInfo) {
				ttfbStart = time.Now()
			},
			GotFirstResponseByte: func() {
				if !ttfbStart.IsZero() {
					ttfbMS = float64(time.Since(ttfbStart).Microseconds()) / 1000.0
				}
			},
		}

		reqCtx := httptrace.WithClientTrace(ctx, trace)
		req, err := http.NewRequestWithContext(reqCtx, method, cfg.URL, nil)
		if err != nil {
			failures++
			tr.CloseIdleConnections()
			continue
		}
		resp, err := client.Do(req)
		if err != nil {
			failures++
			tr.CloseIdleConnections()
			continue
		}
		_, _ = io.Copy(io.Discard, io.LimitReader(resp.Body, 1<<20))
		resp.Body.Close()
		tr.CloseIdleConnections()

		rttMS := float64(time.Since(reqStart).Microseconds()) / 1000.0
		if protocol == "" {
			protocol = resp.Proto
		}
		dnsSamples = append(dnsSamples, dnsMS)
		tcpSamples = append(tcpSamples, tcpMS)
		tlsSamples = append(tlsSamples, tlsMS)
		ttfbSamples = append(ttfbSamples, ttfbMS)
		rttSamples = append(rttSamples, rttMS)

		if observed, hit := detectCacheStatus(resp.Header); observed {
			cacheObserved++
			if hit {
				cacheHits++
			}
		}
	}

	if len(rttSamples) == 0 {
		return Result{
			Status:          "unavailable",
			Source:          "httptrace",
			Samples:         samples,
			PacketLossRatio: 1.0,
		}
	}

	var jitterMS float64
	if len(rttSamples) > 1 {
		var sumDiff float64
		for i := 1; i < len(rttSamples); i++ {
			sumDiff += math.Abs(rttSamples[i] - rttSamples[i-1])
		}
		jitterMS = sumDiff / float64(len(rttSamples)-1)
	}

	var cacheRatio float64
	if cacheObserved > 0 {
		cacheRatio = float64(cacheHits) / float64(cacheObserved)
	}

	return Result{
		Status:                   "measured",
		Source:                   "httptrace",
		Protocol:                 protocol,
		Samples:                  samples,
		DNSLookupMS:              mean(dnsSamples),
		TCPConnectMS:             mean(tcpSamples),
		TLSHandshakeMS:           mean(tlsSamples),
		TTFBMS:                   mean(ttfbSamples),
		DNSLookupP95MS:           percentile(dnsSamples, 0.95),
		TCPConnectP95MS:          percentile(tcpSamples, 0.95),
		TLSHandshakeP95MS:        percentile(tlsSamples, 0.95),
		TTFBP95MS:                percentile(ttfbSamples, 0.95),
		EdgeCacheHitRatio:        cacheRatio,
		EdgeCacheHeadersObserved: cacheObserved > 0,
		PacketLossRatio:          float64(failures) / float64(samples),
		JitterMS:                 jitterMS,
	}
}

func detectCacheStatus(h http.Header) (observed bool, hit bool) {
	if cf := strings.ToUpper(strings.TrimSpace(h.Get("CF-Cache-Status"))); cf != "" {
		return true, cf == "HIT" || cf == "REVALIDATED" || cf == "STALE"
	}
	if xc := strings.ToUpper(strings.TrimSpace(h.Get("X-Cache"))); xc != "" {
		return true, strings.Contains(xc, "HIT")
	}
	if xch := strings.TrimSpace(h.Get("X-Cache-Hits")); xch != "" {
		n, err := strconv.Atoi(strings.Fields(xch)[0])
		return true, err == nil && n > 0
	}
	if age := strings.TrimSpace(h.Get("Age")); age != "" {
		n, err := strconv.Atoi(age)
		return true, err == nil && n > 0
	}
	return false, false
}

func mean(values []float64) float64 {
	if len(values) == 0 {
		return 0
	}
	var sum float64
	for _, v := range values {
		sum += v
	}
	return sum / float64(len(values))
}

func percentile(values []float64, p float64) float64 {
	if len(values) == 0 {
		return 0
	}
	cp := append([]float64(nil), values...)
	sort.Float64s(cp)
	idx := int(math.Ceil(p*float64(len(cp)))) - 1
	if idx < 0 {
		idx = 0
	}
	if idx >= len(cp) {
		idx = len(cp) - 1
	}
	return cp[idx]
}
