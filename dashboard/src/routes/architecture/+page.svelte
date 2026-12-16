<script lang="ts">
	import { useDashboard } from '$lib/state/dashboard.svelte';
	import PageHeader from '$lib/components/shell/PageHeader.svelte';
	import BoardPanel from '$lib/components/shell/BoardPanel.svelte';
	import DataTable from '$lib/components/primitives/DataTable.svelte';
	import WorkflowDiagram from '$lib/components/charts/WorkflowDiagram.svelte';
	import ComponentsDiagram from '$lib/components/charts/ComponentsDiagram.svelte';
	import RuntimeDiagram from '$lib/components/charts/RuntimeDiagram.svelte';
	import TelemetryStackMatrix from '$lib/components/charts/TelemetryStackMatrix.svelte';

	const ctrl = useDashboard();
	const d = $derived(ctrl.activeData);
</script>

<PageHeader
	index="10"
	title="Architecture"
	purpose="How Extent is built and where this report comes from. Every mutation is planned first and recorded so it can be previewed and undone."
	meta="DOCS/ARCHITECTURE.MD"
/>

<div class="board">
	<BoardPanel title="Workflow" figure="Fig. A1 — commands in order (click read-only boxes to run)" span={12}>
		<WorkflowDiagram phases={d.architecture.phases} />
	</BoardPanel>

	<BoardPanel title="Components" figure="Fig. A2 — packages by layer" span={12}>
		<ComponentsDiagram layers={d.architecture.layers} />
	</BoardPanel>

	<BoardPanel title="Runtime" figure="Fig. A3 — the local LGTM stack (click nodes)" span={6}>
		<RuntimeDiagram signalStatus={d.signalStatus} />
	</BoardPanel>

	<BoardPanel title="Design goals" figure="Extent vs doing it by hand" span={6}>
		<ul class="goals">
			{#each d.architecture.goals as item}
				<li>
					<span class="g-title">{item.goal}</span>
					<span class="g-desc">{item.description}</span>
				</li>
			{/each}
		</ul>
	</BoardPanel>

	<BoardPanel title="Telemetry Stack Pillars" figure="OpenTelemetry · Loki · Mimir/Prometheus · Tempo · Grafana" span={12}>
		<TelemetryStackMatrix data={d} localTelemetry={ctrl.localTelemetry} />
	</BoardPanel>

	<BoardPanel title="LGTM stack daemons" figure="Container inventory" span={7}>
		<DataTable
			compact={true}
			columns={[
				{ key: 'daemon', label: 'DAEMON', kind: 'mono' },
				{ key: 'image', label: 'CONTAINER IMAGE', kind: 'mono' },
				{ key: 'ports', label: 'PORTS', kind: 'mono' },
				{ key: 'memory', label: 'STATE / MEMORY', kind: 'mono' },
				{ key: 'status', label: 'STATUS', kind: 'chip' }
			]}
			rows={d.architecture.daemons}
		/>
	</BoardPanel>

	<BoardPanel title="Collector pipeline contract" figure="otel-collector.yaml · read-only" span={5}>
		<pre class="yaml mono">{d.architecture.collectorYaml}</pre>
	</BoardPanel>
</div>

<style>
	.goals {
		list-style: none;
		margin: 0;
		padding: 0;
	}

	.goals li {
		display: grid;
		grid-template-columns: 185px 1fr;
		gap: 16px;
		padding: 14px 0;
		border-top: 1px solid var(--rule);
	}

	.goals li:first-child {
		border-top-color: var(--ink);
	}

	.g-title {
		font-size: 15px;
		font-weight: 600;
	}

	.g-desc {
		font-size: 14px;
		color: var(--ink-2);
	}

	.yaml {
		margin: 0;
		padding: 14px 16px;
		background: var(--paper);
		border: 1px solid var(--ink);
		font-size: 11.5px;
		line-height: 1.65;
		max-height: 360px;
		overflow: auto;
	}
</style>
