# Changelog

All notable changes to Extent are documented in this file.

## [v1.2.1] - 2026-12-16

### Features

- **Built-In Docker-Free Local Telemetry Engine (`internal/localtelemetry`):** Embedded pure-Go OTLP/HTTP (`:4318`), Prometheus (`:9090`), Tempo (`:3200`), and Loki (`:3100`) servers with real Windows/Unix host CPU sampling and route- and severity-diverse sampling for local observability without Docker.
- **Dashboard Control Plane & One-Click Run-All (`internal/dashboard`):** Added `/api/extent/telemetry/{status,start,stop}` lifecycle endpoints, `--journey` support, and `POST /api/extent/run-all` to start local telemetry, probe all discovered GET routes, and execute `analyze`, full `report`, `score`, and `cardinality` automatically.
- **Dashboard UI & Per-Route Insights (`dashboard/`):** Added `RouteSwitcher` across Overview and Measurements, `TelemetryStackMatrix` (OpenTelemetry, Loki, Mimir/Prometheus, Tempo, Grafana coverage), `JourneyWaterfall` (Layer 8 steps & Apdex), expanded Soak latency distribution and baseline load summary, full Web Vital descriptions with probed-URL mismatch notices, live per-span OTel dossiers, scrollable CLI output panels, and persistent runner settings.

### Bug fixes

- Fixed `0.0 ms` span durations (`startTimeUnixNano`/`endTimeUnixNano` fallback and `durationNanos`) and incoming HTTP server span classification (`http_server` vs `external_http`, suppressing empty-destination findings) in `internal/evidence`.
- Fixed inflated container CPU percentages in `internal/reporter` by using normalized container CPU ratios and reporting container CPU as unmeasured when no containers are running, plus added per-route latency breakdown (`Report.Routes`).
- Removed static specimen fallbacks in live dashboard mode across Comparison, Audit, Soak, and Methods tabs, and reported unreachable `extent score` backends honestly as `Unavailable` rather than `0/100 GRADE F`.
- Fixed numeric `Rate (RPS)` coercion trimming and added `AbortController` request timeouts in the dashboard runner so `Run All` cannot hang indefinitely.

## [v1.2.0] - 2026-12-16

### Features

- **Interactive Single-Binary Control Plane (`extent dashboard`):** Embedded the 10-tab SvelteKit Svalbard dashboard into the `extent` binary (`internal/dashboard/`) with native `/api/extent/*` endpoints, live workspace scanning, mutating-command confirmation gates, and reactive 8-layer reporting.
- **Full-Stack 8-Layer Performance Model:**
  - **Layer 2 (Network & Edge):** Added `net/http/httptrace` cold-connection probe (`internal/network`) measuring DNS lookup, TCP connect, TLS handshake, TTFB, edge cache hit ratio, packet loss, and jitter (plus Prometheus CDN fallback).
  - **Layer 7 (Browser Core Web Vitals):** Added real headless Chromium CDP `PerformanceObserver` probe (`internal/frontend`) and `report --browser` measuring **TTFB, FCP, LCP, INP, CLS, TBT, and Hydration Time** with budget verdicts (plus Prometheus RUM fallback).
  - **Layer 8 (End-to-End & Apdex):** Added multi-step cookie-jar HTTP journey runner (`internal/journey`), shared `traceparent` waterfall spans, and Apdex scoring (`report --journey`, `--apdex-t`, plus Prometheus histogram Apdex fallback).
  - **Layers 1, 3, 4, 5, 6:** Added service-scoped `containerCPU` with quota/core normalization, trace-backed `DBShare`, SQL literal/UUID/`IN` masking, DB plan/exec/object-storage metrics, Go/Node/Python/.NET runtime metrics, and gRPC/GraphQL/WebSocket/serialization API metrics.
- **Framework & CLI Upgrades:**
  - **Go:** Added `&http.Server{Handler: ...}` wrapping, `GinMiddleware`, and `FiberMiddleware` AST instrumentation.
  - **Python:** Wired both `manage.py` and `wsgi.py`/`asgi.py` for Django, initialized all 6 DB/cache instrumentors, and scanned `pyproject.toml` in `analyze`.
  - **Node / Frontend:** Added `instrumentation.{ts,js}` entrypoints, `extent.esm.env`, `extent.webvitals.js`, and Svelte/SvelteKit SPA-only guard.
  - **CLI Ergonomics:** Added `apply --undo`, `apply --json`, `--force` undo override, `stack down --project-name`, `extent.yaml` `service.name` fallback, and auto-detection for reachable local Loki/Tempo.

