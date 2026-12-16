package instrumenter

import (
	"fmt"
	"os"
	"path"
	"path/filepath"
	"sort"
	"strconv"
	"strings"

	"github.com/Anubisx404/Extent/internal/fileops"
	"golang.org/x/mod/semver"
)

var nodeDependencyPins = pins.Node.Dependencies
var nodeDatabasePins = pins.Node.Database

var nodeDependencies = []string{
	"@opentelemetry/api",
	"@opentelemetry/sdk-node",
	"@opentelemetry/auto-instrumentations-node",
	"@opentelemetry/exporter-trace-otlp-http",
	"@opentelemetry/exporter-metrics-otlp-http",
	"@opentelemetry/exporter-logs-otlp-http",
	"@opentelemetry/sdk-logs",
	"@opentelemetry/sdk-metrics",
	"@opentelemetry/resources",
}

var nodeESMDependencyPins = pins.Node.ESM

var nodeESMDependencies = []string{"@opentelemetry/instrumentation"}

var nodeEntrypoints = []string{"server.js", "index.js", "src/server.js", "src/index.js", "server.mjs", "index.mjs", "src/server.mjs", "src/index.mjs", "server.ts", "index.ts", "src/server.ts", "src/index.ts", "src/main.ts", "instrumentation.ts", "instrumentation.js"}

const nodeESMLoaderFlag = "--import ./extent.instrumentation.mjs"

var nodeDatabaseInstrumentation = map[string][]string{
	"pg":       {"@opentelemetry/instrumentation-pg"},
	"mysql":    {"@opentelemetry/instrumentation-mysql"},
	"mysql2":   {"@opentelemetry/instrumentation-mysql2"},
	"mongodb":  {"@opentelemetry/instrumentation-mongodb"},
	"mongoose": {"@opentelemetry/instrumentation-mongodb"},
	"redis":    {"@opentelemetry/instrumentation-redis"},
	"ioredis":  {"@opentelemetry/instrumentation-ioredis"},
}

