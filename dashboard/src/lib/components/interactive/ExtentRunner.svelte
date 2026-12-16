<script lang="ts">
	import type { ExtentCapabilityId } from '$lib/domain/types';
	import { useDashboard, type CliRunPayload } from '$lib/state/dashboard.svelte';

	const ctrl = useDashboard();

	let service = $state(ctrl.activeData.serviceName || 'checkout');
	let windowVal = $state('30m');
	let targetUrl = $state('');
	let soak = $state('1s');
	let concurrency = $state(2);
	let profile = $state('full');
	let prometheus = $state('http://localhost:9090');
	let tempo = $state('');
	let loki = $state('');

	let pendingMutation = $state<{ cap: ExtentCapabilityId; label: string } | null>(null);

	const groups: {
		title: string;
		mutating?: boolean;
		items: { cap: ExtentCapabilityId; label: string; local?: boolean }[];
	}[] = [
		{
			title: 'Discover',
			items: [
				{ cap: 'scan', label: 'extent scan' },
				{ cap: 'analyze', label: 'extent analyze' },
				{ cap: 'plan', label: 'extent plan' },
				{ cap: 'instrument-dry-run', label: 'extent instrument --dry-run' }
			]
		},
		{
			title: 'Measure & Report',
			items: [
				{ cap: 'report', label: 'extent report (LGTM)' },
				{ cap: 'report', label: 'extent report --local', local: true },
				{ cap: 'report-browser', label: 'extent report --browser', local: true },
				{ cap: 'baseline', label: 'extent baseline --local', local: true },
				{ cap: 'smoke', label: 'extent smoke', local: true }
			]
		},
		{
			title: 'Audit & Verify',
			items: [
				{ cap: 'verify', label: 'extent verify' },
				{ cap: 'doctor', label: 'extent doctor' },
				{ cap: 'score', label: 'extent score' },
				{ cap: 'cardinality', label: 'extent cardinality' },
				{ cap: 'stack-status', label: 'extent stack status' }
			]
		},
		{
			title: 'Provision & Stack (confirm)',
			mutating: true,
			items: [
				{ cap: 'apply', label: 'extent apply' },
				{ cap: 'apply-undo', label: 'extent apply --undo' },
				{ cap: 'deps', label: 'extent deps --install' },
				{ cap: 'stack-up', label: 'extent stack up' },
				{ cap: 'stack-down', label: 'extent stack down' },
				{ cap: 'instrument-apply', label: 'extent instrument --apply' },
				{ cap: 'instrument-undo', label: 'extent instrument --undo' }
			]
		}
	];

	function buildPayload(local?: boolean, confirm?: boolean): CliRunPayload {
		return {
			service: service.trim() || undefined,
			window: windowVal.trim() || undefined,
			url: targetUrl.trim() || undefined,
			local,
			soak: local ? soak : undefined,
			concurrency: local ? Number(concurrency) : undefined,
			profile,
			prometheus: prometheus.trim() || undefined,
			tempo: tempo.trim() || undefined,
			loki: loki.trim() || undefined,
			confirm
		};
	}

	async function handleClick(item: { cap: ExtentCapabilityId; label: string; local?: boolean }, mutating?: boolean) {
		if (mutating) {
			pendingMutation = { cap: item.cap, label: item.label };
			return;
		}
		await ctrl.runCapability(item.cap, buildPayload(item.local, false));
	}

	async function confirmMutation() {
		if (!pendingMutation) return;
		const cap = pendingMutation.cap;
		pendingMutation = null;
		await ctrl.runCapability(cap, buildPayload(false, true));
	}

	function formatConsoleLines(): string[] {
		if (ctrl.runningCapability) {
			return [`$ extent ${ctrl.runningCapability} …`, 'Executing against local repository…'];
		}
		if (ctrl.cliError) {
			return ['[ERROR]', ctrl.cliError];
		}
		const res = ctrl.lastCliResult;
		if (!res) {
			return ['Ready. Click any Extent command above to execute and hydrate all dashboard tabs.'];
		}
		const body = res.stdout || res.stderr || '(no output)';
		const lines = body.split('\n').slice(0, 12);
		return [
			`$ ${res.command}  [exit ${res.exitCode} · ${res.durationMs}ms · ${res.schema ?? 'text'}]`,
			...lines
		];
	}
</script>

