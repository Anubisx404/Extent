import { execFile } from 'node:child_process';
import { existsSync } from 'node:fs';
import path from 'node:path';
import { promisify } from 'node:util';
import type { ExtentCapabilityId, ExtentCommandResult, ExtentStatus } from '$lib/domain/types';

const execFileAsync = promisify(execFile);

export const READ_ONLY_CAPABILITIES: readonly ExtentCapabilityId[] = [
	'version',
	'scan',
	'analyze',
	'plan',
	'cardinality',
	'verify',
	'doctor',
	'score',
	'stack-status',
	'report',
	'report-browser',
	'baseline',
	'smoke',
	'instrument-dry-run'
];

export const MUTATING_CAPABILITIES: readonly ExtentCapabilityId[] = [
	'apply',
	'apply-undo',
	'deps',
	'stack-up',
	'stack-down',
	'instrument-apply',
	'instrument-undo'
];

const ALLOWED_CAPABILITIES: readonly ExtentCapabilityId[] = [
	...READ_ONLY_CAPABILITIES,
	...MUTATING_CAPABILITIES
];

const PROFILES = ['minimal', 'full', 'high-cardinality-safe', 'low-resource', 'report-heavy', 'no-docker'] as const;
const MODES = ['zero-code', 'bootstrap', 'deep'] as const;

export interface ExtentRunOptions {
	service?: string;
	window?: string;
	url?: string;
	local?: boolean;
	browser?: boolean;
	soak?: string;
	concurrency?: number;
	rate?: number;
	compare?: string;
	profile?: string;
	force?: boolean;
	mode?: string;
	entrypoint?: string;
	experimental?: boolean;
	branch?: string;
	wait?: boolean;
	apdexT?: string;
	prometheus?: string;
	tempo?: string;
	loki?: string;
	confirm?: boolean;
	binOverride?: string;
	repoOverride?: string;
}

export function isExtentCapability(value: string): value is ExtentCapabilityId {
	return (ALLOWED_CAPABILITIES as readonly string[]).includes(value);
}

export function isMutatingCapability(value: ExtentCapabilityId): boolean {
	return (MUTATING_CAPABILITIES as readonly string[]).includes(value);
}

export function validateServiceName(value: string): string {
	const trimmed = value.trim();
	if (!/^[a-zA-Z0-9._-]{1,64}$/.test(trimmed)) {
		throw new Error('Invalid service name: use 1-64 alphanumeric, dot, underscore, or hyphen characters.');
	}
	return trimmed;
}

export function validateWindow(value: string): string {
	const trimmed = value.trim();
	if (!/^[0-9]{1,4}(s|m|h|d)$/.test(trimmed)) {
		throw new Error('Invalid window: expected duration like 15m, 1h, or 30s.');
	}
	return trimmed;
}

export function validateSoakDuration(value: string): string {
	const trimmed = value.trim();
	if (!/^[0-9]{1,4}(ms|s|m)$/.test(trimmed)) {
		throw new Error('Invalid soak duration: expected 1s..30m.');
	}
	return trimmed;
}

export function validateConcurrency(value: number): number {
	if (!Number.isInteger(value) || value < 1 || value > 64) {
		throw new Error('Invalid concurrency: must be an integer between 1 and 64.');
	}
	return value;
}

export function validateRate(value: number): number {
	if (!Number.isFinite(value) || value < 0 || value > 10000) {
		throw new Error('Invalid rate: must be between 0 and 10000 rps.');
	}
	return value;
}

export function validateProfile(value: string): string {
	const trimmed = value.trim();
	if (!(PROFILES as readonly string[]).includes(trimmed)) {
		throw new Error(`Invalid profile: expected one of ${PROFILES.join(', ')}.`);
	}
	return trimmed;
}

export function validateMode(value: string): string {
	const trimmed = value.trim();
	if (!(MODES as readonly string[]).includes(trimmed)) {
		throw new Error(`Invalid mode: expected one of ${MODES.join(', ')}.`);
	}
	return trimmed;
}

export function validateCompare(value: string): string {
	const trimmed = value.trim();
	if (trimmed === 'baseline') return 'baseline';
	if (trimmed.includes('..') || !/^[a-zA-Z0-9._/-]{1,128}$/.test(trimmed)) {
		throw new Error('Invalid compare target: use "baseline" or a safe relative path.');
	}
	return trimmed;
}

export function validateHttpUrl(value: string): string {
	const trimmed = value.trim();
	const parsed = new URL(trimmed);
	if (parsed.protocol !== 'http:' && parsed.protocol !== 'https:') {
		throw new Error('Invalid URL protocol: only http and https are allowed.');
	}
	return parsed.toString().replace(/\/$/, '');
}

