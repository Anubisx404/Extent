package frontend

import (
	"bufio"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strings"
	"time"
)

type Config struct {
	URL         string
	BrowserPath string
	Timeout     time.Duration
	SettleDelay time.Duration
}

type Result struct {
	Status          string            `json:"status"`
	Source          string            `json:"source"`
	URL             string            `json:"url"`
	Browser         string            `json:"browser,omitempty"`
	TTFBMS          float64           `json:"ttfbMs"`
	FCPMS           float64           `json:"fcpMs"`
	LCPMS           float64           `json:"lcpMs"`
	INPMS           float64           `json:"inpMs"`
	CLS             float64           `json:"cls"`
	TBTMS           float64           `json:"tbtMs"`
	HydrationMS     float64           `json:"hydrationMs"`
	HydrationSource string            `json:"hydrationSource,omitempty"`
	LongTaskCount   int               `json:"longTaskCount"`
	Budgets         map[string]string `json:"budgets,omitempty"`
	Error           string            `json:"error,omitempty"`
}

var devToolsURLPattern = regexp.MustCompile(`ws://127\.0\.0\.1:(\d+)/`)

func Probe(ctx context.Context, cfg Config) Result {
	if strings.TrimSpace(cfg.URL) == "" {
		return Result{Status: "missing", Source: "cdp-browser", Error: "url is required"}
	}
	browserBin := strings.TrimSpace(cfg.BrowserPath)
	if browserBin == "" {
		var err error
		browserBin, err = FindBrowser()
		if err != nil {
			return Result{Status: "unavailable", Source: "cdp-browser", URL: cfg.URL, Error: err.Error()}
		}
	}
	timeout := cfg.Timeout
	if timeout <= 0 {
		timeout = 25 * time.Second
	}
	settle := cfg.SettleDelay
	if settle <= 0 {
		settle = 450 * time.Millisecond
	}

	probeCtx, cancel := context.WithTimeout(ctx, timeout)
	defer cancel()

	userDataDir, err := os.MkdirTemp("", "extent-cdp-*")
	if err != nil {
		return Result{Status: "unavailable", Source: "cdp-browser", URL: cfg.URL, Browser: filepath.Base(browserBin), Error: err.Error()}
	}
	defer os.RemoveAll(userDataDir)

	cmd := exec.CommandContext(
		probeCtx,
		browserBin,
		"--headless=new",
		"--disable-gpu",
		"--no-sandbox",
		"--disable-dev-shm-usage",
		"--no-first-run",
		"--no-default-browser-check",
		"--remote-debugging-port=0",
		"--user-data-dir="+userDataDir,
		"about:blank",
	)
	stderr, err := cmd.StderrPipe()
	if err != nil {
		return Result{Status: "unavailable", Source: "cdp-browser", URL: cfg.URL, Browser: filepath.Base(browserBin), Error: err.Error()}
	}
	if err := cmd.Start(); err != nil {
		return Result{Status: "unavailable", Source: "cdp-browser", URL: cfg.URL, Browser: filepath.Base(browserBin), Error: err.Error()}
	}
	defer func() {
		if cmd.Process != nil {
			_ = cmd.Process.Kill()
		}
		_ = cmd.Wait()
	}()

	port, err := waitForDevToolsPort(probeCtx, stderr)
	if err != nil {
		return Result{Status: "unavailable", Source: "cdp-browser", URL: cfg.URL, Browser: filepath.Base(browserBin), Error: err.Error()}
	}

	pageWS, err := findPageTargetWS(probeCtx, port)
	if err != nil {
		return Result{Status: "unavailable", Source: "cdp-browser", URL: cfg.URL, Browser: filepath.Base(browserBin), Error: err.Error()}
	}

	cdp, err := dialCDP(probeCtx, pageWS)
	if err != nil {
		return Result{Status: "unavailable", Source: "cdp-browser", URL: cfg.URL, Browser: filepath.Base(browserBin), Error: err.Error()}
	}
	defer cdp.close()

	if _, err := cdp.send(probeCtx, "Page.enable", nil); err != nil {
		return Result{Status: "unavailable", Source: "cdp-browser", URL: cfg.URL, Browser: filepath.Base(browserBin), Error: err.Error()}
	}
	if _, err := cdp.send(probeCtx, "Runtime.enable", nil); err != nil {
		return Result{Status: "unavailable", Source: "cdp-browser", URL: cfg.URL, Browser: filepath.Base(browserBin), Error: err.Error()}
	}
	if _, err := cdp.send(probeCtx, "Page.addScriptToEvaluateOnNewDocument", map[string]any{"source": cdpVitalsInitScript}); err != nil {
		return Result{Status: "unavailable", Source: "cdp-browser", URL: cfg.URL, Browser: filepath.Base(browserBin), Error: err.Error()}
	}

	loadCh := make(chan error, 1)
	go func() {
		_, waitErr := cdp.waitEvent(probeCtx, "Page.loadEventFired")
		loadCh <- waitErr
	}()

	if _, err := cdp.send(probeCtx, "Page.navigate", map[string]any{"url": cfg.URL}); err != nil {
		return Result{Status: "unavailable", Source: "cdp-browser", URL: cfg.URL, Browser: filepath.Base(browserBin), Error: err.Error()}
	}

	select {
	case <-loadCh:
	case <-time.After(10 * time.Second):
	case <-probeCtx.Done():
		return Result{Status: "unavailable", Source: "cdp-browser", URL: cfg.URL, Browser: filepath.Base(browserBin), Error: probeCtx.Err().Error()}
	}

	select {
	case <-time.After(settle):
	case <-probeCtx.Done():
		return Result{Status: "unavailable", Source: "cdp-browser", URL: cfg.URL, Browser: filepath.Base(browserBin), Error: probeCtx.Err().Error()}
	}

	triggerBrowserInteraction(probeCtx, cdp)

	select {
	case <-time.After(300 * time.Millisecond):
	case <-probeCtx.Done():
		return Result{Status: "unavailable", Source: "cdp-browser", URL: cfg.URL, Browser: filepath.Base(browserBin), Error: probeCtx.Err().Error()}
	}

	rawVitals, err := evalString(probeCtx, cdp, "window.__extentReadVitals()")
	if err != nil {
		return Result{Status: "unavailable", Source: "cdp-browser", URL: cfg.URL, Browser: filepath.Base(browserBin), Error: err.Error()}
	}

	var parsed struct {
		TTFBMS          float64 `json:"ttfbMs"`
		FCPMS           float64 `json:"fcpMs"`
		LCPMS           float64 `json:"lcpMs"`
		INPMS           float64 `json:"inpMs"`
		CLS             float64 `json:"cls"`
		TBTMS           float64 `json:"tbtMs"`
		HydrationMS     float64 `json:"hydrationMs"`
		HydrationSource string  `json:"hydrationSource"`
		LongTaskCount   int     `json:"longTaskCount"`
	}
	if err := json.Unmarshal([]byte(rawVitals), &parsed); err != nil {
		return Result{Status: "unavailable", Source: "cdp-browser", URL: cfg.URL, Browser: filepath.Base(browserBin), Error: err.Error()}
	}

	res := Result{
		Status:          "measured",
		Source:          "cdp-browser",
		URL:             cfg.URL,
		Browser:         filepath.Base(browserBin),
		TTFBMS:          parsed.TTFBMS,
		FCPMS:           parsed.FCPMS,
		LCPMS:           parsed.LCPMS,
		INPMS:           parsed.INPMS,
		CLS:             parsed.CLS,
		TBTMS:           parsed.TBTMS,
		HydrationMS:     parsed.HydrationMS,
		HydrationSource: parsed.HydrationSource,
		LongTaskCount:   parsed.LongTaskCount,
	}
	res.Budgets = EvaluateBudgets(res)
	return res
}

