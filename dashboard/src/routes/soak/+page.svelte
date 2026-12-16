<script lang="ts">
	import { useDashboard } from '$lib/state/dashboard.svelte';
	import PageHeader from '$lib/components/shell/PageHeader.svelte';
	import BoardPanel from '$lib/components/shell/BoardPanel.svelte';
	import KpiTile from '$lib/components/primitives/KpiTile.svelte';
	import DataTable from '$lib/components/primitives/DataTable.svelte';
	import PanelLink from '$lib/components/primitives/PanelLink.svelte';
	import SoakStatusStrip from '$lib/components/charts/SoakStatusStrip.svelte';

	const ctrl = useDashboard();
	const d = $derived(ctrl.activeData);
</script>

<PageHeader
	index="06"
	title="Sustained Soak Performance"
	purpose="Synthetic traffic Extent sent to the target URL while the report ran."
	meta="SOAK · {d.soak.requests} REQUESTS"
/>

<div class="board">
	<BoardPanel title="Soak traffic" figure="Fig. 10 — responses by status class" span={12}>
		<div class="kpis">
			<KpiTile label="Duration" value={d.soak.duration} />
			<KpiTile label="Concurrency" value={d.soak.concurrency} />
			<KpiTile label="Requests" value={d.soak.requests} />
			<KpiTile label="Throughput" value={d.soak.throughput} />
		</div>
		<SoakStatusStrip totalRequests={d.soak.requests} classes={d.soak.classCounts} />
	</BoardPanel>

	<BoardPanel title="Status codes" figure="Counts" span={6}>
		<DataTable
			compact={true}
			columns={[
				{ key: 'code', label: 'STATUS CODE', kind: 'text' },
				{ key: 'count', label: 'COUNT', kind: 'num' },
				{ key: 'share', label: 'SHARE', kind: 'num' }
			]}
			rows={d.soak.statusCodes}
		/>
	</BoardPanel>

	<BoardPanel title="Against the baseline" figure="Load summary" span={6}>
		<p class="summary">{d.soak.baselineNote}</p>
		<PanelLink href="/comparison" label="Before vs after" />
	</BoardPanel>
</div>

<style>
	.kpis {
		display: grid;
		grid-template-columns: repeat(4, minmax(0, 1fr));
		gap: 24px;
	}

	.summary {
		margin: 0;
		font-size: 16px;
	}
</style>
