package dashboard

import (
	"bytes"
	"context"
	"embed"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"mime"
	"net"
	"net/http"
	"net/url"
	"os"
	"os/exec"
	"path"
	"path/filepath"
	"regexp"
	"runtime"
	"strconv"
	"strings"
	"time"

	"github.com/Anubisx404/Extent/internal/analyzer"
	"github.com/Anubisx404/Extent/internal/buildinfo"
	"github.com/Anubisx404/Extent/internal/cardinality"
	"github.com/Anubisx404/Extent/internal/localtelemetry"
	"github.com/Anubisx404/Extent/internal/scanner"
)

type Options struct {
	Repo       string
	Host       string
	Port       int
	Open       bool
	BinaryPath string
	Telemetry  *localtelemetry.Manager
}

type StatusPayload struct {
	Available            bool     `json:"available"`
	BinaryPath           string   `json:"binaryPath"`
	RepoPath             string   `json:"repoPath"`
	Version              string   `json:"version"`
	Commit               string   `json:"commit"`
	Go                   string   `json:"go"`
	OS                   string   `json:"os"`
	Arch                 string   `json:"arch"`
	Capabilities         []string `json:"capabilities"`
	MutatingCapabilities []string `json:"mutatingCapabilities"`
}

type CommandResult struct {
	OK         bool            `json:"ok"`
	Capability string          `json:"capability"`
	Command    string          `json:"command"`
	ExitCode   int             `json:"exitCode"`
	DurationMS int64           `json:"durationMs"`
	Schema     *string         `json:"schema"`
	Data       json.RawMessage `json:"data"`
	Stdout     string          `json:"stdout"`
	Stderr     string          `json:"stderr"`
	ExecutedAt string          `json:"executedAt"`
}

type RunRequest struct {
	Capability   string   `json:"capability"`
	Service      string   `json:"service"`
	Window       string   `json:"window"`
	URL          string   `json:"url"`
	Local        bool     `json:"local"`
	Browser      bool     `json:"browser"`
	Soak         string   `json:"soak"`
	Concurrency  *int     `json:"concurrency"`
	Rate         *float64 `json:"rate"`
	Compare      string   `json:"compare"`
	Profile      string   `json:"profile"`
	Force        bool     `json:"force"`
	Mode         string   `json:"mode"`
	Entrypoint   string   `json:"entrypoint"`
	Experimental bool     `json:"experimental"`
	Branch       string   `json:"branch"`
	Wait         bool     `json:"wait"`
	ApdexT       string   `json:"apdexT"`
	Journey      string   `json:"journey"`
	Prometheus   string   `json:"prometheus"`
	Tempo        string   `json:"tempo"`
	Loki         string   `json:"loki"`
	Confirm      bool     `json:"confirm"`
}

var readOnlyCapabilities = []string{
	"version",
	"scan",
	"analyze",
	"plan",
	"cardinality",
	"verify",
	"doctor",
	"score",
	"stack-status",
	"report",
	"report-browser",
	"baseline",
	"smoke",
	"instrument-dry-run",
}

var mutatingCapabilities = []string{
	"apply",
	"apply-undo",
	"deps",
	"stack-up",
	"stack-down",
	"instrument-apply",
	"instrument-undo",
}

var (
	servicePattern = regexp.MustCompile(`^[a-zA-Z0-9][a-zA-Z0-9._-]{0,63}$`)
	windowPattern  = regexp.MustCompile(`^[1-9][0-9]*(s|m|h|d|ms)$`)
	allowedProfile = map[string]bool{
		"minimal": true, "full": true, "high-cardinality-safe": true,
		"low-resource": true, "report-heavy": true, "no-docker": true,
	}
	allowedMode = map[string]bool{
		"zero-code": true, "bootstrap": true, "deep": true,
	}
)

