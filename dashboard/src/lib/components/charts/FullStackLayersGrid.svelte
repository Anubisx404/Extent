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
		const infra = l?.infrastructure;
		const db = l?.databaseStorage;
		const rt = l?.applicationRuntime;
		const api = l?.apiEndpoint;
		const fe = l?.frontend;
		const e2e = l?.endToEnd;
		return [
			{
				idx: 'L1',
				name: 'Infrastructure & OS',
				status: normalizeStatus(infra?.status),
				summary: infra?.status === 'measured'
					? [
							`Host CPU ${(infra.cpuUtilizationPct ?? 0).toFixed(0)}%`,
							infra.rssBytes ? `RSS ${(infra.rssBytes / (1024 * 1024)).toFixed(1)} MB` : '',
							infra.containerCpuUtilPct && infra.containerCpuUtilPct > 0
								? `Container ${infra.containerCpuUtilPct.toFixed(0)}%`
								: 'No containers'
						].filter(Boolean).join(' · ')
					: 'Requires node-exporter / cAdvisor or Local Telemetry'
			},
			{
				idx: 'L2',
				name: 'Network & Edge',
				status: normalizeStatus(l?.networkEdge?.status),
				summary: l?.networkEdge?.status === 'measured'
					? `${l.networkEdge.protocol || 'HTTP'} · DNS ${l.networkEdge.dnsLookupMs.toFixed(1)}ms · TCP ${l.networkEdge.tcpConnectMs.toFixed(1)}ms · TTFB ${l.networkEdge.ttfbMs.toFixed(1)}ms · Jitter ${l.networkEdge.jitterMs.toFixed(1)}ms`
					: 'Pass target URL to probe'
			},
			{
				idx: 'L3',
				name: 'Database & Storage',
				status: normalizeStatus(db?.status),
				summary: db?.status === 'measured'
					? [
							`p50/p95/p99 ${(db.queryP50Ms ?? 0).toFixed(1)}/${(db.queryP95Ms ?? 0).toFixed(1)}/${(db.queryP99Ms ?? 0).toFixed(1)}ms`,
							db.dbShare ? `DB Share ${(db.dbShare * 100).toFixed(0)}%` : '',
							db.poolMax ? `Pool ${db.poolActive ?? 0}/${db.poolMax}` : '',
							`N+1 ${db.nPlusOneFindingsCount ?? 0}`
						].filter(Boolean).join(' · ')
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
				status: normalizeStatus(rt?.status),
				summary: rt?.status === 'measured'
					? [
							rt.heapUsedBytes ? `Heap ${(rt.heapUsedBytes / (1024 * 1024)).toFixed(1)} MB` : '',
							`GC ${(rt.gcPauseP95Ms ?? 0).toFixed(1)}ms`,
							`Pool ${(rt.workerPoolUtilPct ?? 0).toFixed(0)}%`,
							rt.eventLoopLagMs ? `EventLoop ${rt.eventLoopLagMs.toFixed(1)}ms` : '',
							rt.goroutines ? `Goroutines ${rt.goroutines.toFixed(0)}` : ''
						].filter(Boolean).join(' · ')
					: 'No runtime metrics'
			},
			{
				idx: 'L6',
				name: 'API & Endpoints',
				status: normalizeStatus(api?.status),
				summary: api?.status === 'measured'
					? `RPS ${(api.rps ?? 0).toFixed(1)} · p50/p95/p99 ${(api.p50Ms ?? 0).toFixed(1)}/${(api.p95Ms ?? 0).toFixed(1)}/${(api.p99Ms ?? 0).toFixed(1)}ms · Err ${(api.errorRatePct ?? 0).toFixed(2)}%`
					: 'No HTTP RED samples'
			},
			{
				idx: 'L7',
				name: 'Frontend Web Vitals',
				status: normalizeStatus(fe?.status),
				summary: fe?.status === 'measured'
					? `${fe.source}: LCP ${fe.lcpMs.toFixed(0)}ms · INP ${fe.inpMs.toFixed(0)}ms · CLS ${fe.cls.toFixed(3)} · Hydration ${fe.hydrationMs.toFixed(0)}ms`
					: 'Run extent report --browser'
			},
			{
				idx: 'L8',
				name: 'End-to-End & Apdex',
				status: normalizeStatus(e2e?.status),
				summary: e2e?.apdex
					? [
							`Apdex ${e2e.apdex.score.toFixed(2)} (${e2e.apdex.rating})`,
							e2e.journeyName ? `${e2e.journeyName} (${e2e.steps?.length ?? 0} steps, ${(e2e.journeyDurationMs ?? 0).toFixed(1)}ms)` : `T=${e2e.apdex.thresholdMs.toFixed(0)}ms`
						].join(' · ')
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
