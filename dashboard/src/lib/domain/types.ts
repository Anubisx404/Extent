export type SourceStatus = 'measured' | 'missing' | 'unavailable' | 'not collected';

export type TabId =
	| 'overview'
	| 'measurements'
	| 'traces'
	| 'findings'
	| 'logs'
	| 'soak'
	| 'comparison'
	| 'audit'
	| 'methods'
	| 'architecture';

export type OverlayId =
	| 'warning'
	| 'span_dossier'
	| 'daemon_collector'
	| 'daemon_prom'
	| 'daemon_loki';

export type CommandId = 'verify' | 'smoke' | 'report' | 'score';

export interface TabMeta {
	id: TabId;
	index: string;
	label: string;
	href: string;
	shortcut: string;
	source?: SourceStatus;
}

export interface SpanItem {
	name: string;
	kind: 'root' | 'db' | 'other';
	spanKind: string;
	durationMs: number;
	traceId: string;
	spanId: string;
	context: string;
	clickable?: boolean;
}

export interface TraceExample {
	traceId: string;
	rootOperation: string;
	durationMs: number;
}

export interface FixItem {
	title: string;
	evidence: string;
	suggestion: string;
}

export interface TallyItem {
	label: string;
	count: number | null;
	status: SourceStatus;
}

export interface MetricRow {
	metric: string;
	status: SourceStatus;
	valueUnit: string;
	scope: string;
	source: string;
}

export interface MetricEvidenceRow {
	name: string;
	valueUnit: string;
	labels: string;
}

export interface RouteLatencyRow {
	route: string;
	throughput: string;
	p95Latency: string;
	diagnosticTrace: string;
	status: SourceStatus;
}

export interface PercentileKpi {
	label: string;
	value: string;
	delta: string;
}

export interface DbFindingRow {
	system: string;
	statement: string;
	repeats: number;
	total: string;
	traceId: string;
}

export interface HttpFindingRow {
	destination: string;
	duration: string;
	traceId: string;
}

export interface SoakStatusRow {
	code: string;
	count: number;
	share: string;
}

export interface ComparisonDeltaRow {
	measurement: string;
	before: string;
	after: string;
	change: string;
	ratio: number;
}

export interface CardinalityLabel {
	key: string;
	shortName: string;
	distinctCount: number;
	cardinalityLabel: string;
	storageType: string;
	verdict: SourceStatus;
	isMetadata?: boolean;
}

export interface ConformanceDimension {
	title: string;
	percent: number;
	subtitle: string;
}

export interface ProvenanceQueryRow {
	source: string;
	status: SourceStatus;
	window: string;
	query: string;
	retrieved: string;
}

export interface ReportFlagRow {
	flag: string;
	defaultValue: string;
	meaning: string;
}

export interface CommandPreset {
	id: CommandId;
	label: string;
	tag: string;
	lines: string[];
}

export interface WorkflowPhase {
	phase: string;
	title: string;
	commands: { name: string; role: string; isCurrent?: boolean }[];
}

export interface ArchitectureLayer {
	name: string;
	weight: number;
	twoColumns?: boolean;
	packages: { name: string; role: string; isCurrent?: boolean }[];
}

export interface DesignGoalRow {
	goal: string;
	description: string;
}

export interface DaemonInventoryRow {
	daemon: string;
	image: string;
	ports: string;
	memory: string;
	status: SourceStatus;
}

export interface DossierRow {
	label: string;
	value: string;
}

export interface DossierContent {
	id: OverlayId;
	eyebrow: string;
	title: string;
	rows: DossierRow[];
	note?: string;
}

export interface CpuFrame {
	id: string;
	containerPct: number;
	hostPct: number;
}

export interface PoolFrame {
	id: string;
	active: number;
	idle: number;
	waiting: number;
}

export interface RulerFrame {
	id: string;
	httpMs: number;
	dbMs: number;
}

export type ExtentCapabilityId =
	| 'version'
	| 'scan'
	| 'analyze'
	| 'plan'
	| 'cardinality'
	| 'verify'
	| 'doctor'
	| 'score'
	| 'stack-status'
	| 'report'
	| 'report-browser'
	| 'baseline'
	| 'smoke'
	| 'instrument-dry-run'
	| 'apply'
	| 'apply-undo'
	| 'deps'
	| 'stack-up'
	| 'stack-down'
	| 'instrument-apply'
	| 'instrument-undo';

export interface NetworkEdgeData {
	status: SourceStatus | string;
	source: string;
	protocol?: string;
	samples: number;
	dnsLookupMs: number;
	tcpConnectMs: number;
	tlsHandshakeMs: number;
	ttfbMs: number;
	edgeCacheHitRatio: number;
	edgeCacheHeadersObserved: boolean;
	packetLossRatio: number;
	jitterMs: number;
}

export interface FrontendVitalsData {
	status: SourceStatus | string;
	source: string;
	url?: string;
	ttfbMs: number;
	fcpMs: number;
	lcpMs: number;
	inpMs: number;
	cls: number;
	tbtMs: number;
	hydrationMs: number;
	hydrationSource?: string;
	longTaskCount: number;
	budgets: Record<string, string>;
}

export interface ApdexData {
	score: number;
	thresholdMs: number;
	satisfied: number;
	tolerating: number;
	frustrated: number;
	total: number;
	rating: string;
}