func EvaluateBudgets(r Result) map[string]string {
	return map[string]string{
		"ttfb":      budgetRating(r.TTFBMS, 800, 1800),
		"fcp":       budgetRating(r.FCPMS, 1800, 3000),
		"lcp":       budgetRating(r.LCPMS, 2500, 4000),
		"inp":       budgetRating(r.INPMS, 200, 500),
		"cls":       budgetRating(r.CLS, 0.1, 0.25),
		"tbt":       budgetRating(r.TBTMS, 200, 600),
		"hydration": budgetRating(r.HydrationMS, 500, 1500),
	}
}

func budgetRating(value, goodMax, needsImprovementMax float64) string {
	if value <= goodMax {
		return "good"
	}
	if value <= needsImprovementMax {
		return "needs-improvement"
	}
	return "poor"
}

func waitForDevToolsPort(ctx context.Context, stderr io.Reader) (string, error) {
	lines := make(chan string, 32)
	go func() {
		scanner := bufio.NewScanner(stderr)
		for scanner.Scan() {
			lines <- scanner.Text()
		}
		close(lines)
	}()
	for {
		select {
		case line, ok := <-lines:
			if !ok {
				return "", fmt.Errorf("browser exited before DevTools port became ready")
			}
			if m := devToolsURLPattern.FindStringSubmatch(line); len(m) == 2 {
				return m[1], nil
			}
		case <-ctx.Done():
			return "", ctx.Err()
		}
	}
}

