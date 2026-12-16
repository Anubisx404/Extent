<script lang="ts" generics="T extends object">
	import type { SourceStatus } from '$lib/domain/types';
	import StatusChip from './StatusChip.svelte';

	interface Column<Row> {
		key: keyof Row & string;
		label: string;
		kind?: 'text' | 'mono' | 'num' | 'muted' | 'chip';
		width?: string;
	}

	let {
		columns,
		rows,
		compact = false,
		onRowClick,
		isRowClickable
	}: {
		columns: Column<T>[];
		rows: T[];
		compact?: boolean;
		onRowClick?: (row: T) => void;
		isRowClickable?: (row: T) => boolean;
	} = $props();
</script>

<div class="tbl-wrap">
	<table class="tbl" class:compact>
		<thead>
			<tr>
				{#each columns as col}
					<th
						class:num={col.kind === 'num'}
						style:width={col.width}
					>
						{col.label}
					</th>
				{/each}
			</tr>
		</thead>
		<tbody>
			{#each rows as row}
				{@const clickable = Boolean(onRowClick && (!isRowClickable || isRowClickable(row)))}
				<tr
					class:clickable
					onclick={() => clickable && onRowClick?.(row)}
				>
					{#each columns as col}
						{@const val = row[col.key]}
						<td
							class:mono={col.kind === 'mono' || col.kind === 'num'}
							class:num={col.kind === 'num'}
							class:muted={col.kind === 'muted'}
						>
							{#if col.kind === 'chip'}
								<StatusChip status={val as SourceStatus} />
							{:else}
								{String(val ?? '')}
							{/if}
						</td>
					{/each}
				</tr>
			{/each}
		</tbody>
	</table>
</div>

<style>
	.tbl-wrap {
		border: 1px solid var(--ink);
		background: var(--surface);
		overflow-x: auto;
	}

	.tbl {
		width: 100%;
		border-collapse: collapse;
		text-align: left;
	}

	thead th {
		background: var(--chrome);
		color: var(--accent);
		font-size: 10px;
		font-weight: 600;
		letter-spacing: 0.08em;
		text-transform: uppercase;
		padding: 10px 14px;
		white-space: nowrap;
	}

	tbody td {
		padding: 10px 14px;
		border-top: 1px solid var(--rule);
		font-size: 13px;
		vertical-align: middle;
	}

	.compact tbody td {
		padding: 8px 14px;
	}

	.num {
		text-align: right;
	}

	.muted {
		color: var(--ink-2);
	}

	tr.clickable {
		cursor: pointer;
	}

	tr.clickable:hover td {
		background: var(--accent-soft);
	}
</style>
