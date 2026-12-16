import { getContext, setContext } from 'svelte';
import { applyCapabilityResult } from '$lib/domain/hydrate';
import type {
	CommandId,
	DashboardData,
	DossierContent,
	ExtentCapabilityId,
	ExtentCommandResult,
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
	profile?: string;
	force?: boolean;
	mode?: string;
	prometheus?: string;
	tempo?: string;
	loki?: string;
	confirm?: boolean;
}

export class DashboardController {
	viewMode = $state<'live' | 'specimen'>('live');
	liveData = $state<DashboardData>(undefined as unknown as DashboardData);
	specimenData = $state<DashboardData>(undefined as unknown as DashboardData);
	activeOverlay = $state<OverlayId | null>(null);
	customDossier = $state<DossierContent | null>(null);
	activeCommand = $state<CommandId>('verify');
	runningCapability = $state<ExtentCapabilityId | null>(null);
	lastCliResult = $state<ExtentCommandResult | null>(null);
	runHistory = $state<ExtentCommandResult[]>([]);
	cliError = $state<string | null>(null);

	constructor(initialWorkspace: DashboardData, initialSpecimen: DashboardData) {
		this.liveData = initialWorkspace;
		this.specimenData = initialSpecimen;
	}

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
		const preview = res.stdout.length > 650 ? res.stdout.slice(0, 650) + '…' : res.stdout || res.stderr || '(no output)';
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
		try {
			const resp = await fetch('/api/extent/run', {
				method: 'POST',
				headers: { 'Content-Type': 'application/json' },
				body: JSON.stringify({ capability, ...payload })
			});
			const jsonBody = (await resp.json()) as ExtentCommandResult & { error?: string };
			if (!resp.ok) {
				this.cliError = jsonBody.error ?? `Request failed (${resp.status})`;
				return null;
			}
			this.lastCliResult = jsonBody;
			this.runHistory = [jsonBody, ...this.runHistory].slice(0, 20);
			this.liveData = applyCapabilityResult(this.liveData, jsonBody);
			this.viewMode = 'live';
			return jsonBody;
		} catch (err: unknown) {
			this.cliError = err instanceof Error ? err.message : 'Network error running Extent CLI.';
			return null;
		} finally {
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
	initialSpecimen: DashboardData
): DashboardController {
	const ctrl = new DashboardController(initialWorkspace, initialSpecimen);
	setContext(DASHBOARD_CTX, ctrl);
	return ctrl;
}

export function useDashboard(): DashboardController {
	return getContext<DashboardController>(DASHBOARD_CTX);
}
