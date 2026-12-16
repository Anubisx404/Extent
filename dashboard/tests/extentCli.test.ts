import { describe, expect, it } from 'vitest';
import {
	buildArgs,
	isExtentCapability,
	isMutatingCapability,
	runExtentCapability,
	validateConcurrency,
	validateHttpUrl,
	validateProfile,
	validateServiceName,
	validateWindow
} from '../src/lib/server/extentCli';

describe('extentCli bridge', () => {
	it('enforces strict capability allowlist, mutating confirmation, and input validators', async () => {
		expect(isExtentCapability('scan')).toBe(true);
		expect(isExtentCapability('stack-status')).toBe(true);
		expect(isExtentCapability('apply')).toBe(true);
		expect(isExtentCapability('report-browser')).toBe(true);
		expect(isExtentCapability('apply-undo')).toBe(true);
		expect(isExtentCapability('deps')).toBe(true);
		expect(isExtentCapability('rm -rf')).toBe(false);

		expect(isMutatingCapability('apply')).toBe(true);
		expect(isMutatingCapability('apply-undo')).toBe(true);
		expect(isMutatingCapability('deps')).toBe(true);
		expect(isMutatingCapability('stack-up')).toBe(true);
		expect(isMutatingCapability('scan')).toBe(false);

		await expect(runExtentCapability('apply')).rejects.toThrow(/requires explicit confirmation/i);
		await expect(runExtentCapability('apply-undo')).rejects.toThrow(/requires explicit confirmation/i);
		await expect(runExtentCapability('deps')).rejects.toThrow(/requires explicit confirmation/i);
		await expect(runExtentCapability('stack-down')).rejects.toThrow(/requires explicit confirmation/i);

		expect(buildArgs('report-browser', '/repo', { url: 'http://127.0.0.1:4174', soak: '1s' })).toEqual([
			'report',
			'--json',
			'--local',
			'--url',
			'http://127.0.0.1:4174',
			'--browser',
			'--soak',
			'1s',
			'/repo'
		]);
		expect(buildArgs('apply', '/repo', { profile: 'full', branch: 'obs-setup' })).toEqual([
			'apply',
			'--json',
			'--branch',
			'obs-setup',
			'--profile',
			'full',
			'/repo'
		]);
		expect(buildArgs('apply-undo', '/repo', {})).toEqual(['apply', '--undo', '--json', '/repo']);
		expect(buildArgs('deps', '/repo', {})).toEqual(['deps', '--install', '/repo']);
		expect(buildArgs('instrument-apply', '/repo', { mode: 'deep', entrypoint: 'src/index.ts', experimental: true })).toEqual([
			'instrument',
			'--json',
			'--mode',
			'deep',
			'--entrypoint',
			'src/index.ts',
			'--experimental',
			'--apply',
			'/repo'
		]);
		expect(buildArgs('stack-up', '/repo', { wait: true })).toEqual(['stack', 'up', '--wait=true', '/repo']);

		expect(validateServiceName('checkout-api_1.0')).toBe('checkout-api_1.0');
		expect(() => validateServiceName('bad;service')).toThrow();

		expect(validateWindow('30m')).toBe('30m');
		expect(() => validateWindow('30m;ls')).toThrow();

		expect(validateConcurrency(4)).toBe(4);
		expect(() => validateConcurrency(99)).toThrow();

		expect(validateProfile('full')).toBe('full');
		expect(() => validateProfile('evil')).toThrow();

		expect(validateHttpUrl('http://localhost:9090/')).toBe('http://localhost:9090');
		expect(() => validateHttpUrl('file:///etc/passwd')).toThrow();
	});

	it('executes real extent version --json, scan --json, and cardinality --json', async () => {
		const ver = await runExtentCapability('version');
		expect(ver.exitCode).toBe(0);
		expect(ver.schema).toBe('extent.version/v1');
		expect(ver.ok).toBe(true);

		const scan = await runExtentCapability('scan');
		expect(scan.exitCode).toBe(0);
		expect(scan.schema).toBe('extent.scan/v1');
		expect(Array.isArray(scan.data?.frameworks)).toBe(true);

		const card = await runExtentCapability('cardinality');
		expect(card.exitCode).toBe(0);
		expect(card.schema).toBe('extent.cardinality/v1');
	});
});
