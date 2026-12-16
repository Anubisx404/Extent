<script lang="ts">
	let {
		active = 0,
		idle = 0,
		waiting = 0,
		measured = false
	}: {
		active?: number;
		idle?: number;
		waiting?: number;
		measured?: boolean;
	} = $props();

	const poolSlots = Array.from({ length: 10 }, (_, i) => i);
	const waitSlots = Array.from({ length: 5 }, (_, i) => i);
</script>

<div class="pool-wrap">
	<div class="status-cap">
		<span class="dot" class:active={measured}></span>
		<span class="micro-label">
			{measured ? 'DB POOL TELEMETRY · MEASURED' : 'NOT COLLECTED — RUN EXTENT REPORT'}
		</span>
	</div>

	<div class="slots-row">
		{#each poolSlots as idx}
			<span class="slot" class:active={measured && idx < active} class:unmeasured={!measured}></span>
		{/each}
		<span class="limit-bar" aria-hidden="true"></span>
		{#each waitSlots as widx}
			<span
				class="wait-slot hatch-pattern"
				class:visible={measured && widx < waiting}
			></span>
		{/each}
	</div>

	<div class="legend">
		{#if measured}
			<span class="lg-item">
				<span class="lg-box active"></span>
				<span>{active} active</span>
			</span>
			<span class="lg-item">
				<span class="lg-box idle"></span>
				<span>{idle} idle</span>
			</span>
			<span class="lg-item">
				<span class="lg-box hatch-pattern wait"></span>
				<span>{waiting} waiting beyond pool</span>
			</span>
		{:else}
			<span>Run extent report with Prometheus to inspect DB pool saturation.</span>
		{/if}
	</div>
</div>

<style>
	.pool-wrap {
		display: flex;
		flex-direction: column;
		gap: 12px;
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

	.slots-row {
		display: flex;
		align-items: center;
		gap: 4px;
		min-height: 42px;
	}

	.slot {
		width: 16px;
		height: 26px;
		background: var(--surface);
		border: 1.5px solid var(--ink);
		transition: background-color 320ms ease-in-out;
	}

	.slot.unmeasured {
		border-style: dashed;
		border-color: var(--rule);
	}

	.slot.active {
		background: var(--accent);
		border-width: 1px;
	}

	.limit-bar {
		width: 2px;
		height: 42px;
		background: var(--ink);
		margin: 0 4px;
	}

	.wait-slot {
		width: 16px;
		height: 26px;
		border: 1.5px solid var(--ink-2);
		opacity: 0;
		transform: translateY(4px);
		transition: opacity 320ms ease-in-out, transform 320ms ease-in-out;
	}

	.wait-slot.visible {
		opacity: 1;
		transform: translateY(0);
	}

	.legend {
		display: flex;
		flex-wrap: wrap;
		gap: 16px;
		font-size: 13px;
		color: var(--ink-2);
	}

	.lg-item {
		display: inline-flex;
		align-items: center;
		gap: 6px;
	}

	.lg-box {
		width: 12px;
		height: 12px;
		display: inline-block;
	}

	.lg-box.active {
		background: var(--accent);
		border: 1px solid var(--ink);
	}

	.lg-box.idle {
		background: var(--surface);
		border: 1.5px solid var(--ink);
	}

	.lg-box.wait {
		border: 1px solid var(--ink-2);
	}
</style>
