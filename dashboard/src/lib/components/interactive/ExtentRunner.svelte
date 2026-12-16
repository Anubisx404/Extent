<script lang="ts">
	import type { ExtentCapabilityId } from '$lib/domain/types';
	import { useDashboard, type CliRunPayload } from '$lib/state/dashboard.svelte';

	const ctrl = useDashboard();

	let pendingMutation = $state<{ cap: ExtentCapabilityId; label: string } | null>(null);

	const groups: {
		title: string;
		mutating?: boolean;
		items: { cap: ExtentCapabilityId; label: string; local?: boolean; browser?: boolean }[];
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
				{ cap: 'report-browser', label: 'extent report --browser', browser: true },
				{ cap: 'baseline', label: 'extent baseline --local', local: true },
				{ cap: 'smoke', label: 'extent smoke', local: true }
			]
		},
		{
			title: 'Audit & Verify',
			items: [
				{ cap: 'verify', label: 'extent verify' },
				{ cap: 'verify', label: 'extent verify --local', local: true },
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

	function cleanStr(value: unknown): string {
		return value == null ? '' : String(value).trim();
	}

	function buildPayload(item?: { local?: boolean; browser?: boolean }, confirm?: boolean): CliRunPayload {
		const cfg = ctrl.runnerConfig;
		const rawRate = cleanStr(cfg.rate);
		const parsedRate = rawRate !== '' ? Number(rawRate) : undefined;
		const useLocal = item?.browser ? !ctrl.localTelemetry?.running : item?.local;
		return {
			service: cleanStr(cfg.service) || undefined,
			window: cleanStr(cfg.windowVal) || undefined,
			url: cleanStr(cfg.targetUrl) || undefined,
			local: useLocal,
			browser: item?.browser,
			soak: useLocal || item?.browser ? cleanStr(cfg.soak) || undefined : undefined,
			concurrency: useLocal || item?.browser ? Number(cfg.concurrency) : undefined,
			rate: parsedRate !== undefined && Number.isFinite(parsedRate) ? parsedRate : undefined,
			compare: cleanStr(cfg.compare) || undefined,
			journey: cleanStr(cfg.journey) || undefined,
			apdexT: cleanStr(cfg.apdexT) || undefined,
			profile: cfg.profile,
			prometheus: cleanStr(cfg.prometheus) || undefined,
			tempo: cleanStr(cfg.tempo) || undefined,
			loki: cleanStr(cfg.loki) || undefined,
			confirm
		};
	}

	async function handleClick(item: { cap: ExtentCapabilityId; label: string; local?: boolean; browser?: boolean }, mutating?: boolean) {
		ctrl.saveRunnerConfig();
		if (mutating) {
			pendingMutation = { cap: item.cap, label: item.label };
			return;
		}
		await ctrl.runCapability(item.cap, buildPayload(item, false));
	}

	async function confirmMutation() {
		if (!pendingMutation) return;
		const cap = pendingMutation.cap;
		pendingMutation = null;
		await ctrl.runCapability(cap, buildPayload(undefined, true));
	}

	async function handleTelemetryToggle() {
		if (ctrl.localTelemetry?.running) {
			await ctrl.stopLocalTelemetry();
			return;
		}
		const st = await ctrl.startLocalTelemetry();
		if (st && st.running) {
			ctrl.runnerConfig.prometheus = st.prometheusUrl;
			ctrl.runnerConfig.tempo = st.tempoUrl;
			ctrl.runnerConfig.loki = st.lokiUrl;
			ctrl.saveRunnerConfig();
		}
	}

	function pickEndpointPath(routePath: string) {
		const rawBase = ctrl.runnerConfig.targetUrl.trim() || 'http://127.0.0.1:5055/';
		try {
			const parsed = new URL(rawBase);
			ctrl.runnerConfig.targetUrl = `${parsed.origin}${routePath}`;
		} catch {
			ctrl.runnerConfig.targetUrl = `http://127.0.0.1:5055${routePath}`;
		}
		ctrl.saveRunnerConfig();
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
		const body = [res.stdout, res.stderr ? `stderr:\n${res.stderr}` : '']
			.filter(Boolean)
			.join('\n') || '(no output)';
		const lines = body.split('\n');
		return [
			`$ ${res.command}  [exit ${res.exitCode} · ${res.durationMs}ms · ${res.schema ?? 'text'}]`,
			...lines
		];
	}
</script>

<div class="runner">
	<div class="telemetry-bar">
		<div class="telemetry-meta">
			<div class="micro-label">LOCAL TELEMETRY ENGINE (NO DOCKER)</div>
			<div class="mono telemetry-sub">
				{#if ctrl.localTelemetry?.running}
					RUNNING · OTLP {ctrl.localTelemetry.otlpUrl} · Prom {ctrl.localTelemetry.prometheusUrl} · Tempo {ctrl.localTelemetry.tempoUrl} · Loki {ctrl.localTelemetry.lokiUrl}
					· Spans {ctrl.localTelemetry.spansAccepted} · Metrics {ctrl.localTelemetry.metricsAccepted} · Logs {ctrl.localTelemetry.logsAccepted} · Host CPU {ctrl.localTelemetry.hostCpuPct.toFixed(1)}%
				{:else}
					STOPPED · Click Start to run embedded OTLP (:4318), Prometheus (:9090), Tempo (:3200), and Loki (:3100) locally.
				{/if}
			</div>
		</div>
		<div class="telemetry-actions">
			<button type="button" class="cap-btn primary mono" disabled={ctrl.runningCapability !== null} onclick={ctrl.runAllEndpoints}>
				{ctrl.runningCapability === 'run-all' ? 'Running All Endpoints…' : 'Run All Endpoints (Full Suite)'}
			</button>
			<button type="button" class="cap-btn mono" disabled={ctrl.telemetryBusy} onclick={handleTelemetryToggle}>
				{ctrl.telemetryBusy
					? 'Working…'
					: ctrl.localTelemetry?.running
						? 'Stop Local Telemetry'
						: 'Start Local Telemetry'}
			</button>
			<button type="button" class="cap-btn mono" onclick={ctrl.refreshLocalTelemetry}>Refresh</button>
		</div>
	</div>

	{#if ctrl.probedEndpoints.length > 0}
		<div class="probed-strip mono">
			Last Run All probed {ctrl.probedEndpoints.length} endpoints: {ctrl.probedEndpoints.join(' · ')}
		</div>
	{/if}

	{#if ctrl.activeData.discoveredRoutes.length > 0}
		<div class="quick-routes">
			<span class="micro-label">Target endpoints ({ctrl.activeData.discoveredRoutes.length}):</span>
			{#each ctrl.activeData.discoveredRoutes as r}
				<button type="button" class="route-chip mono" onclick={() => pickEndpointPath(r.path)}>
					{r.method} {r.path}
				</button>
			{/each}
		</div>
	{/if}

	<div class="config-grid" oninput={ctrl.saveRunnerConfig} onchange={ctrl.saveRunnerConfig}>
		<label class="field">
			<span class="micro-label">Service</span>
			<input class="mono" bind:value={ctrl.runnerConfig.service} placeholder="checkout" />
		</label>
		<label class="field">
			<span class="micro-label">Window</span>
			<input class="mono" bind:value={ctrl.runnerConfig.windowVal} placeholder="30m" />
		</label>
		<label class="field wide">
			<span class="micro-label">Target URL (--local / smoke / verify)</span>
			<input class="mono" bind:value={ctrl.runnerConfig.targetUrl} placeholder="http://127.0.0.1:5055/" />
		</label>
		<label class="field">
			<span class="micro-label">Soak</span>
			<input class="mono" bind:value={ctrl.runnerConfig.soak} placeholder="2s" />
		</label>
		<label class="field">
			<span class="micro-label">Concurrency</span>
			<input class="mono" type="number" min="1" max="64" bind:value={ctrl.runnerConfig.concurrency} />
		</label>
		<label class="field">
			<span class="micro-label">Rate (RPS)</span>
			<input class="mono" type="number" min="0" max="10000" bind:value={ctrl.runnerConfig.rate} placeholder="50" />
		</label>
		<label class="field">
			<span class="micro-label">Compare</span>
			<select class="mono" bind:value={ctrl.runnerConfig.compare}>
				<option value="">none</option>
				<option value="baseline">baseline</option>
			</select>
		</label>
		<label class="field wide">
			<span class="micro-label">Journey JSON (--journey)</span>
			<input class="mono" bind:value={ctrl.runnerConfig.journey} placeholder="journey.json" />
		</label>
		<label class="field">
			<span class="micro-label">Apdex T</span>
			<input class="mono" bind:value={ctrl.runnerConfig.apdexT} placeholder="500ms" />
		</label>
		<label class="field">
			<span class="micro-label">Profile</span>
			<select class="mono" bind:value={ctrl.runnerConfig.profile}>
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
			<input class="mono" bind:value={ctrl.runnerConfig.prometheus} placeholder="http://localhost:9090" />
		</label>
		<label class="field">
			<span class="micro-label">Tempo URL</span>
			<input class="mono" bind:value={ctrl.runnerConfig.tempo} placeholder="http://localhost:3200" />
		</label>
		<label class="field">
			<span class="micro-label">Loki URL</span>
			<input class="mono" bind:value={ctrl.runnerConfig.loki} placeholder="http://localhost:3100" />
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

	.telemetry-bar {
		display: flex;
		justify-content: space-between;
		align-items: center;
		gap: 12px;
		flex-wrap: wrap;
		padding: 10px 12px;
		background: var(--paper);
		border: 1.5px solid var(--ink);
	}

	.telemetry-meta {
		display: flex;
		flex-direction: column;
		gap: 4px;
	}

	.telemetry-sub {
		font-size: 11px;
		color: var(--ink-2);
	}

	.telemetry-actions {
		display: flex;
		gap: 8px;
	}

	.quick-routes {
		display: flex;
		flex-wrap: wrap;
		align-items: center;
		gap: 6px;
	}

	.route-chip {
		padding: 3px 8px;
		font-size: 10.5px;
		border: 1px solid var(--ink);
		background: var(--paper);
	}

	.route-chip:hover {
		background: var(--accent-soft);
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

	.cap-btn.primary {
		background: var(--chrome);
		color: var(--accent);
		font-weight: 600;
	}

	.probed-strip {
		font-size: 11px;
		color: var(--ink-2);
		padding: 6px 10px;
		background: var(--paper);
		border: 1px solid var(--rule);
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
		max-height: 320px;
		overflow: auto;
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
