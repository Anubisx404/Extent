<script lang="ts">
	import type { TallyItem } from '$lib/domain/types';
	import StatusSwatch from '$lib/components/primitives/StatusSwatch.svelte';

	let { items }: { items: TallyItem[] } = $props();
</script>

<ul class="tallies">
	{#each items as item}
		<li class="row">
			<span class="name">{item.label}</span>
			<span class="marks">
				{#if item.count === null}
					<StatusSwatch status={item.status} size={14} />
					<span class="unavail">{item.status}</span>
				{:else if item.count === 0}
					<span class="zero"></span>
				{:else}
					{#each Array.from({ length: item.count }) as _}
						<span class="mark"></span>
					{/each}
				{/if}
			</span>
			<span class="count display">{item.count === null ? '—' : item.count}</span>
		</li>
	{/each}
</ul>

<style>
	.tallies {
		list-style: none;
		margin: 0;
		padding: 0;
		display: flex;
		flex-direction: column;
		gap: 8px;
	}

	.row {
		display: grid;
		grid-template-columns: 120px 1fr 32px;
		align-items: center;
		gap: 10px;
	}

	.name {
		font-size: 13px;
	}

	.marks {
		display: flex;
		align-items: center;
		gap: 3px;
	}

	.mark {
		width: 6px;
		height: 15px;
		background: var(--ink);
	}

	.zero {
		width: 32px;
		height: 1px;
		background: var(--ink-3);
	}

	.unavail {
		font-size: 12px;
		color: var(--ink-2);
		margin-left: 4px;
	}

	.count {
		text-align: right;
		font-size: 16px;
		font-weight: 600;
	}
</style>
