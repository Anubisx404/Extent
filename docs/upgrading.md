# Upgrading to v1.2.0

This guide covers upgrading an existing v1.0.x or v1.1.x installation to v1.2.0.

## 1. Install the new binary

Install v1.2.0 via release archive or `go install`, then confirm the version and launch the embedded control plane:

```sh
extent version
extent dashboard /path/to/repo
```

## 2. Regenerate the stack configuration

v1.2.0 adds modern OTel semantic convention fallbacks in Prometheus alerts and Grafana datasources, and aligns `deployment.environment=development` in `.env.observability`. Regenerate files in each repository that uses Extent:

```sh
extent apply --force /path/to/repo
```

Review the result with `git diff` before committing it.

## 3. Node ESM & Go Gin/Fiber projects

- **Node ESM (`"type": "module"`):** Re-run `extent instrument --mode bootstrap --apply /path/to/repo` to emit `extent.esm.env`.
- **Go Gin / Fiber:** Re-run `extent instrument --mode bootstrap --apply /path/to/repo` to generate `internal/observability/{gin,fiber}.go` and inject router middleware.

## 4. Undo still works

Both `extent apply --undo` and `extent instrument --undo` work cleanly, and support `--force` if generated files were edited locally.
