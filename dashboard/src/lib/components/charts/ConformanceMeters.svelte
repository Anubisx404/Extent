<script lang="ts">
	import type { ConformanceDimension } from '$lib/domain/types';
	import StatusChip from '$lib/components/primitives/StatusChip.svelte';

	let {
		score,
		grade,
		scoreMeasured = false,
		scoreComplete = false,
		scoreSummary = '',
		findingsCount = 0,
		indexedLabelsCount = null,
		headroomPct = null,
		dimensions
	}: {
		score: number;
		grade: string;
		scoreMeasured?: boolean;
		scoreComplete?: boolean;
		scoreSummary?: string;
		findingsCount?: number;
		indexedLabelsCount: number | null;
		headroomPct: string | null;
		dimensions: ConformanceDimension[];
	} = $props();
</script>

<div class="conformance">
	<div class="hero">
		<div class="score-left">
			<span class="score display">{scoreMeasured ? score : '—'}</span>
			<span class="denom mono">/ 100</span>
		</div>
		<div class="score-right">
			<span class="badge mono">
				{#if scoreMeasured}
					{grade.toUpperCase()} · {scoreComplete ? 'VERIFIED' : 'PARTIAL'}
				{:else}
					{grade.toUpperCase()}
				{/if}
			</span>
			{#if scoreMeasured && indexedLabelsCount !== null && headroomPct}
				<span class="sub">{indexedLabelsCount} indexed labels · {headroomPct} headroom</span>
			{:else if scoreSummary}
				<span class="sub">{scoreSummary}</span>
			{/if}
			{#if scoreMeasured}
				<span class="sub">{findingsCount === 0 ? 'Zero cardinality violations' : `${findingsCount} cardinality finding(s)`}</span>
			{/if}
		</div>
	</div>

	<div class="dims">
		{#if dimensions.length === 0}
			<div class="empty-dims">
				<StatusChip status="not collected" />
				<span class="sub">Telemetry conformance dimensions not collected yet.</span>
			</div>
		{:else}
			{#each dimensions as dim}
				{@const dimUnmeasured = dim.status && dim.status !== 'measured'}
				<div class="dim">
					<div class="dim-top">
						<span class="dim-title">{dim.title}</span>
						{#if dimUnmeasured}
							<StatusChip status={dim.status ?? 'not collected'} />
						{:else}
							<span class="dim-pct display">{dim.percent}%</span>
						{/if}
					</div>
					<div class="dim-sub">{dim.subtitle}</div>
					<div class="track">
						<span class="fill" style:width="{dimUnmeasured ? 0 : dim.percent}%"></span>
					</div>
				</div>
			{/each}
		{/if}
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
		text-align: right;
	}

	.empty-dims {
		display: flex;
		align-items: center;
		gap: 10px;
		flex-wrap: wrap;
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
		gap: 10px;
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
		word-break: break-word;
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