func Serve(ctx context.Context, opts Options) error {
	if strings.TrimSpace(opts.Host) == "" {
		opts.Host = "127.0.0.1"
	}
	if opts.Port <= 0 {
		opts.Port = 4174
	}
	if opts.Telemetry == nil {
		opts.Telemetry = localtelemetry.NewManager(localtelemetry.DefaultConfig())
	}
	handler, err := NewHandler(opts)
	if err != nil {
		return err
	}
	addr := fmt.Sprintf("%s:%d", opts.Host, opts.Port)
	ln, err := net.Listen("tcp", addr)
	if err != nil {
		return err
	}
	urlStr := fmt.Sprintf("http://%s", ln.Addr().String())
	absRepo, _ := filepath.Abs(opts.Repo)
	fmt.Printf("Extent dashboard listening on %s (repo: %s)\n", urlStr, absRepo)
	if opts.Open {
		go openBrowser(urlStr)
	}
	srv := &http.Server{
		Handler:           handler,
		ReadHeaderTimeout: 10 * time.Second,
	}
	go func() {
		<-ctx.Done()
		_ = opts.Telemetry.Stop()
		shutCtx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
		defer cancel()
		_ = srv.Shutdown(shutCtx)
	}()
	err = srv.Serve(ln)
	if errors.Is(err, http.ErrServerClosed) {
		return nil
	}
	return err
}

