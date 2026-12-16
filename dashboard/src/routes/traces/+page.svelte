<script lang="ts">
	import type { SpanItem } from '$lib/domain/types';
	import { useDashboard } from '$lib/state/dashboard.svelte';
	import PageHeader from '$lib/components/shell/PageHeader.svelte';
	import BoardPanel from '$lib/components/shell/BoardPanel.svelte';
	import DataTable from '$lib/components/primitives/DataTable.svelte';
	import SpanAnatomyChart from '$lib/components/charts/SpanAnatomyChart.svelte';
	import TraceDurationBars from '$lib/components/charts/TraceDurationBars.svelte';
	import JourneyWaterfall from '$lib/components/charts/JourneyWaterfall.svelte';

	const ctrl = useDashboard();
	const d = $derived(ctrl.activeData);

	const exampleRows = $derived(
		d.traceExamples.map((t) => ({
			traceId: t.traceId,
			rootOperation: t.rootOperation,
			duration: `${t.durationMs.toFixed(1)} ms`
		}))
	);

	const spanRows = $derived(
		d.spans.map((s) => ({
			...s,
			duration: `${s.durationMs.toFixed(1)} ms`
		}))
	);
</script>

<PageHeader
	index="03"
	title="Traces"
	purpose="Trace examples for the target service and the anatomy of the slowest one."
	meta="TEMPO · {d.traceExamples.length} TRACES · {d.spans.length} SPANS"
/>

<div class="board">
	<BoardPanel title="Span anatomy" figure="Fig. 3 — share of the slowest trace" span={7}>
		<SpanAnatomyChart spans={d.spans} />
	</BoardPanel>

	<BoardPanel title="Trace durations" figure="Fig. 7 — root duration per trace" span={5}>
		{#if d.traceExamples.length === 0}
			<p class="empty">No trace examples collected yet.</p>
		{:else}
			<TraceDurationBars traces={d.traceExamples} />
			<DataTable
				compact={true}
				columns={[
					{ key: 'traceId', label: 'TRACE ID', kind: 'mono' },
					{ key: 'rootOperation', label: 'ROOT OPERATION', kind: 'mono' },
					{ key: 'duration', label: 'DURATION', kind: 'num' }
				]}
				rows={exampleRows}
			/>
		{/if}
	</BoardPanel>
	<BoardPanel title="End-to-End Journey Waterfall (Layer 8)" figure="Multi-step journey & Apdex" span={12}>
		<JourneyWaterfall endToEnd={d.layers?.endToEnd} />
	</BoardPanel>
</div>

<h3 class="section-heading">Span details (click highlighted span for OTel dossier)</h3>
{#if spanRows.length === 0}
	<p class="empty">No spans collected in the active report.</p>
{:else}
	<DataTable
		compact={true}
		columns={[
			{ key: 'name', label: 'SPAN NAME', kind: 'mono' },
			{ key: 'spanKind', label: 'KIND', kind: 'text' },
			{ key: 'duration', label: 'DURATION', kind: 'num' },
			{ key: 'traceId', label: 'TRACE ID', kind: 'mono' },
			{ key: 'spanId', label: 'SPAN ID', kind: 'mono' },
			{ key: 'context', label: 'CONTEXT', kind: 'mono' }
		]}
		rows={spanRows}
		isRowClickable={(row) => Boolean((row as unknown as SpanItem).clickable)}
		onRowClick={() => ctrl.openOverlay('span_dossier')}
	/>
{/if}

<style>
	.empty {
		margin: 0;
		font-size: 13px;
		color: var(--ink-2);
	}
</style>
