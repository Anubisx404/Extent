package network

import (
	"context"
	"crypto/tls"
	"net/http"
	"net/http/httptest"
	"sync/atomic"
	"testing"
	"time"
)

func TestProbeHTTPMeasurementsAndCacheRatio(t *testing.T) {
	var hits atomic.Int32
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		n := hits.Add(1)
		if n%2 == 0 {
			w.Header().Set("CF-Cache-Status", "HIT")
		} else {
			w.Header().Set("CF-Cache-Status", "MISS")
		}
		time.Sleep(8 * time.Millisecond)
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte("ok"))
	}))
	defer srv.Close()

	res := Probe(context.Background(), Config{URL: srv.URL, Samples: 4})
	if res.Status != "measured" {
		t.Fatalf("status = %q, want measured", res.Status)
	}
	if !res.EdgeCacheHeadersObserved {
		t.Fatalf("expected EdgeCacheHeadersObserved=true")
	}
	if res.EdgeCacheHitRatio != 0.5 {
		t.Fatalf("EdgeCacheHitRatio = %v, want 0.5", res.EdgeCacheHitRatio)
	}
	if res.TTFBMS <= 0 {
		t.Fatalf("expected positive TTFBMS, got %v", res.TTFBMS)
	}
	if res.PacketLossRatio != 0 {
		t.Fatalf("PacketLossRatio = %v, want 0", res.PacketLossRatio)
	}
	if res.JitterMS < 0 {
		t.Fatalf("JitterMS = %v, want >= 0", res.JitterMS)
	}
}

func TestProbeTLSMeasuresHandshake(t *testing.T) {
	srv := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
	}))
	defer srv.Close()

	res := Probe(context.Background(), Config{
		URL:       srv.URL,
		Samples:   3,
		TLSConfig: &tls.Config{InsecureSkipVerify: true},
	})
	if res.Status != "measured" {
		t.Fatalf("status = %q, want measured", res.Status)
	}
	if res.TLSHandshakeMS <= 0 {
		t.Fatalf("expected positive TLSHandshakeMS on HTTPS, got %v", res.TLSHandshakeMS)
	}
	if res.TCPConnectMS < 0 {
		t.Fatalf("unexpected negative TCPConnectMS: %v", res.TCPConnectMS)
	}
}
