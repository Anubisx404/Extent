<script lang="ts">
	import type { SpanItem } from '$lib/domain/types';
	import { useDashboard } from '$lib/state/dashboard.svelte';

	let { spans }: { spans: SpanItem[] } = $props();
	const ctrl = useDashboard();
	const topSpans = $derived(spans.slice(0, 5));
	const maxMs = $derived(topSpans[0]?.durationMs ?? 1);

	function inspectSpan(sp: SpanItem) {
		if (ctrl.viewMode === 'specimen') {
			ctrl.openOverlay('span_dossier');
			return;
		}
		ctrl.openCustomDossier({
			id: 'span_dossier',
			eyebrow: `OTEL SPAN · ${sp.spanKind.toUpperCase()}`,
			title: sp.name,
			rows: [
				{ label: 'DURATION', value: `${sp.durationMs.toFixed(2)} ms` },
				{ label: 'TRACE ID', value: sp.traceId },
				{ label: 'SPAN ID', value: sp.spanId },
				{ label: 'CONTEXT', value: sp.context }
			]
		});
	}
</script>

<div class="anatomy">
	{#if topSpans.length === 0}
		<p class="empty">No span anatomy recorded yet. Run extent report with Tempo to inspect span breakdown.</p>
	{:else}
		<div class="caption mono">trace {topSpans[0].traceId.slice(0, 12)}… · {topSpans.length} spans · click any span for OTel dossier</div>

		<div class="rows">
			{#each topSpans as sp}
				{@const share = Math.max(2, (sp.durationMs / maxMs) * 100)}
				<button
					type="button"
					class="row clickable"
					onclick={() => inspectSpan(sp)}
				>
					<span class="name mono">{sp.name}</span>
					<span class="bar-area">
						<span
							class="bar"
							class:root={sp.kind === 'root'}
							class:db={sp.kind === 'db'}
							class:dots-pattern={sp.kind === 'db'}
							class:other={sp.kind === 'other'}
							style:width="{share}%"
						></span>
					</span>
					<span class="dur display">{sp.durationMs.toFixed(1)} <span class="pct">ms · {Math.round((sp.durationMs / maxMs) * 100)}%</span></span>
				</button>
			{/each}
		</div>

		<div class="legend">
			<span><i class="lg root"></i>longest span</span>
			<span><i class="lg db dots-pattern"></i>database span</span>
			<span><i class="lg other"></i>other span</span>
		</div>
	{/if}
</div>

<style>
	.anatomy {
		display: flex;
		flex-direction: column;
		gap: 14px;
	}

	.caption {
		font-size: 11px;
		color: var(--ink-2);
	}

	.rows {
		display: flex;
		flex-direction: column;
		gap: 12px;
	}

	.row {
		display: grid;
		grid-template-columns: 200px 1fr 122px;
		align-items: center;
		gap: 12px;
		text-align: left;
		cursor: default;
	}

	.row.clickable {
		cursor: pointer;
	}

	.row.clickable:hover .name {
		text-decoration: underline;
		text-decoration-color: var(--accent);
		text-decoration-thickness: 2px;
	}

	.name {
		font-size: 12px;
		overflow: hidden;
		text-overflow: ellipsis;
		white-space: nowrap;
	}

	.bar-area {
		height: 16px;
		border-left: 1px solid var(--rule);
		border-right: 1px solid var(--rule);
		display: flex;
		align-items: center;
	}

	.bar {
		height: 16px;
		display: block;
	}

	.bar.root {
		background: var(--ink);
	}

	.bar.db {
		border: 1px solid var(--ink-2);
	}

	.bar.other {
		background: var(--accent);
		border: 1px solid var(--ink);
	}

	.dur {
		text-align: right;
		font-size: 15px;
		font-weight: 600;
	}

	.pct {
		font-family: var(--font-ui);
		font-size: 12px;
		font-weight: 400;
		color: var(--ink-2);
	}

	.legend {
		display: flex;
		gap: 20px;
		font-size: 13px;
		color: var(--ink-2);
		margin-top: 4px;
	}

	.legend span {
		display: inline-flex;
		align-items: center;
		gap: 6px;
	}

	.lg {
		width: 12px;
		height: 12px;
		display: inline-block;
	}

	.lg.root {
		background: var(--ink);
	}

	.lg.db {
		border: 1px solid var(--ink-2);
	}

	.lg.other {
		background: var(--accent);
		border: 1px solid var(--ink);
	}

	.empty {
		margin: 0;
		font-size: 13px;
		color: var(--ink-2);
	}
</style>
