<script lang="ts">
	import type { CardinalityLabel } from '$lib/domain/types';
	import StatusChip from '$lib/components/primitives/StatusChip.svelte';

	let {
		labels,
		threshold,
		measured = false,
		score = 0
	}: {
		labels: CardinalityLabel[];
		threshold: number;
		measured?: boolean;
		score?: number;
	} = $props();
</script>

<div class="card-chart">
	<div class="threshold-line">
		<span class="mono">SAFETY THRESHOLD: {threshold.toLocaleString()} LABELS</span>
	</div>

	{#if labels.length === 0}
		<div class="empty-card">
			<StatusChip status={measured ? 'measured' : 'not collected'} />
			<p class="empty-copy">
				{#if measured}
					Static cardinality scan passed ({score}/100) with zero unbounded label findings. Live Loki index series breakdown is not collected without Loki.
				{:else}
					Loki label cardinality has not been collected yet. Run extent cardinality.
				{/if}
			</p>
		</div>
	{:else}
		<div class="bars">
			{#each labels as item}
				<div class="bar-col">
					<span class="val mono" class:meta={item.isMetadata}>
						{item.isMetadata ? '0 (META)' : item.distinctCount}
					</span>
					<span
						class="bar"
						class:meta={item.isMetadata}
						style:height="{item.isMetadata ? 6 : Math.max(12, item.distinctCount * 18)}px"
					></span>
					<span class="lbl mono">{item.shortName}</span>
				</div>
			{/each}
		</div>
	{/if}
</div>

<style>
	.card-chart {
		background: var(--paper);
		border: 1px solid var(--ink);
		padding: 16px 24px 18px;
		margin-bottom: 20px;
	}

	.threshold-line {
		border-bottom: 1px dashed var(--ink-2);
		text-align: right;
		padding-bottom: 4px;
		margin-bottom: 22px;
	}

	.threshold-line span {
		font-size: 10px;
		color: var(--ink-2);
	}

	.empty-card {
		display: flex;
		align-items: center;
		gap: 12px;
		flex-wrap: wrap;
		padding: 12px 0 4px;
	}

	.empty-copy {
		margin: 0;
		font-size: 12.5px;
		color: var(--ink-2);
	}

	.bars {
		display: grid;
		grid-template-columns: repeat(5, minmax(0, 1fr));
		gap: 24px;
		align-items: end;
		height: 146px;
		padding: 0 12px;
		border-left: 1.5px solid var(--ink);
		border-bottom: 1.5px solid var(--ink);
	}

	.bar-col {
		display: flex;
		flex-direction: column;
		align-items: center;
		justify-content: flex-end;
		gap: 6px;
		position: relative;
		height: 100%;
	}

	.val {
		font-size: 11px;
		color: var(--ink);
	}

	.val.meta {
		font-size: 10px;
		color: var(--ink-2);
	}

	.bar {
		width: 52px;
		background: var(--ink);
	}

	.bar.meta {
		background: var(--accent);
		border: 1px dashed var(--ink-2);
	}

	.lbl {
		position: absolute;
		bottom: -24px;
		font-size: 11px;
		color: var(--ink-2);
	}
</style>
