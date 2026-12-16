<script lang="ts">
	let {
		index,
		title,
		purpose,
		meta
	}: {
		index: string;
		title: string;
		purpose: string;
		meta: string;
	} = $props();
</script>

<header class="page-head">
	<div class="left">
		<div class="title-row">
			<span class="idx mono">{index}</span>
			<h1 class="title display">{title}</h1>
		</div>
		<p class="purpose">{purpose}</p>
	</div>
	<div class="meta micro-label">{meta}</div>
</header>

<style>
	.page-head {
		display: flex;
		justify-content: space-between;
		align-items: flex-start;
		gap: 24px;
		padding-bottom: 16px;
		margin-bottom: 24px;
		border-bottom: 2px solid var(--ink);
	}

	.title-row {
		display: flex;
		align-items: baseline;
		gap: 16px;
	}

	.idx {
		font-size: 16px;
		color: var(--ink-2);
	}

	.title {
		margin: 0;
		font-size: 36px;
		font-weight: 600;
		line-height: 1.1;
	}

	.purpose {
		margin: 6px 0 0 34px;
		font-size: 16px;
		color: var(--ink-2);
	}

	.meta {
		padding-top: 10px;
		white-space: nowrap;
	}
</style>
