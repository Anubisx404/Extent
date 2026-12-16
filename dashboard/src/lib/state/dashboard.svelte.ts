import { getContext, setContext } from 'svelte';
import { applyCapabilityResult } from '$lib/domain/hydrate';
import type {
	CommandId,
	DashboardData,
	DossierContent,
	ExtentCapabilityId,
	ExtentCommandResult,
	LocalTelemetryStatus,
	OverlayId
} from '$lib/domain/types';

const DASHBOARD_CTX = Symbol('dashboard-controller');

export interface CliRunPayload {
	service?: string;
	window?: string;
	url?: string;
	local?: boolean;
	browser?: boolean;
	soak?: string;
	concurrency?: number;
	rate?: number;
	compare?: string;
	journey?: string;
	apdexT?: string;
	profile?: string;
	force?: boolean;
	mode?: string;
	prometheus?: string;
	tempo?: string;
	loki?: string;
	confirm?: boolean;
}

export interface RunnerConfig {
	service: string;
	windowVal: string;
	targetUrl: string;
	soak: string;
	concurrency: number;
	rate: string | number | null;
	compare: string;
	journey: string;
	apdexT: string;
	profile: string;
	prometheus: string;
	tempo: string;
	loki: string;
}

function safeTrim(value: unknown): string {
	return value == null ? '' : String(value).trim();
}

const RUNNER_STORAGE_KEY = 'extent.runner.v1';

export class DashboardController {
	viewMode = $state<'live' | 'specimen'>('live');
	liveData = $state<DashboardData>(undefined as unknown as DashboardData);
	specimenData = $state<DashboardData>(undefined as unknown as DashboardData);
	activeOverlay = $state<OverlayId | null>(null);
	customDossier = $state<DossierContent | null>(null);
	activeCommand = $state<CommandId>('verify');
	runningCapability = $state<ExtentCapabilityId | 'run-all' | null>(null);
	lastCliResult = $state<ExtentCommandResult | null>(null);
	runHistory = $state<ExtentCommandResult[]>([]);
	cliError = $state<string | null>(null);
	localTelemetry = $state<LocalTelemetryStatus | null>(null);
	telemetryBusy = $state(false);
	selectedRoute = $state<string | null>(null);
	probedEndpoints = $state<string[]>([]);
	runnerConfig = $state<RunnerConfig>({
		service: '',
		windowVal: '30m',
		targetUrl: '',
		soak: '2s',
		concurrency: 4,
		rate: '',
		compare: '',
		journey: '',
		apdexT: '500ms',
		profile: 'full',
		prometheus: 'http://localhost:9090',
		tempo: '',
		loki: ''
	});

	constructor(
		initialWorkspace: DashboardData,
		initialSpecimen: DashboardData,
		initialTelemetry: LocalTelemetryStatus | null = null
	) {
		this.liveData = initialWorkspace;
		this.specimenData = initialSpecimen;
		this.localTelemetry = initialTelemetry;

		const defaultSvc = initialWorkspace.serviceName || 'checkout';
		let saved: Partial<RunnerConfig> = {};
		if (typeof window !== 'undefined' && window.localStorage) {
			try {
				const raw = window.localStorage.getItem(RUNNER_STORAGE_KEY);
				if (raw) {
					saved = JSON.parse(raw) as Partial<RunnerConfig>;
				}
			} catch {}
		}
		this.runnerConfig = {
			service: saved.service || defaultSvc,
			windowVal: saved.windowVal || '30m',
			targetUrl: saved.targetUrl || '',
			soak: saved.soak || '2s',
			concurrency: typeof saved.concurrency === 'number' ? saved.concurrency : 4,
			rate: saved.rate ?? '',
			compare: saved.compare || '',
			journey: saved.journey || '',
			apdexT: saved.apdexT || '500ms',
			profile: saved.profile || 'full',
			prometheus: saved.prometheus || (initialTelemetry?.running ? initialTelemetry.prometheusUrl : 'http://localhost:9090'),
			tempo: saved.tempo ?? (initialTelemetry?.running ? initialTelemetry.tempoUrl : ''),
			loki: saved.loki ?? (initialTelemetry?.running ? initialTelemetry.lokiUrl : '')
		};
	}

	saveRunnerConfig = () => {
		if (typeof window === 'undefined' || !window.localStorage) return;
		try {
			window.localStorage.setItem(RUNNER_STORAGE_KEY, JSON.stringify(this.runnerConfig));
		} catch {}
	};

