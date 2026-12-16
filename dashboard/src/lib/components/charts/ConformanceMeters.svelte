<script lang="ts">
	import type { ConformanceDimension } from '$lib/domain/types';

	let {
		score,
		grade,
		indexedLabelsCount,
		headroomPct,
		dimensions
	}: {
		score: number;
		grade: string;
		indexedLabelsCount: number;
		headroomPct: string;
		dimensions: ConformanceDimension[];
	} = $props();
</script>

<div class="conformance">
	<div class="hero">
		<div class="score-left">
			<span class="score display">{score}</span>
			<span class="denom mono">/ 100</span>
		</div>
		<div class="score-right">
			<span class="badge mono">{grade.toUpperCase()} · VERIFIED</span>
			<span class="sub">{indexedLabelsCount} indexed labels · {headroomPct} headroom</span>
			<span class="sub">Zero cardinality violations</span>
		</div>
	</div>

	<div class="dims">
		{#each dimensions as dim}
			<div class="dim">
				<div class="dim-top">
					<span class="dim-title">{dim.title}</span>
					<span class="dim-pct display">{dim.percent}%</span>
				</div>
				<div class="dim-sub">{dim.subtitle}</div>
				<div class="track">
					<span class="fill" style:width="{dim.percent}%"></span>
				</div>
			</div>
		{/each}
	</div>
</div>

<style>
	.conformance {
		display: flex;
		flex-direction: column;
		gap: 22px;
	}

	.hero {
		background: var(--paper);
		border: 1px solid var(--ink);
		padding: 18px 20px;
		display: flex;
		justify-content: space-between;
		align-items: center;
		gap: 16px;
	}

	.score-left {
		display: flex;
		align-items: baseline;
		gap: 8px;
	}

	.score {
		font-size: 48px;
		font-weight: 600;
		line-height: 1;
	}

	.denom {
		font-size: 16px;
		color: var(--ink-2);
	}

	.score-right {
		display: flex;
		flex-direction: column;
		align-items: flex-end;
		gap: 4px;
	}

	.badge {
		background: var(--chrome);
		color: var(--accent);
		padding: 6px 14px;
		font-size: 11px;
		letter-spacing: 0.06em;
	}

	.sub {
		font-size: 12px;
		color: var(--ink-2);
	}

	.dims {
		display: flex;
		flex-direction: column;
		gap: 18px;
	}

	.dim-top {
		display: flex;
		justify-content: space-between;
		align-items: baseline;
	}

	.dim-title {
		font-size: 14px;
		font-weight: 600;
	}

	.dim-pct {
		font-size: 20px;
		font-weight: 600;
	}

	.dim-sub {
		font-size: 12px;
		color: var(--ink-2);
		margin: 2px 0 8px;
	}

	.track {
		height: 14px;
		background: var(--paper);
		border: 1px solid var(--ink);
	}

	.fill {
		display: block;
		height: 100%;
		background: var(--accent);
		border-right: 1px solid var(--ink);
		transition: width 360ms ease-out;
	}
</style>
