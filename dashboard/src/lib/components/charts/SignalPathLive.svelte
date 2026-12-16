<script lang="ts">
	import type { SignalStatusMap, SourceStatus } from '$lib/domain/types';
	import { useDashboard } from '$lib/state/dashboard.svelte';

	let {
		serviceName,
		signalStatus
	}: {
		serviceName: string;
		signalStatus: SignalStatusMap;
	} = $props();

	const ctrl = useDashboard();

	function sublabel(st: SourceStatus, okText: string): string {
		if (st === 'measured') return okText;
		return st;
	}
</script>

<svg viewBox="0 0 524 204" class="sig-svg" role="img" aria-label="OTLP telemetry signal path">
	<g>
		<rect x="1" y="74" width="118" height="48" fill="var(--surface)" stroke="var(--ink)" stroke-width="2" />
		<text x="11" y="90" font-size="10" font-weight="600" fill="var(--ink-2)" letter-spacing="0.8">SERVICE</text>
		<text x="11" y="109" font-size="13" font-family="var(--font-mono)" fill="var(--ink)">{serviceName}</text>
	</g>

	<path d="M120 98 H148" stroke="var(--ink)" stroke-width="1.5" fill="none" />

	<g class="clickable" onclick={() => ctrl.openOverlay('daemon_collector')} role="button" tabindex="0" onkeydown={(e) => e.key === 'Enter' && ctrl.openOverlay('daemon_collector')}>
		<rect x="148" y="74" width="104" height="48" fill="var(--surface)" stroke="var(--ink)" stroke-width="2" />
		<text x="158" y="90" font-size="10" font-weight="600" fill="var(--ink-2)" letter-spacing="0.8">OTLP :4318</text>
		<text x="158" y="109" font-size="14" fill="var(--ink)">Collector</text>
	</g>

	<path d="M253 98 H270 M270 28 V168" stroke="var(--ink)" stroke-width="1.5" fill="none" />

	{#each [
		{ name: 'Prometheus', sub: sublabel(signalStatus.prometheus, 'measured'), st: signalStatus.prometheus, y: 6, overlay: 'daemon_prom' as const },
		{ name: 'Tempo', sub: sublabel(signalStatus.tempo, 'measured'), st: signalStatus.tempo, y: 76, overlay: 'daemon_prom' as const },
		{ name: 'Loki', sub: sublabel(signalStatus.loki, 'measured'), st: signalStatus.loki, y: 146, overlay: 'daemon_loki' as const }
	] as node}
		<path
			d="M270 {node.y + 22} H288"
			stroke={node.st === 'measured' ? 'var(--ink)' : 'var(--ink-2)'}
			stroke-width="1.5"
			stroke-dasharray={node.st === 'measured' ? undefined : '4 4'}
			fill="none"
		/>

		<g class="clickable" onclick={() => ctrl.openOverlay(node.overlay)} role="button" tabindex="0" onkeydown={(e) => e.key === 'Enter' && ctrl.openOverlay(node.overlay)}>
			<rect x="290" y={node.y} width="228" height="44" fill="var(--surface)" stroke="var(--ink)" stroke-width="2" />
			{#if node.st === 'measured'}
				<rect x="298" y={node.y + 8} width="28" height="28" fill="var(--ink)" />
			{:else if node.st === 'unavailable'}
				<rect x="298" y={node.y + 8} width="28" height="28" fill="var(--surface)" stroke="var(--ink-2)" stroke-width="1.5" />
				<path d="M298 {node.y + 8} L326 {node.y + 36} M298 {node.y + 36} L326 {node.y + 8}" stroke="var(--ink-2)" stroke-width="1.5" />
			{:else}
				<rect x="298" y={node.y + 8} width="28" height="28" fill="var(--surface)" stroke="var(--ink-2)" stroke-width="1.5" stroke-dasharray="3 3" />
			{/if}
			<text x="336" y={node.y + 17} font-size="14" fill="var(--ink)">{node.name}</text>
			<text x="336" y={node.y + 34} font-size="12" font-family="var(--font-mono)" fill="var(--ink-2)">{node.sub}</text>
		</g>

		{#if node.st === 'measured'}
			<circle cx="279" cy={node.y + 22} r="3.5" fill="var(--accent)" stroke="var(--ink)" stroke-width="1.2" class="pulse-dot" />
		{/if}
	{/each}
</svg>

<style>
	.sig-svg {
		width: 100%;
		max-width: 524px;
		height: auto;
	}

	.clickable {
		cursor: pointer;
	}

	.clickable:hover rect:first-child {
		fill: var(--accent-soft);
	}

	.pulse-dot {
		animation: flow-pulse 1.8s ease-in-out infinite;
	}

	@keyframes flow-pulse {
		0%,
		100% {
			opacity: 1;
		}
		50% {
			opacity: 0.35;
		}
	}
</style>