func NewHandler(opts Options) (http.Handler, error) {
	repo := opts.Repo
	if strings.TrimSpace(repo) == "" {
		repo = "."
	}
	absRepo, err := filepath.Abs(repo)
	if err != nil {
		return nil, err
	}
	bin := strings.TrimSpace(opts.BinaryPath)
	if bin == "" {
		exe, exeErr := os.Executable()
		if exeErr == nil {
			bin = exe
		}
	}
	subFS, err := fs.Sub(distFS, "dist")
	if err != nil {
		return nil, err
	}
	telemetry := opts.Telemetry
	if telemetry == nil {
		telemetry = localtelemetry.NewManager(localtelemetry.DefaultConfig())
	}

	mux := http.NewServeMux()
	mux.HandleFunc("/api/extent/status", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet {
			writeJSONError(w, http.StatusMethodNotAllowed, "method not allowed")
			return
		}
		writeJSON(w, http.StatusOK, buildStatus(bin, absRepo))
	})

	mux.HandleFunc("/api/extent/telemetry/status", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet {
			writeJSONError(w, http.StatusMethodNotAllowed, "method not allowed")
			return
		}
		writeJSON(w, http.StatusOK, telemetry.Status())
	})

	mux.HandleFunc("/api/extent/telemetry/start", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			writeJSONError(w, http.StatusMethodNotAllowed, "method not allowed")
			return
		}
		if startErr := telemetry.Start(context.Background()); startErr != nil {
			writeJSONError(w, http.StatusConflict, startErr.Error())
			return
		}
		writeJSON(w, http.StatusOK, telemetry.Status())
	})

	mux.HandleFunc("/api/extent/telemetry/stop", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			writeJSONError(w, http.StatusMethodNotAllowed, "method not allowed")
			return
		}
		if stopErr := telemetry.Stop(); stopErr != nil {
			writeJSONError(w, http.StatusInternalServerError, stopErr.Error())
			return
		}
		writeJSON(w, http.StatusOK, telemetry.Status())
	})

	mux.HandleFunc("/api/extent/workspace", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet {
			writeJSONError(w, http.StatusMethodNotAllowed, "method not allowed")
			return
		}
		scanRes, _ := scanner.Scan(absRepo)
		cardRes := cardinality.Analyze(absRepo)
		collectorYAML := ""
		if raw, readErr := os.ReadFile(filepath.Join(absRepo, "otel-collector.yml")); readErr == nil {
			collectorYAML = string(raw)
		}
		serviceName := filepath.Base(absRepo)
		if serviceName == "" || serviceName == "." || serviceName == string(filepath.Separator) {
			serviceName = "extent"
		}
		writeJSON(w, http.StatusOK, map[string]any{
			"repoPath":       absRepo,
			"serviceName":    serviceName,
			"scan":           scanRes,
			"cardinality":    cardRes,
			"collectorYaml":  collectorYAML,
			"extentStatus":   buildStatus(bin, absRepo),
			"localTelemetry": telemetry.Status(),
		})
	})

	mux.HandleFunc("/api/extent/run", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			writeJSONError(w, http.StatusMethodNotAllowed, "method not allowed")
			return
		}
		var body RunRequest
		if err := json.NewDecoder(io.LimitReader(r.Body, 1<<20)).Decode(&body); err != nil {
			writeJSONError(w, http.StatusBadRequest, "Invalid JSON request body.")
			return
		}
		body = applyLocalTelemetryDefaults(body, telemetry.Status())
		res, err := executeCapability(r.Context(), bin, absRepo, body)
		if err != nil {
			writeJSONError(w, http.StatusBadRequest, err.Error())
			return
		}
		writeJSON(w, http.StatusOK, res)
	})

	mux.HandleFunc("/api/extent/report", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			writeJSONError(w, http.StatusMethodNotAllowed, "method not allowed")
			return
		}
		var body RunRequest
		_ = json.NewDecoder(io.LimitReader(r.Body, 1<<20)).Decode(&body)
		body.Capability = "report"
		body = applyLocalTelemetryDefaults(body, telemetry.Status())
		res, err := executeCapability(r.Context(), bin, absRepo, body)
		if err != nil {
			writeJSONError(w, http.StatusBadRequest, err.Error())
			return
		}
		writeJSON(w, http.StatusOK, map[string]any{"result": res})
	})

	mux.HandleFunc("/api/extent/run-all", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			writeJSONError(w, http.StatusMethodNotAllowed, "method not allowed")
			return
		}
		var body RunRequest
		if err := json.NewDecoder(io.LimitReader(r.Body, 1<<20)).Decode(&body); err != nil {
			writeJSONError(w, http.StatusBadRequest, "Invalid JSON request body.")
			return
		}
		baseURL, err := validateHTTPURL(body.URL)
		if err != nil {
			writeJSONError(w, http.StatusBadRequest, "Run All Endpoints requires a valid Target URL (e.g. http://127.0.0.1:5055/).")
			return
		}
		if strings.TrimSpace(body.Prometheus) == "" && !telemetry.Status().Running {
			if startErr := telemetry.Start(context.Background()); startErr != nil {
				writeJSONError(w, http.StatusConflict, "Failed to start local telemetry: "+startErr.Error())
				return
			}
		}
		telStatus := telemetry.Status()
		body = applyLocalTelemetryDefaults(body, telStatus)
		if strings.TrimSpace(body.Service) == "" {
			body.Service = filepath.Base(absRepo)
		}
		if strings.TrimSpace(body.Soak) == "" {
			body.Soak = "2s"
		}
		if body.Concurrency == nil {
			c := 4
			body.Concurrency = &c
		}
		if strings.TrimSpace(body.Journey) == "" {
			if _, statErr := os.Stat(filepath.Join(absRepo, "journey.json")); statErr == nil {
				body.Journey = "journey.json"
			}
		}

		analysis, _ := analyzer.Analyze(absRepo)
		probed := probeDiscoveredEndpoints(r.Context(), baseURL, analysis.Routes)
		time.Sleep(350 * time.Millisecond)

		var results []CommandResult
		if analyzeRes, aErr := executeCapability(r.Context(), bin, absRepo, RunRequest{Capability: "analyze"}); aErr == nil {
			results = append(results, analyzeRes)
		}

		repReq := body
		repReq.Capability = "report"
		repReq.Local = false
		repReq.Browser = true
		repRes, rErr := executeCapability(r.Context(), bin, absRepo, repReq)
		if rErr != nil {
			writeJSONError(w, http.StatusBadRequest, rErr.Error())
			return
		}
		results = append(results, repRes)

		scoreReq := body
		scoreReq.Capability = "score"
		if scoreRes, sErr := executeCapability(r.Context(), bin, absRepo, scoreReq); sErr == nil {
			results = append(results, scoreRes)
		}

		if cardRes, cErr := executeCapability(r.Context(), bin, absRepo, RunRequest{Capability: "cardinality"}); cErr == nil {
			results = append(results, cardRes)
		}

		writeJSON(w, http.StatusOK, map[string]any{
			"ok":              repRes.OK,
			"probedEndpoints": probed,
			"telemetry":       telemetry.Status(),
			"results":         results,
		})
	})

	mux.Handle("/", spaHandler(subFS))
	return mux, nil
}