export interface LayerMetricsData {
	infrastructure?: {
		status: string;
		cpuUtilizationPct?: number;
		cpuStealPct?: number;
		loadAvg1m?: number;
		containerCpuCores?: number;
		containerCpuUtilPct?: number;
		ioWaitPct?: number;
		diskIops?: number;
	};
	networkEdge?: NetworkEdgeData;
	databaseStorage?: {
		status: string;
		queryP95Ms?: number;
		queryP99Ms?: number;
		planTimeMs?: number;
		execTimeMs?: number;
		bufferHitRatio?: number;
		lockWaits?: number;
		poolUtilizationPct?: number;
		objectStorageMbs?: number;
		dbShare?: number;
		nPlusOneFindingsCount?: number;
	};
	cacheMessaging?: {
		status: string;
		cacheHitRatio?: number;
		evictionRateSec?: number;
		queueDepth?: number;
		jobDurationP95Ms?: number;
	};
	applicationRuntime?: {
		status: string;
		gcPauseP95Ms?: number;
		eventLoopLagMs?: number;
		heapUsedBytes?: number;
		workerPoolUtilPct?: number;
		goroutines?: number;
	};
	apiEndpoint?: {
		status: string;
		rps?: number;
		errorRatePct?: number;
		p50Ms?: number;
		p95Ms?: number;
		p99Ms?: number;
		serializationMs?: number;
		grpcP95Ms?: number;
		graphqlP95Ms?: number;
		webSocketMsgRate?: number;
	};
	frontend?: FrontendVitalsData;
	endToEnd?: {
		status: string;
		journeyName?: string;
		journeyDurationMs?: number;
		apdex?: ApdexData;
	};
}

export interface ExtentStatus {
	available: boolean;
	binaryPath: string;
	repoPath: string;
	version: string;
	commit: string;
	go: string;
	os: string;
	arch: string;
	capabilities: ExtentCapabilityId[];
	mutatingCapabilities: ExtentCapabilityId[];
}

export interface ExtentCommandResult {
	ok: boolean;
	capability: ExtentCapabilityId;
	command: string;
	exitCode: number;
	durationMs: number;
	schema: string | null;
	data: Record<string, unknown> | null;
	stdout: string;
	stderr: string;
	executedAt: string;
}

export interface SignalStatusMap {
	prometheus: SourceStatus;
	tempo: SourceStatus;
	loki: SourceStatus;
}

export interface ProjectMeta {
	root: string;
	runtimes: string[];
	frameworks: string[];
	entrypoints: string[];
	plannedFiles: number;
}

export interface VerifyCheckItem {
	name: string;
	ok: boolean;
	detail: string;
}

export interface CardinalityFinding {
	file: string;
	label: string;
	reason: string;
}

export interface DashboardData {
	dataOrigin: 'live-workspace' | 'live-cli' | 'report-file' | 'specimen';
	cpuMeasured: boolean;
	poolMeasured: boolean;
	latencyMeasured: boolean;
	signalStatus: SignalStatusMap;
	projectMeta: ProjectMeta;
	verifyChecks: VerifyCheckItem[];
	serviceName: string;
	window: string;
	retrievedAt: string;
	exitCodeLabel: string;
	healthStatus: string;
	telemetryScore: number;
	telemetryGrade: string;
	signalIngress: string;
	warningHead: string;
	slowestPath: string;
	httpP95Ms: number;
	dbP95Ms: number;
	summary: string;
	containerCpu: number;
	hostCpu: number;
	pool: {
		active: number;
		idle: number;
		waiting: number;
		http429: number;
		queueLag: number;
		memGrowth: string;
	};
	tabs: TabMeta[];
	tallies: TallyItem[];
	fixes: FixItem[];
	measurements: MetricRow[];
	metricEvidence: MetricEvidenceRow[];
	percentiles: PercentileKpi[];
	routeLatencies: RouteLatencyRow[];
	traceId: string;
	spans: SpanItem[];
	traceExamples: TraceExample[];
	dbFindings: DbFindingRow[];
	httpFindings: HttpFindingRow[];
	rerunCommand: string;
	soak: {
		duration: string;
		concurrency: number;
		requests: number;
		throughput: string;
		classCounts: { label: string; count: number; kind: 'accent' | 'hatch' | 'ink' }[];
		statusCodes: SoakStatusRow[];
		baselineNote: string;
	};
	comparison: {
		summary: string;
		loadSummary: string;
		deltas: ComparisonDeltaRow[];
	};
	audit: {
		indexedLabelsCount: number;
		headroomPct: string;
		threshold: number;
		cardinalityScore: number;
		findings: CardinalityFinding[];
		labels: CardinalityLabel[];
		dimensions: ConformanceDimension[];
	};
	methods: {
		queries: ProvenanceQueryRow[];
		commands: CommandPreset[];
		flags: ReportFlagRow[];
	};
	architecture: {
		phases: WorkflowPhase[];
		layers: ArchitectureLayer[];
		goals: DesignGoalRow[];
		daemons: DaemonInventoryRow[];
		collectorYaml: string;
	};
	overlays: Record<OverlayId, DossierContent>;
	layers?: LayerMetricsData;
}
