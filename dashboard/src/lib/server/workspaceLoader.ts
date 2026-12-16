import { existsSync } from 'node:fs';
import { readFile } from 'node:fs/promises';
import path from 'node:path';
import { applyCapabilityResult } from '$lib/domain/hydrate';
import type { DashboardData } from '$lib/domain/types';
import { resolveExtentRepo, runExtentCapability } from './extentCli';
import { loadDashboardData } from './reportRepository';
import { SPECIMEN_DASHBOARD } from './specimen';

export interface WorkspaceLoadOptions {
	reportPath?: string;
	binOverride?: string;
	repoOverride?: string;
}

export async function loadInitialWorkspace(opts: WorkspaceLoadOptions = {}): Promise<DashboardData> {
	const trimmedReport = opts.reportPath?.trim();
	if (trimmedReport) {
		const loaded = await loadDashboardData(trimmedReport);
		if (loaded.dataOrigin === 'report-file') {
			return loaded;
		}
	}

	const repo = resolveExtentRepo(opts.repoOverride);
	const repoName = path.basename(repo) || 'extent';

	let base = structuredClone(SPECIMEN_DASHBOARD);
	base.dataOrigin = 'live-workspace';
	base.serviceName = repoName;
	base.cpuMeasured = false;
	base.poolMeasured = false;
	base.latencyMeasured = false;
	base.httpP95Ms = 0;
	base.dbP95Ms = 0;
	base.containerCpu = 0;
	base.hostCpu = 0;
	base.exitCodeLabel = '0 (ready)';
	base.healthStatus = 'READY';
	base.warningHead = 'No live report run yet. Use Run Extent on Methods (09) to collect telemetry or run a local benchmark.';
	base.slowestPath = '/ (not collected)';
	base.summary = 'Live workspace connected to Extent CLI. Run extent report (LGTM or --local) to populate latency, traces, and CPU metrics.';
	base.signalStatus = {
		prometheus: 'not collected',
		tempo: 'not collected',
		loki: 'not collected'
	};
	base.measurements = [];
	base.metricEvidence = [];
	base.routeLatencies = [];
	base.spans = [];
	base.traceExamples = [];
	base.dbFindings = [];
	base.httpFindings = [];
	base.fixes = [];
	base.tallies = [
		{ label: 'Traces', count: null, status: 'not collected' },
		{ label: 'Spans', count: null, status: 'not collected' },
		{ label: 'Metric samples', count: null, status: 'not collected' },
		{ label: 'Log events', count: null, status: 'not collected' },
		{ label: 'DB findings', count: null, status: 'not collected' }
	];
	base.architecture.daemons = base.architecture.daemons.map((d) => ({
		...d,
		memory: 'not inspected',
		status: 'not collected'
	}));

	const [scanRes, cardRes] = await Promise.all([
		runExtentCapability('scan', { binOverride: opts.binOverride, repoOverride: repo }),
		runExtentCapability('cardinality', { binOverride: opts.binOverride, repoOverride: repo })
	]);

	if (scanRes.data) {
		base = applyCapabilityResult(base, scanRes);
	}
	if (cardRes.data) {
		base = applyCapabilityResult(base, cardRes);
	}

	const collectorPath = path.join(repo, 'otel-collector.yml');
	if (existsSync(collectorPath)) {
		try {
			base.architecture.collectorYaml = await readFile(collectorPath, 'utf-8');
		} catch {
			base.architecture.collectorYaml = SPECIMEN_DASHBOARD.architecture.collectorYaml;
		}
	}

	return base;
}
