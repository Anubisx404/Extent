<script lang="ts">
	import type { NetworkEdgeData } from '$lib/domain/types';
	import KpiTile from '$lib/components/primitives/KpiTile.svelte';

	interface Props {
		network?: NetworkEdgeData;
	}

	let { network }: Props = $props();

	const measured = $derived(network?.status === 'measured');
	const total = $derived(
		measured
			? Math.max(0.01, (network?.dnsLookupMs ?? 0) + (network?.tcpConnectMs ?? 0) + (network?.tlsHandshakeMs ?? 0) + (network?.ttfbMs ?? 0))
			: 1
	);
	const dnsPct = $derived(measured ? ((network?.dnsLookupMs ?? 0) / total) * 100 : 25);
	const tcpPct = $derived(measured ? ((network?.tcpConnectMs ?? 0) / total) * 100 : 25);
	const tlsPct = $derived(measured ? ((network?.tlsHandshakeMs ?? 0) / total) * 100 : 25);
	const ttfbPct = $derived(measured ? ((network?.ttfbMs ?? 0) / total) * 100 : 25);
</script>

<div class="net-wrap">
	{#if measured}
		<div class="net-meta mono">
			{network!.protocol || 'HTTP'} · {network!.samples} sample(s) · source: {network!.source}
		</div>
	{/if}
	<div class="phase-bar" aria-label="Network connection waterfall">
		<div class="seg dns" style:width="{dnsPct}%" title="DNS Lookup"></div>
		<div class="seg tcp" style:width="{tcpPct}%" title="TCP Connect"></div>
		<div class="seg tls" style:width="{tlsPct}%" title="TLS Handshake"></div>
		<div class="seg ttfb" style:width="{ttfbPct}%" title="TTFB"></div>
	</div>
	<div class="net-kpis">
		<KpiTile label="DNS" value={measured ? `${network!.dnsLookupMs.toFixed(1)} ms` : '—'} />
		<KpiTile label="TCP" value={measured ? `${network!.tcpConnectMs.toFixed(1)} ms` : '—'} />
		<KpiTile label="TLS" value={measured ? `${network!.tlsHandshakeMs.toFixed(1)} ms` : '—'} />
		<KpiTile label="TTFB" value={measured ? `${network!.ttfbMs.toFixed(1)} ms` : '—'} />
		<KpiTile label="Edge Hit" value={measured && network!.edgeCacheHeadersObserved ? `${(network!.edgeCacheHitRatio * 100).toFixed(0)}%` : '—'} />
		<KpiTile label="Jitter" value={measured ? `${network!.jitterMs.toFixed(1)} ms` : '—'} />
		<KpiTile label="Loss" value={measured ? `${(network!.packetLossRatio * 100).toFixed(1)}%` : '—'} />
	</div>
</div>

<style>
	.net-meta {
		font-size: 11px;
		color: var(--ink-2);
		margin-bottom: 8px;
	}

	.phase-bar {
		display: flex;
		height: 12px;
		border: 1px solid var(--ink);
		background: var(--paper);
		overflow: hidden;
		margin-bottom: 14px;
	}

	.seg.dns { background: var(--ink); }
	.seg.tcp { background: var(--ink-2); }
	.seg.tls { background: var(--warn); }
	.seg.ttfb { background: var(--accent); }

	.net-kpis {
		display: grid;
		grid-template-columns: repeat(auto-fit, minmax(95px, 1fr));
		gap: 12px;
	}
</style>
