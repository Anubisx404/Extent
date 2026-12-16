<script lang="ts">
	import type { RouteDetail } from '$lib/domain/types';
	import { useDashboard } from '$lib/state/dashboard.svelte';

	let {
		routes,
		slowestPath,
		httpP95Ms
	}: {
		routes: RouteDetail[];
		slowestPath: string;
		httpP95Ms: number;
	} = $props();

	const ctrl = useDashboard();
</script>

{#if routes.length > 0}
	<div class="route-switcher" role="group" aria-label="Tested endpoints">
		<button
			type="button"
			class="route-pill mono"
			class:active={ctrl.selectedRoute === null}
			onclick={() => ctrl.selectRoute(null)}
		>
			Slowest ({slowestPath}) · {httpP95Ms.toFixed(1)} ms
		</button>
		{#each routes as r}
			<button
				type="button"
				class="route-pill mono"
				class:active={ctrl.selectedRoute === r.route}
				onclick={() => ctrl.selectRoute(r.route)}
			>
				{r.method ? `${r.method} ${r.route}` : r.route} · {r.p95Ms.toFixed(1)} ms
			</button>
		{/each}
	</div>
{/if}

<style>
	.route-switcher {
		display: flex;
		flex-wrap: wrap;
		gap: 6px;
		margin: 8px 0 12px;
	}

	.route-pill {
		padding: 4px 9px;
		font-size: 11px;
		border: 1px solid var(--ink);
		background: var(--paper);
		color: var(--ink);
		cursor: pointer;
	}

	.route-pill:hover {
		background: var(--accent-soft);
	}

	.route-pill.active {
		background: var(--chrome);
		color: var(--accent);
	}
</style>
