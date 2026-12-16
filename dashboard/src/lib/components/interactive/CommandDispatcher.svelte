<script lang="ts">
	import type { CommandPreset, ExtentCapabilityId } from '$lib/domain/types';
	import { useDashboard } from '$lib/state/dashboard.svelte';

	let { commands }: { commands: CommandPreset[] } = $props();
	const ctrl = useDashboard();

	let mode = $state<'specimen' | 'live'>('specimen');
	const current = $derived(commands.find((c) => c.id === ctrl.activeCommand) ?? commands[0]);

	const liveButtons: { cap: ExtentCapabilityId; label: string }[] = [
		{ cap: 'scan', label: 'extent scan' },
		{ cap: 'analyze', label: 'extent analyze' },
		{ cap: 'plan', label: 'extent plan' },
		{ cap: 'cardinality', label: 'extent cardinality' },
		{ cap: 'score', label: 'extent score' },
		{ cap: 'verify', label: 'extent verify' },
		{ cap: 'stack-status', label: 'extent stack status' }
	];

	async function executeLive(cap: ExtentCapabilityId) {
		mode = 'live';
		await ctrl.runCapability(cap);
	}

	function formatLiveLines(): string[] {
		if (ctrl.runningCapability) {
			return [`$ extent ${ctrl.runningCapability} --json`, 'Executing against local repository…'];
		}
		if (ctrl.cliError) {
			return ['[ERROR]', ctrl.cliError];
		}
		const res = ctrl.lastCliResult;
		if (!res) {
			return ['Select any live Extent capability below to execute against this workspace.'];
		}
		const body = res.stdout || res.stderr || '(empty output)';
		const clipped = body.split('\n').slice(0, 7);
		return [
			`$ ${res.command}  [exit ${res.exitCode} · ${res.durationMs}ms · ${res.schema ?? 'raw'}]`,
			...clipped
		];
	}
</script>

<div class="dispatcher-wrap">
	<div class="live-strip">
		<span class="micro-label">LIVE EXTENT CLI:</span>
		{#each liveButtons as btn}
			<button
				type="button"
				class="live-btn mono"
				class:running={ctrl.runningCapability === btn.cap}
				disabled={ctrl.runningCapability !== null}
				onclick={() => executeLive(btn.cap)}
			>
				{ctrl.runningCapability === btn.cap ? `${btn.label}…` : btn.label}
			</button>
		{/each}
	</div>

	<div class="dispatcher">
		<div class="buttons">
			{#each commands as cmd}
				{@const active = mode === 'specimen' && cmd.id === ctrl.activeCommand}
				<button
					type="button"
					class="cmd-btn"
					class:active
					onclick={() => {
						mode = 'specimen';
						ctrl.selectCommand(cmd.id);
					}}
				>
					<span class="mono lbl">{cmd.label}</span>
					<span class="mono tag">{cmd.tag}</span>
				</button>
			{/each}
		</div>

		<div class="console">
			<div class="con-head micro-label">
				{mode === 'live' ? 'LIVE EXTENT CLI OUTPUT' : 'SPECIMEN CLI OUTPUT · CLICK ANY COMMAND LEFT'}
			</div>
			<div class="con-lines">
				{#each mode === 'live' ? formatLiveLines() : current.lines as line, idx}
					<div class="con-line mono" class:lead={idx === 0}>{line}</div>
				{/each}
			</div>
		</div>
	</div>
</div>

<style>
	.dispatcher-wrap {
		display: flex;
		flex-direction: column;
		gap: 12px;
	}

	.live-strip {
		display: flex;
		flex-wrap: wrap;
		align-items: center;
		gap: 8px;
	}

	.live-btn {
		padding: 5px 10px;
		font-size: 11px;
		border: 1px solid var(--ink);
		background: var(--paper);
	}

	.live-btn:hover:not(:disabled) {
		background: var(--accent-soft);
	}

	.live-btn.running {
		background: var(--chrome);
		color: var(--accent);
	}

	.dispatcher {
		display: grid;
		grid-template-columns: 288px 1fr;
		gap: 20px;
	}

	.buttons {
		display: flex;
		flex-direction: column;
		gap: 8px;
	}

	.cmd-btn {
		height: 46px;
		padding: 0 12px;
		border: 1px solid var(--ink);
		background: var(--surface);
		display: flex;
		justify-content: space-between;
		align-items: center;
		gap: 8px;
		text-align: left;
		transition: background-color 140ms ease;
	}

	.cmd-btn:hover {
		background: var(--paper);
	}

	.cmd-btn.active {
		background: var(--chrome);
		color: var(--on-chrome);
	}

	.lbl {
		font-size: 11px;
	}

	.tag {
		font-size: 10px;
		color: var(--ink-2);
	}

	.cmd-btn.active .tag {
		color: var(--accent);
	}

	.console {
		background: var(--chrome);
		border: 1.5px solid var(--ink);
		padding: 14px 16px;
		display: flex;
		flex-direction: column;
		overflow: hidden;
	}

	.con-head {
		color: var(--accent);
		font-size: 10px;
		padding-bottom: 10px;
		border-bottom: 1px solid var(--ink-2);
		margin-bottom: 12px;
	}

	.con-lines {
		display: flex;
		flex-direction: column;
		gap: 6px;
	}

	.con-line {
		font-size: 11.5px;
		color: var(--on-chrome);
		white-space: pre-wrap;
		word-break: break-word;
	}

	.con-line.lead {
		color: var(--accent);
	}

	@media (max-width: 900px) {
		.dispatcher {
			grid-template-columns: 1fr;
		}
	}
</style>