	selectRoute = (route: string | null) => {
		this.selectedRoute = route;
	};

	refreshLocalTelemetry = async () => {
		try {
			const resp = await fetch('/api/extent/telemetry/status');
			if (!resp.ok) return;
			this.localTelemetry = (await resp.json()) as LocalTelemetryStatus;
		} catch {}
	};

	startLocalTelemetry = async (): Promise<LocalTelemetryStatus | null> => {
		this.telemetryBusy = true;
		this.cliError = null;
		try {
			const resp = await fetch('/api/extent/telemetry/start', { method: 'POST' });
			const body = (await resp.json()) as LocalTelemetryStatus & { error?: string };
			if (!resp.ok) {
				this.cliError = body.error ?? `Failed to start local telemetry (${resp.status})`;
				return null;
			}
			this.localTelemetry = body;
			return body;
		} catch (err: unknown) {
			this.cliError = err instanceof Error ? err.message : 'Failed to start local telemetry.';
			return null;
		} finally {
			this.telemetryBusy = false;
		}
	};

	stopLocalTelemetry = async (): Promise<LocalTelemetryStatus | null> => {
		this.telemetryBusy = true;
		this.cliError = null;
		try {
			const resp = await fetch('/api/extent/telemetry/stop', { method: 'POST' });
			const body = (await resp.json()) as LocalTelemetryStatus & { error?: string };
			if (!resp.ok) {
				this.cliError = body.error ?? `Failed to stop local telemetry (${resp.status})`;
				return null;
			}
			this.localTelemetry = body;
			return body;
		} catch (err: unknown) {
			this.cliError = err instanceof Error ? err.message : 'Failed to stop local telemetry.';
			return null;
		} finally {
			this.telemetryBusy = false;
		}
	};

	get activeData(): DashboardData {
		return this.viewMode === 'specimen' ? this.specimenData : this.liveData;
	}

	toggleViewMode = () => {
		this.viewMode = this.viewMode === 'live' ? 'specimen' : 'live';
	};

	setViewMode = (mode: 'live' | 'specimen') => {
		this.viewMode = mode;
	};

	openOverlay = (id: OverlayId) => {
		this.customDossier = null;
		this.activeOverlay = id;
	};

	openCustomDossier = (dossier: DossierContent) => {
		this.activeOverlay = null;
		this.customDossier = dossier;
	};

	openCliDossier = (res: ExtentCommandResult) => {
		const preview = res.stdout || res.stderr || '(no output)';
		this.openCustomDossier({
			id: 'warning',
			eyebrow: `EXTENT CLI · EXIT ${res.exitCode} · ${res.durationMs}ms`,
			title: res.command,
			rows: [
				{ label: 'SCHEMA', value: res.schema ?? 'none' },
				{ label: 'STATUS', value: res.ok ? 'OK (0 errors)' : `DIAGNOSTIC EXIT ${res.exitCode}` },
				{ label: 'EXECUTED AT', value: res.executedAt },
				{ label: 'OUTPUT', value: preview }
			],
			note: res.stderr ? `stderr: ${res.stderr}` : undefined
		});
	};

	closeOverlay = () => {
		this.activeOverlay = null;
		this.customDossier = null;
	};

	selectCommand = (id: CommandId) => {
		this.activeCommand = id;
	};

	runCapability = async (capability: ExtentCapabilityId, payload: CliRunPayload = {}): Promise<ExtentCommandResult | null> => {
		this.runningCapability = capability;
		this.cliError = null;
		const controller = new AbortController();
		const timer = setTimeout(() => controller.abort(), 75000);
		try {
			const resp = await fetch('/api/extent/run', {
				method: 'POST',
				headers: { 'Content-Type': 'application/json' },
				body: JSON.stringify({ capability, ...payload }),
				signal: controller.signal
			});
			const jsonBody = (await resp.json()) as ExtentCommandResult & { error?: string };
			if (!resp.ok) {
				this.cliError = jsonBody.error ?? `Request failed (${resp.status})`;
				return null;
			}
			this.lastCliResult = jsonBody;
			this.runHistory = [jsonBody, ...this.runHistory].slice(0, 20);
			this.liveData = applyCapabilityResult(this.liveData, jsonBody);
			this.selectedRoute = null;
			this.viewMode = 'live';
			void this.refreshLocalTelemetry();
			return jsonBody;
		} catch (err: unknown) {
			if (err instanceof DOMException && err.name === 'AbortError') {
				this.cliError = `Extent CLI request timed out after 75s (${capability}).`;
			} else {
				this.cliError = err instanceof Error ? err.message : 'Network error running Extent CLI.';
			}
			return null;
		} finally {
			clearTimeout(timer);
			this.runningCapability = null;
		}
	};

