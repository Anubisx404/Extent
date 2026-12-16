<script lang="ts">
	import { useDashboard } from '$lib/state/dashboard.svelte';
	import PageHeader from '$lib/components/shell/PageHeader.svelte';
	import BoardPanel from '$lib/components/shell/BoardPanel.svelte';
	import DataTable from '$lib/components/primitives/DataTable.svelte';
	import DumbbellChart from '$lib/components/charts/DumbbellChart.svelte';

	const ctrl = useDashboard();
	const d = $derived(ctrl.activeData);
</script>

<PageHeader
	index="07"
	title="Before vs after"
	purpose="This run against the saved baseline snapshot."
	meta="BASELINE SNAPSHOT"
/>

<div class="board">
	<BoardPanel title="Change per measurement" figure="Fig. 11 — change vs baseline, % of before" span={7}>
		<p class="lead">{d.comparison.summary}</p>
		<DumbbellChart deltas={d.comparison.deltas} />
	</BoardPanel>

	<BoardPanel title="Deltas" figure="Same unit as the measurement" span={5}>
		<DataTable
			compact={true}
			columns={[
				{ key: 'measurement', label: 'MEASUREMENT', kind: 'mono' },
				{ key: 'before', label: 'BEFORE', kind: 'num' },
				{ key: 'after', label: 'AFTER', kind: 'num' },
				{ key: 'change', label: 'CHANGE', kind: 'num' }
			]}
			rows={d.comparison.deltas}
		/>
		<p class="foot">{d.comparison.loadSummary}</p>
	</BoardPanel>
</div>

<style>
	.lead {
		margin: 0 0 8px;
		font-size: 16px;
		color: var(--ink-2);
	}

	.foot {
		margin: 18px 0 0;
		font-size: 14px;
	}
</style>
