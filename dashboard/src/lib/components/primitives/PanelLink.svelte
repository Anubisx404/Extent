<script lang="ts">
	let { href, label }: { href: string; label: string } = $props();
</script>

<a {href} class="panel-link">Open {label} →</a>

<style>
	.panel-link {
		display: inline-block;
		margin-top: auto;
		padding-top: 12px;
		font-size: 13px;
		font-weight: 600;
		color: var(--ink);
		border-bottom: 2px solid var(--accent);
		align-self: flex-start;
	}

	.panel-link:hover {
		background: var(--accent-soft);
	}
</style>
