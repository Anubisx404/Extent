import { describe, expect, it } from 'vitest';
import { applyCapabilityResult } from '../src/lib/domain/hydrate';
import type { ExtentCommandResult } from '../src/lib/domain/types';
import { buildLiveWorkspaceBase } from '../src/lib/domain/workspaceClient';
import { SPECIMEN_DASHBOARD } from '../src/lib/server/specimen';

function makeResult(
	capability: ExtentCommandResult['capability'],
	schema: string,
	data: Record<string, unknown>,
	exitCode = 0
): ExtentCommandResult {
	return {
		ok: exitCode === 0,
		capability,
		command: `extent ${capability} --json`,
		exitCode,
		durationMs: 42,
		schema,
		data,
		stdout: JSON.stringify(data),
		stderr: '',
		executedAt: '2026-12-16T00:00:00.000Z'
	};
}

describe('applyCapabilityResult', () => {
	it('hydrates live report --local payload across overview, measurements, and soak', () => {
		const res = makeResult('report', 'extent.report/v1', {
			schema: 'extent.report/v1',
			ok: true,
			serviceName: 'checkout-local',
			summary: 'Local benchmark complete.',
			slowestPath: '/health',
			slowestPathLatency: 12.4,
			measurements: {
				soakP50: { status: 'measured', scope: 'target', source: 'soak', unit: 'milliseconds', value: 4.1 },
				soakP95: { status: 'measured', scope: 'target', source: 'soak', unit: 'milliseconds', value: 12.4 },
				soakP99: { status: 'measured', scope: 'target', source: 'soak', unit: 'milliseconds', value: 18.9 },
				soakErrorRate: { status: 'measured', scope: 'target', source: 'smoke', unit: 'ratio', value: 0 }
			},
			soakResult: {
				totalRequests: 50,
				rps: 49.5,
				concurrency: 2,
				durationElapsed: 1000000000,
				statusDistribution: { '200': 50 }
			}
		});

		const next = applyCapabilityResult(SPECIMEN_DASHBOARD, res);
		expect(next.dataOrigin).toBe('live-cli');
		expect(next.serviceName).toBe('checkout-local');
		expect(next.slowestPath).toBe('/health');
		expect(next.httpP95Ms).toBe(12.4);
		expect(next.latencyMeasured).toBe(true);
		expect(next.cpuMeasured).toBe(false);
		expect(next.soak.requests).toBe(50);
		expect(next.soak.throughput).toBe('49.5 rps');
		expect(next.healthStatus).toBe('GREEN');
	});

	it('hydrates score, cardinality, verify, and stack-status', () => {
		const scored = applyCapabilityResult(
			SPECIMEN_DASHBOARD,
			makeResult('score', 'extent.score/v1', {
				schema: 'extent.score/v1',
				total: 78,
				dimensions: [{ name: 'Prometheus endpoint', score: 100, detail: '200 OK' }]
			})
		);
		expect(scored.telemetryScore).toBe(78);
		expect(scored.telemetryGrade).toBe('Grade B');
		expect(scored.audit.dimensions).toHaveLength(1);

		const card = applyCapabilityResult(
			scored,
			makeResult('cardinality', 'extent.cardinality/v1', {
				schema: 'extent.cardinality/v1',
				score: 92,
				findings: [{ file: 'app.go', label: 'user_id', reason: 'unbounded' }]
			})
		);
		expect(card.audit.cardinalityScore).toBe(92);
		expect(card.audit.findings).toHaveLength(1);

		const verified = applyCapabilityResult(
			card,
			makeResult('verify', 'extent.verify/v1', {
				schema: 'extent.verify/v1',
				ok: false,
				checks: [{ name: 'extent.yaml', ok: false, detail: 'missing' }]
			}, 5)
		);
		expect(verified.healthStatus).toBe('YELLOW');
		expect(verified.verifyChecks).toHaveLength(1);
	});

	it('hydrates full 8-layer metrics including Web Vitals, NetworkEdge, and Apdex', () => {
		const res = makeResult('report-browser', 'extent.report/v1', {
			schema: 'extent.report/v1',
			ok: true,
			serviceName: 'svalbard-ui',
			summary: 'Browser Web Vitals measured.',
			layers: {
				infrastructure: { status: 'measured', cpuUtilizationPct: 22.5, loadAvg1m: 0.9, containerCpuCores: 0.45 },
				networkEdge: {
					status: 'measured',
					source: 'httptrace',
					samples: 3,
					dnsLookupMs: 1.2,
					tcpConnectMs: 2.3,
					tlsHandshakeMs: 6.4,
					ttfbMs: 14.8,
					edgeCacheHitRatio: 1,
					edgeCacheHeadersObserved: true,
					packetLossRatio: 0,
					jitterMs: 1.1
				},
				frontend: {
					status: 'measured',
					source: 'cdp-browser',
					ttfbMs: 42,
					fcpMs: 110,
					lcpMs: 320,
					inpMs: 48,
					cls: 0.012,
					tbtMs: 25,
					hydrationMs: 140,
					longTaskCount: 1,
					budgets: {
						ttfb: 'good',
						fcp: 'good',
						lcp: 'good',
						inp: 'good',
						cls: 'good',
						tbt: 'good',
						hydration: 'good'
					}
				},
				endToEnd: {
					status: 'measured',
					apdex: {
						score: 0.96,
						thresholdMs: 500,
						satisfied: 18,
						tolerating: 1,
						frustrated: 0,
						total: 19,
						rating: 'Excellent'
					}
				}
			}
		});

		const next = applyCapabilityResult(SPECIMEN_DASHBOARD, res);
		expect(next.layers?.frontend?.status).toBe('measured');
		expect(next.layers?.frontend?.lcpMs).toBe(320);
		expect(next.layers?.frontend?.inpMs).toBe(48);
		expect(next.layers?.frontend?.cls).toBe(0.012);
		expect(next.layers?.networkEdge?.tlsHandshakeMs).toBe(6.4);
		expect(next.layers?.endToEnd?.apdex?.rating).toBe('Excellent');

		const applied = applyCapabilityResult(next, makeResult('apply', 'extent.apply/v1', { written: ['a', 'b', 'c'] }));
		expect(applied.projectMeta.plannedFiles).toBe(3);
	});

	it('clears static specimen data in buildLiveWorkspaceBase and marks unreachable score as Unavailable', () => {
		const live = buildLiveWorkspaceBase('python-clean-architecture');
		expect(live.soakMeasured).toBe(false);
		expect(live.comparisonMeasured).toBe(false);
		expect(live.comparison.deltas).toEqual([]);
		expect(live.soak.statusCodes).toEqual([]);
		expect(live.audit.scoreMeasured).toBe(false);
		expect(live.audit.cardinalityMeasured).toBe(false);
		expect(live.audit.labels).toEqual([]);
		expect(live.audit.dimensions).toEqual([]);
		expect(live.methods.queries).toEqual([]);
		expect(live.tabs.find((t) => t.id === 'audit')?.source).toBe('not collected');

		const unavailScore = applyCapabilityResult(
			live,
			makeResult('score', 'extent.score/v1', {
				schema: 'extent.score/v1',
				total: 0,
				coverage: 0,
				complete: false,
				summary: 'Telemetry Quality Score: 0/100 across 0/7 measured dimensions',
				dimensions: [
					{ name: 'Prometheus endpoint', score: 0, status: 'unavailable', detail: 'connection refused' },
					{ name: 'Log/trace correlation', score: 0, status: 'unknown', detail: '--loki is not set' }
				]
			})
		);
		expect(unavailScore.audit.scoreMeasured).toBe(false);
		expect(unavailScore.telemetryGrade).toBe('Unavailable');
		expect(unavailScore.audit.dimensions[0].status).toBe('unavailable');
		expect(unavailScore.audit.dimensions[1].status).toBe('not collected');
		expect(unavailScore.tabs.find((t) => t.id === 'audit')?.source).toBe('unavailable');

		const compared = applyCapabilityResult(
			live,
			makeResult('report-browser', 'extent.report/v1', {
				schema: 'extent.report/v1',
				ok: true,
				serviceName: 'python-clean-architecture',
				comparison: {
					summary: 'Before vs after: 2 comparable measured dimension(s).',
					loadSummary: 'Throughput 50.0 -> 49.5 RPS',
					deltas: {
						httpP95: {
							before: { status: 'measured', value: 2.0, unit: 'milliseconds' },
							after: { status: 'measured', value: 3.0, unit: 'milliseconds' },
							comparable: true,
							change: 1.0
						},
						frontendLcp: {
							before: { status: '' },
							after: { status: 'measured', value: 100, unit: 'milliseconds' },
							comparable: false
						}
					}
				}
			})
		);
		expect(compared.comparisonMeasured).toBe(true);
		expect(compared.comparison.deltas).toHaveLength(1);
		expect(compared.comparison.deltas[0].measurement).toBe('httpP95');
		expect(compared.comparison.deltas[0].before).toBe('2.0 ms');
		expect(compared.comparison.deltas[0].after).toBe('3.0 ms');
		expect(compared.comparison.deltas[0].change).toBe('+1.0 ms');
		expect(compared.comparison.deltas[0].ratio).toBeCloseTo(0.5);

		const withRoutes = applyCapabilityResult(
			live,
			makeResult('report-browser', 'extent.report/v1', {
				schema: 'extent.report/v1',
				ok: true,
				serviceName: 'python-clean-architecture',
				routes: [
					{ route: '/api/tasks', method: 'GET', p50Ms: 1.5, p95Ms: 4.2, p99Ms: 6.1, rps: 25, requests: 50, source: 'prometheus', status: 'measured' },
					{ route: '/health', method: 'GET', p50Ms: 0.5, p95Ms: 1.2, p99Ms: 2.0, rps: 10, requests: 20, source: 'prometheus', status: 'measured' }
				]
			})
		);
		expect(withRoutes.routes).toHaveLength(2);
		expect(withRoutes.routeLatencies).toHaveLength(2);
		expect(withRoutes.routeLatencies[0].route).toBe('GET /api/tasks');
	});
});
