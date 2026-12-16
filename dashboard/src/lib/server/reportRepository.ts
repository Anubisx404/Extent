import { readFile } from 'node:fs/promises';
import type { DashboardData, FixItem, SourceStatus, TallyItem } from '$lib/domain/types';
import { SPECIMEN_DASHBOARD } from './specimen';

export interface RawReportFile {
	schema?: string;
	ok?: boolean;
	serviceName?: string;
	summary?: string;
	slowestPath?: string;
	slowestPathLatency?: number;
	dbLatency?: number;
	containerCpu?: number;
	hostCpu?: number;
	warnings?: string[];
	recommendations?: { title?: string; evidence?: string; suggestion?: string }[];
	measurements?: Record<string, { status?: string; scope?: string; source?: string; unit?: string; value?: number }>;
	evidence?: {
		traces?: { traceId?: string; rootTraceName?: string; durationMs?: number }[];
		spans?: { traceId?: string; spanId?: string; name?: string; kind?: string; durationMs?: number; attributes?: Record<string, string> }[];
		dbFindings?: { traceId?: string; system?: string; normalizedStatement?: string; repeatCount?: number; totalDurationMs?: number }[];
		externalHttp?: { traceId?: string; destination?: string; durationMs?: number }[];
		metrics?: { name?: string; unit?: string; value?: number; metric?: Record<string, string> }[];
		saturation?: { dbPoolActive?: number; dbPoolIdle?: number; dbPoolWaiting?: number };
		provenance?: { source?: string; status?: string; window?: string; query?: string; retrievedAt?: string }[];
	};
	soakResult?: {
		totalRequests?: number;
		rps?: number;
		concurrency?: number;
		statusDistribution?: Record<string, number>;
	};
	comparison?: {
		summary?: string;
		loadSummary?: string;
		deltas?: Record<string, { before?: { value?: number; unit?: string }; after?: { value?: number; unit?: string }; change?: number }>;
	};
}

function asStatus(value?: string): SourceStatus {
	if (value === 'measured' || value === 'missing' || value === 'unavailable' || value === 'not collected') {
		return value;
	}
	return 'missing';
}

