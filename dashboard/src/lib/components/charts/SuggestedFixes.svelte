<script lang="ts">
	import type { FixItem } from '$lib/domain/types';

	let { fixes, columns = 1 }: { fixes: FixItem[]; columns?: 1 | 2 } = $props();
</script>

<div class="fixes" class:two-col={columns === 2}>
	{#each fixes as fix, i}
		<article class="fix">
			<span class="num display">{String(i + 1).padStart(2, '0')}</span>
			<div class="body">
				<h3 class="title">{fix.title}</h3>
				<p class="evidence">{fix.evidence}</p>
				<p class="suggestion">→ {fix.suggestion}</p>
			</div>
		</article>
	{/each}
</div>

<style>
	.fixes {
		display: grid;
		grid-template-columns: 1fr;
		gap: 16px;
	}

	.fixes.two-col {
		grid-template-columns: repeat(2, minmax(0, 1fr));
		gap: 32px;
	}

	.fix {
		display: flex;
		gap: 16px;
		align-items: flex-start;
	}

	.fixes:not(.two-col) .fix + .fix {
		padding-top: 16px;
		border-top: 1px solid var(--rule);
	}

	.num {
		font-size: 28px;
		font-weight: 600;
		line-height: 1;
	}

	.title {
		margin: 0;
		font-size: 15px;
		font-weight: 600;
	}

	.evidence {
		margin: 4px 0;
		font-size: 13px;
		color: var(--ink-2);
	}

	.suggestion {
		margin: 0;
		font-size: 13px;
		color: var(--ink);
	}

	@media (max-width: 900px) {
		.fixes.two-col {
			grid-template-columns: 1fr;
		}
	}
</style>
