<script lang="ts">
	import type { SourceStatus } from '$lib/domain/types';

	let {
		status,
		size = 12,
		inverted = false
	}: {
		status: SourceStatus | 'here';
		size?: number;
		inverted?: boolean;
	} = $props();
</script>

{#if status === 'measured'}
	<span
		class="sw sw-measured"
		class:inv={inverted}
		style:width="{size}px"
		style:height="{size}px"
		aria-label="measured"
	></span>
{:else if status === 'missing'}
	<span
		class="sw sw-missing hatch-pattern"
		style:width="{size}px"
		style:height="{size}px"
		aria-label="missing"
	></span>
{:else if status === 'unavailable'}
	<svg
		width={size}
		height={size}
		viewBox="0 0 12 12"
		class="sw-svg"
		class:inv={inverted}
		aria-label="unavailable"
	>
		<rect x="0.75" y="0.75" width="10.5" height="10.5" fill={inverted ? 'none' : 'var(--surface)'} stroke={inverted ? 'var(--accent)' : 'var(--ink-2)'} stroke-width="1.5" />
		<path d="M1 1 L11 11 M1 11 L11 1" stroke={inverted ? 'var(--accent)' : 'var(--ink-2)'} stroke-width="1.5" />
	</svg>
{:else if status === 'here'}
	<span class="sw sw-here" style:width="{size}px" style:height="{size}px" aria-label="this report">
		<span class="sw-here-inner"></span>
	</span>
{:else}
	<span
		class="sw sw-not-collected"
		style:width="{size}px"
		style:height="{size}px"
		aria-label="not collected"
	></span>
{/if}

<style>
	.sw {
		display: inline-block;
		flex-shrink: 0;
	}

	.sw-measured {
		background: var(--ink);
	}

	.sw-measured.inv {
		background: var(--accent);
	}

	.sw-missing {
		border: 1.5px solid var(--ink-2);
	}

	.sw-svg {
		display: inline-block;
		flex-shrink: 0;
	}

	.sw-not-collected {
		border: 1.5px dashed var(--ink-2);
	}

	.sw-here {
		border: 1.5px solid var(--ink);
		padding: 2px;
		display: inline-flex;
	}

	.sw-here-inner {
		width: 100%;
		height: 100%;
		border: 1.5px solid var(--ink);
	}
</style>
