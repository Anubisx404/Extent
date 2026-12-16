<script lang="ts">
	import { useDashboard } from '$lib/state/dashboard.svelte';
	import PageHeader from '$lib/components/shell/PageHeader.svelte';
	import BoardPanel from '$lib/components/shell/BoardPanel.svelte';
	import DataTable from '$lib/components/primitives/DataTable.svelte';
	import KpiTile from '$lib/components/primitives/KpiTile.svelte';
	import LatencyRulerLive from '$lib/components/charts/LatencyRulerLive.svelte';
	import CpuWaffleLive from '$lib/components/charts/CpuWaffleLive.svelte';
	import PoolSlotsLive from '$lib/components/charts/PoolSlotsLive.svelte';
	import WebVitalsStrip from '$lib/components/charts/WebVitalsStrip.svelte';
	import NetworkTimingStrip from '$lib/components/charts/NetworkTimingStrip.svelte';
	import FullStackLayersGrid from '$lib/components/charts/FullStackLayersGrid.svelte';
	import PercentilesPanel from '$lib/components/charts/PercentilesPanel.svelte';

	const ctrl = useDashboard();
	const d = $derived(ctrl.activeData);
</script>

<PageHeader
	index="02"
	title="Measurements"
	purpose="Prometheus latency, CPU and saturation signals for the target service."
	meta="PROMETHEUS · {d.window.toUpperCase()} · {d.signalStatus.prometheus.toUpperCase()}"
/>

<div class="board">
	<BoardPanel title="Latency" figure="Fig. 1 — p95 on a log scale" span={8}>
		<div class="path mono">{d.slowestPath}</div>
		<LatencyRulerLive httpMs={d.httpP95Ms} dbMs={d.dbP95Ms} measured={d.latencyMeasured} />

		<h3 class="section-heading">Measurements</h3>
		{#if d.measurements.length === 0}
			<p class="empty">No measurements collected yet. Run extent report on Methods (09).</p>
		{:else}
			<DataTable
				columns={[
					{ key: 'metric', label: 'METRIC', kind: 'text' },
					{ key: 'status', label: 'STATUS', kind: 'chip' },
					{ key: 'valueUnit', label: 'VALUE / UNIT', kind: 'mono' },
					{ key: 'scope', label: 'SCOPE', kind: 'mono' },
					{ key: 'source', label: 'SOURCE', kind: 'mono' }
				]}
				rows={d.measurements}
			/>
		{/if}

		<h3 class="section-heading">Metric evidence</h3>
		{#if d.metricEvidence.length === 0}
			<p class="empty">No Prometheus metric samples in this run.</p>
		{:else}
			<DataTable
				columns={[
					{ key: 'name', label: 'METRIC NAME', kind: 'mono' },
					{ key: 'valueUnit', label: 'VALUE / UNIT', kind: 'num' },
					{ key: 'labels', label: 'LABELS', kind: 'mono' }
				]}
				rows={d.metricEvidence}
			/>
		{/if}
	</BoardPanel>

	<BoardPanel title="CPU pressure" figure="Fig. 4 — 1 cell = 1%" span={4}>
		<CpuWaffleLive containerPct={d.containerCpu} hostPct={d.hostCpu} measured={d.cpuMeasured} />
		<h3 class="section-heading">Saturation · Fig. 5</h3>
		<PoolSlotsLive
			active={d.pool.active}
			idle={d.pool.idle}
			waiting={d.pool.waiting}
			measured={d.poolMeasured}
		/>
		<div class="kpi-grid">
			<KpiTile label="Pool active" value={d.poolMeasured ? d.pool.active : '—'} />
			<KpiTile label="Pool idle" value={d.poolMeasured ? d.pool.idle : '—'} />
			<KpiTile label="Pool waiting" value={d.poolMeasured ? d.pool.waiting : '—'} />
			<KpiTile label="HTTP 429" value={d.pool.http429} />
			<KpiTile label="Queue lag" value={d.pool.queueLag} />
			<KpiTile label="Mem growth" value={d.pool.memGrowth} />
		</div>
	</BoardPanel>
</div>

<div class="board">
	<BoardPanel title="Percentiles & route latency" figure="Fig. 1b — P50 / P95 / P99 distribution" span={12}>
		<PercentilesPanel percentiles={d.percentiles} routeLatencies={d.routeLatencies} />
	</BoardPanel>

	<BoardPanel title="Browser Core Web Vitals (Layer 7)" figure="Chromium CDP PerformanceObserver" span={12}>
		<WebVitalsStrip frontend={d.layers?.frontend} />
	</BoardPanel>

	<BoardPanel title="Network & Edge (Layer 2) & Full-Stack Layers" figure="DNS · TCP · TLS · Cache · 8-Layer Coverage" span={12}>
		<NetworkTimingStrip network={d.layers?.networkEdge} />
		<h3 class="section-heading">8-Layer Coverage</h3>
		<FullStackLayersGrid layers={d.layers} />
	</BoardPanel>
</div>

<style>
	.path {
		font-size: 36px;
		line-height: 1.15;
	}

	.empty {
		margin: 0;
		font-size: 13px;
		color: var(--ink-2);
	}

	.kpi-grid {
		display: grid;
		grid-template-columns: repeat(3, minmax(0, 1fr));
		gap: 18px 16px;
		margin-top: 22px;
	}
</style>
