<script lang="ts">
	import { router } from '@inertiajs/svelte';
	import { formatMoney, monthLabel, shortMonthLabel } from '#lib/money.js';
	import { axisLabel, chartTop, share } from '#lib/reflect.js';
	import { shared } from '#lib/shared.svelte.js';
	import type { ReflectPeriod } from '#lib/types.js';
	import { cn } from '#lib/utils.js';

	type Bar = { label: string; amount: number; income?: boolean };
	type Column = { month: string; hasData: boolean; bars: Bar[]; notes?: string[] };

	let { label, period, columns, line }: { label: string; period: ReflectPeriod; columns: Column[]; line?: number } =
		$props();

	const top = $derived(chartTop([line ?? 0, ...columns.flatMap((c) => c.bars.map((b) => b.amount))]));
	const select = (month: string) =>
		router.get(shared.path, { month, currency: period.currency }, { preserveState: true, preserveScroll: true });

	function spoken(column: Column) {
		const month = monthLabel(column.month) + (column.month === period.current ? ' so far' : '');
		if (!column.hasData) return `${month}: no data`;
		return `${month}: ${[...column.bars.map((b) => `${b.label} ${formatMoney(b.amount, period.currency)}`), ...(column.notes ?? [])].join(', ')}`;
	}

	function under(column: Column, n: number) {
		if (!column.hasData) return 'no data';
		if (column.month === period.current) return 'so far';
		return n === 0 || column.month.endsWith('-01') ? column.month.slice(0, 4) : '';
	}
</script>

<div class="relative pt-2 pl-12">
	<div class="absolute inset-x-0 top-2 h-42" aria-hidden="true">
		{#each [1, 0.5, 0] as part (part)}
			<div class="text-muted-foreground absolute inset-x-0 border-t text-xs" style:top={share(1 - part, 1)}>
				<span class="bg-card absolute -top-2 left-0 pr-1.5 tabular-nums">{axisLabel(top * part)}</span>
			</div>
		{/each}
	</div>
	<div role="group" aria-label={label} class="relative grid grid-cols-6">
		{#each columns as column, n (column.month)}
			{@const selected = column.month === period.month}
			<button
				type="button"
				disabled={!column.hasData}
				aria-pressed={selected}
				aria-label={spoken(column)}
				onclick={() => select(column.month)}
				class={cn(
					'enabled:hover:bg-foreground/5 focus-visible:ring-ring/50 min-w-0 rounded-md pb-1.5 text-center text-xs tabular-nums outline-none focus-visible:ring-3 enabled:cursor-pointer',
					selected ? 'font-semibold' : 'text-muted-foreground'
				)}
			>
				<span class="flex h-42 items-end justify-center gap-0.5 px-[12%]">
					{#each column.hasData ? column.bars : [] as bar (bar.label)}
						<span
							class={cn('max-w-6 flex-1', bar.income ? 'bg-income' : 'bg-foreground/80', !selected && 'bg-[color-mix(in_oklab,var(--income)_40%,var(--card))]', !selected && !bar.income && 'bg-[color-mix(in_oklab,var(--foreground)_30%,var(--card))]')}
							style:height={share(bar.amount, top)}
						></span>
					{/each}
				</span>
				<span class="mt-1.5 block">{shortMonthLabel(column.month).split(' ')[0]}</span>
				<span class="text-muted-foreground block min-h-4 font-normal">{under(column, n)}</span>
				{#if column.hasData && column.notes}
					<span class="mt-1.5 block border-t pt-1.5">
						{#each column.notes as note (note)}<span class="block">{note}</span>{/each}
					</span>
				{/if}
			</button>
		{/each}
	</div>
	{#if line !== undefined}
		<div class="pointer-events-none absolute inset-x-0 top-2 left-12 h-42">
			<div class="border-foreground absolute inset-x-0 border-t border-dashed" style:top={share(top - line, top)}></div>
		</div>
	{/if}
</div>
