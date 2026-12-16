<script lang="ts">
	let { label, value }: { label: string; value: string | number } = $props();
</script>

<div class="kpi">
	<div class="kpi-label micro-label">{label}</div>
	<div class="kpi-val display">{value}</div>
</div>

<style>
	.kpi {
		border-top: 1px solid var(--ink);
		padding-top: 6px;
		min-width: 112px;
	}

	.kpi-label {
		font-size: 10px;
	}

	.kpi-val {
		font-size: 24px;
		font-weight: 600;
		margin-top: 2px;
	}
</style>
