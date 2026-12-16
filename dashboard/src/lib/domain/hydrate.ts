import type {
	DashboardData,
	ExtentCommandResult,
	FixItem,
	SourceStatus,
	TallyItem
} from '$lib/domain/types';

function asStatus(value?: unknown): SourceStatus {
	if (value === 'measured' || value === 'missing' || value === 'unavailable' || value === 'not collected') {
		return value;
	}
	return 'missing';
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
		next.audit.cardinalityScore = score;
		next.audit.findings = findings;
		if (findings.length > 0) {
			next.audit.labels = findings.map((f) => ({
				key: f.label,
				shortName: f.label.slice(0, 10),
				distinctCount: 10,
				cardinalityLabel: f.reason,
				storageType: f.file,
				verdict: 'unavailable'
			}));
		}
		return next;
	}

	if (schema === 'extent.score/v1') {
		const total = typeof data.total === 'number' ? data.total : next.telemetryScore;
		next.telemetryScore = total;
		next.telemetryGrade = gradeForScore(total);
		if (Array.isArray(data.dimensions)) {
			next.audit.dimensions = data.dimensions.map((dim: Record<string, unknown>) => ({
				title: String(dim.name ?? 'Dimension'),
				percent: typeof dim.score === 'number' ? dim.score : 0,
				subtitle: String(dim.detail ?? '')
			}));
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
		const rps = typeof data.rps === 'number' ? data.rps : 0;
		const conc = typeof data.concurrency === 'number' ? data.concurrency : 1;
		const dist = (data.statusDistribution as Record<string, unknown> | undefined) ?? {};
		const mapped = mapStatusClasses(dist, totalReq);
		next.soak = {
			duration: typeof data.durationElapsed === 'number' ? `${(data.durationElapsed / 1e9).toFixed(1)}s` : next.soak.duration,
			concurrency: conc,
			requests: totalReq,
			throughput: `${rps.toFixed(1)} rps`,
			classCounts: mapped.classCounts,
			statusCodes: mapped.statusCodes,
			baselineNote: data.ok ? 'Smoke verification passed.' : 'Smoke verification reported failures.'
		};
		const lat = data.latency as Record<string, number> | undefined;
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
		if (typeof data.containerCpu === 'number' && Number.isFinite(data.containerCpu) && data.containerCpu > 0) {
			next.containerCpu = data.containerCpu;
			next.cpuMeasured = true;
		} else {
			next.cpuMeasured = false;
		}
		if (typeof data.hostCpu === 'number' && Number.isFinite(data.hostCpu) && data.hostCpu > 0) {
			next.hostCpu = data.hostCpu;
			next.cpuMeasured = true;
		}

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
			const rps = typeof soakRes.rps === 'number' ? soakRes.rps : 0;
			const conc = typeof soakRes.concurrency === 'number' ? soakRes.concurrency : 1;
			const dist = (soakRes.statusDistribution as Record<string, unknown> | undefined) ?? {};
			const mapped = mapStatusClasses(dist, totalReq);
			next.soak = {
				duration: typeof soakRes.durationElapsed === 'number' ? `${(soakRes.durationElapsed / 1e9).toFixed(1)}s` : '—',
				concurrency: conc,
				requests: totalReq,
				throughput: `${rps.toFixed(1)} rps`,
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
			const prov = Array.isArray(ev.provenance) ? (ev.provenance as Record<string, unknown>[]) : [];

			next.traceExamples = traces.map((t) => ({
				traceId: String(t.traceId ?? '').slice(0, 24) + '…',
				rootOperation: String(t.rootTraceName ?? 'unknown'),
				durationMs: Number(t.durationMs ?? 0)
			}));
			next.spans = spans.map((s, idx) => ({
				name: String(s.name ?? 'span'),
				kind: idx === 0 ? 'root' : 'other',
				spanKind: String(s.kind ?? 'internal'),
				durationMs: Number(s.durationMs ?? 0),
				traceId: String(s.traceId ?? next.traceId),
				spanId: String(s.spanId ?? '—'),
				context: '—',
				clickable: idx === 1
			}));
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
		}
	}

	if (schema === 'extent.apply/v1') {
		if (Array.isArray(data.written)) {
			next.projectMeta.plannedFiles = data.written.length;
		}
	}

	return next;
}