func spaHandler(sub fs.FS) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet && r.Method != http.MethodHead {
			http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
			return
		}
		clean := strings.TrimPrefix(path.Clean("/"+r.URL.Path), "/")
		if clean == "" {
			clean = "index.html"
		}
		if info, err := fs.Stat(sub, clean); err != nil || info.IsDir() {
			clean = "index.html"
		}
		data, err := fs.ReadFile(sub, clean)
		if err != nil {
			http.NotFound(w, r)
			return
		}
		if ct := mime.TypeByExtension(filepath.Ext(clean)); ct != "" {
			w.Header().Set("Content-Type", ct)
		} else if clean == "index.html" {
			w.Header().Set("Content-Type", "text/html; charset=utf-8")
		}
		_, _ = w.Write(data)
	})
}

func buildStatus(bin, repo string) StatusPayload {
	info := buildinfo.Current()
	allCaps := append(append([]string{}, readOnlyCapabilities...), mutatingCapabilities...)
	return StatusPayload{
		Available:            bin != "",
		BinaryPath:           bin,
		RepoPath:             repo,
		Version:              info.Version,
		Commit:               info.Commit,
		Go:                   info.Go,
		OS:                   info.OS,
		Arch:                 info.Arch,
		Capabilities:         allCaps,
		MutatingCapabilities: append([]string{}, mutatingCapabilities...),
	}
}

func executeCapability(ctx context.Context, bin, repo string, req RunRequest) (CommandResult, error) {
	if !isAllowed(req.Capability, readOnlyCapabilities) && !isAllowed(req.Capability, mutatingCapabilities) {
		return CommandResult{}, fmt.Errorf("Unsupported Extent capability: %s", req.Capability)
	}
	if isAllowed(req.Capability, mutatingCapabilities) && !req.Confirm {
		return CommandResult{}, fmt.Errorf("Mutating capability %q requires explicit confirmation.", req.Capability)
	}
	if bin == "" {
		return CommandResult{}, errors.New("extent binary path is unavailable")
	}
	args, err := buildArgs(req.Capability, repo, req)
	if err != nil {
		return CommandResult{}, err
	}
	timeout := 15 * time.Second
	switch req.Capability {
	case "report", "report-browser", "smoke", "baseline", "stack-up":
		timeout = 60 * time.Second
	}
	runCtx, cancel := context.WithTimeout(ctx, timeout)
	defer cancel()

	start := time.Now()
	executedAt := time.Now().UTC().Format(time.RFC3339Nano)
	cmd := exec.CommandContext(runCtx, bin, args...)
	cmd.Dir = repo
	var stdout, stderr bytes.Buffer
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr
	runErr := cmd.Run()

	exitCode := 0
	if runErr != nil {
		var exitErr *exec.ExitError
		if errors.As(runErr, &exitErr) {
			exitCode = exitErr.ExitCode()
		} else {
			exitCode = 1
		}
	}

	outStr := stdout.String()
	errStr := stderr.String()
	dataBytes := extractJSON(outStr)
	var schemaPtr *string
	if len(dataBytes) > 0 {
		var meta struct {
			Schema string `json:"schema"`
		}
		if json.Unmarshal(dataBytes, &meta) == nil && meta.Schema != "" {
			s := meta.Schema
			schemaPtr = &s
		}
	} else {
		dataBytes = json.RawMessage("null")
	}

	return CommandResult{
		OK:         exitCode == 0 || exitCode == 5,
		Capability: req.Capability,
		Command:    "extent " + strings.Join(args, " "),
		ExitCode:   exitCode,
		DurationMS: time.Since(start).Milliseconds(),
		Schema:     schemaPtr,
		Data:       dataBytes,
		Stdout:     outStr,
		Stderr:     errStr,
		ExecutedAt: executedAt,
	}, nil
}

