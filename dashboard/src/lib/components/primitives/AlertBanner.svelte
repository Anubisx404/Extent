<script lang="ts">
	import { useDashboard } from '$lib/state/dashboard.svelte';

	let { warningHead }: { warningHead: string } = $props();
	const ctrl = useDashboard();
</script>

<div class="alert">
	<div class="alert-left hatch-pattern">
		<span class="alert-badge display">1 WARNING · EXIT 5</span>
	</div>
	<div class="alert-body">
		<div class="alert-head mono">• {warningHead}</div>
		<button type="button" class="alert-btn" onclick={() => ctrl.openOverlay('warning')}>
			▸ Full warning text
		</button>
	</div>
</div>

<style>
	.alert {
		display: flex;
		border: 2px solid var(--ink);
		background: var(--surface);
		margin-bottom: 24px;
	}

	.alert-left {
		width: 220px;
		flex-shrink: 0;
		background-color: var(--paper);
		border-right: 2px solid var(--ink);
		display: flex;
		align-items: center;
		justify-content: center;
		padding: 16px;
	}

	.alert-badge {
		background: var(--surface);
		border: 1.5px solid var(--ink-2);
		padding: 5px 10px;
		font-size: 14px;
		font-weight: 600;
		letter-spacing: 0.06em;
	}

	.alert-body {
		padding: 16px 24px;
		display: flex;
		flex-direction: column;
		gap: 6px;
		justify-content: center;
	}

	.alert-head {
		font-size: 13px;
	}

	.alert-btn {
		align-self: flex-start;
		font-size: 13px;
		color: var(--ink-2);
		border-bottom: 1px solid var(--accent);
	}

	.alert-btn:hover {
		color: var(--ink);
	}
</style>
