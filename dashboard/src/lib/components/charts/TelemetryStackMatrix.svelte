<script lang="ts">
	import StatusChip from '$lib/components/primitives/StatusChip.svelte';
	import type { DashboardData, LocalTelemetryStatus, SourceStatus } from '$lib/domain/types';

	interface Props {
		data: DashboardData;
		localTelemetry?: LocalTelemetryStatus | null;
		compact?: boolean;
	}

	let { data, localTelemetry = null, compact = false }: Props = $props();

	const pillars = $derived.by(() => {
		const lt = localTelemetry;
		const otelStatus: SourceStatus = lt?.running
			? lt.spansAccepted > 0 || lt.metricsAccepted > 0 || lt.logsAccepted > 0
				? 'measured'
				: 'missing'
			: data.dataOrigin === 'specimen'
				? 'measured'
				: 'not collected';

		const lokiCount = data.logs.length > 0 ? data.logs.length : (lt?.logsAccepted ?? 0);
		const promCount = data.metricEvidence.length > 0 ? data.metricEvidence.length : data.measurements.length;
		const tempoCount = data.traceExamples.length > 0 ? data.traceExamples.length : (lt?.spansAccepted ?? 0);

		return [
			{
				tool: 'OpenTelemetry (OTel)',
				role: 'Collection & Instrumentation',
				status: otelStatus,
				endpoint: lt?.running ? `${lt.otlpUrl} (OTLP/HTTP)` : 'OTLP :4317 / :4318',
				liveMetric: lt?.running
					? `${lt.spansAccepted} spans · ${lt.metricsAccepted} metrics · ${lt.logsAccepted} logs`
					: data.dataOrigin === 'specimen'
						? `${data.signalIngress}`
						: 'Local Telemetry stopped',
				purpose:
					'Standardizes and captures telemetry from your code, runtime, and infrastructure—injecting context (like trace_id) so all data connects automatically.',
				href: '/methods',
				linkLabel: 'Methods (09)'
			},
			{
				tool: 'Loki',
				role: 'Logs',
				status: data.signalStatus.loki,
				endpoint: lt?.running ? lt.lokiUrl : 'http://localhost:3100',
				liveMetric:
					data.signalStatus.loki === 'measured'
						? `${lokiCount} event(s) · ${data.logAnomalies.length} anomaly`
						: 'Not collected',
				purpose:
					'Structured and unstructured application logs, error stack traces, HTTP access logs, and database slow-query logs indexed by labels rather than full-text.',
				href: '/logs',
				linkLabel: 'Logs (05)'
			},
			{
				tool: 'Mimir / Prometheus',
				role: 'Metrics',
				status: data.signalStatus.prometheus,
				endpoint: lt?.running ? lt.prometheusUrl : 'http://localhost:9090',
				liveMetric:
					data.signalStatus.prometheus === 'measured'
						? `${promCount} metric(s) · ${data.routes.length} route(s)`
						: 'Not collected',
				purpose:
					'High-volume, long-term time-series data: CPU/memory usage, HTTP request rates, error percentages, latency percentiles (p50, p95, p99), and active DB connections.',
				href: '/measurements',
				linkLabel: 'Measurements (02)'
			},
			{
				tool: 'Tempo',
				role: 'Traces',
				status: data.signalStatus.tempo,
				endpoint: lt?.running ? lt.tempoUrl : 'http://localhost:3200',
				liveMetric:
					data.signalStatus.tempo === 'measured'
						? `${tempoCount} trace(s) · ${data.spans.length} span(s) · ${data.dbFindings.length} DB finding(s)`
						: 'Not collected',
				purpose:
					'End-to-end request lifecycles (waterfall views) showing every microservice hop, internal function call, external API request, and SQL query duration.',
				href: '/traces',
				linkLabel: 'Traces (03)'
			},
			{
				tool: 'Grafana',
				role: 'Visualization & Correlation',
				status: 'measured' as SourceStatus,
				endpoint: 'Extent UI (:4174) · Grafana (:3000)',
				liveMetric: `${data.healthStatus} · Score ${data.audit.scoreMeasured ? `${data.telemetryScore}/100` : data.telemetryGrade}`,
				purpose:
					'Unified dashboards, alerting rules, and seamless pivoting between metrics, logs, and traces in one UI.',
				href: '/',
				linkLabel: 'Overview (01)'
			}
		];
	});
</script>

<div class="stack-grid" class:compact>
	{#each pillars as item}
		<div class="pillar-card">
			<div class="pillar-head">
				<div>
					<div class="tool-name">{item.tool}</div>
					<div class="micro-label role">{item.role}</div>
				</div>
				<StatusChip status={item.status} />
			</div>
			{#if !compact}
				<p class="purpose">{item.purpose}</p>
			{/if}
			<div class="meta mono">{item.endpoint}</div>
			<div class="foot">
				<span class="mono live">{item.liveMetric}</span>
				<a class="link mono" href={item.href}>{item.linkLabel} →</a>
			</div>
		</div>
	{/each}
</div>

<style>
	.stack-grid {
		display: grid;
		grid-template-columns: repeat(auto-fit, minmax(230px, 1fr));
		gap: 12px;
	}

	.pillar-card {
		background: var(--paper);
		border: 1px solid var(--ink);
		padding: 12px 14px;
		display: flex;
		flex-direction: column;
		gap: 8px;
	}

	.pillar-head {
		display: flex;
		justify-content: space-between;
		align-items: flex-start;
		gap: 8px;
	}

	.tool-name {
		font-size: 14px;
		font-weight: 700;
	}

	.role {
		font-size: 10px;
		color: var(--ink-2);
		margin-top: 2px;
	}

	.purpose {
		margin: 0;
		font-size: 12px;
		line-height: 1.45;
		color: var(--ink-2);
	}

	.meta {
		font-size: 10.5px;
		color: var(--ink);
	}

	.foot {
		margin-top: auto;
		padding-top: 8px;
		border-top: 1px solid var(--rule);
		display: flex;
		justify-content: space-between;
		align-items: center;
		gap: 8px;
		flex-wrap: wrap;
	}

	.live {
		font-size: 10.5px;
		color: var(--ink-2);
	}

	.link {
		font-size: 11px;
		color: var(--ink);
		text-decoration: underline;
		text-decoration-color: var(--accent);
		text-decoration-thickness: 2px;
	}
</style>
