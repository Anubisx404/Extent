# Changelog

All notable changes to Extent are documented in this file.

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
