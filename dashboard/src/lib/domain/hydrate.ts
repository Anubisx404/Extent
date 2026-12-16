import type {
	DashboardData,
	ExtentCommandResult,
	FixItem,
	SourceStatus,
	TabMeta,
	TallyItem
} from '$lib/domain/types';

function asStatus(value?: unknown): SourceStatus {
	if (value === 'measured' || value === 'missing' || value === 'unavailable' || value === 'not collected') {
		return value;
	}
	return 'missing';
}

function normalizeDimensionStatus(raw?: unknown, hasNumericScore?: boolean): SourceStatus {
	if (raw === 'measured' || raw === 'ok') return 'measured';
	if (raw === 'unavailable') return 'unavailable';
	if (raw === 'missing') return 'missing';
	if (raw === 'unknown' || raw === 'not collected') return 'not collected';
	return hasNumericScore ? 'measured' : 'not collected';
}

function formatDeltaMetric(key: string, value: unknown, unit: unknown): string {
	if (typeof value !== 'number' || !Number.isFinite(value)) {
		return '—';
	}
	const u = typeof unit === 'string' ? unit : '';
	if (u === 'milliseconds') return `${value.toFixed(1)} ms`;
	if (u === 'seconds') return `${value.toFixed(3)} s`;
	if (u === 'rps') return `${value.toFixed(1)} rps`;
	if (u === 'ratio') return `${(value * 100).toFixed(2)}%`;
	if (u === 'requests') return `${Math.round(value)}`;
	if (u === 'score') return `${value.toFixed(2)}`;
	if (key.toLowerCase().includes('cpu')) return `${(value * 100).toFixed(0)}%`;
	return u ? `${value.toFixed(2)} ${u}` : `${value.toFixed(2)}`;
}

function formatDeltaChange(before: number | null, after: number | null, change: unknown, unit: unknown): string {
	if (typeof change === 'number' && Number.isFinite(change)) {
		const sign = change >= 0 ? '+' : '';
		const u = typeof unit === 'string' ? unit : '';
		if (u === 'milliseconds') return `${sign}${change.toFixed(1)} ms`;
		if (u === 'seconds') return `${sign}${change.toFixed(3)} s`;
		if (u === 'rps') return `${sign}${change.toFixed(1)} rps`;
		if (u === 'ratio') return `${sign}${(change * 100).toFixed(2)} pp`;
		if (u === 'requests') return `${sign}${Math.round(change)}`;
		if (u === 'score') return `${sign}${change.toFixed(2)}`;
		return `${sign}${change.toFixed(2)}`;
	}
	if (before !== null && after !== null) {
		const diff = after - before;
		const sign = diff >= 0 ? '+' : '';
		return `${sign}${diff.toFixed(2)}`;
	}
	return '—';
}

function setTabSource(tabs: TabMeta[], id: TabMeta['id'], status: SourceStatus) {
	for (const tab of tabs) {
		if (tab.id === id) {
			tab.source = status;
		}
	}
}

function gradeForScore(score: number): string {
	if (score >= 90) return 'Grade A';
	if (score >= 75) return 'Grade B';
	if (score >= 60) return 'Grade C';
	if (score >= 40) return 'Grade D';
	return 'Grade F';
}

function mapStatusClasses(dist: Record<string, unknown>, total: number) {
	let c2xx = 0;
	let c4xx = 0;
	let c5xx = 0;
	const statusCodes: { code: string; count: number; share: string }[] = [];

	for (const [code, rawCount] of Object.entries(dist)) {
		const count = typeof rawCount === 'number' ? rawCount : Number(rawCount) || 0;
		const codeNum = Number(code);
		if (codeNum >= 200 && codeNum < 300) c2xx += count;
		else if (codeNum >= 400 && codeNum < 500) c4xx += count;
		else if (codeNum >= 500) c5xx += count;
		const share = total > 0 ? `${((count / total) * 100).toFixed(1)}%` : '0.0%';
		statusCodes.push({ code, count, share });
	}

	return {
		classCounts: [
			{ label: '2xx', count: c2xx, kind: 'accent' as const },
			{ label: '4xx', count: c4xx, kind: 'hatch' as const },
			{ label: '5xx', count: c5xx, kind: 'ink' as const }
		],
		statusCodes
	};
}

