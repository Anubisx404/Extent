import { mkdtemp, rm, writeFile } from 'node:fs/promises';
import { tmpdir } from 'node:os';
import { join } from 'node:path';
import { describe, expect, it } from 'vitest';
import { loadDashboardData } from '../src/lib/server/reportRepository';

describe('reportRepository', () => {
	it('returns specimen dashboard data when no report path is configured', async () => {
		const data = await loadDashboardData();
		expect(data.dataOrigin).toBe('specimen');
		expect(data.serviceName).toBe('checkout');
		expect(data.tabs).toHaveLength(10);
		expect(Object.keys(data.overlays)).toHaveLength(5);
		expect(data.methods.commands).toHaveLength(4);
		expect(data.telemetryScore).toBe(94);
	});

	it('overlays valid extent.report/v1 JSON onto the dashboard model', async () => {
		const dir = await mkdtemp(join(tmpdir(), 'extent-dash-'));
		const file = join(dir, 'report.json');
		try {
			await writeFile(
				file,
				JSON.stringify({
					schema: 'extent.report/v1',
					ok: true,
					serviceName: 'payments',
					summary: 'Payments latency nominal.',
					slowestPath: '/api/pay',
					slowestPathLatency: 84.2,
					dbLatency: 22.1,
					containerCpu: 0.21,
					hostCpu: 0.44
				}),
				'utf-8'
			);
			const data = await loadDashboardData(file);
			expect(data.dataOrigin).toBe('report-file');
			expect(data.serviceName).toBe('payments');
			expect(data.slowestPath).toBe('/api/pay');
			expect(data.httpP95Ms).toBe(84.2);
			expect(data.healthStatus).toBe('GREEN');
			expect(data.exitCodeLabel).toBe('0 (ok)');
		} finally {
			await rm(dir, { recursive: true, force: true });
		}
	});

	it('falls back to specimen data when the report path does not exist', async () => {
		const data = await loadDashboardData('/nonexistent/extent-report.json');
		expect(data.dataOrigin).toBe('specimen');
		expect(data.serviceName).toBe('checkout');
	});
});
