<script lang="ts">
	import type { LayerMetricsData } from '$lib/domain/types';
	import StatusChip from '$lib/components/primitives/StatusChip.svelte';

	let { endToEnd }: { endToEnd?: LayerMetricsData['endToEnd'] } = $props();

	const steps = $derived(endToEnd?.steps ?? []);
	const waterfall = $derived(endToEnd?.waterfall ?? []);
	const totalMs = $derived.by(() => {
		if (endToEnd?.journeyDurationMs && endToEnd.journeyDurationMs > 0) {
			return endToEnd.journeyDurationMs;
		}
		const sum = steps.reduce((acc, s) => acc + s.durationMs, 0);
		return sum > 0 ? sum : 1;
	});
</script>

<div class="journey-wrap">
	{#if !endToEnd || (steps.length === 0 && !endToEnd.apdex)}
		<div class="empty-state">
			<StatusChip status="not collected" />
			<span class="empty-copy">No Layer 8 End-to-End journey or Apdex data collected yet. Run with --journey or --soak.</span>
		</div>
	{:else}
		<div class="head-bar">
			<div class="meta mono">
				{#if endToEnd.journeyName}
					Journey: <strong>{endToEnd.journeyName}</strong> · {steps.length} step(s) · {totalMs.toFixed(1)} ms total
				{:else}
					Soak-derived Apdex
				{/if}
				{#if endToEnd.traceId}
					· trace {endToEnd.traceId.slice(0, 16)}…
				{/if}
			</div>
			{#if endToEnd.apdex}
				<div class="apdex-badge mono">
					Apdex {endToEnd.apdex.score.toFixed(2)} ({endToEnd.apdex.rating}) · T={endToEnd.apdex.thresholdMs.toFixed(0)}ms ·
					{endToEnd.apdex.satisfied} satisfied / {endToEnd.apdex.tolerating} tolerating / {endToEnd.apdex.frustrated} frustrated
				</div>
			{/if}
		</div>

		{#if steps.length > 0}
			<div class="wf-list">
				{#each steps as step, idx}
					{@const span = waterfall[idx]}
					{@const offsetPct = span ? Math.min(95, (span.startOffsetMs / totalMs) * 100) : 0}
					{@const widthPct = Math.max(2, (step.durationMs / totalMs) * 100)}
					<div class="wf-row">
						<span class="wf-name mono">{step.method} {step.name}</span>
						<span class="wf-code mono" class:err={!step.ok}>{step.statusCode}</span>
						<span class="wf-track">
							<span class="wf-bar" class:err={!step.ok} style:left="{offsetPct}%" style:width="{Math.min(100 - offsetPct, widthPct)}%"></span>
						</span>
						<span class="wf-dur display">{step.durationMs.toFixed(1)} ms</span>
					</div>
				{/each}
			</div>
		{/if}
	{/if}
</div>

<style>
	.journey-wrap {
		display: flex;
		flex-direction: column;
		gap: 14px;
	}

	.empty-state {
		display: flex;
		align-items: center;
		gap: 10px;
		flex-wrap: wrap;
	}

	.empty-copy {
		font-size: 13px;
		color: var(--ink-2);
	}

	.head-bar {
		display: flex;
		justify-content: space-between;
		align-items: center;
		gap: 12px;
		flex-wrap: wrap;
	}

	.meta,
	.apdex-badge {
		font-size: 11.5px;
		color: var(--ink-2);
	}

	.apdex-badge {
		padding: 4px 10px;
		background: var(--paper);
		border: 1px solid var(--ink);
		color: var(--ink);
	}

	.wf-list {
		display: flex;
		flex-direction: column;
		gap: 8px;
	}

	.wf-row {
		display: grid;
		grid-template-columns: 220px 54px 1fr 82px;
		align-items: center;
		gap: 10px;
	}

	.wf-name {
		font-size: 11.5px;
		overflow: hidden;
		text-overflow: ellipsis;
		white-space: nowrap;
	}

	.wf-code {
		font-size: 11px;
		text-align: center;
		padding: 2px 6px;
		border: 1px solid var(--ink);
		background: var(--paper);
	}

	.wf-code.err {
		background: var(--warn);
	}

	.wf-track {
		position: relative;
		height: 14px;
		background: var(--paper);
		border: 1px solid var(--rule);
	}

	.wf-bar {
		position: absolute;
		top: 0;
		bottom: 0;
		background: var(--accent);
		border-right: 1px solid var(--ink);
	}

	.wf-bar.err {
		background: var(--warn);
	}

	.wf-dur {
		text-align: right;
		font-size: 13px;
		font-weight: 600;
	}

	@media (max-width: 800px) {
		.wf-row {
			grid-template-columns: 1fr 50px 70px;
		}
		.wf-track {
			display: none;
		}
	}
</style>
