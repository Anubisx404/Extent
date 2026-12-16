<script lang="ts">
	import { useDashboard } from '$lib/state/dashboard.svelte';
	import PageHeader from '$lib/components/shell/PageHeader.svelte';
	import BoardPanel from '$lib/components/shell/BoardPanel.svelte';
	import DataTable from '$lib/components/primitives/DataTable.svelte';
	import StatusChip from '$lib/components/primitives/StatusChip.svelte';
	import PanelLink from '$lib/components/primitives/PanelLink.svelte';
	import ExtentRunner from '$lib/components/interactive/ExtentRunner.svelte';

	const ctrl = useDashboard();
	const d = $derived(ctrl.activeData);

	const vocab = [
		{ status: 'measured' as const, desc: 'The backend answered with data for this service.' },
		{ status: 'missing' as const, desc: 'The backend answered, but returned nothing for this service.' },
		{ status: 'unavailable' as const, desc: 'The query failed: the backend could not be reached or errored.' },
		{ status: 'not collected' as const, desc: 'The source was never queried; its flag was not passed.' }
	];
</script>

<PageHeader
	index="09"
	title="Query Provenance & Extent Runner"
	purpose="Run Extent CLI capabilities directly against this repository and inspect query provenance."
	meta="METHODS · {d.dataOrigin.toUpperCase()}"
/>

<div class="board">
	<BoardPanel title="Extent CLI Control Plane" figure="Execute & hydrate all tabs" span={8}>
		<ExtentRunner />

		<h3 class="section-heading">Query provenance</h3>
		{#if d.methods.queries.length === 0}
			<p class="empty">No Prometheus, Tempo, or Loki provenance queries executed yet.</p>
		{:else}
			<DataTable
				compact={true}
				columns={[
					{ key: 'source', label: 'SOURCE', kind: 'mono' },
					{ key: 'status', label: 'STATUS', kind: 'chip' },
					{ key: 'window', label: 'WINDOW', kind: 'mono' },
					{ key: 'query', label: 'QUERY', kind: 'mono' },
					{ key: 'retrieved', label: 'RETRIEVED', kind: 'num' }
				]}
				rows={d.methods.queries}
			/>
		{/if}
	</BoardPanel>

	<BoardPanel title="Status vocabulary" figure="Used on every tab" span={4}>
		<ul class="vocab">
			{#each vocab as item}
				<li>
					<StatusChip status={item.status} />
					<span class="desc">{item.desc}</span>
				</li>
			{/each}
		</ul>

		<h3 class="section-heading">Exit codes</h3>
		<div class="exit-row">
			<span class="code display">0</span>
			<span>Success.</span>
		</div>
		<div class="exit-row">
			<span class="code display">5</span>
			<span>Report warnings: a query failed or evidence is incomplete.</span>
		</div>

		<PanelLink href="/audit" label="Audit & Score" />
	</BoardPanel>

	<BoardPanel title="extent report flags" figure="Usage" span={12}>
		<DataTable
			columns={[
				{ key: 'flag', label: 'FLAG', kind: 'mono' },
				{ key: 'defaultValue', label: 'DEFAULT', kind: 'mono' },
				{ key: 'meaning', label: 'MEANING', kind: 'text' }
			]}
			rows={d.methods.flags}
		/>
	</BoardPanel>
</div>

<style>
	.vocab {
		list-style: none;
		margin: 0;
		padding: 0;
		display: flex;
		flex-direction: column;
	}

	.vocab li {
		display: grid;
		grid-template-columns: 140px 1fr;
		gap: 12px;
		align-items: start;
		padding: 12px 0;
	}

	.vocab li + li {
		border-top: 1px solid var(--rule);
	}

	.desc {
		font-size: 13px;
		color: var(--ink-2);
	}

	.exit-row {
		display: grid;
		grid-template-columns: 44px 1fr;
		align-items: center;
		padding: 10px 0;
		border-top: 1px solid var(--ink);
		font-size: 13px;
	}

	.code {
		font-size: 24px;
		font-weight: 600;
	}

	.empty {
		margin: 0;
		font-size: 13px;
		color: var(--ink-2);
	}
</style>
