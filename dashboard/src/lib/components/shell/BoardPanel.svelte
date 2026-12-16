<script lang="ts">
	import type { Snippet } from 'svelte';

	let {
		title,
		figure,
		span = 12,
		children
	}: {
		title: string;
		figure: string;
		span?: number;
		children: Snippet;
	} = $props();
</script>

<section class="panel" style:grid-column="span {span}">
	<header class="panel-head">
		<h2 class="panel-title display">{title}</h2>
		<span class="panel-fig mono">{figure}</span>
	</header>
	<div class="panel-body">
		{@render children()}
	</div>
</section>

<style>
	.panel {
		background: var(--surface);
		padding: 18px 24px 24px;
		display: flex;
		flex-direction: column;
		min-width: 0;
	}

	.panel-head {
		display: flex;
		justify-content: space-between;
		align-items: baseline;
		gap: 16px;
		margin-bottom: 16px;
	}

	.panel-title {
		margin: 0;
		font-size: 20px;
		font-weight: 600;
	}

	.panel-fig {
		font-size: 11px;
		color: var(--ink-2);
		text-transform: uppercase;
		text-align: right;
	}

	.panel-body {
		flex: 1;
		display: flex;
		flex-direction: column;
		min-width: 0;
	}

	@media (max-width: 1200px) {
		.panel {
			grid-column: span 1 !important;
		}
	}
</style>