func nodePlan(root string, opts Options) ([]fileops.Step, error) {
	path := filepath.Join(root, "package.json")
	data, e := os.ReadFile(path)
	if e != nil {
		return nil, e
	}
	pkg, e := parseJSONObject(data)
	if e != nil {
		return nil, e
	}
	ep, e := selectEntrypoint(root, opts, nodeEntrypoints)
	if e != nil {
		return nil, e
	}
	esm := isESMTarget(pkg, ep)
	if isSvelteSPAOnly(pkg, ep) {
		steps := []fileops.Step{}
		if old, e := os.ReadFile(filepath.Join(root, "extent.webvitals.js")); e != nil || string(old) != nodeWebVitalsSnippet {
			a := fileops.Create
			if e == nil {
				a = fileops.Update
			}
			steps = append(steps, fileops.Step{Path: "extent.webvitals.js", Action: a, Data: []byte(nodeWebVitalsSnippet), Mode: 0644})
		}
		return steps, nil
	}
	if err := validateNodePins(pkg, esm); err != nil {
		return nil, err
	}
	pkgChanged := addNodeDependenciesPinned(pkg, esm)

	var source []byte
	sourceInstrumented := false
	if ep != "" {
		source, _ = os.ReadFile(filepath.Join(root, ep))
		sourceInstrumented = strings.Contains(string(source), marker)
	}
	loadedByFlag := false
	if esm && ep != "" && !sourceInstrumented {
		rewritten, handled := rewriteNodeStartScript(pkg, ep)
		pkgChanged = pkgChanged || rewritten
		loadedByFlag = handled
	}

	steps := []fileops.Step{}
	if pkgChanged {
		out, e := marshalPackageJSON(pkg, data)
		if e != nil {
			return nil, e
		}
		steps = append(steps, fileops.Step{Path: "package.json", Action: fileops.Update, Data: out, Mode: 0644})
	}
	var name, boot, inj string
	if esm {
		name = "extent.instrumentation.mjs"
		boot = nodeESMBootstrap
		inj = fmt.Sprintf(`import %q; // extent:otel`, relBootstrapImport(ep, "extent.instrumentation.mjs"))
	} else if strings.HasSuffix(ep, ".ts") {
		name = "extent.instrumentation.js"
		boot = nodeCJSBootstrap
		inj = fmt.Sprintf(`import %q; // extent:otel`, relBootstrapImport(ep, "extent.instrumentation"))
	} else {
		name = "extent.instrumentation.js"
		boot = nodeCJSBootstrap
		inj = fmt.Sprintf(`require(%q); // extent:otel`, relBootstrapImport(ep, "extent.instrumentation"))
	}
	if old, e := os.ReadFile(filepath.Join(root, name)); e != nil || string(old) != boot {
		a := fileops.Create
		if e == nil {
			a = fileops.Update
		}
		steps = append(steps, fileops.Step{Path: name, Action: a, Data: []byte(boot), Mode: 0644})
	}
	if ep != "" && !sourceInstrumented && !loadedByFlag {
		steps = append(steps, fileops.Step{Path: ep, Action: fileops.Update, Data: injectNodePreamble(source, inj), Mode: 0644})
	}
	if esm && ep != "" {
		esmEnv := "NODE_OPTIONS=--import ./extent.instrumentation.mjs\n"
		if old, e := os.ReadFile(filepath.Join(root, "extent.esm.env")); e != nil || string(old) != esmEnv {
			a := fileops.Create
			if e == nil {
				a = fileops.Update
			}
			steps = append(steps, fileops.Step{Path: "extent.esm.env", Action: a, Data: []byte(esmEnv), Mode: 0644})
		}
	}
	if hasFrontendDep(pkg) {
		if old, e := os.ReadFile(filepath.Join(root, "extent.webvitals.js")); e != nil || string(old) != nodeWebVitalsSnippet {
			a := fileops.Create
			if e == nil {
				a = fileops.Update
			}
			steps = append(steps, fileops.Step{Path: "extent.webvitals.js", Action: a, Data: []byte(nodeWebVitalsSnippet), Mode: 0644})
		}
	}
	return steps, nil
}

func isSvelteSPAOnly(pkg *jsonObject, ep string) bool {
	if pkg == nil || ep != "" {
		return false
	}
	for _, section := range []string{"dependencies", "devDependencies"} {
		m := pkg.object(section)
		if m == nil {
			continue
		}
		_, hasSvelte := m.get("svelte")
		_, hasKit := m.get("@sveltejs/kit")
		if hasSvelte || hasKit {
			return true
		}
	}
	return false
}

func hasFrontendDep(pkg *jsonObject) bool {
	if pkg == nil {
		return false
	}
	for _, section := range []string{"dependencies", "devDependencies"} {
		m := pkg.object(section)
		if m == nil {
			continue
		}
		for _, dep := range []string{"svelte", "@sveltejs/kit", "next", "react"} {
			if _, exists := m.get(dep); exists {
				return true
			}
		}
	}
	return false
}

func relBootstrapImport(ep, target string) string {
	dir := filepath.Dir(filepath.FromSlash(ep))
	if dir == "." || dir == "" {
		return "./" + target
	}
	rel, err := filepath.Rel(dir, ".")
	if err != nil {
		return "./" + target
	}
	cleaned := path.Clean(filepath.ToSlash(rel))
	if cleaned == "." || cleaned == "" {
		return "./" + target
	}
	return cleaned + "/" + target
}

func isESMTarget(pkg *jsonObject, ep string) bool {
	typ, _ := pkg.get("type")
	if s, ok := typ.(string); ok && s == "module" {
		return true
	}
	return strings.HasSuffix(ep, ".mjs")
}

