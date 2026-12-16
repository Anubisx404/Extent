package frontend

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"
)

func TestProbeRealBrowserWebVitals(t *testing.T) {
	if _, err := FindBrowser(); err != nil {
		t.Skipf("browser unavailable: %v", err)
	}

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		time.Sleep(40 * time.Millisecond)
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		_, _ = w.Write([]byte(`<!doctype html>
<html>
<head><title>Extent Web Vitals Fixture</title></head>
<body style="margin:0;padding:24px;font-family:sans-serif">
  <div id="banner-slot"></div>
  <h1 style="font-size:48px;margin:0 0 16px 0">Svalbard Telemetry Hero Content</h1>
  <p id="status">idle</p>
  <button id="action" style="padding:16px 24px;font-size:18px">Trigger Action</button>
  <script>
    const busy = (ms) => {
      const end = performance.now() + ms;
      while (performance.now() < end) {}
    };
    requestAnimationFrame(() => {
      busy(75);
      performance.mark("__extent_hydration_end");
      setTimeout(() => {
        const banner = document.createElement("div");
        banner.style.height = "120px";
        banner.style.background = "#8CC9E6";
        banner.textContent = "Shifted Header";
        document.getElementById("banner-slot").appendChild(banner);
      }, 60);
    });
    document.getElementById("action").addEventListener("click", () => {
      busy(35);
      document.getElementById("status").textContent = "clicked";
    });
  </script>
</body>
</html>`))
	}))
	defer srv.Close()

	res := Probe(context.Background(), Config{
		URL:         srv.URL,
		Timeout:     25 * time.Second,
		SettleDelay: 500 * time.Millisecond,
	})
	if res.Status != "measured" {
		t.Fatalf("status = %q, error = %q", res.Status, res.Error)
	}
	if res.TTFBMS <= 0 {
		t.Fatalf("expected TTFBMS > 0, got %v", res.TTFBMS)
	}
	if res.FCPMS <= 0 {
		t.Fatalf("expected FCPMS > 0, got %v", res.FCPMS)
	}
	if res.LCPMS <= 0 {
		t.Fatalf("expected LCPMS > 0, got %v", res.LCPMS)
	}
	if res.INPMS <= 0 {
		t.Fatalf("expected INPMS > 0, got %v", res.INPMS)
	}
	if res.CLS <= 0 {
		t.Fatalf("expected CLS > 0, got %v", res.CLS)
	}
	if res.TBTMS <= 0 || res.LongTaskCount < 1 {
		t.Fatalf("expected TBTMS > 0 and LongTaskCount >= 1, got tbt=%v count=%d", res.TBTMS, res.LongTaskCount)
	}
	if res.HydrationMS <= 0 {
		t.Fatalf("expected HydrationMS > 0, got %v", res.HydrationMS)
	}
	for _, k := range []string{"ttfb", "fcp", "lcp", "inp", "cls", "tbt", "hydration"} {
		if res.Budgets[k] == "" {
			t.Fatalf("missing budget verdict for %s", k)
		}
	}
}