<div class="runner">
	<div class="config-grid">
		<label class="field">
			<span class="micro-label">Service</span>
			<input class="mono" bind:value={service} placeholder="checkout" />
		</label>
		<label class="field">
			<span class="micro-label">Window</span>
			<input class="mono" bind:value={windowVal} placeholder="30m" />
		</label>
		<label class="field wide">
			<span class="micro-label">Target URL (--local / smoke / verify)</span>
			<input class="mono" bind:value={targetUrl} placeholder="http://127.0.0.1:4174" />
		</label>
		<label class="field">
			<span class="micro-label">Soak</span>
			<input class="mono" bind:value={soak} placeholder="1s" />
		</label>
		<label class="field">
			<span class="micro-label">Concurrency</span>
			<input class="mono" type="number" min="1" max="64" bind:value={concurrency} />
		</label>
		<label class="field">
			<span class="micro-label">Profile</span>
			<select class="mono" bind:value={profile}>
				<option value="full">full</option>
				<option value="minimal">minimal</option>
				<option value="high-cardinality-safe">high-cardinality-safe</option>
				<option value="low-resource">low-resource</option>
				<option value="report-heavy">report-heavy</option>
				<option value="no-docker">no-docker</option>
			</select>
		</label>
		<label class="field wide">
			<span class="micro-label">Prometheus URL</span>
			<input class="mono" bind:value={prometheus} placeholder="http://localhost:9090" />
		</label>
		<label class="field">
			<span class="micro-label">Tempo URL</span>
			<input class="mono" bind:value={tempo} placeholder="http://localhost:3200" />
		</label>
		<label class="field">
			<span class="micro-label">Loki URL</span>
			<input class="mono" bind:value={loki} placeholder="http://localhost:3100" />
		</label>
	</div>

	<div class="groups">
		{#each groups as grp}
			<div class="group">
				<div class="micro-label grp-title">{grp.title}</div>
				<div class="btn-row">
					{#each grp.items as item}
						<button
							type="button"
							class="cap-btn mono"
							class:mut={grp.mutating}
							disabled={ctrl.runningCapability !== null}
							onclick={() => handleClick(item, grp.mutating)}
						>
							{ctrl.runningCapability === item.cap ? `${item.label}…` : item.label}
						</button>
					{/each}
				</div>
			</div>
		{/each}
	</div>

	{#if pendingMutation}
		<div class="confirm-bar" role="alert">
			<span class="mono">Confirm mutating action: <strong>{pendingMutation.label}</strong> on target repository?</span>
			<div class="confirm-actions">
				<button type="button" class="confirm-yes mono" onclick={confirmMutation}>Confirm & Run</button>
				<button type="button" class="confirm-no mono" onclick={() => (pendingMutation = null)}>Cancel</button>
			</div>
		</div>
	{/if}

	<div class="console">
		<div class="con-head">
			<span class="micro-label">LIVE EXTENT CLI CONSOLE</span>
			<button type="button" class="refresh-btn mono" onclick={ctrl.refreshWorkspace}>Reload Workspace</button>
		</div>
		<div class="con-lines">
			{#each formatConsoleLines() as line, idx}
				<div class="con-line mono" class:lead={idx === 0}>{line}</div>
			{/each}
		</div>
	</div>

	{#if ctrl.runHistory.length > 0}
		<div class="history">
			<div class="micro-label">SESSION RUN HISTORY ({ctrl.runHistory.length})</div>
			<div class="hist-list">
				{#each ctrl.runHistory as item}
					<button type="button" class="hist-row mono" onclick={() => ctrl.openCliDossier(item)}>
						<span>{item.command}</span>
						<span>exit {item.exitCode} · {item.durationMs}ms · {item.schema ?? 'text'}</span>
					</button>
				{/each}
			</div>
		</div>
	{/if}
</div>

<style>
	.runner {
		display: flex;
		flex-direction: column;
		gap: 16px;
	}

	.config-grid {
		display: grid;
		grid-template-columns: repeat(5, minmax(0, 1fr));
		gap: 10px;
	}

	.field {
		display: flex;
		flex-direction: column;
		gap: 4px;
	}

	.field.wide {
		grid-column: span 2;
	}

	.field input,
	.field select {
		height: 32px;
		padding: 0 8px;
		border: 1px solid var(--ink);
		background: var(--paper);
		font-size: 12px;
		color: var(--ink);
	}

	.groups {
		display: flex;
		flex-direction: column;
		gap: 10px;
	}

	.grp-title {
		font-size: 10px;
		margin-bottom: 6px;
	}

	.btn-row {
		display: flex;
		flex-wrap: wrap;
		gap: 8px;
	}

	.cap-btn {
		padding: 6px 10px;
		font-size: 11px;
		border: 1px solid var(--ink);
		background: var(--paper);
	}

	.cap-btn:hover:not(:disabled) {
		background: var(--accent-soft);
	}

	.cap-btn.mut {
		border-style: dashed;
		border-color: var(--ink-2);
	}

	.confirm-bar {
		display: flex;
		justify-content: space-between;
		align-items: center;
		gap: 12px;
		padding: 10px 14px;
		background: var(--accent-soft);
		border: 2px solid var(--ink);
		font-size: 12px;
		flex-wrap: wrap;
	}

	.confirm-actions {
		display: flex;
		gap: 8px;
	}

	.confirm-yes {
		padding: 6px 12px;
		background: var(--chrome);
		color: var(--accent);
		border: 1px solid var(--ink);
		font-size: 11px;
	}

	.confirm-no {
		padding: 6px 12px;
		background: var(--surface);
		border: 1px solid var(--ink);
		font-size: 11px;
	}

	.console {
		background: var(--chrome);
		border: 1.5px solid var(--ink);
		padding: 12px 16px;
	}

	.con-head {
		display: flex;
		justify-content: space-between;
		align-items: center;
		padding-bottom: 8px;
		border-bottom: 1px solid var(--ink-2);
		margin-bottom: 10px;
	}

	.con-head .micro-label {
		color: var(--accent);
		font-size: 10px;
	}

	.refresh-btn {
		font-size: 10px;
		color: var(--on-chrome);
		border: 1px solid var(--ink-2);
		padding: 3px 8px;
	}

	.con-lines {
		display: flex;
		flex-direction: column;
		gap: 4px;
		max-height: 220px;
		overflow-y: auto;
	}

	.con-line {
		font-size: 11px;
		color: var(--on-chrome);
		white-space: pre-wrap;
		word-break: break-word;
	}

	.con-line.lead {
		color: var(--accent);
	}

	.hist-list {
		display: flex;
		flex-direction: column;
		gap: 4px;
		margin-top: 6px;
	}

	.hist-row {
		display: flex;
		justify-content: space-between;
		gap: 12px;
		padding: 6px 10px;
		border: 1px solid var(--rule);
		background: var(--paper);
		font-size: 11px;
		text-align: left;
	}

	.hist-row:hover {
		background: var(--accent-soft);
	}

	@media (max-width: 1000px) {
		.config-grid {
			grid-template-columns: 1fr 1fr;
		}
		.field.wide {
			grid-column: span 2;
		}
	}
</style>