func rewriteNodeStartScript(pkg *jsonObject, ep string) (changed bool, handled bool) {
	scripts := pkg.object("scripts")
	if scripts == nil {
		return false, false
	}
	value, _ := scripts.get("start")
	start, ok := value.(string)
	if !ok {
		return false, false
	}
	if strings.Contains(start, nodeESMLoaderFlag) {
		return false, true
	}
	fields := strings.Fields(start)
	if len(fields) < 2 || fields[0] != "node" || strings.HasPrefix(fields[1], "-") {
		return false, false
	}
	if filepath.ToSlash(filepath.Clean(fields[1])) != ep {
		return false, false
	}
	idx := strings.Index(start, "node")
	updated := start[:idx] + "node " + nodeESMLoaderFlag + start[idx+len("node"):]
	scripts.set("start", updated)
	return true, true
}

func injectNodePreamble(source []byte, injection string) []byte {
	text := string(source)
	if strings.HasPrefix(text, "#!") {
		if newline := strings.IndexByte(text, '\n'); newline >= 0 {
			return []byte(text[:newline+1] + injection + "\n" + text[newline+1:])
		}
		return []byte(text + "\n" + injection + "\n")
	}
	return []byte(injection + "\n" + text)
}

func addNodeDependenciesPinned(pkg *jsonObject, esm bool) bool {
	changed := false
	deps := pkg.object("dependencies")
	if deps == nil {
		deps = newJSONObject()
		pkg.set("dependencies", deps)
	}
	devDeps := pkg.object("devDependencies")
	required := nodeDependencies
	if esm {
		required = append(append([]string{}, nodeDependencies...), nodeESMDependencies...)
	}
	for _, d := range required {
		if _, exists := dependencyConstraint(deps, devDeps, d); !exists {
			deps.set(d, nodePinFor(d))
			changed = true
		}
	}
	apps := make([]string, 0, len(nodeDatabaseInstrumentation))
	for app := range nodeDatabaseInstrumentation {
		apps = append(apps, app)
	}
	sort.Strings(apps)
	for _, app := range apps {
		if _, ok := dependencyConstraint(deps, devDeps, app); ok {
			for _, d := range nodeDatabaseInstrumentation[app] {
				if _, ok := dependencyConstraint(deps, devDeps, d); !ok {
					deps.set(d, nodeDatabasePins[d])
					changed = true
				}
			}
		}
	}
	return changed
}

func nodePinFor(name string) string {
	if version, ok := nodeDependencyPins[name]; ok {
		return version
	}
	return nodeESMDependencyPins[name]
}

func validateNodePins(pkg *jsonObject, esm bool) error {
	deps := pkg.object("dependencies")
	devDeps := pkg.object("devDependencies")
	pins := make(map[string]string, len(nodeDependencyPins)+len(nodeDatabasePins)+len(nodeESMDependencyPins))
	for name, version := range nodeDependencyPins {
		pins[name] = version
	}
	for name, version := range nodeDatabasePins {
		pins[name] = version
	}
	if esm {
		for name, version := range nodeESMDependencyPins {
			pins[name] = version
		}
	}
	for name, expected := range pins {
		if constraint, ok := dependencyConstraint(deps, devDeps, name); ok && !nodeConstraintAllows(constraint, expected) {
			return fmt.Errorf("incompatible OpenTelemetry dependency %s=%s; expected a constraint containing %s", name, constraint, expected)
		}
	}
	return nil
}

func dependencyConstraint(deps, devDeps *jsonObject, name string) (string, bool) {
	for _, collection := range []*jsonObject{deps, devDeps} {
		if value, ok := collection.get(name); ok {
			constraint, valid := value.(string)
			return constraint, valid
		}
	}
	return "", false
}

