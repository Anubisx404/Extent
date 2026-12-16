<script lang="ts">
	import { useDashboard } from '$lib/state/dashboard.svelte';
	import PageHeader from '$lib/components/shell/PageHeader.svelte';
	import BoardPanel from '$lib/components/shell/BoardPanel.svelte';
	import DataTable from '$lib/components/primitives/DataTable.svelte';
	import StatusSwatch from '$lib/components/primitives/StatusSwatch.svelte';
	import StatusChip from '$lib/components/primitives/StatusChip.svelte';

	const ctrl = useDashboard();
	const d = $derived(ctrl.activeData);

	const levelCounts = $derived.by(() => {
		const counts: Record<string, number> = { error: 0, warn: 0, info: 0, other: 0 };
		for (const item of d.logs) {
			const lvl = item.level.toLowerCase();
			if (lvl.includes('err')) counts.error++;
			else if (lvl.includes('warn')) counts.warn++;
			else if (lvl.includes('info')) counts.info++;
			else counts.other++;
		}
		return [
			{ name: 'error', count: counts.error },
			{ name: 'warn', count: counts.warn },
			{ name: 'info', count: counts.info },
			{ name: 'other', count: counts.other },
			{ name: 'anomalies', count: d.logAnomalies.length }
		];
	});
</script>

<PageHeader
	index="05"
	title="Logs"
	purpose="Error and warning anomalies and log events correlated with the target service."
	meta="LOKI · {d.signalStatus.loki.toUpperCase()} · {d.logs.length} EVENTS"
/>

<div class="board">
	<BoardPanel title="Log levels" figure="Fig. 9 — 1 mark = 1 event" span={4}>
		<ul class="levels">
			{#each levelCounts as lev}
				<li>
					<span class="name">{lev.name}</span>
					<span class="st">
						<StatusSwatch status={d.signalStatus.loki} size={14} />
						<span>{d.signalStatus.loki}</span>
					</span>
					<span class="dash display">{d.signalStatus.loki === 'measured' ? lev.count : '—'}</span>
				</li>
			{/each}
		</ul>
		<p class="note">When Loki is unavailable or not collected, every level is a gap, not a zero.</p>
	</BoardPanel>

	<BoardPanel title="Correlated log stream & anomalies" figure="Trace-correlated Loki events" span={8}>
		{#if d.logs.length > 0}
			<DataTable
				compact={true}
				columns={[
					{ key: 'level', label: 'LEVEL', kind: 'mono' },
					{ key: 'traceId', label: 'TRACE ID', kind: 'mono' },
					{ key: 'requestId', label: 'REQ ID', kind: 'mono' },
					{ key: 'message', label: 'MESSAGE', kind: 'text' }
				]}
				rows={d.logs}
			/>
		{:else}
			<div class="unavail-head">
				<button type="button" class="chip-btn" onclick={() => ctrl.openOverlay('daemon_loki')}>
					<StatusChip status={d.signalStatus.loki} />
				</button>
				<span>Loki status: {d.signalStatus.loki}. Start Local Telemetry (no Docker) or extent stack up, then run extent report.</span>
			</div>
			<pre class="cmd mono">{d.rerunCommand}</pre>
			<p class="note">
				Log events, levels and anomalies appear here once Loki or Local Telemetry answers.
			</p>
		{/if}
	</BoardPanel>
</div>

<style>
	.levels {
		list-style: none;
		margin: 0;
		padding: 0;
		display: flex;
		flex-direction: column;
		gap: 12px;
	}

	.levels li {
		display: grid;
		grid-template-columns: 90px 1fr 24px;
		align-items: center;
		gap: 10px;
	}

	.name {
		font-size: 13px;
	}

	.st {
		display: inline-flex;
		align-items: center;
		gap: 8px;
		font-size: 12px;
		color: var(--ink-2);
	}

	.dash {
		text-align: right;
		font-size: 16px;
		font-weight: 600;
	}

	.unavail-head {
		display: flex;
		align-items: center;
		gap: 16px;
		font-size: 15px;
		color: var(--ink-2);
		flex-wrap: wrap;
	}

	.chip-btn {
		padding: 4px 8px;
		border: 1px solid var(--rule);
	}

	.chip-btn:hover {
		background: var(--accent-soft);
		border-color: var(--ink);
	}

	.cmd {
		margin: 18px 0;
		padding: 16px;
		background: var(--paper);
		border: 1px solid var(--ink);
		font-size: 13px;
		line-height: 1.55;
		overflow-x: auto;
	}

	.note {
		margin: 16px 0 0;
		font-size: 13px;
		color: var(--ink-2);
	}
</style>
