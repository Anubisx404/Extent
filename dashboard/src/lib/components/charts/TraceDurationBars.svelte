<script lang="ts">
	import type { TraceExample } from '$lib/domain/types';

	let { traces }: { traces: TraceExample[] } = $props();
	const maxMs = $derived(Math.max(...traces.map((t) => t.durationMs), 1));
</script>

<div class="trace-bars">
	{#each traces as tr, i}
		<div class="row">
			<span class="op mono">{tr.rootOperation}</span>
			<span class="track">
				<span
					class="bar"
					class:slowest={i === 0}
					style:width="{Math.max(2, (tr.durationMs / maxMs) * 100)}%"
				></span>
			</span>
			<span class="val display">{tr.durationMs.toFixed(1)} ms</span>
		</div>
	{/each}
</div>

<style>
	.trace-bars {
		display: flex;
		flex-direction: column;
		gap: 10px;
		margin-bottom: 16px;
	}

	.row {
		display: grid;
		grid-template-columns: 185px 1fr 82px;
		align-items: center;
		gap: 12px;
	}

	.op {
		font-size: 12px;
		overflow: hidden;
		text-overflow: ellipsis;
		white-space: nowrap;
	}

	.track {
		height: 16px;
		display: flex;
		align-items: center;
	}

	.bar {
		height: 16px;
		background: var(--accent);
		border: 1px solid var(--ink);
	}

	.bar.slowest {
		background: var(--ink);
	}

	.val {
		text-align: right;
		font-size: 15px;
		font-weight: 600;
	}
</style>