func buildArgs(capability, repo string, req RunRequest) ([]string, error) {
	switch capability {
	case "version":
		return []string{"version", "--json"}, nil
	case "stack-status":
		return []string{"stack", "status", "--json", repo}, nil
	case "stack-up":
		waitFlag := "--wait=false"
		if req.Wait {
			waitFlag = "--wait=true"
		}
		return []string{"stack", "up", waitFlag, repo}, nil
	case "stack-down":
		return []string{"stack", "down", repo}, nil
	case "apply":
		args := []string{"apply", "--json"}
		if strings.TrimSpace(req.Branch) != "" {
			v, err := validateService(req.Branch)
			if err != nil {
				return nil, err
			}
			args = append(args, "--branch", v)
		}
		if strings.TrimSpace(req.Profile) != "" {
			p := strings.TrimSpace(req.Profile)
			if !allowedProfile[p] {
				return nil, fmt.Errorf("unsupported profile %q", p)
			}
			args = append(args, "--profile", p)
		}
		if req.Force {
			args = append(args, "--force")
		}
		return append(args, repo), nil
	case "apply-undo":
		return []string{"apply", "--undo", "--json", repo}, nil
	case "deps":
		return []string{"deps", "--install", repo}, nil
	case "instrument-dry-run", "instrument-apply", "instrument-undo":
		args := []string{"instrument", "--json"}
		if strings.TrimSpace(req.Mode) != "" {
			m := strings.TrimSpace(req.Mode)
			if !allowedMode[m] {
				return nil, fmt.Errorf("unsupported mode %q", m)
			}
			args = append(args, "--mode", m)
		}
		if strings.TrimSpace(req.Entrypoint) != "" {
			args = append(args, "--entrypoint", strings.TrimSpace(req.Entrypoint))
		}
		if req.Experimental {
			args = append(args, "--experimental")
		}
		if req.Force {
			args = append(args, "--force")
		}
		switch capability {
		case "instrument-dry-run":
			args = append(args, "--dry-run")
		case "instrument-apply":
			args = append(args, "--apply")
		case "instrument-undo":
			args = append(args, "--undo")
		}
		return append(args, repo), nil
	case "scan", "analyze", "plan":
		return []string{capability, "--json", repo}, nil
	case "cardinality":
		args := []string{"cardinality", "--json"}
		var err error
		if args, err = appendTelemetry(args, req, false); err != nil {
			return nil, err
		}
		return append(args, repo), nil
	case "score":
		args := []string{"score", "--json"}
		if strings.TrimSpace(req.Service) != "" {
			v, err := validateService(req.Service)
			if err != nil {
				return nil, err
			}
			args = append(args, "--service", v)
		}
		var err error
		if args, err = appendTelemetry(args, req, true); err != nil {
			return nil, err
		}
		return args, nil
	case "verify", "doctor":
		args := []string{capability, "--json"}
		if strings.TrimSpace(req.Service) != "" {
			v, err := validateService(req.Service)
			if err != nil {
				return nil, err
			}
			args = append(args, "--service", v)
		}
		if strings.TrimSpace(req.URL) != "" {
			u, err := validateHTTPURL(req.URL)
			if err != nil {
				return nil, err
			}
			args = append(args, "--url", u)
		}
		if req.Local {
			args = append(args, "--local")
		}
		var err error
		if args, err = appendTelemetry(args, req, true); err != nil {
			return nil, err
		}
		return append(args, repo), nil
	case "smoke":
		u, err := validateHTTPURL(req.URL)
		if err != nil {
			return nil, errors.New("Smoke capability requires a target --url.")
		}
		args := []string{"smoke", "--json", "--url", u}
		if strings.TrimSpace(req.Service) != "" {
			v, err := validateService(req.Service)
			if err != nil {
				return nil, err
			}
			args = append(args, "--service", v)
		}
		if req.Local {
			args = append(args, "--local")
		}
		if args, err = appendTelemetry(args, req, true); err != nil {
			return nil, err
		}
		if strings.TrimSpace(req.Soak) != "" {
			d, err := validateDuration(req.Soak)
			if err != nil {
				return nil, err
			}
			args = append(args, "--duration", d)
		}
		if req.Concurrency != nil {
			if *req.Concurrency < 1 || *req.Concurrency > 64 {
				return nil, errors.New("Concurrency must be between 1 and 64.")
			}
			args = append(args, "--concurrency", strconv.Itoa(*req.Concurrency))
		}
		if req.Rate != nil {
			if *req.Rate < 0 || *req.Rate > 10000 {
				return nil, errors.New("Rate limit must be between 0 and 10000 RPS.")
			}
			args = append(args, "--rate", strconv.FormatFloat(*req.Rate, 'f', -1, 64))
		}
		return args, nil
	case "report", "report-browser", "baseline":
		cmd := capability
		if capability == "report-browser" {
			cmd = "report"
		}
		args := []string{cmd, "--json"}
		if strings.TrimSpace(req.Service) != "" {
			v, err := validateService(req.Service)
			if err != nil {
				return nil, err
			}
			args = append(args, "--service", v)
		}
		if strings.TrimSpace(req.Window) != "" {
			d, err := validateDuration(req.Window)
			if err != nil {
				return nil, err
			}
			args = append(args, "--last", d)
		}
		var err error
		if args, err = appendTelemetry(args, req, true); err != nil {
			return nil, err
		}
		if (capability == "report" || capability == "report-browser") && strings.TrimSpace(req.Compare) != "" {
			c := strings.TrimSpace(req.Compare)
			if !servicePattern.MatchString(c) {
				return nil, errors.New("Invalid compare target.")
			}
			args = append(args, "--compare", c)
		}
		useLocal := req.Local || (capability == "report-browser" && strings.TrimSpace(req.Prometheus) == "")
		if useLocal {
			u, err := validateHTTPURL(req.URL)
			if err != nil {
				return nil, errors.New("Local/browser report requires a target --url.")
			}
			args = append(args, "--local", "--url", u)
		} else if strings.TrimSpace(req.URL) != "" {
			u, err := validateHTTPURL(req.URL)
			if err != nil {
				return nil, err
			}
			args = append(args, "--url", u)
		}
		if capability == "report-browser" || req.Browser {
			args = append(args, "--browser")
		}
		if (capability == "report" || capability == "report-browser") && strings.TrimSpace(req.Journey) != "" {
			jPath, jErr := validateRepoFile(repo, req.Journey)
			if jErr != nil {
				return nil, jErr
			}
			args = append(args, "--journey", jPath)
		}
		if strings.TrimSpace(req.ApdexT) != "" {
			d, err := validateDuration(req.ApdexT)
			if err != nil {
				return nil, err
			}
			args = append(args, "--apdex-t", d)
		}
		if strings.TrimSpace(req.Soak) != "" {
			d, err := validateDuration(req.Soak)
			if err != nil {
				return nil, err
			}
			args = append(args, "--soak", d)
		}
		if req.Concurrency != nil {
			if *req.Concurrency < 1 || *req.Concurrency > 64 {
				return nil, errors.New("Concurrency must be between 1 and 64.")
			}
			args = append(args, "--concurrency", strconv.Itoa(*req.Concurrency))
		}
		if req.Rate != nil {
			if *req.Rate < 0 || *req.Rate > 10000 {
				return nil, errors.New("Rate limit must be between 0 and 10000 RPS.")
			}
			args = append(args, "--rate", strconv.FormatFloat(*req.Rate, 'f', -1, 64))
		}
		return append(args, repo), nil
	}
	return nil, fmt.Errorf("unsupported capability %q", capability)
}

