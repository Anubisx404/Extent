<script lang="ts">
	import { formatMs, logScalePercent } from '$lib/domain/format';

	let {
		httpMs = 0,
		dbMs = 0,
		measured = false
	}: {
		httpMs?: number;
		dbMs?: number;
		measured?: boolean;
	} = $props();

	const httpPct = $derived(measured ? logScalePercent(httpMs) : 0);
	const dbPct = $derived(measured && dbMs > 0 ? logScalePercent(dbMs) : 0);

	const decades = [
		{ idx: 0, label: '1 ms' },
		{ idx: 1, label: '10 ms' },
		{ idx: 2, label: '100 ms' },
		{ idx: 3, label: '1 s' }
	];
	const minors = [2, 3, 4, 5, 6, 7, 8, 9];
</script>

<div class="ruler-shell">
	<div class="ruler-wrap" aria-label="Log-scale latency ruler">
		{#if measured}
			<div class="http-readout" style:left="{Math.max(18, httpPct)}%">
				<span class="num display">{formatMs(httpMs)}</span>
				<span class="tag">HTTP p95</span>
			</div>
		{:else}
			<div class="unmeasured-readout micro-label">LATENCY NOT YET MEASURED</div>
		{/if}

		<div class="track">
			<div class="http-fill" style:width="{httpPct}%"></div>
			<div class="axis"></div>

			{#each decades as dec}
				<span class="major" style:left="{(dec.idx / 3) * 100}%"></span>
				<span class="tick-lbl mono" style:left="{(dec.idx / 3) * 100}%">{dec.label}</span>
				{#if dec.idx < 3}
					{#each minors as m}
						<span
							class="minor"
							style:left="{((dec.idx + Math.log10(m)) / 3) * 100}%"
						></span>
					{/each}
				{/if}
			{/each}

			{#if measured}
				<svg class="marker http-marker" style:left="{httpPct}%" width="14" height="12" viewBox="0 0 14 12">
					<path d="M0 0 L14 0 L7 11 Z" fill="var(--accent)" stroke="var(--ink)" stroke-width="1.5" />
				</svg>
			{/if}

			{#if measured && dbMs > 0}
				<svg class="marker db-marker" style:left="{dbPct}%" width="12" height="11" viewBox="0 0 12 11">
					<path d="M6 1 L11 10 L1 10 Z" fill="var(--surface)" stroke="var(--ink-2)" stroke-width="1.5" />
				</svg>
			{/if}
		</div>

		{#if measured && dbMs > 0}
			<div class="db-readout" style:left="{Math.max(18, dbPct)}%">
				DB p95 {formatMs(dbMs)}
			</div>
		{/if}
	</div>
</div>

<style>
	.ruler-shell {
		margin: 12px 0 8px;
	}

	.ruler-wrap {
		display: block;
		width: 100%;
		max-width: 820px;
		position: relative;
		padding: 38px 0 36px;
	}

	.http-readout {
		position: absolute;
		top: 0;
		transform: translateX(-82%);
		display: inline-flex;
		align-items: baseline;
		gap: 8px;
		white-space: nowrap;
		transition: left 420ms ease-in-out;
	}

	.http-readout .num {
		font-size: 28px;
		font-weight: 600;
	}

	.http-readout .tag {
		font-size: 13px;
	}

	.unmeasured-readout {
		position: absolute;
		top: 10px;
		left: 0;
	}

	.track {
		position: relative;
		height: 16px;
	}

	.http-fill {
		position: absolute;
		left: 0;
		top: 4px;
		height: 8px;
		background: var(--accent);
		transition: width 420ms ease-in-out;
	}

	.axis {
		position: absolute;
		left: 0;
		right: 0;
		top: 7px;
		height: 2px;
		background: var(--ink);
	}

	.major {
		position: absolute;
		top: 0;
		width: 1.5px;
		height: 16px;
		background: var(--ink);
		transform: translateX(-50%);
	}

	.minor {
		position: absolute;
		top: 4px;
		width: 1px;
		height: 8px;
		background: var(--ink-3);
	}

	.tick-lbl {
		position: absolute;
		top: 34px;
		transform: translateX(-50%);
		font-size: 11px;
		color: var(--ink-2);
		white-space: nowrap;
	}

	.marker {
		position: absolute;
		transform: translateX(-50%);
		transition: left 420ms ease-in-out;
	}

	.http-marker {
		top: -12px;
	}

	.db-marker {
		top: 16px;
	}

	.db-readout {
		position: absolute;
		top: 56px;
		transform: translateX(-88%);
		font-size: 12px;
		color: var(--ink-2);
		white-space: nowrap;
		transition: left 420ms ease-in-out;
	}
</style>
