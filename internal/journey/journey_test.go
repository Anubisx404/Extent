package journey

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

func TestRunMultiStepJourneyAndApdex(t *testing.T) {
	var seenTraceParents []string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		seenTraceParents = append(seenTraceParents, r.Header.Get("traceparent"))
		switch r.URL.Path {
		case "/login":
			http.SetCookie(w, &http.Cookie{Name: "session", Value: "abc123", Path: "/"})
			w.WriteHeader(http.StatusOK)
		case "/dashboard":
			c, err := r.Cookie("session")
			if err != nil || c.Value != "abc123" {
				w.WriteHeader(http.StatusUnauthorized)
				return
			}
			time.Sleep(15 * time.Millisecond)
			w.WriteHeader(http.StatusOK)
		default:
			w.WriteHeader(http.StatusNotFound)
		}
	}))
	defer srv.Close()

	res := Run(context.Background(), Config{
		Name:           "login-to-dashboard",
		ApdexThreshold: 200 * time.Millisecond,
		Steps: []Step{
			{Name: "login", Method: "POST", URL: srv.URL + "/login", ExpectedStatus: 200},
			{Name: "dashboard", Method: "GET", URL: srv.URL + "/dashboard", ExpectedStatus: 200},
		},
	})

	if !res.OK || res.Status != "measured" {
		t.Fatalf("journey failed: %#v", res)
	}
	if len(res.Steps) != 2 || len(res.Waterfall) != 2 {
		t.Fatalf("expected 2 steps and 2 waterfall spans, got %d/%d", len(res.Steps), len(res.Waterfall))
	}
	if res.Apdex == nil || res.Apdex.Score != 1.0 || res.Apdex.Rating != "Excellent" {
		t.Fatalf("unexpected apdex: %#v", res.Apdex)
	}
	if len(seenTraceParents) != 2 || !strings.Contains(seenTraceParents[0], res.TraceID) || !strings.Contains(seenTraceParents[1], res.TraceID) {
		t.Fatalf("expected shared traceId %s in traceparent headers %v", res.TraceID, seenTraceParents)
	}
}

func TestComputeApdexBuckets(t *testing.T) {
	a := ComputeApdex([]float64{50, 100, 300, 900}, 100)
	if a.Satisfied != 2 || a.Tolerating != 1 || a.Frustrated != 1 {
		t.Fatalf("unexpected buckets: %#v", a)
	}
	want := 2.5 / 4.0
	if a.Score != want || a.Rating != "Poor" {
		t.Fatalf("score=%v rating=%q, want %v Poor", a.Score, a.Rating, want)
	}
}