export function applyCapabilityResult(current: DashboardData, result: ExtentCommandResult): DashboardData {
	const next = JSON.parse(JSON.stringify(current)) as DashboardData;
	const data = result.data;
	if (!data) {
		if (!result.ok) {
			next.exitCodeLabel = `${result.exitCode} (error)`;
			next.warningHead = result.stderr || result.stdout || `Command ${result.command} exited ${result.exitCode}`;
		}
		return next;
	}

	const schema = result.schema;
	next.retrievedAt = result.executedAt.slice(0, 16).replace('T', ' ') + 'Z';

	if (schema === 'extent.scan/v1') {
		next.projectMeta = {
			...next.projectMeta,
			root: typeof data.root === 'string' ? data.root : next.projectMeta.root,
			runtimes: Array.isArray(data.runtimes) ? data.runtimes.map(String) : next.projectMeta.runtimes,
			frameworks: Array.isArray(data.frameworks) ? data.frameworks.map(String) : next.projectMeta.frameworks,
			entrypoints: Array.isArray(data.entrypoints) ? data.entrypoints.map(String) : next.projectMeta.entrypoints
		};
		return next;
	}

	if (schema === 'extent.analyze/v1') {
		if (typeof data.serviceName === 'string' && data.serviceName && next.dataOrigin === 'live-workspace') {
			next.serviceName = data.serviceName;
		}
		next.projectMeta = {
			...next.projectMeta,
			root: typeof data.root === 'string' ? data.root : next.projectMeta.root,
			runtimes: Array.isArray(data.runtime) ? data.runtime.map(String) : next.projectMeta.runtimes,
			frameworks: Array.isArray(data.frameworks) ? data.frameworks.map(String) : next.projectMeta.frameworks,
			entrypoints: Array.isArray(data.entrypoints) ? data.entrypoints.map(String) : next.projectMeta.entrypoints
		};
		if (Array.isArray(data.routes)) {
			next.discoveredRoutes = (data.routes as Record<string, unknown>[]).map((r) => ({
				method: String(r.method ?? 'GET'),
				path: String(r.path ?? '/'),
				file: String(r.file ?? '')
			}));
		}
		return next;
	}

	if (schema === 'extent.plan/v1') {
		const changes = Array.isArray(data.changes) ? data.changes : [];
		next.projectMeta.plannedFiles = changes.length;
		return next;
	}

	if (schema === 'extent.cardinality/v1') {
		const score = typeof data.score === 'number' ? data.score : next.audit.cardinalityScore;
		const findings = Array.isArray(data.findings)
			? data.findings.map((f: Record<string, unknown>) => ({
					file: String(f.file ?? ''),
					label: String(f.label ?? ''),
					reason: String(f.reason ?? '')
				}))
			: [];
		next.audit.cardinalityMeasured = true;
		next.audit.cardinalityScore = score;
		next.audit.findings = findings;
		next.audit.labels = findings.map((f) => ({
			key: f.label,
			shortName: f.label.slice(0, 10),
			distinctCount: 10,
			cardinalityLabel: f.reason,
			storageType: f.file,
			verdict: 'unavailable'
		}));
		return next;
	}

	if (schema === 'extent.score/v1') {
		const total = typeof data.total === 'number' ? data.total : next.telemetryScore;
		const coverage = typeof data.coverage === 'number' ? data.coverage : undefined;
		const complete = Boolean(data.complete);
		const summary = typeof data.summary === 'string' ? data.summary : '';

		if (Array.isArray(data.dimensions)) {
			next.audit.dimensions = data.dimensions.map((dim: Record<string, unknown>) => ({
				title: String(dim.name ?? 'Dimension'),
				percent: typeof dim.score === 'number' ? dim.score : 0,
				subtitle: String(dim.detail ?? ''),
				status: normalizeDimensionStatus(dim.status, typeof dim.score === 'number')
			}));
		}

		const measuredCount = next.audit.dimensions.filter((dim) => dim.status === 'measured').length;
		const hasMeasurement = coverage !== undefined ? coverage > 0 : measuredCount > 0;

		if (!hasMeasurement) {
			const hasUnavail = next.audit.dimensions.some((dim) => dim.status === 'unavailable');
			next.audit.scoreMeasured = false;
			next.audit.scoreComplete = false;
			next.audit.scoreCoverage = 0;
			next.audit.scoreSummary = summary || '0 dimensions measured — telemetry backend unreachable.';
			next.telemetryScore = 0;
			next.telemetryGrade = hasUnavail ? 'Unavailable' : 'Not collected';
			setTabSource(next.tabs, 'audit', hasUnavail ? 'unavailable' : 'not collected');
		} else {
			next.audit.scoreMeasured = true;
			next.audit.scoreComplete = complete;
			next.audit.scoreCoverage = coverage ?? 1;
			next.audit.scoreSummary =
				summary || `${measuredCount}/${next.audit.dimensions.length} dimensions measured.`;
			next.telemetryScore = total;
			next.telemetryGrade = gradeForScore(total);
			setTabSource(next.tabs, 'audit', 'measured');
		}
		return next;
	}

	if (schema === 'extent.stack-status/v1') {
		const comps = Array.isArray(data.components) ? (data.components as Record<string, unknown>[]) : [];
		const byName = new Map(comps.map((c) => [String(c.service ?? ''), c]));
		next.architecture.daemons = next.architecture.daemons.map((d) => {
			const hit = byName.get(d.daemon);
			if (!hit) return d;
			const state = String(hit.state ?? 'unknown');
			const health = String(hit.health ?? '');
			const isUp = state === 'running' && (health === '' || health === 'healthy');
			return {
				...d,
				memory: health ? `${state} (${health})` : state,
				status: isUp ? 'measured' : 'unavailable'
			};
		});
		const promUp = next.architecture.daemons.find((d) => d.daemon === 'prometheus')?.status;
		const tempoUp = next.architecture.daemons.find((d) => d.daemon === 'tempo')?.status;
		const lokiUp = next.architecture.daemons.find((d) => d.daemon === 'loki')?.status;
		next.signalStatus = {
			prometheus: promUp ?? next.signalStatus.prometheus,
			tempo: tempoUp ?? next.signalStatus.tempo,
			loki: lokiUp ?? next.signalStatus.loki
		};
		return next;
	}

	if (schema === 'extent.verify/v1' || schema === 'extent.doctor/v1') {
		const checks = Array.isArray(data.checks)
			? (data.checks as Record<string, unknown>[]).map((c) => ({
					name: String(c.name ?? 'check'),
					ok: Boolean(c.ok),
					detail: String(c.detail ?? (c.ok ? 'ok' : 'failed'))
				}))
			: [];
		next.verifyChecks = checks;
		const failed = checks.filter((c) => !c.ok);
		if (failed.length > 0) {
			next.healthStatus = 'YELLOW';
			next.exitCodeLabel = `${result.exitCode} (warnings)`;
			next.warningHead = `${failed[0].name}: ${failed[0].detail}`;
		} else {
			next.healthStatus = 'GREEN';
			next.exitCodeLabel = '0 (ok)';
			next.warningHead = 'All verification checks passed.';
		}
		return next;
	}

	if (schema === 'extent.smoke/v1') {
		const totalReq = typeof data.totalRequests === 'number' ? data.totalRequests : 0;
		const failedReq = typeof data.failedRequests === 'number' ? data.failedRequests : 0;
		const rps = typeof data.rps === 'number' ? data.rps : 0;
		const conc = typeof data.concurrency === 'number' ? data.concurrency : 1;
		const dist = (data.statusDistribution as Record<string, unknown> | undefined) ?? {};
		const mapped = mapStatusClasses(dist, totalReq);
		const lat = data.latency as Record<string, number> | undefined;
		const checks = Array.isArray(data.checks)
			? (data.checks as Record<string, unknown>[]).map((c) => ({
					name: String(c.name ?? 'check'),
					ok: Boolean(c.ok),
					status: String(c.status ?? (c.ok ? 'passed' : 'failed')),
					detail: String(c.detail ?? '')
				}))
			: [];
		const errDenom = totalReq + failedReq;
		const errCount = failedReq + (mapped.classCounts[1]?.count ?? 0) + (mapped.classCounts[2]?.count ?? 0);
		next.soakMeasured = true;
		setTabSource(next.tabs, 'soak', 'measured');
		setTabSource(next.tabs, 'measurements', 'measured');
		next.soak = {
			duration: typeof data.durationElapsed === 'number' ? `${(data.durationElapsed / 1e9).toFixed(1)}s` : next.soak.duration,
			concurrency: conc,
			requests: totalReq,
			failedRequests: failedReq,
			errorRatePct: errDenom > 0 ? (errCount / errDenom) * 100 : 0,
			correlationId: typeof data.correlationId === 'string' ? data.correlationId : undefined,
			throughput: `${rps.toFixed(1)} rps`,
			latency: lat
				? {
						minMs: Number(lat.minMs ?? 0),
						meanMs: Number(lat.meanMs ?? 0),
						p50Ms: Number(lat.p50Ms ?? 0),
						p95Ms: Number(lat.p95Ms ?? 0),
						p99Ms: Number(lat.p99Ms ?? 0),
						maxMs: Number(lat.maxMs ?? 0)
					}
				: undefined,
			checks,
			classCounts: mapped.classCounts,
			statusCodes: mapped.statusCodes,
			baselineNote: data.ok ? 'Smoke verification passed.' : 'Smoke verification reported failures.'
		};
		if (lat && typeof lat.p95Ms === 'number') {
			next.httpP95Ms = lat.p95Ms;
			next.latencyMeasured = true;
			next.percentiles = [
				{ label: 'P50 LATENCY', value: `${(lat.p50Ms ?? 0).toFixed(1)} ms`, delta: 'smoke run' },
				{ label: 'P95 LATENCY', value: `${(lat.p95Ms ?? 0).toFixed(1)} ms`, delta: 'smoke run' },
				{ label: 'P99 LATENCY', value: `${(lat.p99Ms ?? 0).toFixed(1)} ms`, delta: 'smoke run' },
				{ label: 'FAILED REQ', value: String(data.failedRequests ?? 0), delta: `${totalReq} total` }
			];
		}
		return next;
	}

	if (schema === 'extent.report/v1') {
		next.dataOrigin = 'live-cli';
		if (typeof data.serviceName === 'string' && data.serviceName) {
			next.serviceName = data.serviceName;
		}
		if (typeof data.summary === 'string' && data.summary) {
			next.summary = data.summary;
		}
		if (typeof data.slowestPath === 'string' && data.slowestPath) {
			next.slowestPath = data.slowestPath;
		}
		if (typeof data.slowestPathLatency === 'number' && Number.isFinite(data.slowestPathLatency) && data.slowestPathLatency > 0) {
			next.httpP95Ms = data.slowestPathLatency;
			next.latencyMeasured = true;
		}
		if (typeof data.dbLatency === 'number' && Number.isFinite(data.dbLatency) && data.dbLatency > 0) {
			next.dbP95Ms = data.dbLatency < 10 ? data.dbLatency * 1000 : data.dbLatency;
		} else if (typeof data.dbLatency === 'number') {
			next.dbP95Ms = 0;
		}
		const layersObj = data.layers as Record<string, Record<string, unknown>> | undefined;
		const infraLayer = layersObj?.infrastructure;
		const infraContainerPct = typeof infraLayer?.containerCpuUtilPct === 'number' ? infraLayer.containerCpuUtilPct : 0;
		if (infraContainerPct > 0) {
			next.containerCpu = infraContainerPct / 100;
			next.containerCpuMeasured = true;
		} else if (typeof data.containerCpu === 'number' && Number.isFinite(data.containerCpu) && data.containerCpu > 0 && data.containerCpu <= 1) {
			next.containerCpu = data.containerCpu;
			next.containerCpuMeasured = true;
		} else {
			next.containerCpu = 0;
			next.containerCpuMeasured = false;
		}
		if (typeof data.hostCpu === 'number' && Number.isFinite(data.hostCpu) && data.hostCpu > 0) {
			next.hostCpu = data.hostCpu;
			next.hostCpuMeasured = true;
		} else {
			next.hostCpu = 0;
			next.hostCpuMeasured = false;
		}
		next.cpuMeasured = next.hostCpuMeasured || next.containerCpuMeasured;

		const warnings = Array.isArray(data.warnings) ? (data.warnings as string[]) : [];
		if (warnings.length > 0) {
			next.warningHead = warnings[0];
			next.exitCodeLabel = '5 (warnings)';
			next.healthStatus = 'YELLOW';
		} else if (data.ok === true) {
			next.warningHead = 'No telemetry warnings reported.';
			next.exitCodeLabel = '0 (ok)';
			next.healthStatus = 'GREEN';
		}

		const meas = (data.measurements as Record<string, Record<string, unknown>> | undefined) ?? {};
		const measRows = Object.entries(meas).map(([metric, m]) => ({
			metric,
			status: asStatus(m.status),
			valueUnit: typeof m.value === 'number' ? `${Number(m.value).toFixed(3)} ${String(m.unit ?? '')}`.trim() : '—',
			scope: String(m.scope ?? 'target'),
			source: String(m.source ?? 'prometheus')
		}));
		if (measRows.length > 0) {
			next.measurements = measRows;
		}

		const p50 = typeof meas.soakP50?.value === 'number' ? meas.soakP50.value : null;
		const p95 = typeof meas.soakP95?.value === 'number' ? meas.soakP95.value : (next.latencyMeasured ? next.httpP95Ms : null);
		const p99 = typeof meas.soakP99?.value === 'number' ? meas.soakP99.value : null;
		const errRatio = typeof meas.soakErrorRate?.value === 'number' ? meas.soakErrorRate.value : null;
		if (p50 !== null || p95 !== null || p99 !== null) {
			next.percentiles = [
				{ label: 'P50 LATENCY', value: p50 !== null ? `${p50.toFixed(1)} ms` : '—', delta: 'measured' },
				{ label: 'P95 LATENCY', value: p95 !== null ? `${p95.toFixed(1)} ms` : '—', delta: 'measured' },
				{ label: 'P99 LATENCY', value: p99 !== null ? `${p99.toFixed(1)} ms` : '—', delta: 'measured' },
				{ label: 'ERROR RATE', value: errRatio !== null ? `${(errRatio * 100).toFixed(2)}%` : '0.00%', delta: 'measured' }
			];
		}

		const soakRes = data.soakResult as Record<string, unknown> | undefined;
		if (soakRes && typeof soakRes.totalRequests === 'number') {
			const totalReq = soakRes.totalRequests;
			const failedReq = typeof soakRes.failedRequests === 'number' ? soakRes.failedRequests : 0;
			const rps = typeof soakRes.rps === 'number' ? soakRes.rps : 0;
			const conc = typeof soakRes.concurrency === 'number' ? soakRes.concurrency : 1;
			const dist = (soakRes.statusDistribution as Record<string, unknown> | undefined) ?? {};
			const mapped = mapStatusClasses(dist, totalReq);
			const lat = soakRes.latency as Record<string, number> | undefined;
			const checks = Array.isArray(soakRes.checks)
				? (soakRes.checks as Record<string, unknown>[]).map((c) => ({
						name: String(c.name ?? 'check'),
						ok: Boolean(c.ok),
						status: String(c.status ?? (c.ok ? 'passed' : 'failed')),
						detail: String(c.detail ?? '')
					}))
				: [];
			const errDenom = totalReq + failedReq;
			const errCount = failedReq + (mapped.classCounts[1]?.count ?? 0) + (mapped.classCounts[2]?.count ?? 0);
			next.soakMeasured = true;
			setTabSource(next.tabs, 'soak', 'measured');
			next.soak = {
				duration: typeof soakRes.durationElapsed === 'number' ? `${(soakRes.durationElapsed / 1e9).toFixed(1)}s` : '—',
				concurrency: conc,
				requests: totalReq,
				failedRequests: failedReq,
				errorRatePct: errDenom > 0 ? (errCount / errDenom) * 100 : 0,
				correlationId: typeof soakRes.correlationId === 'string' ? soakRes.correlationId : undefined,
				throughput: `${rps.toFixed(1)} rps`,
				latency: lat
					? {
							minMs: Number(lat.minMs ?? 0),
							meanMs: Number(lat.meanMs ?? 0),
							p50Ms: Number(lat.p50Ms ?? 0),
							p95Ms: Number(lat.p95Ms ?? 0),
							p99Ms: Number(lat.p99Ms ?? 0),
							maxMs: Number(lat.maxMs ?? 0)
						}
					: undefined,
				checks,
				classCounts: mapped.classCounts,
				statusCodes: mapped.statusCodes,
				baselineNote: next.summary
			};
			next.routeLatencies = [
				{
					route: next.slowestPath,
					throughput: `${rps.toFixed(1)} rps`,
					p95Latency: `${next.httpP95Ms.toFixed(1)} ms`,
					diagnosticTrace: 'local HTTP benchmark',
					status: 'measured'
				}
			];
		}

		const ev = data.evidence as Record<string, unknown> | undefined;
		if (ev) {
			const sat = ev.saturation as Record<string, number> | undefined;
			if (sat && (typeof sat.dbPoolActive === 'number' || typeof sat.dbPoolWaiting === 'number')) {
				next.poolMeasured = true;
				next.pool.active = sat.dbPoolActive ?? 0;
				next.pool.idle = sat.dbPoolIdle ?? 0;
				next.pool.waiting = sat.dbPoolWaiting ?? 0;
			} else {
				next.poolMeasured = false;
			}

			const traces = Array.isArray(ev.traces) ? (ev.traces as Record<string, unknown>[]) : [];
			const spans = Array.isArray(ev.spans) ? (ev.spans as Record<string, unknown>[]) : [];
			const dbF = Array.isArray(ev.dbFindings) ? (ev.dbFindings as Record<string, unknown>[]) : [];
			const httpF = Array.isArray(ev.externalHttp) ? (ev.externalHttp as Record<string, unknown>[]) : [];
			const metrics = Array.isArray(ev.metrics) ? (ev.metrics as Record<string, unknown>[]) : [];
			const logs = Array.isArray(ev.logs) ? (ev.logs as Record<string, unknown>[]) : [];
			const logAnoms = Array.isArray(ev.logAnomalies) ? (ev.logAnomalies as Record<string, unknown>[]) : [];
			const prov = Array.isArray(ev.provenance) ? (ev.provenance as Record<string, unknown>[]) : [];

			next.traceExamples = traces.map((t) => ({
				traceId: String(t.traceId ?? '').slice(0, 24) + '…',
				rootOperation: String(t.rootTraceName ?? 'unknown'),
				durationMs: Number(t.durationMs ?? 0)
			}));
			next.spans = spans.map((s, idx) => {
				const attrs = (s.attributes as Record<string, string> | undefined) ?? {};
				const spanKind = String(s.kind ?? 'internal');
				const ctxText =
					attrs['db.statement'] ||
					(attrs['http.route'] ? `${attrs['http.route']} · ${attrs['http.response.status_code'] ?? attrs['http.status_code'] ?? ''}`.trim() : '') ||
					attrs['server.address'] ||
					'—';
				return {
					name: String(s.name ?? 'span'),
					kind: spanKind === 'database' ? 'db' : idx === 0 ? 'root' : 'other',
					spanKind,
					durationMs: Number(s.durationMs ?? 0),
					traceId: String(s.traceId ?? next.traceId),
					spanId: String(s.spanId ?? '—'),
					context: ctxText,
					clickable: idx === 1
				};
			});
			next.dbFindings = dbF.map((f) => ({
				system: String(f.system ?? 'sql'),
				statement: String(f.normalizedStatement ?? ''),
				repeats: Number(f.repeatCount ?? 1),
				total: `${Number(f.totalDurationMs ?? 0).toFixed(1)} ms`,
				traceId: String(f.traceId ?? '').slice(0, 16) + '…'
			}));
			next.httpFindings = httpF.map((h) => ({
				destination: String(h.destination ?? ''),
				duration: `${Number(h.durationMs ?? 0).toFixed(1)} ms`,
				traceId: String(h.traceId ?? '').slice(0, 16) + '…'
			}));
			next.metricEvidence = metrics.map((m) => ({
				name: String(m.name ?? ''),
				valueUnit: `${Number(m.value ?? 0).toFixed(3)} ${String(m.unit ?? '')}`.trim(),
				labels: ''
			}));
			next.logs = logs.map((l) => ({
				serviceName: String(l.serviceName ?? ''),
				level: String(l.level ?? 'info').toLowerCase(),
				traceId: String(l.traceId ?? ''),
				spanId: String(l.spanId ?? ''),
				requestId: String(l.requestId ?? ''),
				message: String(l.message ?? '')
			}));
			next.logAnomalies = logAnoms.map((a) => ({
				serviceName: String(a.serviceName ?? ''),
				level: String(a.level ?? 'warn').toLowerCase(),
				traceId: String(a.traceId ?? ''),
				spanId: String(a.spanId ?? ''),
				message: String(a.message ?? ''),
				problem: String(a.problem ?? '')
			}));
			if (prov.length > 0) {
				next.methods.queries = prov.map((p) => ({
					source: String(p.source ?? ''),
					status: asStatus(p.status),
					window: String(p.window ?? next.window),
					query: String(p.query ?? ''),
					retrieved: String(p.retrievedAt ?? next.retrievedAt)
				}));
				for (const p of prov) {
					const src = String(p.source ?? '');
					if (src === 'prometheus' || src === 'tempo' || src === 'loki') {
						next.signalStatus[src] = asStatus(p.status);
					}
				}
			}
			const tallies: TallyItem[] = [
				{ label: 'Traces', count: traces.length, status: next.signalStatus.tempo },
				{ label: 'Spans', count: spans.length, status: next.signalStatus.tempo },
				{ label: 'Metric samples', count: metrics.length, status: next.signalStatus.prometheus },
				{ label: 'Log events', count: logs.length, status: next.signalStatus.loki },
				{ label: 'DB findings', count: dbF.length, status: next.signalStatus.tempo },
				{ label: 'External HTTP', count: httpF.length, status: next.signalStatus.tempo }
			];
			next.tallies = tallies;
		} else {
			next.poolMeasured = false;
		}

		if (Array.isArray(data.recommendations) && data.recommendations.length > 0) {
			const fixes: FixItem[] = (data.recommendations as Record<string, unknown>[]).map((r) => ({
				title: String(r.title ?? ''),
				evidence: String(r.evidence ?? ''),
				suggestion: String(r.suggestion ?? '')
			}));
			next.fixes = fixes;
		} else {
			next.fixes = [];
		}

		if (data.layers && typeof data.layers === 'object') {
			next.layers = data.layers as DashboardData['layers'];
			const api = next.layers?.apiEndpoint;
			if (api && api.status === 'measured' && p50 === null) {
				next.percentiles = [
					{ label: 'P50 LATENCY', value: api.p50Ms !== undefined ? `${api.p50Ms.toFixed(1)} ms` : '—', delta: 'prometheus' },
					{ label: 'P95 LATENCY', value: api.p95Ms !== undefined ? `${api.p95Ms.toFixed(1)} ms` : '—', delta: 'prometheus' },
					{ label: 'P99 LATENCY', value: api.p99Ms !== undefined ? `${api.p99Ms.toFixed(1)} ms` : '—', delta: 'prometheus' },
					{ label: 'ERROR RATE', value: api.errorRatePct !== undefined ? `${api.errorRatePct.toFixed(2)}%` : '0.00%', delta: 'prometheus' }
				];
			}
		}

		if (Array.isArray(data.routes) && data.routes.length > 0) {
			next.routes = (data.routes as Record<string, unknown>[]).map((r) => ({
				route: String(r.route ?? '/'),
				method: typeof r.method === 'string' && r.method ? r.method : undefined,
				p50Ms: typeof r.p50Ms === 'number' ? r.p50Ms : undefined,
				p95Ms: typeof r.p95Ms === 'number' ? r.p95Ms : 0,
				p99Ms: typeof r.p99Ms === 'number' ? r.p99Ms : undefined,
				dbP95Ms: typeof r.dbP95Ms === 'number' ? r.dbP95Ms : undefined,
				rps: typeof r.rps === 'number' ? r.rps : undefined,
				requests: typeof r.requests === 'number' ? r.requests : undefined,
				errorRate: typeof r.errorRate === 'number' ? r.errorRate : undefined,
				source: typeof r.source === 'string' ? r.source : undefined,
				status: asStatus(r.status)
			}));
			next.routeLatencies = next.routes.map((r) => ({
				route: r.method ? `${r.method} ${r.route}` : r.route,
				throughput: r.rps !== undefined ? `${r.rps.toFixed(1)} rps` : `${r.requests ?? 1} req`,
				p95Latency: `${r.p95Ms.toFixed(1)} ms`,
				diagnosticTrace: r.source ?? 'telemetry',
				status: r.status
			}));
		}

		if (next.measurements.length > 0 || next.latencyMeasured || next.layers?.frontend?.status === 'measured') {
			setTabSource(next.tabs, 'measurements', 'measured');
		}
		setTabSource(next.tabs, 'traces', next.signalStatus.tempo);
		setTabSource(next.tabs, 'findings', next.signalStatus.tempo);
		setTabSource(next.tabs, 'logs', next.signalStatus.loki);

		const cmp = data.comparison as Record<string, unknown> | undefined;
		if (cmp) {
			const priorityOrder = [
				'httpP95',
				'soakP50',
				'soakP95',
				'soakP99',
				'soakThroughput',
				'networkTtfb',
				'networkJitter',
				'apdexScore',
				'containerCPU',
				'hostCPU',
				'dbP95',
				'frontendLcp',
				'frontendInp',
				'frontendTtfb'
			];
			const mappedDeltas: DashboardData['comparison']['deltas'] = [];
			if (Array.isArray(cmp.deltas)) {
				for (const item of cmp.deltas as Record<string, unknown>[]) {
					mappedDeltas.push({
						measurement: String(item.measurement ?? item.metric ?? ''),
						before: String(item.before ?? '—'),
						after: String(item.after ?? '—'),
						change: String(item.change ?? '—'),
						ratio: typeof item.ratio === 'number' && Number.isFinite(item.ratio) ? item.ratio : 0
					});
				}
			} else if (cmp.deltas && typeof cmp.deltas === 'object') {
				const deltaMap = cmp.deltas as Record<string, Record<string, unknown>>;
				const keys = Object.keys(deltaMap).sort((a, b) => {
					const ia = priorityOrder.indexOf(a);
					const ib = priorityOrder.indexOf(b);
					if (ia !== -1 && ib !== -1) return ia - ib;
					if (ia !== -1) return -1;
					if (ib !== -1) return 1;
					return a.localeCompare(b);
				});
				for (const key of keys) {
					const entry = deltaMap[key];
					if (!entry || entry.comparable !== true) continue;
					const beforeObj = (entry.before as Record<string, unknown> | undefined) ?? {};
					const afterObj = (entry.after as Record<string, unknown> | undefined) ?? {};
					const bVal = typeof beforeObj.value === 'number' && Number.isFinite(beforeObj.value) ? beforeObj.value : null;
					const aVal = typeof afterObj.value === 'number' && Number.isFinite(afterObj.value) ? afterObj.value : null;
					const unit = afterObj.unit ?? beforeObj.unit;
					if (bVal === null && aVal === null) continue;
					const ratio = bVal !== null && bVal !== 0 && aVal !== null ? (aVal - bVal) / Math.abs(bVal) : 0;
					mappedDeltas.push({
						measurement: key,
						before: formatDeltaMetric(key, bVal, unit),
						after: formatDeltaMetric(key, aVal, unit),
						change: formatDeltaChange(bVal, aVal, entry.change, unit),
						ratio
					});
				}
			}

			if (mappedDeltas.length > 0) {
				next.comparisonMeasured = true;
				next.comparison = {
					summary: typeof cmp.summary === 'string' && cmp.summary ? cmp.summary : 'Baseline comparison measured.',
					loadSummary: typeof cmp.loadSummary === 'string' && cmp.loadSummary ? cmp.loadSummary : next.summary,
					deltas: mappedDeltas
				};
				if (next.soakMeasured) {
					next.soak.baselineNote = next.comparison.loadSummary;
					next.soak.regressionDetected = Boolean(cmp.loadRegression);
				}
			}
		}
	}

	if (schema === 'extent.apply/v1') {
		if (Array.isArray(data.written)) {
			next.projectMeta.plannedFiles = data.written.length;
		}
	}

	return next;
}