export function resolveExtentBinary(override?: string): string {
	const trimmed = override?.trim();
	if (trimmed) return trimmed;
	const candidate = process.platform === 'win32'
		? path.resolve(process.cwd(), '..', 'extent.exe')
		: path.resolve(process.cwd(), '..', 'extent');
	if (existsSync(candidate)) {
		return candidate;
	}
	return process.platform === 'win32' ? 'extent.exe' : 'extent';
}

export function resolveExtentRepo(override?: string): string {
	const trimmed = override?.trim() || process.env.EXTENT_REPO?.trim();
	if (trimmed) return path.resolve(trimmed);
	return path.resolve(process.cwd(), '..');
}

function appendTelemetryUrls(args: string[], opts: ExtentRunOptions, includeTempoLoki: boolean) {
	if (opts.prometheus && opts.prometheus.trim()) {
		args.push('--prometheus', validateHttpUrl(opts.prometheus));
	}
	if (includeTempoLoki) {
		if (opts.tempo && opts.tempo.trim()) {
			args.push('--tempo', validateHttpUrl(opts.tempo));
		}
		if (opts.loki && opts.loki.trim()) {
			args.push('--loki', validateHttpUrl(opts.loki));
		}
	}
}

export function buildArgs(capability: ExtentCapabilityId, repo: string, opts: ExtentRunOptions): string[] {
	if (capability === 'stack-status') {
		return ['stack', 'status', '--json', repo];
	}
	if (capability === 'stack-up') {
		return ['stack', 'up', opts.wait ? '--wait=true' : '--wait=false', repo];
	}
	if (capability === 'stack-down') {
		return ['stack', 'down', repo];
	}
	if (capability === 'apply') {
		const args = ['apply', '--json'];
		if (opts.branch && opts.branch.trim()) {
			args.push('--branch', validateServiceName(opts.branch));
		}
		if (opts.profile && opts.profile.trim()) {
			args.push('--profile', validateProfile(opts.profile));
		}
		if (opts.force) {
			args.push('--force');
		}
		args.push(repo);
		return args;
	}
	if (capability === 'apply-undo') {
		return ['apply', '--undo', '--json', repo];
	}
	if (capability === 'deps') {
		return ['deps', '--install', repo];
	}
	if (capability === 'instrument-dry-run' || capability === 'instrument-apply' || capability === 'instrument-undo') {
		const args = ['instrument', '--json'];
		if (opts.mode && opts.mode.trim()) {
			args.push('--mode', validateMode(opts.mode));
		}
		if (opts.entrypoint && opts.entrypoint.trim()) {
			args.push('--entrypoint', opts.entrypoint.trim());
		}
		if (opts.experimental) {
			args.push('--experimental');
		}
		if (opts.force) {
			args.push('--force');
		}
		if (capability === 'instrument-dry-run') args.push('--dry-run');
		if (capability === 'instrument-apply') args.push('--apply');
		if (capability === 'instrument-undo') args.push('--undo');
		args.push(repo);
		return args;
	}
	if (capability === 'version') {
		return ['version', '--json'];
	}

	const args: string[] = [capability, '--json'];

	if (capability === 'scan' || capability === 'analyze' || capability === 'plan') {
		args.push(repo);
		return args;
	}

	if (capability === 'cardinality') {
		appendTelemetryUrls(args, opts, false);
		args.push(repo);
		return args;
	}

	if (capability === 'score') {
		if (opts.service && opts.service.trim()) {
			args.push('--service', validateServiceName(opts.service));
		}
		appendTelemetryUrls(args, opts, true);
		return args;
	}

	if (capability === 'verify' || capability === 'doctor') {
		if (opts.service && opts.service.trim()) {
			args.push('--service', validateServiceName(opts.service));
		}
		appendTelemetryUrls(args, opts, true);
		if (opts.url && opts.url.trim()) {
			args.push('--url', validateHttpUrl(opts.url));
		}
		if (opts.local) {
			args.push('--local');
		}
		args.push(repo);
		return args;
	}

	if (capability === 'smoke') {
		if (!opts.url || !opts.url.trim()) {
			throw new Error('Smoke capability requires a target --url.');
		}
		args.push('--url', validateHttpUrl(opts.url));
		if (opts.service && opts.service.trim()) {
			args.push('--service', validateServiceName(opts.service));
		}
		if (opts.local) args.push('--local');
		appendTelemetryUrls(args, opts, true);
		if (opts.soak && opts.soak.trim()) {
			args.push('--duration', validateSoakDuration(opts.soak));
		}
		if (opts.concurrency !== undefined) {
			args.push('--concurrency', String(validateConcurrency(opts.concurrency)));
		}
		if (opts.rate !== undefined) {
			args.push('--rate', String(validateRate(opts.rate)));
		}
		return args;
	}

	if (capability === 'report' || capability === 'report-browser' || capability === 'baseline') {
		const cmd = capability === 'report-browser' ? 'report' : capability;
		const fullArgs: string[] = [cmd, '--json'];
		if (opts.service && opts.service.trim()) {
			fullArgs.push('--service', validateServiceName(opts.service));
		}
		if (opts.window && opts.window.trim()) {
			fullArgs.push('--last', validateWindow(opts.window));
		}
		appendTelemetryUrls(fullArgs, opts, true);
		if ((capability === 'report' || capability === 'report-browser') && opts.compare && opts.compare.trim()) {
			fullArgs.push('--compare', validateCompare(opts.compare));
		}
		const useLocal = opts.local || capability === 'report-browser';
		if (useLocal) {
			if (!opts.url || !opts.url.trim()) {
				throw new Error('Local/browser report requires a target --url.');
			}
			fullArgs.push('--local', '--url', validateHttpUrl(opts.url));
		} else if (opts.url && opts.url.trim()) {
			fullArgs.push('--url', validateHttpUrl(opts.url));
		}
		if (capability === 'report-browser' || opts.browser) {
			fullArgs.push('--browser');
		}
		if (opts.apdexT && opts.apdexT.trim()) {
			fullArgs.push('--apdex-t', validateWindow(opts.apdexT));
		}
		if (opts.soak && opts.soak.trim()) {
			fullArgs.push('--soak', validateSoakDuration(opts.soak));
		}
		if (opts.concurrency !== undefined) {
			fullArgs.push('--concurrency', String(validateConcurrency(opts.concurrency)));
		}
		if (opts.rate !== undefined) {
			fullArgs.push('--rate', String(validateRate(opts.rate)));
		}
		fullArgs.push(repo);
		return fullArgs;
	}

	args.push(repo);
	return args;
}

