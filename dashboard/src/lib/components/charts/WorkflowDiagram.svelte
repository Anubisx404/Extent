<script lang="ts">
	import type { ExtentCapabilityId, WorkflowPhase } from '$lib/domain/types';
	import { useDashboard } from '$lib/state/dashboard.svelte';

	let { phases }: { phases: WorkflowPhase[] } = $props();
	const ctrl = useDashboard();

	const capMap: Record<string, ExtentCapabilityId> = {
		'extent scan': 'scan',
		'extent analyze': 'analyze',
		'extent plan': 'plan',
		'extent verify / doctor': 'verify',
		'extent cardinality': 'cardinality',
		'extent score': 'score'
	};

	async function runPhaseCmd(name: string) {
		const cap = capMap[name];
		if (!cap) return;
		const res = await ctrl.runCapability(cap);
		if (res) {
			ctrl.openCliDossier(res);
		}
	}
</script>

<div class="workflow">
	{#each phases as ph}
		<div class="phase">
			<div class="ph-num mono">{ph.phase}</div>
			<div class="ph-title">{ph.title}</div>
			<div class="cmds">
				{#each ph.commands as cmd}
					{@const mappedCap = capMap[cmd.name]}
					<div class="cmd-wrap" class:here={cmd.isCurrent}>
						{#if mappedCap}
							<button type="button" class="cmd-box clickable" onclick={() => runPhaseCmd(cmd.name)}>
								<div class="cmd-name mono">{cmd.name}</div>
								<div class="cmd-role" class:strong={cmd.isCurrent}>{cmd.role}</div>
							</button>
						{:else}
							<div class="cmd-box">
								<div class="cmd-name mono">{cmd.name}</div>
								<div class="cmd-role" class:strong={cmd.isCurrent}>{cmd.role}</div>
							</div>
						{/if}
					</div>
				{/each}
			</div>
		</div>
	{/each}
</div>

<p class="caption">
	Input: the target repository. Phases run left to right; the double rule marks the command that produced this report.
</p>

<style>
	.workflow {
		display: grid;
		grid-template-columns: repeat(4, minmax(0, 1fr));
		border: 1px solid var(--ink);
		background: var(--surface);
	}

	.phase {
		padding: 14px 16px 18px;
	}

	.phase + .phase {
		border-left: 1px solid var(--ink);
	}

	.ph-num {
		font-size: 11px;
		color: var(--ink-2);
	}

	.ph-title {
		font-size: 14px;
		font-weight: 600;
		margin: 2px 0 12px;
	}

	.cmds {
		display: flex;
		flex-direction: column;
		gap: 10px;
	}

	.cmd-wrap.here {
		border: 2px solid var(--ink);
		padding: 2px;
	}

	.cmd-box {
		width: 100%;
		text-align: left;
		border: 1px solid var(--ink);
		background: var(--surface);
		padding: 7px 10px;
	}

	.cmd-box.clickable {
		cursor: pointer;
	}

	.cmd-box.clickable:hover {
		background: var(--accent-soft);
	}

	.cmd-wrap.here .cmd-box {
		background: var(--accent-soft);
	}

	.cmd-name {
		font-size: 13px;
	}

	.cmd-role {
		font-size: 12px;
		color: var(--ink-2);
		margin-top: 2px;
	}

	.cmd-role.strong {
		color: var(--ink);
		font-weight: 600;
	}

	.caption {
		margin: 12px 0 0;
		font-size: 13px;
		color: var(--ink-2);
	}

	@media (max-width: 1000px) {
		.workflow {
			grid-template-columns: 1fr;
		}
		.phase + .phase {
			border-left: 0;
			border-top: 1px solid var(--ink);
		}
	}
</style>
