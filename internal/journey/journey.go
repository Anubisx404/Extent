package journey

import (
	"bytes"
	"context"
	"crypto/rand"
	"encoding/hex"
	"fmt"
	"io"
	"net/http"
	"net/http/cookiejar"
	"strings"
	"time"
)

type Step struct {
	Name           string            `json:"name"`
	Method         string            `json:"method,omitempty"`
	URL            string            `json:"url"`
	Headers        map[string]string `json:"headers,omitempty"`
	Body           string            `json:"body,omitempty"`
	ExpectedStatus int               `json:"expectedStatus,omitempty"`
}

type Config struct {
	Name           string
	Steps          []Step
	ApdexThreshold time.Duration
	RequestTimeout time.Duration
}

type StepResult struct {
	Name       string  `json:"name"`
	Method     string  `json:"method"`
	URL        string  `json:"url"`
	StatusCode int     `json:"statusCode"`
	DurationMS float64 `json:"durationMs"`
	OK         bool    `json:"ok"`
	Error      string  `json:"error,omitempty"`
}

type WaterfallSpan struct {
	Name          string  `json:"name"`
	Layer         string  `json:"layer"`
	TraceID       string  `json:"traceId"`
	StartOffsetMS float64 `json:"startOffsetMs"`
	DurationMS    float64 `json:"durationMs"`
	ExclusiveMS   float64 `json:"exclusiveMs"`
	Status        string  `json:"status"`
}

type ApdexSummary struct {
	Score       float64 `json:"score"`
	ThresholdMS float64 `json:"thresholdMs"`
	Satisfied   int     `json:"satisfied"`
	Tolerating  int     `json:"tolerating"`
	Frustrated  int     `json:"frustrated"`
	Total       int     `json:"total"`
	Rating      string  `json:"rating"`
}

type Result struct {
	Status          string          `json:"status"`
	Name            string          `json:"name,omitempty"`
	TraceID         string          `json:"traceId,omitempty"`
	TotalDurationMS float64         `json:"totalDurationMs"`
	Steps           []StepResult    `json:"steps,omitempty"`
	Waterfall       []WaterfallSpan `json:"waterfall,omitempty"`
	Apdex           *ApdexSummary   `json:"apdex,omitempty"`
	OK              bool            `json:"ok"`
}

func Run(ctx context.Context, cfg Config) Result {
	if len(cfg.Steps) == 0 {
		return Result{Status: "missing"}
	}
	timeout := cfg.RequestTimeout
	if timeout <= 0 {
		timeout = 10 * time.Second
	}
	thresholdMS := float64(cfg.ApdexThreshold.Milliseconds())
	if thresholdMS <= 0 {
		thresholdMS = 500
	}

	jar, _ := cookiejar.New(nil)
	client := &http.Client{Jar: jar, Timeout: timeout}
	traceID := randomHex(16)

	journeyStart := time.Now()
	allOK := true
	results := make([]StepResult, 0, len(cfg.Steps))
	waterfall := make([]WaterfallSpan, 0, len(cfg.Steps))
	latencies := make([]float64, 0, len(cfg.Steps))

	for _, step := range cfg.Steps {
		method := strings.ToUpper(strings.TrimSpace(step.Method))
		if method == "" {
			method = http.MethodGet
		}
		var bodyReader io.Reader
		if step.Body != "" {
			bodyReader = bytes.NewBufferString(step.Body)
		}
		startOffsetMS := float64(time.Since(journeyStart).Microseconds()) / 1000.0
		stepStart := time.Now()
		req, err := http.NewRequestWithContext(ctx, method, step.URL, bodyReader)
		if err != nil {
			allOK = false
			results = append(results, StepResult{Name: step.Name, Method: method, URL: step.URL, OK: false, Error: err.Error()})
			continue
		}
		for k, v := range step.Headers {
			req.Header.Set(k, v)
		}
		spanID := randomHex(8)
		req.Header.Set("traceparent", fmt.Sprintf("00-%s-%s-01", traceID, spanID))
		req.Header.Set("X-Request-ID", traceID)

		resp, err := client.Do(req)
		durMS := float64(time.Since(stepStart).Microseconds()) / 1000.0
		if err != nil {
			allOK = false
			results = append(results, StepResult{Name: step.Name, Method: method, URL: step.URL, DurationMS: durMS, OK: false, Error: err.Error()})
			waterfall = append(waterfall, WaterfallSpan{Name: step.Name, Layer: "end_to_end", TraceID: traceID, StartOffsetMS: startOffsetMS, DurationMS: durMS, ExclusiveMS: durMS, Status: "error"})
			latencies = append(latencies, thresholdMS*5)
			continue
		}
		_, _ = io.Copy(io.Discard, io.LimitReader(resp.Body, 1<<20))
		resp.Body.Close()

		expected := step.ExpectedStatus
		stepOK := (expected > 0 && resp.StatusCode == expected) || (expected == 0 && resp.StatusCode >= 200 && resp.StatusCode < 400)
		spanStatus := "ok"
		if !stepOK {
			allOK = false
			spanStatus = "error"
			latencies = append(latencies, thresholdMS*5)
		} else {
			latencies = append(latencies, durMS)
		}
		results = append(results, StepResult{Name: step.Name, Method: method, URL: step.URL, StatusCode: resp.StatusCode, DurationMS: durMS, OK: stepOK})
		waterfall = append(waterfall, WaterfallSpan{Name: step.Name, Layer: "api_endpoint", TraceID: traceID, StartOffsetMS: startOffsetMS, DurationMS: durMS, ExclusiveMS: durMS, Status: spanStatus})
	}

	totalMS := float64(time.Since(journeyStart).Microseconds()) / 1000.0
	apdex := ComputeApdex(latencies, thresholdMS)
	return Result{
		Status:          "measured",
		Name:            cfg.Name,
		TraceID:         traceID,
		TotalDurationMS: totalMS,
		Steps:           results,
		Waterfall:       waterfall,
		Apdex:           &apdex,
		OK:              allOK,
	}
}

func ComputeApdex(latenciesMS []float64, thresholdMS float64) ApdexSummary {
	if thresholdMS <= 0 {
		thresholdMS = 500
	}
	var satisfied, tolerating, frustrated int
	for _, v := range latenciesMS {
		switch {
		case v <= thresholdMS:
			satisfied++
		case v <= 4*thresholdMS:
			tolerating++
		default:
			frustrated++
		}
	}
	total := len(latenciesMS)
	score := 0.0
	if total > 0 {
		score = (float64(satisfied) + 0.5*float64(tolerating)) / float64(total)
	}
	return ApdexSummary{
		Score:       score,
		ThresholdMS: thresholdMS,
		Satisfied:   satisfied,
		Tolerating:  tolerating,
		Frustrated:  frustrated,
		Total:       total,
		Rating:      apdexRating(score),
	}
}

func apdexRating(score float64) string {
	switch {
	case score >= 0.94:
		return "Excellent"
	case score >= 0.85:
		return "Good"
	case score >= 0.70:
		return "Fair"
	case score >= 0.50:
		return "Poor"
	default:
		return "Unacceptable"
	}
}

func randomHex(n int) string {
	b := make([]byte, n)
	_, _ = rand.Read(b)
	return hex.EncodeToString(b)
}
