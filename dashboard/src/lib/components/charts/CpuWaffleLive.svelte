<script lang="ts">
	let {
		containerPct = 0,
		hostPct = 0,
		measured = false
	}: {
		containerPct?: number;
		hostPct?: number;
		measured?: boolean;
	} = $props();

	const cells = Array.from({ length: 100 }, (_, i) => i);

	function cellFilled(index: number, ratio: number): boolean {
		if (!measured) return false;
		const rowFromBottom = 9 - Math.floor(index / 10);
		const col = index % 10;
		const cellOrder = rowFromBottom * 10 + col;
		return cellOrder < Math.round(ratio * 100);
	}
</script>

<div class="waffle-wrap">
	<div class="status-cap">
		<span class="dot" class:active={measured}></span>
		<span class="micro-label">
			{measured ? 'PROMETHEUS · MEASURED' : 'NOT COLLECTED — RUN EXTENT REPORT'}
		</span>
	</div>

	<div class="waffles">
		{#each [
			{ label: 'Container', pct: containerPct },
			{ label: 'Host', pct: hostPct }
		] as item}
			<div class="waffle-col">
				<div class="grid" aria-label="{item.label} CPU {measured ? Math.round(item.pct * 100) + '%' : 'not collected'}">
					{#each cells as i}
						<span class="cell" class:filled={cellFilled(i, item.pct)}></span>
					{/each}
				</div>
				<div class="waffle-foot">
					<span class="micro-label">{item.label}</span>
					<span class="pct display">{measured ? `${Math.round(item.pct * 100)}%` : '—'}</span>
				</div>
			</div>
		{/each}
	</div>
</div>

<style>
	.waffle-wrap {
		display: flex;
		flex-direction: column;
		gap: 10px;
	}

	.status-cap {
		display: inline-flex;
		align-items: center;
		gap: 8px;
	}

	.status-cap .micro-label {
		font-size: 9.5px;
	}

	.dot {
		width: 8px;
		height: 8px;
		border-radius: 50%;
		background: var(--ink-3);
		border: 1px solid var(--ink);
	}

	.dot.active {
		background: var(--accent);
	}

	.waffles {
		display: flex;
		gap: 28px;
		flex-wrap: wrap;
	}

	.waffle-col {
		display: flex;
		flex-direction: column;
		gap: 8px;
	}

	.grid {
		display: grid;
		grid-template-columns: repeat(10, 12px);
		gap: 3px;
	}

	.cell {
		width: 12px;
		height: 12px;
		background: var(--surface);
		border: 1px solid var(--rule);
		transition: background-color 280ms ease-in-out, border-color 280ms ease-in-out;
	}

	.cell.filled {
		background: var(--accent);
		border-color: var(--ink);
	}

	.waffle-foot {
		display: flex;
		justify-content: space-between;
		align-items: baseline;
	}

	.pct {
		font-size: 20px;
		font-weight: 600;
	}
</style>