func nodeConstraintAllows(constraint, expected string) bool {
	constraint = strings.TrimSpace(constraint)
	want := "v" + strings.TrimPrefix(expected, "v")
	if !semver.IsValid(want) {
		return false
	}
	if constraint == expected || constraint == "v"+expected || constraint == "="+expected {
		return true
	}
	if strings.HasPrefix(constraint, "^") || strings.HasPrefix(constraint, "~") {
		kind := constraint[0]
		lower := "v" + strings.TrimPrefix(strings.TrimSpace(constraint[1:]), "v")
		if !semver.IsValid(lower) || semver.Compare(want, lower) < 0 {
			return false
		}
		wantParts := semverParts(want)
		lowerParts := semverParts(lower)
		if kind == '~' {
			return wantParts[0] == lowerParts[0] && wantParts[1] == lowerParts[1]
		}
		if lowerParts[0] > 0 {
			return wantParts[0] == lowerParts[0]
		}
		if lowerParts[1] > 0 {
			return wantParts[0] == 0 && wantParts[1] == lowerParts[1]
		}
		return wantParts == lowerParts
	}
	return false
}

func semverParts(version string) [3]int {
	core := strings.TrimPrefix(version, "v")
	if cutoff := strings.IndexAny(core, "-+"); cutoff >= 0 {
		core = core[:cutoff]
	}
	fields := strings.Split(core, ".")
	parts := [3]int{}
	for i := 0; i < len(fields) && i < len(parts); i++ {
		parts[i], _ = strconv.Atoi(fields[i])
	}
	return parts
}

const nodeCJSBootstrap = `// Generated by Extent. Keep this file imported before application code.
const { NodeSDK } = require("@opentelemetry/sdk-node");
const { BatchLogRecordProcessor } = require("@opentelemetry/sdk-logs");
const { logs } = require("@opentelemetry/api-logs");
const { PeriodicExportingMetricReader } = require("@opentelemetry/sdk-metrics");
const { resourceFromAttributes } = require("@opentelemetry/resources");
const { getNodeAutoInstrumentations } = require("@opentelemetry/auto-instrumentations-node");
const { OTLPTraceExporter } = require("@opentelemetry/exporter-trace-otlp-http");
const { OTLPMetricExporter } = require("@opentelemetry/exporter-metrics-otlp-http");
const { OTLPLogExporter } = require("@opentelemetry/exporter-logs-otlp-http");
const { IncomingMessage } = require("node:http");

const resource = resourceFromAttributes({
  "service.name": process.env.OTEL_SERVICE_NAME || "service",
  "service.namespace": process.env.OTEL_SERVICE_NAMESPACE || "default",
  "deployment.environment.name": process.env.OTEL_DEPLOYMENT_ENVIRONMENT || "development",
});
const configuredMetricInterval = Number(process.env.OTEL_METRIC_EXPORT_INTERVAL || 5000);
const metricExportIntervalMillis = Number.isFinite(configuredMetricInterval) && configuredMetricInterval >= 1000
  ? configuredMetricInterval
  : 5000;

const sdk = new NodeSDK({
  resource,
  traceExporter: new OTLPTraceExporter(),
  metricReaders: [new PeriodicExportingMetricReader({ exporter: new OTLPMetricExporter(), exportIntervalMillis: metricExportIntervalMillis })],
  logRecordProcessors: [new BatchLogRecordProcessor({ exporter: new OTLPLogExporter() })],
  instrumentations: [getNodeAutoInstrumentations({
    "@opentelemetry/instrumentation-pg": {
      enhancedDatabaseReporting: true,
      requireParentSpan: true,
    },
    "@opentelemetry/instrumentation-mysql": { enhancedDatabaseReporting: true },
    "@opentelemetry/instrumentation-mongodb": { enhancedDatabaseReporting: true },
    "@opentelemetry/instrumentation-redis": { requireParentSpan: true },
    "@opentelemetry/instrumentation-http": {
      requestHook: (_span, request) => {
        // Log incoming server requests only; outgoing client requests are skipped.
        if (!(request instanceof IncomingMessage)) return;
        logs.getLogger("extent.http").emit({
          body: "HTTP request",
          attributes: { "http.request.header.x_request_id": request.headers?.["x-request-id"] || "" },
        });
      },
      headersToSpanAttributes: {
        client: { requestHeaders: ["x-request-id"], responseHeaders: ["x-request-id"] },
        server: { requestHeaders: ["x-request-id"], responseHeaders: ["x-request-id"] },
      },
    },
  })],
});

let stopping = false;
async function shutdown(signal) {
  if (stopping) return;
  stopping = true;
  try {
    await sdk.shutdown();
  } catch (error) {
    console.error("extent: OpenTelemetry shutdown failed", error);
    process.exitCode = 1;
  }
  if (signal) process.exit();
}

process.once("SIGTERM", () => void shutdown("SIGTERM"));
process.once("SIGINT", () => void shutdown("SIGINT"));
sdk.start();

try {
  const { metrics } = require("@opentelemetry/api");
  const { monitorEventLoopDelay } = require("node:perf_hooks");
  const elHistogram = monitorEventLoopDelay({ resolution: 20 });
  elHistogram.enable();
  const runtimeMeter = metrics.getMeter("extent.runtime");
  const rssGauge = runtimeMeter.createObservableGauge("process_resident_memory_bytes");
  const heapGauge = runtimeMeter.createObservableGauge("runtime_heap_used_bytes");
  const elGauge = runtimeMeter.createObservableGauge("nodejs_eventloop_lag_ms");
  runtimeMeter.addBatchObservableCallback((result) => {
    const mem = process.memoryUsage();
    result.observe(rssGauge, mem.rss);
    result.observe(heapGauge, mem.heapUsed);
    result.observe(elGauge, elHistogram.percentile(95) / 1e6);
    elHistogram.reset();
  }, [rssGauge, heapGauge, elGauge]);
} catch {}

module.exports = { sdk, shutdown };
`