export function normalizeReportPayload(
	parsed: RawReportFile,
	origin: 'report-file' | 'live-cli' = 'report-file'
): DashboardData {
	const base = structuredClone(SPECIMEN_DASHBOARD);
	base.dataOrigin = origin;

	if (typeof parsed.serviceName === 'string' && parsed.serviceName.length > 0) {
		base.serviceName = parsed.serviceName;
	}
	if (typeof parsed.summary === 'string' && parsed.summary.length > 0) {
		base.summary = parsed.summary;
	}
	if (typeof parsed.slowestPath === 'string' && parsed.slowestPath.length > 0) {
		base.slowestPath = parsed.slowestPath;
	}
	if (typeof parsed.slowestPathLatency === 'number' && Number.isFinite(parsed.slowestPathLatency)) {
		base.httpP95Ms = parsed.slowestPathLatency;
	}
	if (typeof parsed.dbLatency === 'number' && Number.isFinite(parsed.dbLatency)) {
		base.dbP95Ms = parsed.dbLatency > 0 && parsed.dbLatency < 10 ? parsed.dbLatency * 1000 : parsed.dbLatency;
	}
	if (typeof parsed.containerCpu === 'number' && Number.isFinite(parsed.containerCpu)) {
		base.containerCpu = parsed.containerCpu;
	}
	if (typeof parsed.hostCpu === 'number' && Number.isFinite(parsed.hostCpu)) {
		base.hostCpu = parsed.hostCpu;
	}
	if (Array.isArray(parsed.warnings) && parsed.warnings.length > 0) {
		base.warningHead = parsed.warnings[0];
		base.exitCodeLabel = '5 (warnings)';
		base.healthStatus = 'YELLOW';
	} else if (parsed.ok === true) {
		base.warningHead = 'No telemetry warnings reported.';
		base.exitCodeLabel = '0 (ok)';
		base.healthStatus = 'GREEN';
	}

	if (parsed.measurements && typeof parsed.measurements === 'object') {
		const rows = Object.entries(parsed.measurements).map(([metric, m]) => ({
			metric,
			status: asStatus(m.status),
			valueUnit: typeof m.value === 'number' ? `${m.value} ${m.unit ?? ''}`.trim() : '—',
			scope: m.scope ?? 'target',
			source: m.source ?? 'prometheus'
		}));
		if (rows.length > 0) {
			base.measurements = rows;
		}
	}

	if (parsed.evidence) {
		const ev = parsed.evidence;
		if (ev.saturation) {
			base.pool.active = ev.saturation.dbPoolActive ?? base.pool.active;
			base.pool.idle = ev.saturation.dbPoolIdle ?? base.pool.idle;
			base.pool.waiting = ev.saturation.dbPoolWaiting ?? base.pool.waiting;
		}
		if (Array.isArray(ev.traces) && ev.traces.length > 0) {
			base.traceExamples = ev.traces.map((t) => ({
				traceId: (t.traceId ?? '').slice(0, 24) + '…',
				rootOperation: t.rootTraceName ?? 'unknown',
				durationMs: t.durationMs ?? 0
			}));
		}
		if (Array.isArray(ev.spans) && ev.spans.length > 0) {
			base.spans = ev.spans.map((s, idx) => ({
				name: s.name ?? 'span',
				kind: idx === 0 ? 'root' : s.attributes?.['db.system'] ? 'db' : 'other',
				spanKind: s.kind ?? 'internal',
				durationMs: s.durationMs ?? 0,
				traceId: s.traceId ?? base.traceId,
				spanId: s.spanId ?? '—',
				context: s.attributes ? Object.values(s.attributes).slice(0, 2).join(' · ') : '—',
				clickable: idx === 1
			}));
		}
		if (Array.isArray(ev.dbFindings) && ev.dbFindings.length > 0) {
			base.dbFindings = ev.dbFindings.map((f) => ({
				system: f.system ?? 'sql',
				statement: f.normalizedStatement ?? '',
				repeats: f.repeatCount ?? 1,
				total: `${(f.totalDurationMs ?? 0).toFixed(1)} ms`,
				traceId: (f.traceId ?? '').slice(0, 16) + '…'
			}));
		}
		if (Array.isArray(ev.externalHttp) && ev.externalHttp.length > 0) {
			base.httpFindings = ev.externalHttp.map((h) => ({
				destination: h.destination ?? 'external',
				duration: `${(h.durationMs ?? 0).toFixed(1)} ms`,
				traceId: (h.traceId ?? '').slice(0, 16) + '…'
			}));
		}
		if (Array.isArray(ev.metrics) && ev.metrics.length > 0) {
			base.metricEvidence = ev.metrics.map((m) => ({
				name: m.name ?? 'metric',
				valueUnit: `${(m.value ?? 0).toFixed(3)} ${m.unit ?? ''}`.trim(),
				labels: m.metric ? Object.entries(m.metric).map(([k, v]) => `${k}=${v}`).join(', ') : ''
			}));
		}
		if (Array.isArray(ev.provenance) && ev.provenance.length > 0) {
			base.methods.queries = ev.provenance.map((p) => ({
				source: p.source ?? 'prometheus',
				status: asStatus(p.status),
				window: p.window ?? base.window,
				query: p.query ?? '',
				retrieved: p.retrievedAt ?? base.retrievedAt
			}));
		}
		const tallies: TallyItem[] = [
			{ label: 'Traces', count: ev.traces?.length ?? 0, status: 'measured' },
			{ label: 'Spans', count: ev.spans?.length ?? 0, status: 'measured' },
			{ label: 'Metric samples', count: ev.metrics?.length ?? 0, status: 'measured' },
			{ label: 'DB findings', count: ev.dbFindings?.length ?? 0, status: 'measured' },
			{ label: 'External HTTP', count: ev.externalHttp?.length ?? 0, status: 'measured' }
		];
		base.tallies = tallies;
	}

	if (Array.isArray(parsed.recommendations) && parsed.recommendations.length > 0) {
		const mapped: FixItem[] = parsed.recommendations
			.filter((r) => typeof r.title === 'string')
			.map((r) => ({
				title: r.title ?? '',
				evidence: r.evidence ?? '',
				suggestion: r.suggestion ?? ''
			}));
		if (mapped.length > 0) {
			base.fixes = mapped;
		}
	}

	if (parsed.soakResult && typeof parsed.soakResult.totalRequests === 'number') {
		const sr = parsed.soakResult;
		base.soak.requests = sr.totalRequests ?? base.soak.requests;
		base.soak.concurrency = sr.concurrency ?? base.soak.concurrency;
		if (typeof sr.rps === 'number') {
			base.soak.throughput = `${sr.rps.toFixed(1)} rps`;
		}
	}

	if (parsed.comparison?.summary) {
		base.comparison.summary = parsed.comparison.summary;
		if (parsed.comparison.loadSummary) {
			base.comparison.loadSummary = parsed.comparison.loadSummary;
		}
	}

	return base;
}

export async function loadDashboardData(reportPath?: string): Promise<DashboardData> {
	const base = structuredClone(SPECIMEN_DASHBOARD);
	const trimmed = reportPath?.trim();
	if (!trimmed) {
		return base;
	}

	try {
		const rawText = await readFile(trimmed, 'utf-8');
		const parsed = JSON.parse(rawText) as RawReportFile;
		if (parsed.schema !== 'extent.report/v1' || typeof parsed.serviceName !== 'string') {
			return base;
		}
		return normalizeReportPayload(parsed, 'report-file');
	} catch {
		return base;
	}
}
