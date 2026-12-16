<script lang="ts">
	import type { ArchitectureLayer } from '$lib/domain/types';

	let { layers }: { layers: ArchitectureLayer[] } = $props();
</script>

<div class="layers">
	{#each layers as layer}
		<div class="layer" style:flex={layer.weight}>
			<div class="layer-title">{layer.name}</div>
			<div class="pkgs" class:two-col={layer.twoColumns}>
				{#each layer.packages as pkg}
					<div class="pkg-wrap" class:here={pkg.isCurrent}>
						<div class="pkg">
							<div class="pkg-name mono">{pkg.name}</div>
							<div class="pkg-role">{pkg.role}</div>
						</div>
					</div>
				{/each}
			</div>
		</div>
	{/each}
</div>

<p class="shared">
	Shared: internal/fileops transactional writes, backups and undo · internal/state .extent/state.json ownership · internal/process bounded subprocesses · internal/observability bounded query client
</p>

<style>
	.layers {
		display: flex;
		border: 1px solid var(--ink);
		background: var(--surface);
	}

	.layer {
		padding: 12px 14px 16px;
		min-width: 0;
	}

	.layer + .layer {
		border-left: 1px solid var(--ink);
	}

	.layer-title {
		font-size: 14px;
		font-weight: 600;
		margin-bottom: 10px;
	}

	.pkgs {
		display: grid;
		grid-template-columns: 1fr;
		gap: 8px;
	}

	.pkgs.two-col {
		grid-template-columns: repeat(2, minmax(0, 1fr));
	}

	.pkg-wrap.here {
		border: 2px solid var(--ink);
		padding: 2px;
	}

	.pkg {
		border: 1px solid var(--rule);
		background: var(--surface);
		padding: 5px 8px;
	}

	.pkg-wrap.here .pkg {
		border-color: var(--ink);
		background: var(--accent-soft);
	}

	.pkg-name {
		font-size: 12px;
	}

	.pkg-role {
		font-size: 11px;
		color: var(--ink-2);
	}

	.shared {
		margin: 12px 0 0;
		font-size: 13px;
		color: var(--ink-2);
	}

	@media (max-width: 1100px) {
		.layers {
			flex-direction: column;
		}
		.layer + .layer {
			border-left: 0;
			border-top: 1px solid var(--ink);
		}
	}
</style>
