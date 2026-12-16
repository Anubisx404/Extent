<script lang="ts">
	import type { FrontendVitalsData } from '$lib/domain/types';
	import StatusChip from '$lib/components/primitives/StatusChip.svelte';

	interface Props {
		frontend?: FrontendVitalsData;
		selectedRoute?: string | null;
	}

	let { frontend, selectedRoute = null }: Props = $props();

	const probedPath = $derived.by(() => {
		if (!frontend?.url) return '';
		try {
			return new URL(frontend.url).pathname || '/';
		} catch {
			return frontend.url;
		}
	});

	const routeDiffers = $derived(
		Boolean(frontend?.status === 'measured' && selectedRoute && probedPath && selectedRoute !== probedPath)
	);

	const metrics = $derived.by(() => {
		const f = frontend;
		const measured = f?.status === 'measured';
		return [
			{ key: 'ttfb', label: 'TTFB', fullName: 'Time to First Byte', target: '< 800ms', val: measured ? `${f!.ttfbMs.toFixed(0)} ms` : '—', pct: measured ? Math.min(100, (f!.ttfbMs / 800) * 100) : 0, verdict: f?.budgets?.ttfb ?? 'missing' },
			{ key: 'fcp', label: 'FCP', fullName: 'First Contentful Paint', target: '< 1800ms', val: measured ? `${f!.fcpMs.toFixed(0)} ms` : '—', pct: measured ? Math.min(100, (f!.fcpMs / 1800) * 100) : 0, verdict: f?.budgets?.fcp ?? 'missing' },
			{ key: 'lcp', label: 'LCP', fullName: 'Largest Contentful Paint', target: '< 2500ms', val: measured ? `${f!.lcpMs.toFixed(0)} ms` : '—', pct: measured ? Math.min(100, (f!.lcpMs / 2500) * 100) : 0, verdict: f?.budgets?.lcp ?? 'missing' },
			{ key: 'inp', label: 'INP', fullName: 'Interaction to Next Paint', target: '< 200ms', val: measured ? `${f!.inpMs.toFixed(0)} ms` : '—', pct: measured ? Math.min(100, (f!.inpMs / 200) * 100) : 0, verdict: f?.budgets?.inp ?? 'missing' },
			{ key: 'cls', label: 'CLS', fullName: 'Cumulative Layout Shift', target: '< 0.10', val: measured ? f!.cls.toFixed(3) : '—', pct: measured ? Math.min(100, (f!.cls / 0.1) * 100) : 0, verdict: f?.budgets?.cls ?? 'missing' },
			{ key: 'tbt', label: 'TBT', fullName: 'Total Blocking Time', target: '< 200ms', val: measured ? `${f!.tbtMs.toFixed(0)} ms` : '—', pct: measured ? Math.min(100, (f!.tbtMs / 200) * 100) : 0, verdict: f?.budgets?.tbt ?? 'missing' },
			{ key: 'hydration', label: 'HYDRATION', fullName: 'Client Hydration Time', target: '< 500ms', val: measured ? `${f!.hydrationMs.toFixed(0)} ms` : '—', pct: measured ? Math.min(100, (f!.hydrationMs / 500) * 100) : 0, verdict: f?.budgets?.hydration ?? 'missing' }
		];
	});

	function chipStatus(verdict: string) {
		if (verdict === 'good') return 'measured' as const;
		if (verdict === 'needs-improvement' || verdict === 'poor') return 'unavailable' as const;
		return 'not collected' as const;
	}
</script>

<div class="vitals-wrap">
	{#if frontend?.status !== 'measured'}
		<p class="hint mono">Browser Core Web Vitals not collected yet. Run <strong>extent report --browser</strong> with a target URL.</p>
	{:else}
		<p class="hint mono">
			Probed HTML page: <strong>{frontend.url || '/'}</strong>
			{#if frontend.browser} · {frontend.browser}{/if}
			· {frontend.longTaskCount} long task(s)
			{#if frontend.hydrationSource} · hydration mark: {frontend.hydrationSource}{/if}
		</p>
		{#if routeDiffers}
			<p class="hint mono">
				Note: Selected route <strong>{selectedRoute}</strong> is tracked in Layers 2 & 6; Browser Web Vitals only apply to the probed HTML page ({probedPath}).
			</p>
		{/if}
	{/if}
	<div class="vitals-grid">
		{#each metrics as m}
			<div class="vital-card">
				<div class="vital-head">
					<span class="micro-label">{m.label}</span>
					<StatusChip status={chipStatus(m.verdict)} />
				</div>
				<div class="vital-name">{m.fullName}</div>
				<div class="vital-val display">{m.val}</div>
				<div class="bar-track"><div class="bar-fill" class:warn={m.verdict === 'poor' || m.verdict === 'needs-improvement'} style:width="{m.pct}%"></div></div>
				<div class="vital-foot mono"><span>Budget {m.target}</span><span>{m.verdict}</span></div>
			</div>
		{/each}
	</div>
</div>

<style>
	.hint {
		margin: 0 0 12px;
		font-size: 12px;
		color: var(--ink-2);
	}

	.vitals-grid {
		display: grid;
		grid-template-columns: repeat(auto-fit, minmax(150px, 1fr));
		gap: 12px;
	}

	.vital-card {
		background: var(--paper);
		border: 1px solid var(--ink);
		padding: 10px 12px;
	}

	.vital-head {
		display: flex;
		justify-content: space-between;
		align-items: center;
		gap: 6px;
	}

	.vital-name {
		font-size: 11px;
		color: var(--ink-2);
		margin-top: 4px;
		line-height: 1.25;
	}

	.vital-val {
		font-size: 22px;
		font-weight: 600;
		margin: 6px 0;
	}

	.bar-track {
		height: 6px;
		background: var(--rule);
		overflow: hidden;
		margin-bottom: 6px;
	}

	.bar-fill {
		height: 100%;
		background: var(--accent);
		transition: width 220ms ease;
	}

	.bar-fill.warn {
		background: var(--warn);
	}

	.vital-foot {
		display: flex;
		justify-content: space-between;
		font-size: 10px;
		color: var(--ink-2);
	}
</style>
