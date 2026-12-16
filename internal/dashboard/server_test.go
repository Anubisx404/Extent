package dashboard

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/Anubisx404/Extent/internal/localtelemetry"
)

func TestHandlerServesStaticSPAAndAPIRoutes(t *testing.T) {
	h, err := NewHandler(Options{Repo: "../..", BinaryPath: "extent.exe"})
	if err != nil {
		t.Fatalf("NewHandler: %v", err)
	}

	req := httptest.NewRequest(http.MethodGet, "/", nil)
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK || !strings.Contains(strings.ToLower(rec.Body.String()), "<html") {
		t.Fatalf("GET / code=%d body=%q", rec.Code, rec.Body.String()[:min(len(rec.Body.String()), 120)])
	}

	reqSPA := httptest.NewRequest(http.MethodGet, "/measurements", nil)
	recSPA := httptest.NewRecorder()
	h.ServeHTTP(recSPA, reqSPA)
	if recSPA.Code != http.StatusOK || !strings.Contains(strings.ToLower(recSPA.Body.String()), "<html") {
		t.Fatalf("GET /measurements SPA fallback failed: code=%d", recSPA.Code)
	}

	reqStatus := httptest.NewRequest(http.MethodGet, "/api/extent/status", nil)
	recStatus := httptest.NewRecorder()
	h.ServeHTTP(recStatus, reqStatus)
	if recStatus.Code != http.StatusOK {
		t.Fatalf("GET /api/extent/status code=%d", recStatus.Code)
	}
	var st StatusPayload
	if err := json.Unmarshal(recStatus.Body.Bytes(), &st); err != nil || !st.Available {
		t.Fatalf("unexpected status payload: err=%v st=%#v", err, st)
	}

	reqWS := httptest.NewRequest(http.MethodGet, "/api/extent/workspace", nil)
	recWS := httptest.NewRecorder()
	h.ServeHTTP(recWS, reqWS)
	if recWS.Code != http.StatusOK || !strings.Contains(recWS.Body.String(), `"scan"`) {
		t.Fatalf("GET /api/extent/workspace failed: code=%d", recWS.Code)
	}

	reqBad := httptest.NewRequest(http.MethodPost, "/api/extent/run", bytes.NewBufferString(`{"capability":"rm -rf"}`))
	recBad := httptest.NewRecorder()
	h.ServeHTTP(recBad, reqBad)
	if recBad.Code != http.StatusBadRequest {
		t.Fatalf("expected 400 for invalid capability, got %d", recBad.Code)
	}

	reqMut := httptest.NewRequest(http.MethodPost, "/api/extent/run", bytes.NewBufferString(`{"capability":"apply"}`))
	recMut := httptest.NewRecorder()
	h.ServeHTTP(recMut, reqMut)
	if recMut.Code != http.StatusBadRequest || !strings.Contains(recMut.Body.String(), "confirmation") {
		t.Fatalf("expected 400 confirmation gate, got %d %s", recMut.Code, recMut.Body.String())
	}
}

func TestHandlerManagesLocalTelemetryLifecycle(t *testing.T) {
	mgr := localtelemetry.NewManager(localtelemetry.Config{
		Host:      "127.0.0.1",
		OTLPPort:  0,
		PromPort:  0,
		TempoPort: 0,
		LokiPort:  0,
	})
	h, err := NewHandler(Options{Repo: "../..", BinaryPath: "extent.exe", Telemetry: mgr})
	if err != nil {
		t.Fatalf("NewHandler: %v", err)
	}
	defer func() { _ = mgr.Stop() }()

	recStart := httptest.NewRecorder()
	h.ServeHTTP(recStart, httptest.NewRequest(http.MethodPost, "/api/extent/telemetry/start", nil))
	if recStart.Code != http.StatusOK || !strings.Contains(recStart.Body.String(), `"running":true`) {
		t.Fatalf("telemetry start failed: code=%d body=%s", recStart.Code, recStart.Body.String())
	}

	recStatus := httptest.NewRecorder()
	h.ServeHTTP(recStatus, httptest.NewRequest(http.MethodGet, "/api/extent/telemetry/status", nil))
	if recStatus.Code != http.StatusOK || !strings.Contains(recStatus.Body.String(), `"running":true`) {
		t.Fatalf("telemetry status failed: code=%d body=%s", recStatus.Code, recStatus.Body.String())
	}

	recStop := httptest.NewRecorder()
	h.ServeHTTP(recStop, httptest.NewRequest(http.MethodPost, "/api/extent/telemetry/stop", nil))
	if recStop.Code != http.StatusOK || !strings.Contains(recStop.Body.String(), `"running":false`) {
		t.Fatalf("telemetry stop failed: code=%d body=%s", recStop.Code, recStop.Body.String())
	}
}
