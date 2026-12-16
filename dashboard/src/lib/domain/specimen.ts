import type { DashboardData } from '$lib/domain/types';

export const TRACE_ID = '4bf92f3577b34da6a3ce929d0e0e4736';

export const SPECIMEN_DASHBOARD: DashboardData = {
	dataOrigin: 'specimen',
	cpuMeasured: true,
	hostCpuMeasured: true,
	containerCpuMeasured: true,
	poolMeasured: true,
	latencyMeasured: true,
	soakMeasured: true,
	comparisonMeasured: true,
	signalStatus: {
		prometheus: 'measured',
		tempo: 'measured',
		loki: 'unavailable'
	},
	projectMeta: {
		root: 'specimen/checkout',
		runtimes: ['go'],
		frameworks: ['nethttp'],
		entrypoints: ['cmd/checkout/main.go'],
		plannedFiles: 11
	},
	verifyChecks: [],
	serviceName: 'checkout',
	window: 'last 30m',
	retrievedAt: '2026-10-17 18:30Z',
	exitCodeLabel: '5 (warnings)',
	healthStatus: 'YELLOW',
	telemetryScore: 94,
	telemetryGrade: 'Grade A',
	signalIngress: '4,812 sig/s',
	warningHead: 'loki evidence query failed — localhost:3100: connection refused',
	slowestPath: '/api/orders/{id}',
	httpP95Ms: 412.6,
	dbP95Ms: 287.0,
	summary:
		'Slowest path is /api/orders/{id}; no dominant DB or CPU bottleneck is obvious from the current Prometheus signals.',
	containerCpu: 0.34,
	hostCpu: 0.61,
	pool: {
		active: 10,
		idle: 0,
		waiting: 3,
		http429: 0,
		queueLag: 0,
		memGrowth: '0 B/s'
	},
	tabs: [
		{ id: 'overview', index: '01', label: 'Overview', href: '/', shortcut: '1' },
		{ id: 'measurements', index: '02', label: 'Measurements', href: '/measurements', shortcut: '2', source: 'measured' },
		{ id: 'traces', index: '03', label: 'Traces', href: '/traces', shortcut: '3', source: 'measured' },
		{ id: 'findings', index: '04', label: 'Findings', href: '/findings', shortcut: '4', source: 'measured' },
		{ id: 'logs', index: '05', label: 'Logs', href: '/logs', shortcut: '5', source: 'unavailable' },
		{ id: 'soak', index: '06', label: 'Soak', href: '/soak', shortcut: '6', source: 'measured' },
		{ id: 'comparison', index: '07', label: 'Before vs after', href: '/comparison', shortcut: '7' },
		{ id: 'audit', index: '08', label: 'Audit & Score', href: '/audit', shortcut: '8', source: 'measured' },
		{ id: 'methods', index: '09', label: 'Methods', href: '/methods', shortcut: '9' },
		{ id: 'architecture', index: '10', label: 'Architecture', href: '/architecture', shortcut: '0' }
	],
	tallies: [
		{ label: 'Traces', count: 3, status: 'measured' },
		{ label: 'Spans', count: 6, status: 'measured' },
		{ label: 'Metric samples', count: 2, status: 'measured' },
		{ label: 'Log events', count: null, status: 'unavailable' },
		{ label: 'Anomalies', count: null, status: 'unavailable' },
		{ label: 'DB findings', count: 1, status: 'measured' },
		{ label: 'External HTTP', count: 1, status: 'measured' },
		{ label: 'Queue findings', count: 0, status: 'measured' }
	],
	fixes: [
		{
			title: 'Possible N+1 query pattern',
			evidence: 'The same normalized database statement pattern repeated many times in request traces.',
			suggestion: 'Replace per-row queries with a single WHERE id IN (...) lookup or preloaded relation.'
		},
		{
			title: 'Database connection pool exhaustion',
			evidence: '3 requests/clients waiting for available database connections.',
			suggestion: 'Increase database pool max connections, optimize connection lease durations, or add read replicas.'
		}
	],
	measurements: [
		{ metric: 'HTTP p95 latency', status: 'measured', valueUnit: '412.600 milliseconds', scope: 'target', source: 'prometheus' },
		{ metric: 'DB p95 latency', status: 'measured', valueUnit: '0.287 seconds', scope: 'target', source: 'prometheus' },
		{ metric: 'Container CPU pressure', status: 'measured', valueUnit: '34%', scope: 'global', source: 'prometheus' },
		{ metric: 'Host CPU pressure', status: 'measured', valueUnit: '61%', scope: 'global', source: 'prometheus' }
	],
	metricEvidence: [
		{ name: 'http_server_duration_milliseconds', valueUnit: '412.600 ms', labels: 'http_route=/api/orders/{id}, service_name=checkout' },
		{ name: 'http_server_duration_milliseconds', valueUnit: '128.000 ms', labels: 'http_route=/api/orders, service_name=checkout' }
	],
	percentiles: [
		{ label: 'P50 LATENCY', value: '14.2 ms', delta: '-5.3% vs baseline' },
		{ label: 'P95 LATENCY', value: '412.6 ms', delta: '+30.4% vs baseline' },
		{ label: 'P99 LATENCY', value: '684.0 ms', delta: '+18.2% vs baseline' },
		{ label: 'ERROR RATE', value: '0.02%', delta: 'nominal (<0.1%)' }
	],
	routeLatencies: [
		{ route: 'GET /api/orders/{id}', throughput: '142 rps', p95Latency: '412.6 ms', diagnosticTrace: 'SELECT order_items (45% span)', status: 'measured' },
		{ route: 'GET /api/orders', throughput: '310 rps', p95Latency: '128.0 ms', diagnosticTrace: 'SELECT orders (index scan)', status: 'measured' },
		{ route: 'GET /api/v1/inventory', throughput: '850 rps', p95Latency: '12.1 ms', diagnosticTrace: 'redis.cache_hit', status: 'measured' },
		{ route: 'GET /health', throughput: '24 rps', p95Latency: '3.0 ms', diagnosticTrace: 'health_check', status: 'measured' }
	],
	routes: [
		{ route: '/api/orders/{id}', method: 'GET', p50Ms: 38.0, p95Ms: 412.6, p99Ms: 684.0, dbP95Ms: 287.0, rps: 142, requests: 4200, source: 'prometheus', status: 'measured' },
		{ route: '/api/orders', method: 'GET', p50Ms: 18.0, p95Ms: 128.0, p99Ms: 210.0, dbP95Ms: 41.0, rps: 310, requests: 9300, source: 'prometheus', status: 'measured' },
		{ route: '/api/v1/inventory', method: 'GET', p50Ms: 4.2, p95Ms: 12.1, p99Ms: 22.4, dbP95Ms: 0, rps: 850, requests: 25500, source: 'prometheus', status: 'measured' },
		{ route: '/health', method: 'GET', p50Ms: 1.1, p95Ms: 3.0, p99Ms: 5.2, dbP95Ms: 0, rps: 24, requests: 720, source: 'prometheus', status: 'measured' }
	],
	discoveredRoutes: [
		{ method: 'GET', path: '/api/orders/{id}', file: 'handlers/orders.go' },
		{ method: 'GET', path: '/api/orders', file: 'handlers/orders.go' },
		{ method: 'GET', path: '/api/v1/inventory', file: 'handlers/inventory.go' },
		{ method: 'GET', path: '/health', file: 'handlers/health.go' }
	],
	logs: [],
	logAnomalies: [],
	traceId: TRACE_ID,
	spans: [
		{ name: 'GET /api/orders/{id}', kind: 'root', spanKind: 'server', durationMs: 412.6, traceId: TRACE_ID, spanId: '00f067aa0ba902b7', context: 'GET /api/orders/{id} · 200' },
		{ name: 'SELECT order_items', kind: 'db', spanKind: 'client', durationMs: 186.4, traceId: TRACE_ID, spanId: '1b2c3d4e5f607182', context: 'postgresql', clickable: true },
		{ name: 'POST payments.internal', kind: 'other', spanKind: 'client', durationMs: 94.2, traceId: TRACE_ID, spanId: '2c3d4e5f60718293', context: 'payments.internal' },
		{ name: 'SELECT orders', kind: 'db', spanKind: 'client', durationMs: 41.0, traceId: TRACE_ID, spanId: '3d4e5f60718293a4', context: 'postgresql' },
		{ name: 'render order json', kind: 'other', spanKind: 'internal', durationMs: 12.3, traceId: TRACE_ID, spanId: '4e5f60718293a4b5', context: '—' },
		{ name: 'GET /api/orders', kind: 'root', spanKind: 'server', durationMs: 128.0, traceId: 'a1c3e5f7091b2d4f6a8c0e2f4b6d8f01', spanId: '5f60718293a4b5c6', context: '—' }
	],
	traceExamples: [
		{ traceId: '4bf92f3577b34da6a3ce929d…', rootOperation: 'GET /api/orders/{id}', durationMs: 412.6 },
		{ traceId: 'a1c3e5f7091b2d4f6a8c0e…', rootOperation: 'GET /api/orders', durationMs: 128.0 },
		{ traceId: '0f9e8d7c6b5a493827160…', rootOperation: 'GET /health', durationMs: 3.0 }
	],
	dbFindings: [
		{ system: 'postgresql', statement: 'SELECT * FROM order_items WHERE order_id = ?', repeats: 12, total: '186.4 ms', traceId: TRACE_ID.slice(0, 16) + '…' }
	],
	httpFindings: [
		{ destination: 'payments.internal:8443', duration: '94.2 ms', traceId: TRACE_ID.slice(0, 16) + '…' }
	],
	rerunCommand:
		'extent report\n  --service checkout\n  --last 30m\n  --tempo http://localhost:3200\n  --loki http://localhost:3100\n  --format html',
	soak: {
		duration: '2m0s',
		concurrency: 8,
		requests: 9600,
		failedRequests: 0,
		errorRatePct: 1.88,
		throughput: '80.0 rps',
		latency: {
			minMs: 2.1,
			meanMs: 42.6,
			p50Ms: 14.2,
			p95Ms: 412.6,
			p99Ms: 684.0,
			maxMs: 912.4
		},
		classCounts: [
			{ label: '2xx', count: 9420, kind: 'accent' },
			{ label: '4xx', count: 120, kind: 'hatch' },
			{ label: '5xx', count: 60, kind: 'ink' }
		],
		statusCodes: [
			{ code: '200', count: 9420, share: '98.1%' },
			{ code: '429', count: 120, share: '1.2%' },
			{ code: '500', count: 60, share: '0.6%' }
		],
		baselineNote: 'Baseline Comparison: Throughput fell from 92.4 to 80.0 rps at the same concurrency.'
	},
	comparison: {
		summary: 'HTTP p95 rose 96.1 ms against the baseline.',
		loadSummary: 'Throughput fell from 92.4 to 80.0 rps at the same concurrency.',
		deltas: [
			{ measurement: 'containerCPU', before: '29%', after: '34%', change: '+5 pts', ratio: 0.172 },
			{ measurement: 'dbP95', before: '0.201 s', after: '0.287 s', change: '+0.086 s', ratio: 0.428 },
			{ measurement: 'hostCPU', before: '58%', after: '61%', change: '+3 pts', ratio: 0.052 },
			{ measurement: 'httpP95', before: '316.5 ms', after: '412.6 ms', change: '+96.1 ms', ratio: 0.304 }
		]
	},
	audit: {
		indexedLabelsCount: 14,
		headroomPct: '99.86%',
		threshold: 10000,
		cardinalityScore: 100,
		cardinalityMeasured: true,
		scoreMeasured: true,
		scoreComplete: true,
		scoreCoverage: 1,
		scoreSummary: '4/4 conformance dimensions verified.',
		findings: [],
		labels: [
			{ key: 'service.name', shortName: 'service', distinctCount: 5, cardinalityLabel: '5 distinct values', storageType: 'Indexed Label', verdict: 'measured' },
			{ key: 'deployment.environment', shortName: 'env', distinctCount: 2, cardinalityLabel: '2 distinct values', storageType: 'Indexed Label', verdict: 'measured' },
			{ key: 'http.request.method', shortName: 'method', distinctCount: 4, cardinalityLabel: '4 distinct values', storageType: 'Indexed Label', verdict: 'measured' },
			{ key: 'http.response.status_code', shortName: 'status', distinctCount: 6, cardinalityLabel: '6 distinct values', storageType: 'Indexed Label', verdict: 'measured' },
			{ key: 'enduser.id', shortName: 'user_id', distinctCount: 0, cardinalityLabel: 'Unbounded (UUID)', storageType: 'Structured Metadata', verdict: 'measured', isMetadata: true }
		],
		dimensions: [
			{ title: 'W3C TraceContext Propagation', percent: 98, subtitle: 'traceparent & tracestate preserved across HTTP/DB' },
			{ title: 'OpenTelemetry v1.34 Semantic Compliance', percent: 92, subtitle: 'http.*, db.system, db.statement conventions' },
			{ title: 'Loki Label Cardinality Safety (<10k)', percent: 95, subtitle: 'All dynamic IDs excluded from index labels' },
			{ title: 'Collector Ingestion Buffer Headroom', percent: 91, subtitle: '42 MB / 512 MB limit (memory_limiter active)' }
		]
	},
	methods: {
		queries: [
			{ source: 'tempo', status: 'measured', window: '30m', query: 'service trace search', retrieved: '2026-10-17T18:30:00Z' },
			{ source: 'loki', status: 'unavailable', window: '30m', query: 'service logs and error/warning anomalies', retrieved: '2026-10-17T18:30:00Z' },
			{ source: 'prometheus', status: 'measured', window: '30m', query: 'service HTTP p95 latency', retrieved: '2026-10-17T18:30:00Z' },
			{ source: 'prometheus', status: 'measured', window: '30m', query: 'service saturation queries', retrieved: '2026-10-17T18:30:00Z' }
		],
		commands: [
			{
				id: 'verify',
				label: 'extent verify --strict',
				tag: '[EXEC]',
				lines: [
					'$ extent verify --strict',
					'[OK] extent.yaml contract v1.0 valid',
					'[OK] OTLP gRPC (:4317) -> ACTIVE (4,812 sig/s)',
					'[OK] Prometheus (:9090) -> 4/4 measured',
					'[WARN] Loki (:3100) -> connection refused (exit 5)'
				]
			},
			{
				id: 'smoke',
				label: 'extent smoke --synthetic-traffic',
				tag: '[EXEC]',
				lines: [
					'$ extent smoke --synthetic-traffic --concurrency 8',
					'Sent 9,600 requests in 2m0s (80.0 rps)',
					'HTTP 200: 9,420 (98.1%)  429: 120 (1.2%)  500: 60',
					'Tempo correlated 3 traces / 6 spans',
					'Baseline delta: throughput 92.4 -> 80.0 rps'
				]
			},
			{
				id: 'report',
				label: 'extent report --diff-baseline',
				tag: '[EXEC]',
				lines: [
					'$ extent report --service checkout --last 30m --diff-baseline',
					'Slowest path: /api/orders/{id} (412.6 ms, +96.1 ms)',
					'DB p95: 287.0 ms (+0.086 s vs baseline)',
					'Bottleneck: SELECT order_items (12x repeats, 186.4 ms)',
					'Report written: extent-report.html (exit 5)'
				]
			},
			{
				id: 'score',
				label: 'extent score --strict',
				tag: '[EXEC]',
				lines: [
					'$ extent score --strict',
					'Telemetry quality score: 94 / 100 (GRADE A)',
					'W3C TraceContext: 98%  |  OTel v1.34 Semantic: 92%',
					'Loki cardinality: 14 indexed labels (<10,000 SAFE)',
					'Buffer headroom: 91% (42 MB / 512 MB limit)'
				]
			}
		],
		flags: [
			{ flag: '--service', defaultValue: '—', meaning: 'target service.name for scoped evidence' },
			{ flag: '--last', defaultValue: '30m', meaning: 'lookback window label for report output' },
			{ flag: '--prometheus', defaultValue: 'http://localhost:9090', meaning: 'Prometheus base URL' },
			{ flag: '--tempo', defaultValue: '—', meaning: 'Tempo base URL for trace evidence' },
			{ flag: '--loki', defaultValue: '—', meaning: 'Loki base URL for log evidence' },
			{ flag: '--format', defaultValue: 'text', meaning: 'report format: text, markdown, html, json' },
			{ flag: '--compare', defaultValue: '—', meaning: 'compare against a baseline file or the word baseline' },
			{ flag: '--include-data', defaultValue: 'false', meaning: 'include raw gathered app data appendix' },
			{ flag: '--json', defaultValue: 'false', meaning: 'print JSON output' },
			{ flag: '--soak', defaultValue: '0', meaning: 'sustained soak duration (requires --url)' },
			{ flag: '--url', defaultValue: '—', meaning: 'target application URL for soak testing' },
			{ flag: '--concurrency', defaultValue: '1', meaning: 'concurrent synthetic request workers for soak testing' },
			{ flag: '--rate', defaultValue: 'unset', meaning: 'requests per second for soak testing; 0 means unlimited. Unset defaults to 50 with --soak, unlimited otherwise' }
		]
	},
	architecture: {
		phases: [
			{
				phase: 'PHASE 1',
				title: 'Discovery & planning',
				commands: [
					{ name: 'extent scan', role: 'Runtime and framework detection' },
					{ name: 'extent analyze', role: 'AST, routes, DB, queues' },
					{ name: 'extent plan', role: 'Rollout strategy and profiles' }
				]
			},
			{
				phase: 'PHASE 2',
				title: 'Provisioning & instrumentation',
				commands: [
					{ name: 'extent apply', role: 'extent.yaml and LGTM configs' },
					{ name: 'extent instrument', role: 'OTel bootstrap injection' },
					{ name: 'extent deps', role: 'SDK dependency sync' }
				]
			},
			{
				phase: 'PHASE 3',
				title: 'Stack & verification',
				commands: [
					{ name: 'extent stack up', role: 'Docker Compose LGTM stack' },
					{ name: 'extent verify / doctor', role: 'Config and endpoint checks' },
					{ name: 'extent smoke', role: 'Synthetic traffic and correlation' }
				]
			},
			{
				phase: 'PHASE 4',
				title: 'Analysis & quality',
				commands: [
					{ name: 'extent cardinality', role: 'Loki label risk score' },
					{ name: 'extent score', role: 'Telemetry quality rating' },
					{ name: 'extent report / baseline', role: 'Prometheus bottlenecks and diff · THIS REPORT', isCurrent: true }
				]
			}
		],
		layers: [
			{
				name: 'CLI',
				weight: 1,
				packages: [
					{ name: 'cmd/extent', role: 'entrypoint and command handlers' },
					{ name: 'recipes/', role: 'framework recipe metadata' }
				]
			},
			{
				name: 'Analysis & contract',
				weight: 1.25,
				packages: [
					{ name: 'internal/scanner', role: 'runtimes, frameworks' },
					{ name: 'internal/analyzer', role: 'deep repo analysis' },
					{ name: 'internal/planner', role: 'proposed changes' },
					{ name: 'internal/contract', role: 'observability contract' },
					{ name: 'internal/config', role: 'extent.yaml' }
				]
			},
			{
				name: 'Instrumentation & GitOps',
				weight: 1.35,
				packages: [
					{ name: 'internal/instrumenter', role: 'bootstrap injection' },
					{ name: 'internal/deps', role: 'dependency installs' },
					{ name: 'internal/codemods', role: 'experimental AST patches' },
					{ name: 'internal/gitops', role: 'branches and git' }
				]
			},
			{
				name: 'Stack provisioning',
				weight: 1.25,
				packages: [
					{ name: 'internal/templates', role: 'Compose, Collector, LGTM files' },
					{ name: 'internal/stack', role: 'up, down, status, readiness' }
				]
			},
			{
				name: 'Verification & evidence',
				weight: 2.4,
				twoColumns: true,
				packages: [
					{ name: 'verifier', role: 'verify, doctor' },
					{ name: 'smoke', role: 'traffic correlation' },
					{ name: 'evidence', role: 'Tempo, Loki, Prometheus clients' },
					{ name: 'reporter', role: 'bottleneck report synthesis', isCurrent: true },
					{ name: 'recommendations', role: 'remediation' },
					{ name: 'baseline', role: 'before/after' },
					{ name: 'cardinality', role: 'label safety' },
					{ name: 'scorer', role: 'quality score' }
				]
			}
		],
		goals: [
			{ goal: 'Structural integrity', description: 'Bounded OpenTelemetry bootstrap and local LGTM configuration with pinned dependencies.' },
			{ goal: 'Cross-domain sync', description: 'Transactional changes, ownership checks, exact backups, idempotent apply, conflict-safe undo.' },
			{ goal: 'Source changes', description: 'Syntax-aware Go edits; constrained Node and Python bootstrap edits; deep codemods experimental.' },
			{ goal: 'Operational safety', description: 'Built-in cardinality checks and telemetry quality scoring (extent score).' },
			{ goal: 'Feedback loop', description: 'Smoke checks correlate synthetic traffic with Prometheus, Tempo and Loki.' }
		],
		daemons: [
			{ daemon: 'otel-collector', image: 'otel/opentelemetry-collector-contrib:0.114.0', ports: '4317, 4318', memory: '42 / 512 MB', status: 'measured' },
			{ daemon: 'prometheus', image: 'prom/prometheus:v2.54.0', ports: '9090', memory: '128 / 1024 MB', status: 'measured' },
			{ daemon: 'tempo', image: 'grafana/tempo:2.6.0', ports: '3200, 4317', memory: '110 / 512 MB', status: 'measured' },
			{ daemon: 'loki', image: 'grafana/loki:3.1.0', ports: '3100', memory: 'unreachable', status: 'unavailable' },
			{ daemon: 'grafana', image: 'grafana/grafana:11.2.0', ports: '3000', memory: '64 / 256 MB', status: 'measured' }
		],
		collectorYaml: [
			'receivers:',
			'  otlp: { protocols: { grpc: 0.0.0.0:4317, http: 0.0.0.0:4318 } }',
			'processors:',
			'  memory_limiter: { check_interval: 1s, limit_percentage: 80 }',
			'  batch: { timeout: 1s, send_batch_size: 1024 }',
			'exporters:',
			'  prometheus: { endpoint: 0.0.0.0:8889 }',
			'  otlp/tempo: { endpoint: tempo:4317 }',
			'  loki:       { endpoint: http://loki:3100/loki/api/v1/push }',
			'service.pipelines: traces -> tempo | metrics -> prometheus | logs -> loki'
		].join('\n')
	},
	overlays: {
		warning: {
			id: 'warning',
			eyebrow: 'EXIT CODE 5 · WARNING',
			title: 'Loki evidence query failed',
			rows: [
				{ label: 'TARGET ENDPOINT', value: 'http://localhost:3100/loki/api/v1/query_range' },
				{ label: 'ERROR', value: 'dial tcp 127.0.0.1:3100: connect: connection refused' },
				{ label: 'IMPACT', value: 'Log levels and anomaly counts are marked UNAVAILABLE (not zero).' },
				{ label: 'RECOVERY', value: 'extent stack up && extent report --service checkout --loki http://localhost:3100' }
			]
		},
		span_dossier: {
			id: 'span_dossier',
			eyebrow: 'SPAN AUDIT · BOTTLENECK (45% OF TRACE)',
			title: 'SELECT order_items',
			rows: [
				{ label: 'TRACEPARENT', value: '00-4bf92f3577b34da6a3ce929d0e0e4736-1b2c3d4e5f607182-01' },
				{ label: 'SERVICE / KIND', value: 'checkout  ·  CLIENT (postgresql)' },
				{ label: 'DURATION / REPEATS', value: '186.4 ms total  ·  12x normalized repeats' },
				{ label: 'DB.STATEMENT', value: 'SELECT * FROM order_items WHERE order_id = ?' }
			],
			note: 'Remediation: replace per-row queries with WHERE order_id IN (...) or a preloaded join.'
		},
		daemon_collector: {
			id: 'daemon_collector',
			eyebrow: 'DAEMON DOSSIER · MEASURED',
			title: 'OpenTelemetry Collector (v0.114.0)',
			rows: [
				{ label: 'ENDPOINTS', value: ':4317 (OTLP gRPC)  ·  :4318 (OTLP HTTP)  ·  :8889 (Prom)' },
				{ label: 'INGESTION RATE', value: '4,812 signals/sec  ·  0 dropped spans' },
				{ label: 'MEMORY HEADROOM', value: '42 MB / 512 MB limit (8.2% buffer utilization)' },
				{ label: 'PIPELINES', value: 'traces -> tempo  |  metrics -> prometheus  |  logs -> loki' }
			],
			note: 'Configured via extent apply with memory_limiter and batch processors.'
		},
		daemon_prom: {
			id: 'daemon_prom',
			eyebrow: 'DAEMON DOSSIERS · MEASURED',
			title: 'Prometheus (:9090) & Tempo (:3200)',
			rows: [
				{ label: 'PROMETHEUS v2.54.0', value: '15s scrape  ·  4,812 active series  ·  4/4 measurements' },
				{ label: 'TEMPO v2.6.0', value: 'Parquet storage  ·  3 traces / 6 spans returned' },
				{ label: 'SAMPLING POLICY', value: 'Tail-sampled: 100% errors / 5% nominal requests' },
				{ label: 'MEMORY', value: 'Prometheus 128/1024 MB  ·  Tempo 110/512 MB' }
			],
			note: 'Both backends answered cleanly for service=checkout over the 30m window.'
		},
		daemon_loki: {
			id: 'daemon_loki',
			eyebrow: 'DAEMON DOSSIER · UNAVAILABLE',
			title: 'Grafana Loki Log Engine (v3.1.0)',
			rows: [
				{ label: 'ENDPOINT', value: 'http://localhost:3100  ·  connection refused' },
				{ label: 'CARDINALITY AUDIT', value: '14 indexed labels verified safe (<10,000 threshold)' },
				{ label: 'STRUCTURED META', value: 'enduser.id routed outside index labels' },
				{ label: 'RECOVERY', value: 'Run `extent stack up` to start the Loki container.' }
			],
			note: 'Exit code 5 was triggered solely because Loki did not answer the evidence query.'
		}
	}
};