const nodeESMBootstrap = `// Generated by Extent. Keep this file imported before application code.
// Run the application with: node --import ./extent.instrumentation.mjs <entrypoint>
import { register } from "node:module";
register("@opentelemetry/instrumentation/hook.mjs", import.meta.url);

import { NodeSDK } from "@opentelemetry/sdk-node";
import { IncomingMessage } from "node:http";
import { BatchLogRecordProcessor } from "@opentelemetry/sdk-logs";
import { logs } from "@opentelemetry/api-logs";
import { PeriodicExportingMetricReader } from "@opentelemetry/sdk-metrics";
import { resourceFromAttributes } from "@opentelemetry/resources";
import { getNodeAutoInstrumentations } from "@opentelemetry/auto-instrumentations-node";
import { OTLPTraceExporter } from "@opentelemetry/exporter-trace-otlp-http";
import { OTLPMetricExporter } from "@opentelemetry/exporter-metrics-otlp-http";
import { OTLPLogExporter } from "@opentelemetry/exporter-logs-otlp-http";

const resource = resourceFromAttributes({
  "service.name": process.env.OTEL_SERVICE_NAME || "service",
  "service.namespace": process.env.OTEL_SERVICE_NAMESPACE || "default",
  "deployment.environment.name": process.env.OTEL_DEPLOYMENT_ENVIRONMENT || "development",
});
const configuredMetricInterval = Number(process.env.OTEL_METRIC_EXPORT_INTERVAL || 5000);
const metricExportIntervalMillis = Number.isFinite(configuredMetricInterval) && configuredMetricInterval >= 1000
  ? configuredMetricInterval
  : 5000;

const sdk = new NodeSDK({
  resource,
  traceExporter: new OTLPTraceExporter(),
  metricReaders: [new PeriodicExportingMetricReader({ exporter: new OTLPMetricExporter(), exportIntervalMillis: metricExportIntervalMillis })],
  logRecordProcessors: [new BatchLogRecordProcessor({ exporter: new OTLPLogExporter() })],
  instrumentations: [getNodeAutoInstrumentations({
    "@opentelemetry/instrumentation-pg": {
      enhancedDatabaseReporting: true,
      requireParentSpan: true,
    },
    "@opentelemetry/instrumentation-mysql": { enhancedDatabaseReporting: true },
    "@opentelemetry/instrumentation-mongodb": { enhancedDatabaseReporting: true },
    "@opentelemetry/instrumentation-redis": { requireParentSpan: true },
    "@opentelemetry/instrumentation-http": {
      requestHook: (_span, request) => {
        // Log incoming server requests only; outgoing client requests are skipped.
        if (!(request instanceof IncomingMessage)) return;
        logs.getLogger("extent.http").emit({
          body: "HTTP request",
          attributes: { "http.request.header.x_request_id": request.headers?.["x-request-id"] || "" },
        });
      },
      headersToSpanAttributes: {
        client: { requestHeaders: ["x-request-id"], responseHeaders: ["x-request-id"] },
        server: { requestHeaders: ["x-request-id"], responseHeaders: ["x-request-id"] },
      },
    },
  })],
});

let stopping = false;
async function shutdown(signal) {
  if (stopping) return;
  stopping = true;
  try {
    await sdk.shutdown();
  } catch (error) {
    console.error("extent: OpenTelemetry shutdown failed", error);
    process.exitCode = 1;
  }
  if (signal) process.exit();
}

process.once("SIGTERM", () => void shutdown("SIGTERM"));
process.once("SIGINT", () => void shutdown("SIGINT"));
sdk.start();

import { metrics as _esmMetrics } from "@opentelemetry/api";
import { monitorEventLoopDelay as _esmMonitorLoop } from "node:perf_hooks";
try {
  const _elHist = _esmMonitorLoop({ resolution: 20 });
  _elHist.enable();
  const _runtimeMeter = _esmMetrics.getMeter("extent.runtime");
  const _rssGauge = _runtimeMeter.createObservableGauge("process_resident_memory_bytes");
  const _heapGauge = _runtimeMeter.createObservableGauge("runtime_heap_used_bytes");
  const _elGauge = _runtimeMeter.createObservableGauge("nodejs_eventloop_lag_ms");
  _runtimeMeter.addBatchObservableCallback((result) => {
    const mem = process.memoryUsage();
    result.observe(_rssGauge, mem.rss);
    result.observe(_heapGauge, mem.heapUsed);
    result.observe(_elGauge, _elHist.percentile(95) / 1e6);
    _elHist.reset();
  }, [_rssGauge, _heapGauge, _elGauge]);
} catch {}

export { sdk, shutdown };
`