func applyLocalTelemetryDefaults(req RunRequest, st localtelemetry.Status) RunRequest {
	if !st.Running {
		return req
	}
	if strings.TrimSpace(req.Prometheus) == "" {
		req.Prometheus = st.PrometheusURL
	}
	if strings.TrimSpace(req.Tempo) == "" {
		req.Tempo = st.TempoURL
	}
	if strings.TrimSpace(req.Loki) == "" {
		req.Loki = st.LokiURL
	}
	return req
}

var routeParamPattern = regexp.MustCompile(`(<[^>]+>|\{[^}]+\}|:[a-zA-Z_][a-zA-Z0-9_]*)`)

func probeDiscoveredEndpoints(ctx context.Context, rawBaseURL string, routes []analyzer.Route) []string {
	parsed, err := url.Parse(rawBaseURL)
	if err != nil || parsed.Scheme == "" || parsed.Host == "" {
		return nil
	}
	origin := parsed.Scheme + "://" + parsed.Host
	seen := map[string]bool{}
	var targets []string
	for _, rt := range routes {
		method := strings.ToUpper(strings.TrimSpace(rt.Method))
		if method != "" && method != "GET" {
			continue
		}
		concrete := routeParamPattern.ReplaceAllString(strings.TrimSpace(rt.Path), "1")
		if concrete == "" {
			concrete = "/"
		}
		if !strings.HasPrefix(concrete, "/") {
			concrete = "/" + concrete
		}
		if strings.Contains(concrete, "/analytics/summary") {
			concrete += "?mode=nplus1"
		}
		if !seen[concrete] {
			seen[concrete] = true
			targets = append(targets, concrete)
		}
	}
	if len(targets) == 0 {
		targets = []string{"/"}
	}
	client := &http.Client{Timeout: 3 * time.Second}
	probed := make([]string, 0, len(targets))
	for _, pathStr := range targets {
		fullURL := origin + pathStr
		for i := 0; i < 3; i++ {
			req, reqErr := http.NewRequestWithContext(ctx, http.MethodGet, fullURL, nil)
			if reqErr != nil {
				break
			}
			resp, doErr := client.Do(req)
			if doErr == nil {
				_ = resp.Body.Close()
			}
		}
		probed = append(probed, "GET "+pathStr)
	}
	return probed
}