### Bug fixes

- Resolved `pnpm`/`yarn` vs `npm` package manager collision in `scanner.go`.
- Added `Microsoft.NET.Sdk.Web`, `efcore`, and `hotchocolate` detection in `scanner.go`.
- Rejected `NaN`/`Inf` Prometheus query results instead of recording them as `"measured"`.
- Removed unit-mismatched `rate()` fallback on HTTP 429 saturation queries.
- Added PID liveness and TTL stale-lock recovery for `.extent/lock`.
- Added modern OTel semantic convention `or` fallbacks to Prometheus alerts and Grafana datasources/dashboards.

## [v1.1.0] - 2026-12-16

### Features

- **No-Docker & Local Benchmark Modes:** Added the `no-docker` profile and `--local` flags for `smoke`, `baseline`, and `report`, including client latency statistics, baseline soak duration, baseline delta comparisons, HTML dashboard reporting, and `--output` file writing.
- **Expanded Runtime & Framework Instrumentation:**
  - **Python:** Added `pyproject.toml` (PEP 621 and Poetry) support, `uv`/`poetry` dependency installation in `extent deps`, and Django detection/instrumentation (`manage.py`, `wsgi.py`, `DjangoInstrumentor`).
  - **Node.js / TypeScript:** Added TypeScript entrypoint support (`server.ts`, `index.ts`, `src/server.ts`, `src/index.ts`, `src/main.ts`) for both CJS and ESM.
  - **Go:** Added `otelhttp` `WrapHandler` wrapping for plain `net/http` (`http.ListenAndServe`), `slog` OTLP log bridge integration, and `net/http` scanner detection.
  - **.NET:** Added clean architecture, modern solutions, Central Package Management (CPM), host lifecycle support, and OTLP logging (`WithLogging` / `AddOtlpExporter`).
- **Observability & Scoring Enhancements:** Added stable OTel HTTP and DB semantic convention fallbacks, live Prometheus label cardinality analysis (`cardinality`), log-trace correlation and service-scoped scoring (`scorer`), and `ErrBodyLimit` for oversized responses.
- **Safety, Sandboxing & Contracts:**
  - Moved dynamic JS route inspection behind an explicit `--dynamic` flag on `analyze`, running in an isolated environment (`ReplaceEnv`) with bounded output and timeout.
  - Added package-based service name detection (`package.json`, `pyproject.toml`, `go.mod`).
  - Added explicit versioning for `extent.yaml` and `.extent/` state manifests, rejecting configs written by newer Extent versions.
  - Added JSON schema validation for CLI `--json` outputs under `schemas/`.
  - Added `debug.ReadBuildInfo()` fallback for `extent version` when installed via `go install`.
- **Stack & Release Hardening:**
  - Rendered generated stack configs from typed structs with golden tests, waited for Loki and Tempo readiness, and generated Grafana credentials in `.env.observability`.
  - Added keyless Cosign `.sigstore.json` signing for `checksums.txt` and GitHub build provenance attestations for release archives.

### Bug fixes

- Authenticated Grafana API checks in `verify` without relying on default credentials.
- Sent the correlation `traceparent` header once in `smoke` and handled Prometheus counter resets.
- Used `go mod tidy` during Go dependency installation so pinned OTel versions are preserved.
- Skipped oversized traces and padded short trace IDs in `evidence`.
- Rejected unsafe step paths and verified per-write rollback in `fileops`.
- Queried git branch existence with `rev-parse --quiet` in `gitops`.
- Normalized golden fixtures to LF across platforms and stabilized CI Go 1.25/1.26 and live LGTM E2E runner execution.

### Upgrade notes

See [docs/upgrading.md](docs/upgrading.md) for v1.0.x upgrade steps, including regenerating stack configuration (`extent apply --force`), re-running Node ESM bootstrap (`--import`), and noting that `analyze` no longer executes target JS code unless `--dynamic` is passed.

## [v1.0.1] - 2026-09-21

- Added soak testing, saturation telemetry, dynamic routing, and enhanced reporting.
- Resolved `gofmt` formatting and Go toolchain pin compatibility for CI/CD.

## [v1.0.0] - 2026-08-26

- Initial release of Extent CLI with repository scanning, LGTM stack generation, OpenTelemetry bootstrap instrumentation, telemetry smoke verification, scoring, and bottleneck reporting.
