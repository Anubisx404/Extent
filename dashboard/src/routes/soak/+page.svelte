<script lang="ts">
	import { useDashboard } from '$lib/state/dashboard.svelte';
	import PageHeader from '$lib/components/shell/PageHeader.svelte';
	import BoardPanel from '$lib/components/shell/BoardPanel.svelte';
	import KpiTile from '$lib/components/primitives/KpiTile.svelte';
	import DataTable from '$lib/components/primitives/DataTable.svelte';
	import PanelLink from '$lib/components/primitives/PanelLink.svelte';
	import StatusChip from '$lib/components/primitives/StatusChip.svelte';
	import SoakStatusStrip from '$lib/components/charts/SoakStatusStrip.svelte';

	const ctrl = useDashboard();
	const d = $derived(ctrl.activeData);
</script>

<PageHeader
	index="06"
	title="Sustained Soak Performance"
	purpose="Synthetic traffic Extent sent to the target URL while the report ran."
	meta={d.soakMeasured ? `SOAK · ${d.soak.requests} REQUESTS` : 'SOAK · NOT COLLECTED'}
/>

<div class="board">
	<BoardPanel title="Soak traffic" figure="Fig. 10 — responses by status class" span={12}>
		{#if !d.soakMeasured}
			<div class="empty-state">
				<StatusChip status="not collected" />
				<span class="empty-text">Soak traffic not collected yet. Run extent smoke or extent report --local on Methods (09).</span>
			</div>
		{:else}
			<div class="kpis">
				<KpiTile label="Duration" value={d.soak.duration} />
				<KpiTile label="Concurrency" value={d.soak.concurrency} />
				<KpiTile label="Requests" value={d.soak.requests} />
				<KpiTile label="Throughput" value={d.soak.throughput} />
				<KpiTile label="Failed Req" value={d.soak.failedRequests ?? 0} />
				<KpiTile label="Error Rate" value={d.soak.errorRatePct !== undefined ? `${d.soak.errorRatePct.toFixed(2)}%` : '0.00%'} />
			</div>
			<SoakStatusStrip totalRequests={d.soak.requests} classes={d.soak.classCounts} />
		{/if}
	</BoardPanel>

	{#if d.soakMeasured && d.soak.latency}
		<BoardPanel title="Soak latency distribution" figure="Client-side end-to-end timing across all soak requests" span={12}>
			<div class="kpis">
				<KpiTile label="Min" value={`${d.soak.latency.minMs.toFixed(1)} ms`} />
				<KpiTile label="Mean" value={`${d.soak.latency.meanMs.toFixed(1)} ms`} />
				<KpiTile label="P50" value={`${d.soak.latency.p50Ms.toFixed(1)} ms`} />
				<KpiTile label="P95" value={`${d.soak.latency.p95Ms.toFixed(1)} ms`} />
				<KpiTile label="P99" value={`${d.soak.latency.p99Ms.toFixed(1)} ms`} />
				<KpiTile label="Max" value={`${d.soak.latency.maxMs.toFixed(1)} ms`} />
			</div>
		</BoardPanel>
	{/if}

	<BoardPanel title="Status codes & checks" figure="Counts and verification assertions" span={6}>
		{#if !d.soakMeasured || d.soak.statusCodes.length === 0}
			<p class="empty-text">Status code distribution is not collected.</p>
		{:else}
			<DataTable
				compact={true}
				columns={[
					{ key: 'code', label: 'STATUS CODE', kind: 'text' },
					{ key: 'count', label: 'COUNT', kind: 'num' },
					{ key: 'share', label: 'SHARE', kind: 'num' }
				]}
				rows={d.soak.statusCodes}
			/>
			{#if d.soak.correlationId}
				<p class="corr mono">Correlation ID: {d.soak.correlationId}</p>
			{/if}
			{#if d.soak.checks && d.soak.checks.length > 0}
				<div class="checks">
					{#each d.soak.checks as chk}
						<div class="chk-row mono">
							<StatusChip status={chk.ok ? 'measured' : 'unavailable'} />
							<span>{chk.name}: {chk.detail}</span>
						</div>
					{/each}
				</div>
			{/if}
		{/if}
	</BoardPanel>

	<BoardPanel title="Against the baseline" figure="Load profile comparison" span={6}>
		{#if d.soakMeasured && d.comparisonMeasured}
			<div class="reg-row">
				<StatusChip status={d.soak.regressionDetected ? 'unavailable' : 'measured'} />
				<span class="mono">{d.soak.regressionDetected ? 'LOAD REGRESSION DETECTED' : 'LOAD PROFILE STABLE'}</span>
			</div>
		{/if}
		<p class="summary">{d.soak.baselineNote}</p>
		<PanelLink href="/comparison" label="Before vs after" />
	</BoardPanel>
</div>

<style>
	.empty-state {
		display: flex;
		align-items: center;
		gap: 12px;
		flex-wrap: wrap;
	}

	.empty-text {
		margin: 0;
		font-size: 13px;
		color: var(--ink-2);
	}

	.kpis {
		display: grid;
		grid-template-columns: repeat(auto-fit, minmax(120px, 1fr));
		gap: 20px;
	}

	.corr {
		margin: 12px 0 0;
		font-size: 11px;
		color: var(--ink-2);
	}

	.checks {
		display: flex;
		flex-direction: column;
		gap: 6px;
		margin-top: 10px;
	}

	.chk-row {
		display: flex;
		align-items: center;
		gap: 8px;
		font-size: 11px;
	}

	.reg-row {
		display: flex;
		align-items: center;
		gap: 10px;
		margin-bottom: 10px;
		font-size: 12px;
	}

	.summary {
		margin: 0 0 12px;
		font-size: 15px;
	}
</style>