func appendTelemetry(args []string, req RunRequest, includeTempoLoki bool) ([]string, error) {
	if strings.TrimSpace(req.Prometheus) != "" {
		u, err := validateHTTPURL(req.Prometheus)
		if err != nil {
			return nil, err
		}
		args = append(args, "--prometheus", u)
	}
	if includeTempoLoki {
		if strings.TrimSpace(req.Tempo) != "" {
			u, err := validateHTTPURL(req.Tempo)
			if err != nil {
				return nil, err
			}
			args = append(args, "--tempo", u)
		}
		if strings.TrimSpace(req.Loki) != "" {
			u, err := validateHTTPURL(req.Loki)
			if err != nil {
				return nil, err
			}
			args = append(args, "--loki", u)
		}
	}
	return args, nil
}

func validateService(raw string) (string, error) {
	trimmed := strings.TrimSpace(raw)
	if !servicePattern.MatchString(trimmed) {
		return "", errors.New("Invalid service name.")
	}
	return trimmed, nil
}

func validateRepoFile(repo, raw string) (string, error) {
	trimmed := strings.TrimSpace(raw)
	if trimmed == "" || filepath.IsAbs(trimmed) {
		return "", errors.New("Journey file must be a relative path inside the target repository.")
	}
	absRepo, err := filepath.Abs(repo)
	if err != nil {
		return "", err
	}
	joined := filepath.Clean(filepath.Join(absRepo, trimmed))
	rel, err := filepath.Rel(absRepo, joined)
	if err != nil || rel == ".." || strings.HasPrefix(rel, ".."+string(filepath.Separator)) {
		return "", errors.New("Journey file path escapes target repository.")
	}
	info, err := os.Stat(joined)
	if err != nil || info.IsDir() {
		return "", fmt.Errorf("Journey file %q not found in repository.", trimmed)
	}
	return joined, nil
}

func validateDuration(raw string) (string, error) {
	trimmed := strings.TrimSpace(raw)
	if !windowPattern.MatchString(trimmed) {
		return "", errors.New("Invalid duration format.")
	}
	return trimmed, nil
}

func validateHTTPURL(raw string) (string, error) {
	trimmed := strings.TrimSpace(raw)
	parsed, err := url.Parse(trimmed)
	if err != nil || parsed.Host == "" || (parsed.Scheme != "http" && parsed.Scheme != "https") {
		return "", errors.New("Invalid URL: only http and https are allowed.")
	}
	return strings.TrimRight(parsed.String(), "/"), nil
}

func isAllowed(v string, list []string) bool {
	for _, item := range list {
		if item == v {
			return true
		}
	}
	return false
}

func extractJSON(raw string) json.RawMessage {
	trimmed := strings.TrimSpace(raw)
	if trimmed == "" {
		return nil
	}
	var js map[string]any
	if json.Unmarshal([]byte(trimmed), &js) == nil {
		return json.RawMessage(trimmed)
	}
	return nil
}

func writeJSON(w http.ResponseWriter, status int, payload any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.Header().Set("Cache-Control", "no-store")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(payload)
}

func writeJSONError(w http.ResponseWriter, status int, msg string) {
	writeJSON(w, status, map[string]string{"error": msg})
}

func openBrowser(urlStr string) {
	var cmd *exec.Cmd
	switch runtime.GOOS {
	case "windows":
		cmd = exec.Command("cmd", "/c", "start", "", urlStr)
	case "darwin":
		cmd = exec.Command("open", urlStr)
	default:
		cmd = exec.Command("xdg-open", urlStr)
	}
	_ = cmd.Start()
}

var _ embed.FS
