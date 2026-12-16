<script lang="ts">
	import type { ExtentCommandResult } from '$lib/domain/types';
	import { useDashboard } from '$lib/state/dashboard.svelte';
	import PageHeader from '$lib/components/shell/PageHeader.svelte';
	import BoardPanel from '$lib/components/shell/BoardPanel.svelte';
	import DataTable from '$lib/components/primitives/DataTable.svelte';
	import PanelLink from '$lib/components/primitives/PanelLink.svelte';
	import CardinalityChart from '$lib/components/charts/CardinalityChart.svelte';
	import ConformanceMeters from '$lib/components/charts/ConformanceMeters.svelte';

	const ctrl = useDashboard();
	const d = $derived(ctrl.activeData);
	let auditCliResult = $state<ExtentCommandResult | null>(null);

	async function runAuditCap(cap: 'cardinality' | 'score') {
		const res = await ctrl.runCapability(cap, { service: d.serviceName });
		if (res) {
			auditCliResult = res;
		}
	}
</script>

<PageHeader
	index="08"
	title="Audit & Score"
	purpose="Telemetry quality rating, OpenTelemetry v1.34 conformance and Loki label cardinality safety."
	meta="EXTENT SCORE · {d.audit.scoreMeasured ? `${d.telemetryScore}/100 ${d.telemetryGrade.toUpperCase()}` : d.telemetryGrade.toUpperCase()} · CARDINALITY {d.audit.cardinalityMeasured ? `${d.audit.cardinalityScore}/100` : 'NOT COLLECTED'}"
/>

<div class="board">
	<BoardPanel title="Loki label cardinality" figure="Fig. 12 — {d.audit.cardinalityMeasured ? `Score ${d.audit.cardinalityScore}/100` : 'Not collected'}" span={7}>
		<CardinalityChart
			labels={d.audit.labels}
			threshold={d.audit.threshold}
			measured={d.audit.cardinalityMeasured}
			score={d.audit.cardinalityScore}
		/>

		{#if d.audit.labels.length > 0}
			<DataTable
				columns={[
					{ key: 'key', label: 'INDEX LABEL KEY', kind: 'mono' },
					{ key: 'cardinalityLabel', label: 'CARDINALITY', kind: 'text' },
					{ key: 'storageType', label: 'STORAGE TYPE', kind: 'text' },
					{ key: 'verdict', label: 'VERDICT', kind: 'chip' }
				]}
				rows={d.audit.labels}
			/>
		{/if}

		<p class="foot">
			{#if d.audit.cardinalityMeasured}
				Cardinality score: {d.audit.cardinalityScore}/100. {d.audit.findings.length === 0 ? 'Zero unbounded label findings detected.' : `${d.audit.findings.length} cardinality finding(s) detected.`}
			{:else}
				Cardinality scan has not been executed yet.
			{/if}
		</p>
	</BoardPanel>

	<BoardPanel title="Telemetry quality score" figure="Fig. 13 — OTel v1.34 conformance" span={5}>
		<ConformanceMeters
			score={d.telemetryScore}
			grade={d.telemetryGrade}
			scoreMeasured={d.audit.scoreMeasured}
			scoreComplete={d.audit.scoreComplete}
			scoreSummary={d.audit.scoreSummary}
			findingsCount={d.audit.findings.length}
			indexedLabelsCount={d.audit.indexedLabelsCount}
			headroomPct={d.audit.headroomPct}
			dimensions={d.audit.dimensions}
		/>
		<div class="audit-actions">
			<button type="button" class="audit-btn mono" disabled={ctrl.runningCapability !== null} onclick={() => runAuditCap('cardinality')}>
				{ctrl.runningCapability === 'cardinality' ? 'Running cardinality…' : 'Run extent cardinality'}
			</button>
			<button type="button" class="audit-btn mono" disabled={ctrl.runningCapability !== null} onclick={() => runAuditCap('score')}>
				{ctrl.runningCapability === 'score' ? 'Running score…' : 'Run extent score'}
			</button>
			<button
				type="button"
				class="audit-btn mono"
				disabled={ctrl.telemetryBusy}
				onclick={() => (ctrl.localTelemetry?.running ? ctrl.stopLocalTelemetry() : ctrl.startLocalTelemetry())}
			>
				{ctrl.telemetryBusy
					? 'Working…'
					: ctrl.localTelemetry?.running
						? 'Stop Local Telemetry'
						: 'Start Local Telemetry'}
			</button>
		</div>

		{#if auditCliResult}
			<div class="cli-strip">
				<div class="mono cli-head">
					{auditCliResult.command} · exit {auditCliResult.exitCode} · {auditCliResult.durationMs}ms · {auditCliResult.schema ?? 'raw'}
				</div>
				<pre class="mono cli-body">{auditCliResult.stdout || auditCliResult.stderr || '(no output)'}</pre>
			</div>
		{/if}

		<div class="links">
			<PanelLink href="/methods" label="Methods" />
			<PanelLink href="/architecture" label="Architecture" />
		</div>
	</BoardPanel>
</div>

<style>
	.foot {
		margin: 16px 0 0;
		font-size: 13px;
		color: var(--ink-2);
	}

	.links {
		display: flex;
		gap: 24px;
		margin-top: auto;
	}

	.audit-actions {
		display: flex;
		gap: 10px;
		margin-top: 18px;
		flex-wrap: wrap;
	}

	.audit-btn {
		padding: 7px 12px;
		font-size: 11px;
		border: 1px solid var(--ink);
		background: var(--paper);
	}

	.audit-btn:hover:not(:disabled) {
		background: var(--accent-soft);
	}

	.cli-strip {
		margin-top: 12px;
		background: var(--chrome);
		color: var(--on-chrome);
		border: 1px solid var(--ink);
		padding: 10px 12px;
	}

	.cli-head {
		font-size: 10.5px;
		color: var(--accent);
		margin-bottom: 6px;
	}

	.cli-body {
		margin: 0;
		font-size: 11px;
		max-height: 280px;
		overflow: auto;
		white-space: pre;
		padding-bottom: 4px;
	}
</style>
