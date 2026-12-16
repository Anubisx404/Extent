<script lang="ts">
	import type { LayerMetricsData, SourceStatus } from '$lib/domain/types';
	import StatusChip from '$lib/components/primitives/StatusChip.svelte';

	interface Props {
		layers?: LayerMetricsData;
	}

	let { layers }: Props = $props();

	function normalizeStatus(s?: string): SourceStatus {
		if (s === 'measured' || s === 'missing' || s === 'unavailable' || s === 'not collected') return s;
		return 'not collected';
	}

	const rows = $derived.by(() => {
		const l = layers;
		return [
			{
				idx: 'L1',
				name: 'Infrastructure & OS',
				status: normalizeStatus(l?.infrastructure?.status),
				summary: l?.infrastructure?.status === 'measured'
					? `CPU ${(l.infrastructure.cpuUtilizationPct ?? 0).toFixed(0)}% · Load ${(l.infrastructure.loadAvg1m ?? 0).toFixed(2)} · Container ${(l.infrastructure.containerCpuUtilPct ?? 0).toFixed(0)}%`
					: 'Requires node-exporter / cAdvisor'
			},
			{
				idx: 'L2',
				name: 'Network & Edge',
				status: normalizeStatus(l?.networkEdge?.status),
				summary: l?.networkEdge?.status === 'measured'
					? `DNS ${l.networkEdge.dnsLookupMs.toFixed(1)}ms · TLS ${l.networkEdge.tlsHandshakeMs.toFixed(1)}ms · Jitter ${l.networkEdge.jitterMs.toFixed(1)}ms`
					: 'Pass target URL to probe'
			},
			{
				idx: 'L3',
				name: 'Database & Storage',
				status: normalizeStatus(l?.databaseStorage?.status),
				summary: l?.databaseStorage?.status === 'measured'
					? `p95 ${(l.databaseStorage.queryP95Ms ?? 0).toFixed(1)}ms · Plan/Exec ${(l.databaseStorage.planTimeMs ?? 0).toFixed(1)}/${(l.databaseStorage.execTimeMs ?? 0).toFixed(1)}ms · N+1 ${l.databaseStorage.nPlusOneFindingsCount ?? 0}`
					: 'No DB telemetry in window'
			},
			{
				idx: 'L4',
				name: 'Caching & Messaging',
				status: normalizeStatus(l?.cacheMessaging?.status),
				summary: l?.cacheMessaging?.status === 'measured'
					? `Cache Hit ${((l.cacheMessaging.cacheHitRatio ?? 0) * 100).toFixed(0)}% · Queue ${l.cacheMessaging.queueDepth ?? 0}`
					: 'No Redis/Queue metrics'
			},
			{
				idx: 'L5',
				name: 'App Runtime',
				status: normalizeStatus(l?.applicationRuntime?.status),
				summary: l?.applicationRuntime?.status === 'measured'
					? `EventLoop ${(l.applicationRuntime.eventLoopLagMs ?? 0).toFixed(1)}ms · GC ${(l.applicationRuntime.gcPauseP95Ms ?? 0).toFixed(1)}ms · Pool ${(l.applicationRuntime.workerPoolUtilPct ?? 0).toFixed(0)}%`
					: 'No runtime metrics'
			},
			{
				idx: 'L6',
				name: 'API & Endpoints',
				status: normalizeStatus(l?.apiEndpoint?.status),
				summary: l?.apiEndpoint?.status === 'measured'
					? `RPS ${(l.apiEndpoint.rps ?? 0).toFixed(1)} · p95 ${(l.apiEndpoint.p95Ms ?? 0).toFixed(1)}ms · gRPC ${(l.apiEndpoint.grpcP95Ms ?? 0).toFixed(0)}ms`
					: 'No HTTP RED samples'
			},
			{
				idx: 'L7',
				name: 'Frontend Web Vitals',
				status: normalizeStatus(l?.frontend?.status),
				summary: l?.frontend?.status === 'measured'
					? `${l.frontend.source}: LCP ${l.frontend.lcpMs.toFixed(0)}ms · INP ${l.frontend.inpMs.toFixed(0)}ms · CLS ${l.frontend.cls.toFixed(3)}`
					: 'Run extent report --browser'
			},
			{
				idx: 'L8',
				name: 'End-to-End & Apdex',
				status: normalizeStatus(l?.endToEnd?.status),
				summary: l?.endToEnd?.apdex
					? `Apdex ${l.endToEnd.apdex.score.toFixed(2)} (${l.endToEnd.apdex.rating}) · T=${l.endToEnd.apdex.thresholdMs.toFixed(0)}ms`
					: 'Run soak or --journey'
			}
		];
	});
</script>

<div class="layers-grid">
	{#each rows as row}
		<div class="layer-card">
			<div class="layer-head">
				<span class="mono idx">{row.idx}</span>
				<span class="name">{row.name}</span>
				<StatusChip status={row.status} />
			</div>
			<div class="layer-summary mono">{row.summary}</div>
		</div>
	{/each}
</div>

<style>
	.layers-grid {
		display: grid;
		grid-template-columns: repeat(auto-fit, minmax(230px, 1fr));
		gap: 10px;
	}

	.layer-card {
		background: var(--paper);
		border: 1px solid var(--ink);
		padding: 10px 12px;
	}

	.layer-head {
		display: flex;
		align-items: center;
		gap: 8px;
		margin-bottom: 6px;
	}

	.idx {
		font-size: 11px;
		font-weight: 700;
		color: var(--ink-2);
	}

	.name {
		font-size: 13px;
		font-weight: 600;
		margin-right: auto;
	}

	.layer-summary {
		font-size: 11px;
		color: var(--ink-2);
	}
</style>
