<script lang="ts">
	let {
		totalRequests,
		classes
	}: {
		totalRequests: number;
		classes: { label: string; count: number; kind: 'accent' | 'hatch' | 'ink' }[];
	} = $props();

	function fmtClass(c: { label: string; count: number }): string {
		const share = totalRequests > 0 ? ((c.count / totalRequests) * 100).toFixed(1) : '0.0';
		return `${c.label} · ${c.count} (${share}%)`;
	}
</script>

<div class="strip-wrap">
	<div class="strip">
		{#each classes as cls}
			{@const pct = totalRequests > 0 ? (cls.count / totalRequests) * 100 : 0}
			<span
				class="seg"
				class:accent={cls.kind === 'accent'}
				class:hatch-pattern={cls.kind === 'hatch'}
				class:ink={cls.kind === 'ink'}
				style:width="{pct}%"
				title="{cls.label}: {cls.count}"
			></span>
		{/each}
	</div>
	<div class="labels">
		<span>{classes[0] ? fmtClass(classes[0]) : '2xx · 0'}</span>
		<span>{classes[1] ? fmtClass(classes[1]) : '4xx · 0'} &nbsp;&nbsp; {classes[2] ? fmtClass(classes[2]) : '5xx · 0'}</span>
	</div>
</div>

<style>
	.strip-wrap {
		display: flex;
		flex-direction: column;
		gap: 10px;
		margin-top: 18px;
	}

	.strip {
		display: flex;
		height: 28px;
		width: 100%;
		border: 1px solid var(--ink);
		background: var(--paper);
	}

	.seg {
		display: block;
		height: 100%;
		transition: width 320ms ease-out;
	}

	.seg.accent {
		background: var(--accent);
		border-right: 1px solid var(--ink);
	}

	.seg.hatch-pattern {
		border-right: 1px solid var(--ink-2);
	}

	.seg.ink {
		background: var(--ink);
	}

	.labels {
		display: flex;
		justify-content: space-between;
		font-size: 13px;
	}
</style>
