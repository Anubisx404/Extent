import { applyCapabilityResult } from '$lib/domain/hydrate';
import { SPECIMEN_DASHBOARD } from '$lib/domain/specimen';
import type { DashboardData, ExtentCommandResult, ExtentStatus } from '$lib/domain/types';

export interface WorkspaceApiPayload {
	repoPath?: string;
	serviceName?: string;
	scan?: Record<string, unknown> | null;
	cardinality?: Record<string, unknown> | null;
	collectorYaml?: string;
	extentStatus?: ExtentStatus;
}

export function buildLiveWorkspaceBase(repoName: string): DashboardData {
	const base = JSON.parse(JSON.stringify(SPECIMEN_DASHBOARD)) as DashboardData;
	base.dataOrigin = 'live-workspace';
	base.serviceName = repoName || 'extent';
	base.cpuMeasured = false;
	base.poolMeasured = false;
	base.latencyMeasured = false;
	base.httpP95Ms = 0;
	base.dbP95Ms = 0;
	base.containerCpu = 0;
	base.hostCpu = 0;
	base.exitCodeLabel = '0 (ready)';
	base.healthStatus = 'READY';
	base.warningHead =
		'No live report run yet. Use Run Extent on Methods (09) to collect telemetry or run a local benchmark.';
	base.slowestPath = '/ (not collected)';
	base.summary =
		'Live workspace connected to Extent CLI. Run extent report (LGTM or --local) to populate latency, traces, and CPU metrics.';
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
	return base;
}

export function hydrateWorkspaceResponse(payload: WorkspaceApiPayload): {
	workspace: DashboardData;
	extentStatus: ExtentStatus;
} {
	let ws = buildLiveWorkspaceBase(payload.serviceName || 'extent');
	const now = new Date().toISOString();

	if (payload.scan) {
		const scanCmd: ExtentCommandResult = {
			ok: true,
			capability: 'scan',
			command: 'extent scan --json',
			exitCode: 0,
			durationMs: 0,
			schema: 'extent.scan/v1',
			data: payload.scan,
			stdout: '',
			stderr: '',
			executedAt: now
		};
		ws = applyCapabilityResult(ws, scanCmd);
	}

	if (payload.cardinality) {
		const cardCmd: ExtentCommandResult = {
			ok: true,
			capability: 'cardinality',
			command: 'extent cardinality --json',
			exitCode: 0,
			durationMs: 0,
			schema: 'extent.cardinality/v1',
			data: payload.cardinality,
			stdout: '',
			stderr: '',
			executedAt: now
		};
		ws = applyCapabilityResult(ws, cardCmd);
	}

	if (payload.collectorYaml && payload.collectorYaml.trim()) {
		ws.architecture.collectorYaml = payload.collectorYaml;
	}

	const extentStatus: ExtentStatus = payload.extentStatus ?? {
		available: false,
		binaryPath: '',
		repoPath: payload.repoPath ?? '',
		version: '',
		commit: '',
		go: '',
		os: '',
		arch: '',
		capabilities: [],
		mutatingCapabilities: []
	};

	return { workspace: ws, extentStatus };
}