func findPageTargetWS(ctx context.Context, port string) (string, error) {
	client := &http.Client{Timeout: 3 * time.Second}
	listURL := "http://127.0.0.1:" + port + "/json/list"
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, listURL, nil)
	if err != nil {
		return "", err
	}
	resp, err := client.Do(req)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()
	var targets []struct {
		Type                 string `json:"type"`
		WebSocketDebuggerURL string `json:"webSocketDebuggerUrl"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&targets); err != nil {
		return "", err
	}
	for _, t := range targets {
		if t.Type == "page" && t.WebSocketDebuggerURL != "" {
			return t.WebSocketDebuggerURL, nil
		}
	}
	return "", fmt.Errorf("no DevTools page target found")
}

func triggerBrowserInteraction(ctx context.Context, cdp *cdpConn) {
	coordsRaw, err := evalString(ctx, cdp, `(() => {
		window.__extentStartInteractionProbe && window.__extentStartInteractionProbe();
		const el = document.querySelector("button, [role='button'], a, input");
		if (!el) return JSON.stringify({ x: 16, y: 16 });
		const r = el.getBoundingClientRect();
		return JSON.stringify({ x: Math.max(1, r.left + r.width / 2), y: Math.max(1, r.top + r.height / 2) });
	})()`)
	x, y := 16.0, 16.0
	if err == nil {
		var coords struct {
			X float64 `json:"x"`
			Y float64 `json:"y"`
		}
		if json.Unmarshal([]byte(coordsRaw), &coords) == nil && coords.X > 0 && coords.Y > 0 {
			x, y = coords.X, coords.Y
		}
	}
	_, _ = cdp.send(ctx, "Input.dispatchMouseEvent", map[string]any{
		"type":       "mousePressed",
		"x":          x,
		"y":          y,
		"button":     "left",
		"clickCount": 1,
	})
	_, _ = cdp.send(ctx, "Input.dispatchMouseEvent", map[string]any{
		"type":       "mouseReleased",
		"x":          x,
		"y":          y,
		"button":     "left",
		"clickCount": 1,
	})
	_, _ = cdp.send(ctx, "Input.dispatchKeyEvent", map[string]any{
		"type": "keyDown",
		"key":  "Tab",
	})
	_, _ = cdp.send(ctx, "Input.dispatchKeyEvent", map[string]any{
		"type": "keyUp",
		"key":  "Tab",
	})
}

func evalString(ctx context.Context, cdp *cdpConn, expr string) (string, error) {
	raw, err := cdp.send(ctx, "Runtime.evaluate", map[string]any{
		"expression":    expr,
		"returnByValue": true,
	})
	if err != nil {
		return "", err
	}
	var out struct {
		Result struct {
			Value any `json:"value"`
		} `json:"result"`
	}
	if err := json.Unmarshal(raw, &out); err != nil {
		return "", err
	}
	s, ok := out.Result.Value.(string)
	if !ok {
		return "", fmt.Errorf("unexpected evaluate result: %v", out.Result.Value)
	}
	return s, nil
}