	runAllEndpoints = async (): Promise<boolean> => {
		this.runningCapability = 'run-all';
		this.cliError = null;
		const controller = new AbortController();
		const timer = setTimeout(() => controller.abort(), 90000);
		try {
			this.saveRunnerConfig();
			const cfg = this.runnerConfig;
			const rawRate = safeTrim(cfg.rate);
			const parsedRate = rawRate !== '' ? Number(rawRate) : undefined;
			const resp = await fetch('/api/extent/run-all', {
				method: 'POST',
				headers: { 'Content-Type': 'application/json' },
				body: JSON.stringify({
					service: safeTrim(cfg.service) || undefined,
					window: safeTrim(cfg.windowVal) || undefined,
					url: safeTrim(cfg.targetUrl) || undefined,
					soak: safeTrim(cfg.soak) || '2s',
					concurrency: Number(cfg.concurrency) || 4,
					rate: parsedRate !== undefined && Number.isFinite(parsedRate) ? parsedRate : undefined,
					compare: safeTrim(cfg.compare) || undefined,
					journey: safeTrim(cfg.journey) || undefined,
					apdexT: safeTrim(cfg.apdexT) || undefined,
					prometheus: safeTrim(cfg.prometheus) || undefined,
					tempo: safeTrim(cfg.tempo) || undefined,
					loki: safeTrim(cfg.loki) || undefined
				}),
				signal: controller.signal
			});
			const body = (await resp.json()) as {
				ok?: boolean;
				error?: string;
				probedEndpoints?: string[];
				telemetry?: LocalTelemetryStatus;
				results?: ExtentCommandResult[];
			};
			if (!resp.ok) {
				this.cliError = body.error ?? `Run All failed (${resp.status})`;
				return false;
			}
			if (Array.isArray(body.probedEndpoints)) {
				this.probedEndpoints = body.probedEndpoints;
			}
			if (body.telemetry) {
				this.localTelemetry = body.telemetry;
				if (body.telemetry.running) {
					this.runnerConfig.prometheus = body.telemetry.prometheusUrl;
					this.runnerConfig.tempo = body.telemetry.tempoUrl;
					this.runnerConfig.loki = body.telemetry.lokiUrl;
					this.saveRunnerConfig();
				}
			}
			if (Array.isArray(body.results)) {
				let updated = this.liveData;
				for (const item of body.results) {
					updated = applyCapabilityResult(updated, item);
					this.runHistory = [item, ...this.runHistory].slice(0, 20);
					this.lastCliResult = item;
				}
				this.liveData = updated;
				this.selectedRoute = null;
				this.viewMode = 'live';
			}
			return Boolean(body.ok);
		} catch (err: unknown) {
			if (err instanceof DOMException && err.name === 'AbortError') {
				this.cliError = 'Run All Endpoints timed out after 90s.';
			} else {
				this.cliError = err instanceof Error ? err.message : 'Network error running full endpoint suite.';
			}
			return false;
		} finally {
			clearTimeout(timer);
			this.runningCapability = null;
		}
	};

	refreshWorkspace = async () => {
		this.cliError = null;
		try {
			const resp = await fetch('/api/extent/workspace');
			if (!resp.ok) return;
			const body = (await resp.json()) as { dashboard?: DashboardData };
			if (body.dashboard) {
				this.liveData = body.dashboard;
				this.viewMode = 'live';
			}
		} catch (err: unknown) {
			this.cliError = err instanceof Error ? err.message : 'Failed to refresh workspace.';
		}
	};
}

export function createDashboardContext(
	initialWorkspace: DashboardData,
	initialSpecimen: DashboardData,
	initialTelemetry: LocalTelemetryStatus | null = null
): DashboardController {
	const ctrl = new DashboardController(initialWorkspace, initialSpecimen, initialTelemetry);
	setContext(DASHBOARD_CTX, ctrl);
	return ctrl;
}

export function useDashboard(): DashboardController {
	return getContext<DashboardController>(DASHBOARD_CTX);
}
