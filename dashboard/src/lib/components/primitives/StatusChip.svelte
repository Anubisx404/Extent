<script lang="ts">
	import type { SourceStatus } from '$lib/domain/types';
	import StatusSwatch from './StatusSwatch.svelte';

	let { status }: { status: SourceStatus } = $props();
</script>

<span class="chip">
	<StatusSwatch {status} size={12} />
	<span class="chip-label">{status}</span>
</span>

<style>
	.chip {
		display: inline-flex;
		align-items: center;
		gap: 8px;
	}

	.chip-label {
		font-size: 11px;
		font-weight: 600;
		letter-spacing: 0.06em;
		text-transform: uppercase;
		color: var(--ink);
	}
</style>
