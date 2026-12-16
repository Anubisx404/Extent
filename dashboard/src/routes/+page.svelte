<script lang="ts">
	import { useDashboard } from '$lib/state/dashboard.svelte';
	import AlertBanner from '$lib/components/primitives/AlertBanner.svelte';
	import BoardPanel from '$lib/components/shell/BoardPanel.svelte';
	import PanelLink from '$lib/components/primitives/PanelLink.svelte';
	import KpiTile from '$lib/components/primitives/KpiTile.svelte';
	import LatencyRulerLive from '$lib/components/charts/LatencyRulerLive.svelte';
	import SignalPathLive from '$lib/components/charts/SignalPathLive.svelte';
	import CpuWaffleLive from '$lib/components/charts/CpuWaffleLive.svelte';
	import PoolSlotsLive from '$lib/components/charts/PoolSlotsLive.svelte';
	import EvidenceTallies from '$lib/components/charts/EvidenceTallies.svelte';
	import SuggestedFixes from '$lib/components/charts/SuggestedFixes.svelte';
	import WebVitalsStrip from '$lib/components/charts/WebVitalsStrip.svelte';
	import NetworkTimingStrip from '$lib/components/charts/NetworkTimingStrip.svelte';
	import FullStackLayersGrid from '$lib/components/charts/FullStackLayersGrid.svelte';

	const ctrl = useDashboard();
	const d = $derived(ctrl.activeData);
</script>

<AlertBanner warningHead={d.warningHead} />

<div class="board">
	<BoardPanel title="Slowest path" figure="Fig. 1 — p95 on a log scale" span={7}>
		<div class="path mono">{d.slowestPath}</div>
		<LatencyRulerLive httpMs={d.httpP95Ms} dbMs={d.dbP95Ms} measured={d.latencyMeasured} />
		<p class="summary">{d.summary}</p>
		<div class="scan-strip mono">
			<span>Runtimes: {d.projectMeta.runtimes.join(', ') || 'none'}</span>
			<span>Frameworks: {d.projectMeta.frameworks.join(', ') || 'none'}</span>
			<span>Entrypoints: {d.projectMeta.entrypoints.length}</span>
		</div>
		<PanelLink href="/measurements" label="Measurements" />
	</BoardPanel>

	<BoardPanel title="Signal path" figure="Fig. 2 — live OTLP flow (click nodes)" span={5}>
		<SignalPathLive serviceName={d.serviceName} signalStatus={d.signalStatus} />
		<PanelLink href="/architecture" label="Architecture" />
	</BoardPanel>

	<BoardPanel title="CPU pressure" figure="Fig. 4 — 1 cell = 1%" span={3}>
		<CpuWaffleLive containerPct={d.containerCpu} hostPct={d.hostCpu} measured={d.cpuMeasured} />
	</BoardPanel>

	<BoardPanel title="Saturation" figure="Fig. 5 — DB pool slots" span={4}>
		<PoolSlotsLive
			active={d.pool.active}
			idle={d.pool.idle}
			waiting={d.pool.waiting}
			measured={d.poolMeasured}
		/>
		<div class="pool-kpis">
			<KpiTile label="HTTP 429" value={d.pool.http429} />
			<KpiTile label="Queue lag" value={d.pool.queueLag} />
			<KpiTile label="Mem growth" value={d.pool.memGrowth} />
		</div>
	</BoardPanel>

	<BoardPanel title="Evidence" figure="Fig. 6 — 1 mark = 1 item" span={5}>
		<EvidenceTallies items={d.tallies} />
		<PanelLink href="/methods" label="Methods" />
	</BoardPanel>

	<BoardPanel title="Suggested fixes" figure="Derived from this evidence" span={12}>
		{#if d.fixes.length === 0}
			<p class="empty">No remediation findings in the active report.</p>
		{:else}
			<SuggestedFixes fixes={d.fixes} columns={2} />
		{/if}
		<PanelLink href="/findings" label="Findings" />
	</BoardPanel>

	<BoardPanel title="Browser Web Vitals (Layer 7)" figure="TTFB · FCP · LCP · INP · CLS · TBT · Hydration" span={12}>
		<WebVitalsStrip frontend={d.layers?.frontend} />
		<PanelLink href="/measurements" label="All 8 Layers" />
	</BoardPanel>

	<BoardPanel title="Network & Edge (Layer 2)" figure="DNS · TCP · TLS · TTFB · Jitter · Edge Cache" span={12}>
		<NetworkTimingStrip network={d.layers?.networkEdge} />
	</BoardPanel>

	<BoardPanel title="Full-Stack 8-Layer Matrix" figure="Bare Metal to Browser" span={12}>
		<FullStackLayersGrid layers={d.layers} />
	</BoardPanel>
</div>

<style>
	.path {
		font-size: 36px;
		line-height: 1.15;
		margin-bottom: 4px;
	}

	.summary {
		margin: 12px 0 8px;
		font-size: 16px;
		color: var(--ink-2);
	}

	.scan-strip {
		display: flex;
		flex-wrap: wrap;
		gap: 16px;
		font-size: 11px;
		color: var(--ink-2);
		padding: 6px 10px;
		background: var(--paper);
		border: 1px solid var(--rule);
		margin-bottom: 6px;
	}

	.pool-kpis {
		display: flex;
		gap: 20px;
		margin-top: 22px;
		flex-wrap: wrap;
	}

	.empty {
		margin: 0;
		font-size: 14px;
		color: var(--ink-2);
	}
</style>
