<script lang="ts">
	import type { SignalStatusMap } from '$lib/domain/types';
	import { useDashboard } from '$lib/state/dashboard.svelte';

	let { signalStatus }: { signalStatus: SignalStatusMap } = $props();
	const ctrl = useDashboard();
</script>

<svg viewBox="0 0 608 336" class="runtime-svg" role="img" aria-label="Local LGTM runtime stack">
	<g>
		<rect x="2" y="102" width="116" height="52" fill="var(--surface)" stroke="var(--ink)" stroke-width="2" />
		<text x="12" y="122" font-size="14" fill="var(--ink)">Application</text>
		<text x="12" y="140" font-size="11" font-family="var(--font-mono)" fill="var(--ink-2)">OTLP export</text>
	</g>

	<path d="M118 128 H148" stroke="var(--ink)" stroke-width="1.5" fill="none" />

	<g class="clickable" onclick={() => ctrl.openOverlay('daemon_collector')} role="button" tabindex="0" onkeydown={(e) => e.key === 'Enter' && ctrl.openOverlay('daemon_collector')}>
		<rect x="148" y="102" width="120" height="52" fill="var(--surface)" stroke="var(--ink)" stroke-width="2" />
		<text x="158" y="122" font-size="14" fill="var(--ink)">Collector</text>
		<text x="158" y="140" font-size="11" font-family="var(--font-mono)" fill="var(--ink-2)">:4317 / :4318</text>
	</g>

	<path d="M268 128 H290 M290 36 V216" stroke="var(--ink)" stroke-width="1.5" fill="none" />
	<path d="M268 272 H310 V50" stroke="var(--ink-2)" stroke-width="1.5" stroke-dasharray="4 4" fill="none" />

	{#each [
		{ name: 'Prometheus', port: ':9090', y: 10, st: signalStatus.prometheus, overlay: 'daemon_prom' as const },
		{ name: 'Tempo', port: ':3200', y: 100, st: signalStatus.tempo, overlay: 'daemon_prom' as const },
		{ name: 'Loki', port: ':3100', y: 190, st: signalStatus.loki, overlay: 'daemon_loki' as const }
	] as node}
		<path d="M290 {node.y + 26} H340" stroke="var(--ink)" stroke-width="1.5" fill="none" />
		<path d="M310 {node.y + 40} H334" stroke="var(--ink-2)" stroke-width="1.5" stroke-dasharray="4 4" fill="none" />
		<path d="M340 {node.y + 40} l-7 -4 v8 z" fill="var(--ink-2)" />

		<g class="clickable" onclick={() => ctrl.openOverlay(node.overlay)} role="button" tabindex="0" onkeydown={(e) => e.key === 'Enter' && ctrl.openOverlay(node.overlay)}>
			<rect x="342" y={node.y} width="150" height="52" fill="var(--surface)" stroke="var(--ink)" stroke-width="2" />
			<text x="352" y={node.y + 20} font-size="14" fill="var(--ink)">{node.name}</text>
			<text x="352" y={node.y + 38} font-size="11" font-family="var(--font-mono)" fill="var(--ink-2)">{node.port}</text>
			{#if node.st === 'measured'}
				<rect x="462" y={node.y + 14} width="22" height="22" fill="var(--ink)" />
			{:else if node.st === 'unavailable'}
				<rect x="462" y={node.y + 14} width="22" height="22" fill="var(--surface)" stroke="var(--ink-2)" stroke-width="1.5" />
				<path d="M462 {node.y + 14} L484 {node.y + 36} M462 {node.y + 36} L484 {node.y + 14}" stroke="var(--ink-2)" stroke-width="1.5" />
			{:else}
				<rect x="462" y={node.y + 14} width="22" height="22" fill="var(--surface)" stroke="var(--ink-2)" stroke-width="1.5" stroke-dasharray="3 3" />
			{/if}
		</g>

		<path d="M492 {node.y + 26} H512" stroke="var(--ink)" stroke-width="1" fill="none" />
	{/each}

	<path d="M512 36 V216 M512 128 H524" stroke="var(--ink)" stroke-width="1" fill="none" />
	<rect x="524" y="102" width="78" height="52" fill="var(--surface)" stroke="var(--ink)" stroke-width="2" />
	<text x="534" y="122" font-size="14" fill="var(--ink)">Grafana</text>
	<text x="534" y="140" font-size="11" font-family="var(--font-mono)" fill="var(--ink-2)">:3000</text>

	<rect x="144" y="242" width="128" height="60" fill="none" stroke="var(--ink)" stroke-width="2" />
	<rect x="148" y="246" width="120" height="52" fill="var(--accent-soft)" stroke="var(--ink)" stroke-width="1.5" />
	<text x="158" y="266" font-size="14" fill="var(--ink)">extent report</text>
	<text x="158" y="284" font-size="11" font-family="var(--font-mono)" fill="var(--ink-2)">this report</text>

	<path d="M2 320 H30" stroke="var(--ink)" stroke-width="1.5" />
	<text x="36" y="324" font-size="11" fill="var(--ink-2)">telemetry</text>
	<path d="M112 320 H140" stroke="var(--ink-2)" stroke-width="1.5" stroke-dasharray="4 4" />
	<text x="146" y="324" font-size="11" fill="var(--ink-2)">evidence queries</text>
	<text x="602" y="324" font-size="11" fill="var(--ink-2)" text-anchor="end">swatch = active source status</text>
</svg>

<style>
	.runtime-svg {
		width: 100%;
		max-width: 608px;
		height: auto;
	}

	.clickable {
		cursor: pointer;
	}

	.clickable:hover rect:first-child {
		fill: var(--accent-soft);
	}
</style>
