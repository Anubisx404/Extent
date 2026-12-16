import { applyCapabilityResult } from '$lib/domain/hydrate';
import { SPECIMEN_DASHBOARD } from '$lib/domain/specimen';
import type {
	DashboardData,
	ExtentCommandResult,
	ExtentStatus,
	LocalTelemetryStatus
} from '$lib/domain/types';

export interface WorkspaceApiPayload {
	repoPath?: string;
	serviceName?: string;
	scan?: Record<string, unknown> | null;
	cardinality?: Record<string, unknown> | null;
	collectorYaml?: string;
	extentStatus?: ExtentStatus;
	localTelemetry?: LocalTelemetryStatus;
}

export function buildLiveWorkspaceBase(repoName: string): DashboardData {
	const base = JSON.parse(JSON.stringify(SPECIMEN_DASHBOARD)) as DashboardData;
	const service = repoName || 'extent';
	base.dataOrigin = 'live-workspace';
	base.serviceName = service;
	base.cpuMeasured = false;
	base.hostCpuMeasured = false;
	base.containerCpuMeasured = false;
	base.poolMeasured = false;
	base.latencyMeasured = false;
	base.soakMeasured = false;
	base.comparisonMeasured = false;
	base.httpP95Ms = 0;
	base.dbP95Ms = 0;
	base.containerCpu = 0;
	base.hostCpu = 0;
	base.retrievedAt = 'not collected';
	base.window = 'not collected';
	base.signalIngress = 'not collected';
	base.traceId = '';
	base.telemetryScore = 0;
	base.telemetryGrade = 'Not collected';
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
	base.pool = {
		active: 0,
		idle: 0,
		waiting: 0,
		http429: 0,
		queueLag: 0,
		memGrowth: '—'
	};
	base.tabs = base.tabs.map((t) => (t.source ? { ...t, source: 'not collected' } : t));
	base.measurements = [];
	base.metricEvidence = [];
	base.percentiles = [
		{ label: 'P50 LATENCY', value: '—', delta: 'not collected' },
		{ label: 'P95 LATENCY', value: '—', delta: 'not collected' },
		{ label: 'P99 LATENCY', value: '—', delta: 'not collected' },
		{ label: 'ERROR RATE', value: '—', delta: 'not collected' }
	];
	base.routeLatencies = [];
	base.routes = [];
	base.discoveredRoutes = [];
	base.logs = [];
	base.logAnomalies = [];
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
	base.soak = {
		duration: '—',
		concurrency: 0,
		requests: 0,
		throughput: '—',
		classCounts: [],
		statusCodes: [],
		baselineNote: 'Not collected. Run extent smoke or extent report --local from Methods (09).'
	};
	base.comparison = {
		summary: 'Not collected. Run extent report --compare baseline to compare against a saved baseline snapshot.',
		loadSummary: 'Not collected.',
		deltas: []
	};
	base.audit = {
		indexedLabelsCount: null,
		headroomPct: null,
		threshold: 10000,
		cardinalityScore: 0,
		cardinalityMeasured: false,
		scoreMeasured: false,
		scoreComplete: false,
		scoreCoverage: 0,
		scoreSummary: 'Not collected. Run extent score with Prometheus running to evaluate telemetry quality.',
		findings: [],
		labels: [],
		dimensions: []
	};
	base.methods.queries = [];
	base.rerunCommand =
		`extent report\n  --service ${service}\n  --last 30m\n  --tempo http://localhost:3200\n  --loki http://localhost:3100\n  --format html`;
	base.architecture.daemons = base.architecture.daemons.map((d) => ({
		...d,
		memory: 'not inspected',
		status: 'not collected'
	}));
	base.architecture.collectorYaml = 'Not present in this workspace (no-docker profile or not generated yet).';
	base.layers = undefined;
	return base;
}

export function hydrateWorkspaceResponse(payload: WorkspaceApiPayload): {
	workspace: DashboardData;
	extentStatus: ExtentStatus;
	localTelemetry: LocalTelemetryStatus | null;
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

	return { workspace: ws, extentStatus, localTelemetry: payload.localTelemetry ?? null };
}
