<script lang="ts">
	import type { DossierContent, OverlayId } from '$lib/domain/types';
	import { useDashboard } from '$lib/state/dashboard.svelte';

	let { overlays }: { overlays: Record<OverlayId, DossierContent> } = $props();
	const ctrl = useDashboard();
	const dossier = $derived(ctrl.customDossier ?? (ctrl.activeOverlay ? overlays[ctrl.activeOverlay] : null));
</script>

{#if dossier}
	<div
		class="backdrop"
		role="presentation"
		onclick={(e) => e.target === e.currentTarget && ctrl.closeOverlay()}
	>
		<div class="modal" role="dialog" aria-modal="true" aria-labelledby="dossier-title">
			<header class="head">
				<div>
					<div class="eyebrow micro-label">{dossier.eyebrow}</div>
					<h2 id="dossier-title" class="title display">{dossier.title}</h2>
				</div>
				<button type="button" class="close-btn mono" onclick={ctrl.closeOverlay}>
					CLOSE ×
				</button>
			</header>

			<div class="rows">
				{#each dossier.rows as row}
					<div class="row">
						<div class="row-k micro-label">{row.label}</div>
						<div class="row-v mono">{row.value}</div>
					</div>
				{/each}
			</div>

			{#if dossier.note}
				<div class="note">{dossier.note}</div>
			{/if}
		</div>
	</div>
{/if}

<style>
	.backdrop {
		position: fixed;
		inset: 0;
		background: rgba(40, 42, 51, 0.56);
		z-index: 60;
		display: flex;
		align-items: center;
		justify-content: center;
		padding: 24px;
	}

	.modal {
		width: 100%;
		max-width: 720px;
		max-height: 85vh;
		display: flex;
		flex-direction: column;
		background: var(--surface);
		border: 2px solid var(--ink);
		animation: rise 180ms ease-out;
	}

	@keyframes rise {
		from {
			opacity: 0;
			transform: translateY(12px);
		}
		to {
			opacity: 1;
			transform: translateY(0);
		}
	}

	.head {
		background: var(--chrome);
		color: var(--on-chrome);
		border-bottom: 2px solid var(--accent);
		padding: 16px 24px;
		display: flex;
		justify-content: space-between;
		align-items: center;
		gap: 16px;
	}

	.eyebrow {
		color: var(--accent);
		font-size: 10px;
	}

	.title {
		margin: 4px 0 0;
		font-size: 22px;
		font-weight: 600;
	}

	.close-btn {
		background: var(--paper);
		color: var(--ink);
		border: 1px solid var(--accent);
		padding: 7px 14px;
		font-size: 11px;
		flex-shrink: 0;
	}

	.close-btn:hover {
		background: var(--accent);
	}

	.rows {
		padding: 12px 24px;
		overflow-y: auto;
	}

	.row {
		padding: 12px 0;
	}

	.row + .row {
		border-top: 1px solid var(--rule);
	}

	.row-k {
		font-size: 10px;
		margin-bottom: 4px;
	}

	.row-v {
		font-size: 12.5px;
		white-space: pre-wrap;
		word-break: break-word;
		max-height: 45vh;
		overflow: auto;
	}

	.note {
		margin: 0 24px 20px;
		padding: 10px 14px;
		background: var(--accent-soft);
		border: 1px solid var(--ink);
		font-size: 12.5px;
	}
</style>