function tryParseJson(raw: string): Record<string, unknown> | null {
	const trimmed = raw.trim();
	if (!trimmed) return null;
	try {
		const parsed = JSON.parse(trimmed);
		if (parsed && typeof parsed === 'object' && !Array.isArray(parsed)) {
			return parsed as Record<string, unknown>;
		}
		return null;
	} catch {
		return null;
	}
}

export async function runExtentCapability(
	capability: ExtentCapabilityId,
	opts: ExtentRunOptions = {}
): Promise<ExtentCommandResult> {
	if (!isExtentCapability(capability)) {
		throw new Error(`Unsupported Extent capability: ${capability}`);
	}
	if (isMutatingCapability(capability) && opts.confirm !== true) {
		throw new Error(`Mutating capability "${capability}" requires explicit confirmation.`);
	}

	const bin = resolveExtentBinary(opts.binOverride);
	const repo = resolveExtentRepo(opts.repoOverride);
	const args = buildArgs(capability, repo, opts);
	const timeoutMs =
		capability === 'report' ||
		capability === 'report-browser' ||
		capability === 'smoke' ||
		capability === 'baseline' ||
		capability === 'stack-up'
			? 60000
			: 15000;
	const start = Date.now();
	const executedAt = new Date().toISOString();

	let stdout = '';
	let stderr = '';
	let exitCode = 0;

	try {
		const res = await execFileAsync(bin, args, {
			cwd: repo,
			timeout: timeoutMs,
			maxBuffer: 4 * 1024 * 1024,
			shell: false,
			windowsHide: true
		});
		stdout = res.stdout ?? '';
		stderr = res.stderr ?? '';
	} catch (err: unknown) {
		const execErr = err as { code?: number | string; stdout?: string; stderr?: string; message?: string };
		stdout = execErr.stdout ?? '';
		stderr = execErr.stderr ?? execErr.message ?? '';
		exitCode = typeof execErr.code === 'number' ? execErr.code : 1;
	}

	const durationMs = Date.now() - start;
	const data = tryParseJson(stdout);
	const schema = data && typeof data.schema === 'string' ? data.schema : null;
	const ok = exitCode === 0 && (data === null || data.ok !== false);

	return {
		ok,
		capability,
		command: `extent ${args.join(' ')}`,
		exitCode,
		durationMs,
		schema,
		data,
		stdout: stdout.trim(),
		stderr: stderr.trim(),
		executedAt
	};
}

export async function getExtentStatus(binOverride?: string, repoOverride?: string): Promise<ExtentStatus> {
	const bin = resolveExtentBinary(binOverride);
	const repo = resolveExtentRepo(repoOverride);
	const res = await runExtentCapability('version', { binOverride: bin, repoOverride: repo });
	const payload = res.data ?? {};
	return {
		available: res.exitCode === 0 && res.schema === 'extent.version/v1',
		binaryPath: bin,
		repoPath: repo,
		version: typeof payload.version === 'string' ? payload.version : 'unavailable',
		commit: typeof payload.commit === 'string' ? payload.commit : 'unknown',
		go: typeof payload.go === 'string' ? payload.go : 'unknown',
		os: typeof payload.os === 'string' ? payload.os : process.platform,
		arch: typeof payload.arch === 'string' ? payload.arch : process.arch,
		capabilities: [...ALLOWED_CAPABILITIES],
		mutatingCapabilities: [...MUTATING_CAPABILITIES]
	};
}
