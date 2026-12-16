<script lang="ts">
	import { dumbbellPercent } from '$lib/domain/format';
	import type { ComparisonDeltaRow } from '$lib/domain/types';

	let { deltas }: { deltas: ComparisonDeltaRow[] } = $props();
	const zeroX = dumbbellPercent(0);
	const ticks = [-0.1, 0, 0.25, 0.5];
</script>

<div class="dumbbell-wrap">
	<div class="rows">
		{#each deltas as row}
			{@const endX = dumbbellPercent(row.ratio)}
			<div class="row">
				<span class="k mono">{row.measurement}</span>
				<span class="plot">
					{#each ticks as t}
						<span class="tick" class:zero={t === 0} style:left="{dumbbellPercent(t)}%"></span>
					{/each}
					<span
						class="stem"
						style:left="{Math.min(zeroX, endX)}%"
						style:width="{Math.abs(endX - zeroX)}%"
					></span>
					<span class="dot baseline" style:left="{zeroX}%"></span>
					<span class="dot current" style:left="{endX}%"></span>
				</span>
				<span class="val">{row.before} → {row.after} ({row.change}, {Math.round(row.ratio * 100) >= 0 ? '+' : ''}{Math.round(row.ratio * 100)}%)</span>
			</div>
		{/each}
	</div>

	<div class="axis-labels">
		<span></span>
		<span class="tick-row">
			{#each ticks as t}
				<span class="mono" style:left="{dumbbellPercent(t)}%">{t >= 0 ? '+' : ''}{Math.round(t * 100)}%</span>
			{/each}
		</span>
		<span></span>
	</div>

	<div class="legend">
		<span><i class="dot baseline"></i>baseline</span>
		<span><i class="dot current"></i>this run</span>
	</div>
</div>

<style>
	.dumbbell-wrap {
		display: flex;
		flex-direction: column;
		gap: 12px;
		margin-top: 12px;
	}

	.rows {
		display: flex;
		flex-direction: column;
		gap: 14px;
	}

	.row {
		display: grid;
		grid-template-columns: 120px 1fr 270px;
		align-items: center;
		gap: 14px;
	}

	.k {
		font-size: 12px;
	}

	.plot {
		position: relative;
		height: 24px;
	}

	.tick {
		position: absolute;
		top: 0;
		bottom: 0;
		width: 1px;
		background: var(--rule);
	}

	.tick.zero {
		background: var(--ink);
	}

	.stem {
		position: absolute;
		top: 10.5px;
		height: 3px;
		background: var(--ink);
	}

	.dot {
		width: 12px;
		height: 12px;
		border-radius: 50%;
		display: inline-block;
	}

	.plot .dot {
		position: absolute;
		top: 6px;
		transform: translateX(-50%);
	}

	.dot.baseline {
		background: var(--surface);
		border: 2px solid var(--ink-2);
	}

	.dot.current {
		background: var(--accent);
		border: 2px solid var(--ink);
	}

	.val {
		text-align: right;
		font-size: 13px;
	}

	.axis-labels {
		display: grid;
		grid-template-columns: 120px 1fr 270px;
		gap: 14px;
	}

	.tick-row {
		position: relative;
		height: 16px;
	}

	.tick-row span {
		position: absolute;
		transform: translateX(-50%);
		font-size: 11px;
		color: var(--ink-2);
	}

	.legend {
		display: flex;
		gap: 20px;
		font-size: 13px;
		color: var(--ink-2);
		margin-top: 8px;
	}

	.legend span {
		display: inline-flex;
		align-items: center;
		gap: 6px;
	}
</style>
