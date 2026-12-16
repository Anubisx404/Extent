<script lang="ts">
	import type { DashboardData, ExtentStatus } from '$lib/domain/types';
	import { useDashboard } from '$lib/state/dashboard.svelte';

	let { data, extentStatus }: { data: DashboardData; extentStatus?: ExtentStatus } = $props();
	const ctrl = useDashboard();

	function inspectCli() {
		if (!extentStatus) return;
		ctrl.openCustomDossier({
			id: 'warning',
			eyebrow: extentStatus.available ? 'EXTENT CLI · CONNECTED' : 'EXTENT CLI · UNAVAILABLE',
			title: `Extent ${extentStatus.version}`,
			rows: [
				{ label: 'BINARY PATH', value: extentStatus.binaryPath },
				{ label: 'TARGET REPOSITORY', value: extentStatus.repoPath },
				{ label: 'RUNTIME / ARCH', value: `${extentStatus.go} · ${extentStatus.os}/${extentStatus.arch}` },
				{ label: 'DETECTED FRAMEWORKS', value: data.projectMeta.frameworks.join(', ') || 'none' }
			],
			note: `Active mode: ${ctrl.viewMode.toUpperCase()} (${data.dataOrigin})`
		});
	}
</script>

<header class="topbar">
	<div class="brand">
		<img src="/app_icon_96.png" alt="Extent" width="40" height="40" />
		<div>
			<div class="brand-name display">EXTENT</div>
			<div class="brand-sub micro-label">Observability console</div>
		</div>
	</div>

	<div class="facts">
		<div class="fact">
			<span class="fact-k micro-label">Target service</span>
			<span class="fact-v display">{data.serviceName}</span>
		</div>
		<div class="fact">
			<span class="fact-k micro-label">Window</span>
			<span class="fact-v display">{data.window}</span>
		</div>
		<div class="fact">
			<span class="fact-k micro-label">Updated</span>
			<span class="fact-v display">{data.retrievedAt}</span>
		</div>
		<div class="fact">
			<span class="fact-k micro-label">Exit code</span>
			<span class="fact-v display">{data.exitCodeLabel}</span>
		</div>
		<a class="fact fact-link" href="/audit">
			<span class="fact-k micro-label">Score</span>
			<span class="fact-v display">
				{data.audit.scoreMeasured ? `${data.telemetryScore}/100 · ${data.telemetryGrade}` : data.telemetryGrade}
			</span>
		</a>
		<button type="button" class="fact fact-btn" onclick={ctrl.toggleViewMode} title="Switch between Live Workspace and Specimen Demo">
			<span class="fact-k micro-label">
				<span class="beacon" class:specimen={ctrl.viewMode === 'specimen'}></span>
				Data mode
			</span>
			<span class="fact-v display">{ctrl.viewMode === 'live' ? 'LIVE' : 'SPECIMEN'} · {data.dataOrigin}</span>
		</button>
		{#if extentStatus}
			<button type="button" class="fact fact-btn" onclick={inspectCli} title="Inspect Extent CLI binary">
				<span class="fact-k micro-label">Extent CLI</span>
				<span class="fact-v display">{extentStatus.available ? 'READY' : 'OFFLINE'}</span>
			</button>
		{/if}
		<button
			type="button"
			class="fact fact-btn"
			disabled={ctrl.telemetryBusy}
			onclick={() => (ctrl.localTelemetry?.running ? ctrl.stopLocalTelemetry() : ctrl.startLocalTelemetry())}
			title="Start or stop built-in Docker-free OTLP, Prometheus, Tempo, and Loki"
		>
			<span class="fact-k micro-label">
				<span class="beacon" class:specimen={!ctrl.localTelemetry?.running}></span>
				Local Telemetry
			</span>
			<span class="fact-v display">
				{#if ctrl.telemetryBusy}
					WORKING…
				{:else if ctrl.localTelemetry?.running}
					ON · STOP
				{:else}
					OFF · START
				{/if}
			</span>
		</button>
		<a class="fact fact-link run-cta" href="/methods">
			<span class="fact-k micro-label">Control plane</span>
			<span class="fact-v display">Run Extent ▸</span>
		</a>
	</div>

	<button type="button" class="health-box" onclick={() => ctrl.openOverlay('warning')}>
		<span class="health-swatch hatch-pattern-accent" aria-hidden="true"></span>
		<span class="health-meta">
			<span class="health-k micro-label">Health status:</span>
			<span class="health-v display">{data.healthStatus}</span>
		</span>
	</button>
</header>

<style>
	.topbar {
		height: var(--bar-h);
		background: var(--chrome);
		color: var(--on-chrome);
		border-bottom: 2px solid var(--accent);
		display: flex;
		align-items: stretch;
		position: sticky;
		top: 0;
		z-index: 30;
	}

	.brand {
		width: var(--rail-w);
		flex-shrink: 0;
		padding: 0 24px;
		border-right: 1px solid var(--ink-2);
		display: flex;
		align-items: center;
		gap: 12px;
	}

	.brand-name {
		font-size: 20px;
		font-weight: 600;
		letter-spacing: 0.24em;
		line-height: 1.1;
	}

	.brand-sub {
		color: var(--accent);
		font-size: 10px;
		margin-top: 2px;
	}

	.facts {
		flex: 1;
		display: flex;
		align-items: stretch;
		min-width: 0;
		overflow-x: auto;
	}

	.fact {
		padding: 12px 16px;
		display: flex;
		flex-direction: column;
		justify-content: center;
		border-right: 1px solid rgba(97, 79, 66, 0.45);
		white-space: nowrap;
	}

	.fact-link:hover,
	.fact-btn:hover {
		background: rgba(140, 201, 230, 0.12);
	}

	.fact-btn {
		text-align: left;
	}

	.run-cta .fact-v {
		color: var(--accent);
	}

	.fact-k {
		color: var(--accent);
		font-size: 10px;
		display: flex;
		align-items: center;
		gap: 6px;
	}

	.fact-v {
		font-size: 15px;
		color: var(--on-chrome);
		margin-top: 2px;
	}

	.beacon {
		width: 8px;
		height: 8px;
		border-radius: 50%;
		background: var(--accent);
		display: inline-block;
	}

	.beacon.specimen {
		background: var(--ink-3);
	}

	.health-box {
		width: 240px;
		flex-shrink: 0;
		padding: 0 20px;
		border-left: 1px solid var(--ink-2);
		display: flex;
		align-items: center;
		gap: 14px;
		text-align: left;
	}

	.health-box:hover {
		background: rgba(140, 201, 230, 0.12);
	}

	.health-swatch {
		width: 28px;
		height: 28px;
		border: 2px solid var(--accent);
		flex-shrink: 0;
	}

	.health-meta {
		display: flex;
		flex-direction: column;
	}

	.health-k {
		color: var(--on-chrome);
		font-size: 10px;
	}

	.health-v {
		color: var(--accent);
		font-size: 22px;
		font-weight: 600;
		letter-spacing: 0.06em;
		line-height: 1.05;
	}
</style>
