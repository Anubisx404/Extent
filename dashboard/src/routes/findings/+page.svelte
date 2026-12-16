<script lang="ts">
	import { useDashboard } from '$lib/state/dashboard.svelte';
	import PageHeader from '$lib/components/shell/PageHeader.svelte';
	import BoardPanel from '$lib/components/shell/BoardPanel.svelte';
	import DataTable from '$lib/components/primitives/DataTable.svelte';
	import DbRepeatsChart from '$lib/components/charts/DbRepeatsChart.svelte';
	import SuggestedFixes from '$lib/components/charts/SuggestedFixes.svelte';

	const ctrl = useDashboard();
	const d = $derived(ctrl.activeData);
</script>

<PageHeader
	index="04"
	title="Findings"
	purpose="Database, external HTTP and queue spans worth acting on, and the fixes they suggest."
	meta="TEMPO · {d.dbFindings.length} DB · {d.httpFindings.length} HTTP · 0 QUEUE"
/>

<div class="board">
	<BoardPanel title="Span findings" figure="Fig. 8 — 1 mark = 1 repeat" span={7}>
		{#if d.dbFindings[0]}
			<DbRepeatsChart
				statement={d.dbFindings[0].statement}
				repeats={d.dbFindings[0].repeats}
				total={d.dbFindings[0].total}
			/>
		{/if}

		<h3 class="section-heading">Database findings (click row for span dossier)</h3>
		{#if d.dbFindings.length === 0}
			<p class="empty">No repeated database findings recorded.</p>
		{:else}
			<DataTable
				columns={[
					{ key: 'system', label: 'SYSTEM', kind: 'text' },
					{ key: 'statement', label: 'NORMALIZED STATEMENT', kind: 'mono' },
					{ key: 'repeats', label: 'REPEAT', kind: 'num' },
					{ key: 'total', label: 'TOTAL', kind: 'num' },
					{ key: 'traceId', label: 'TRACE ID', kind: 'mono' }
				]}
				rows={d.dbFindings}
				isRowClickable={() => true}
				onRowClick={() => ctrl.openOverlay('span_dossier')}
			/>
		{/if}

		<h3 class="section-heading">External HTTP findings</h3>
		{#if d.httpFindings.length === 0}
			<p class="empty">No external HTTP findings recorded.</p>
		{:else}
			<DataTable
				columns={[
					{ key: 'destination', label: 'DESTINATION', kind: 'mono' },
					{ key: 'duration', label: 'DURATION', kind: 'num' },
					{ key: 'traceId', label: 'TRACE ID', kind: 'mono' }
				]}
				rows={d.httpFindings}
			/>
		{/if}

		<h3 class="section-heading">Queue findings</h3>
		<p class="empty">No queue or messaging spans were observed.</p>
	</BoardPanel>

	<BoardPanel title="Suggested fixes" figure="Derived from this evidence" span={5}>
		{#if d.fixes.length === 0}
			<p class="empty">No suggested fixes in the active report.</p>
		{:else}
			<SuggestedFixes fixes={d.fixes} columns={1} />
		{/if}
	</BoardPanel>
</div>

<style>
	.empty {
		margin: 0;
		font-size: 14px;
		color: var(--ink-2);
	}
</style>
