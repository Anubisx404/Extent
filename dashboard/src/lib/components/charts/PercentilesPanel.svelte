<script lang="ts">
	import type { PercentileKpi, RouteLatencyRow } from '$lib/domain/types';
	import DataTable from '$lib/components/primitives/DataTable.svelte';

	interface Props {
		percentiles: PercentileKpi[];
		routeLatencies: RouteLatencyRow[];
		onSelectRoute?: (route: string) => void;
	}

	let { percentiles, routeLatencies, onSelectRoute }: Props = $props();
</script>

<div class="pct-cards">
	{#each percentiles as kpi}
		<div class="pct-card">
			<div class="micro-label">{kpi.label}</div>
			<div class="pct-row">
				<span class="pct-val display">{kpi.value}</span>
				<span class="pct-delta mono">{kpi.delta}</span>
			</div>
		</div>
	{/each}
</div>

{#if routeLatencies.length > 0}
	<DataTable
		compact={true}
		columns={[
			{ key: 'route', label: 'ROUTE SPECIFICATION', kind: 'mono' },
			{ key: 'throughput', label: 'THROUGHPUT', kind: 'num' },
			{ key: 'p95Latency', label: 'P95 LATENCY', kind: 'num' },
			{ key: 'diagnosticTrace', label: 'DIAGNOSTIC TRACE', kind: 'mono' },
			{ key: 'status', label: 'STATUS', kind: 'chip' }
		]}
		rows={routeLatencies}
		isRowClickable={() => Boolean(onSelectRoute)}
		onRowClick={(row) => {
			if (!onSelectRoute) return;
			const raw = String((row as unknown as RouteLatencyRow).route ?? '');
			const parts = raw.split(' ');
			onSelectRoute(parts.length > 1 ? parts.slice(1).join(' ') : raw);
		}}
	/>
{/if}

<style>
	.pct-cards {
		display: grid;
		grid-template-columns: repeat(4, minmax(0, 1fr));
		gap: 16px;
		margin-bottom: 16px;
	}

	.pct-card {
		background: var(--paper);
		border: 1px solid var(--ink);
		padding: 10px 14px;
	}

	.pct-row {
		display: flex;
		justify-content: space-between;
		align-items: baseline;
		margin-top: 4px;
		gap: 8px;
	}

	.pct-val {
		font-size: 22px;
		font-weight: 600;
	}

	.pct-delta {
		font-size: 11px;
		color: var(--ink-2);
	}

	@media (max-width: 1100px) {
		.pct-cards {
			grid-template-columns: repeat(2, minmax(0, 1fr));
		}
	}
</style>