const nodeWebVitalsSnippet = `export function initExtentWebVitals(endpoint = "/api/telemetry/webvitals") {
  if (typeof window === "undefined" || typeof PerformanceObserver === "undefined") return;
  const state = { ttfbMs: 0, fcpMs: 0, lcpMs: 0, inpMs: 0, cls: 0, tbtMs: 0, hydrationMs: 0 };
  const nav = performance.getEntriesByType("navigation")[0];
  if (nav) state.ttfbMs = Math.max(0, nav.responseStart - nav.startTime);
  const obs = (type, cb, opts = {}) => {
    try {
      const po = new PerformanceObserver((list) => list.getEntries().forEach(cb));
      po.observe({ type, buffered: true, ...opts });
    } catch {}
  };
  obs("paint", (e) => { if (e.name === "first-contentful-paint") state.fcpMs = e.startTime; });
  obs("largest-contentful-paint", (e) => { state.lcpMs = e.startTime; });
  obs("layout-shift", (e) => { if (!e.hadRecentInput) state.cls += e.value; });
  obs("longtask", (e) => { if (e.duration > 50) state.tbtMs += e.duration - 50; });
  obs("event", (e) => { if (e.duration > state.inpMs) state.inpMs = e.duration; }, { durationThreshold: 16 });
  const flush = () => {
    const mark = performance.getEntriesByName("__extent_hydration_end")[0];
    if (mark) state.hydrationMs = mark.startTime;
    navigator.sendBeacon?.(endpoint, JSON.stringify({ url: location.pathname, ...state }));
  };
  addEventListener("visibilitychange", () => { if (document.visibilityState === "hidden") flush(); });
  addEventListener("pagehide", flush);
}
`
