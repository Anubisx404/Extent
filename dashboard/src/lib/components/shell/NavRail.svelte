<script lang="ts">
	import type { TabMeta } from '$lib/domain/types';
	import StatusSwatch from '$lib/components/primitives/StatusSwatch.svelte';

	let { tabs, currentPath }: { tabs: TabMeta[]; currentPath: string } = $props();

	function isActive(href: string): boolean {
		if (href === '/') return currentPath === '/';
		return currentPath.startsWith(href);
	}
</script>

<aside class="rail" aria-label="Report sections">
	<nav class="rail-nav">
		{#each tabs as tab}
			{@const active = isActive(tab.href)}
			<a href={tab.href} class="rail-item" class:active aria-current={active ? 'page' : undefined}>
				<span class="active-bar" aria-hidden="true"></span>
				<span class="idx mono">{tab.index}</span>
				<span class="lbl">{tab.label}</span>
				{#if tab.source}
					<span class="sw">
						<StatusSwatch status={tab.source} size={12} inverted={active} />
					</span>
				{/if}
			</a>
		{/each}
	</nav>

	<div class="rail-key">
		<div class="micro-label key-title">Key</div>
		<ul class="key-list">
			{#each ['measured', 'missing', 'unavailable', 'not collected'] as const as st}
				<li>
					<StatusSwatch status={st} size={12} />
					<span>{st}</span>
				</li>
			{/each}
		</ul>
	</div>

	<div class="rail-foot">
		<div class="micro-label">extent.report/v1 · keys 1–0</div>
		<div class="micro-label">exit 0 = ok · 5 = warnings</div>
	</div>
</aside>

<style>
	.rail {
		width: var(--rail-w);
		flex-shrink: 0;
		background: var(--surface);
		border-right: 1px solid var(--ink);
		display: flex;
		flex-direction: column;
		justify-content: space-between;
	}

	.rail-nav {
		display: flex;
		flex-direction: column;
	}

	.rail-item {
		height: 48px;
		padding: 0 20px 0 24px;
		border-bottom: 1px solid var(--rule);
		display: flex;
		align-items: center;
		gap: 14px;
		position: relative;
		transition: background-color 120ms ease-out;
	}

	.active-bar {
		position: absolute;
		left: 0;
		top: 0;
		bottom: 0;
		width: 0;
		background: var(--accent);
		transition: width 120ms ease-out;
	}

	.rail-item:hover {
		background: var(--paper);
	}

	.rail-item:hover .active-bar {
		width: 2px;
	}

	.rail-item.active {
		background: var(--chrome);
		color: var(--on-chrome);
	}

	.rail-item.active .active-bar {
		width: 4px;
	}

	.idx {
		font-size: 11px;
		color: var(--ink-2);
		width: 18px;
	}

	.rail-item.active .idx {
		color: var(--accent);
	}

	.lbl {
		font-size: 15px;
		flex: 1;
	}

	.rail-item.active .lbl {
		font-weight: 600;
	}

	.sw {
		display: inline-flex;
		align-items: center;
	}

	.rail-key {
		margin-top: auto;
		padding: 20px 24px;
		border-top: 1px solid var(--rule);
	}

	.key-title {
		margin-bottom: 12px;
	}

	.key-list {
		list-style: none;
		margin: 0;
		padding: 0;
		display: flex;
		flex-direction: column;
		gap: 10px;
	}

	.key-list li {
		display: flex;
		align-items: center;
		gap: 10px;
		color: var(--ink-2);
		font-size: 13px;
	}

	.rail-foot {
		padding: 16px 24px 20px;
		border-top: 1px solid var(--rule);
		display: flex;
		flex-direction: column;
		gap: 6px;
	}

	.rail-foot .micro-label {
		font-size: 10px;
	}

	@media (max-width: 1200px) {
		.rail {
			width: 100%;
			border-right: 0;
			border-bottom: 1px solid var(--ink);
		}

		.rail-nav {
			flex-direction: row;
			flex-wrap: wrap;
		}

		.rail-item {
			flex: 1 1 180px;
		}

		.rail-key,
		.rail-foot {
			display: none;
		}
	}
</style>
