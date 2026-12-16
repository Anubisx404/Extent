<script lang="ts">
	let { statement, repeats, total }: { statement: string; repeats: number; total: string } = $props();
</script>

<div class="repeats">
	<div class="stmt mono">{statement}</div>
	<div class="row">
		<div class="marks">
			{#each Array.from({ length: repeats }) as _}
				<span class="mark"></span>
			{/each}
		</div>
		<div class="summary">
			<span class="cnt display">{repeats}×</span>
			<span class="dur">· {total}</span>
		</div>
	</div>
</div>

<style>
	.repeats {
		display: flex;
		flex-direction: column;
		gap: 8px;
		margin-bottom: 16px;
	}

	.stmt {
		font-size: 12px;
	}

	.row {
		display: flex;
		justify-content: space-between;
		align-items: center;
		gap: 12px;
	}

	.marks {
		display: flex;
		gap: 3px;
	}

	.mark {
		width: 6px;
		height: 18px;
		background: var(--ink-2);
	}

	.summary {
		display: flex;
		align-items: baseline;
		gap: 6px;
	}

	.cnt {
		font-size: 17px;
		font-weight: 600;
	}

	.dur {
		font-size: 12px;
		color: var(--ink-2);
	}
</style>
