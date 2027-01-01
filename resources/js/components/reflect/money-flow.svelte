<script lang="ts">
	import ChevronRight from '@lucide/svelte/icons/chevron-right';
	import MonthBars from './month-bars.svelte';
	import * as Card from '#components/ui/card/index.js';
	import { formatMoney, fullDayLabel } from '#lib/money.js';
	import type { Reflection } from '#lib/types.js';
	import { cn } from '#lib/utils.js';

	let { reflection }: { reflection: Reflection } = $props();

	const period = $derived(reflection.period);
	const inProgress = $derived(period.month === period.current);
	const selected = $derived(reflection.months[reflection.months.length - 1]);
	const difference = $derived(selected.money_in - selected.spent);
	const title = $derived.by(() => {
		if (inProgress) return `${formatMoney(selected.spent, period.currency)} spent through ${fullDayLabel(period.today)}`;
		if (difference === 0) return 'The same amount came in and went out';
		const amount = formatMoney(Math.abs(difference), period.currency);
		return difference < 0 ? `${amount} more went out than came in` : `${amount} more came in than went out`;
	});
	const columns = $derived(
		reflection.months.map((m) => ({
			month: m.month,
			hasData: m.has_data,
			bars: [
				{ label: 'money in', amount: m.money_in, income: true },
				{ label: 'spent', amount: m.spent }
			]
		}))
	);
	const sum = $derived(
		[
			{ label: 'Money in minus spent', amount: difference },
			{ label: 'Starting balances', amount: reflection.starting },
			{ label: 'Reconciliations and other adjustments', amount: reflection.adjustments }
		].filter((row, n) => n === 0 || row.amount !== 0)
	);
</script>

<Card.Root>
	<Card.Content class="flex flex-col gap-4">
		<h2 class="text-xl font-semibold text-balance">{title}</h2>
		<dl class="flex flex-wrap gap-x-8 gap-y-2">
			<div>
				<dt class="text-muted-foreground flex items-center gap-1.5 text-xs"><span class="bg-income size-2 rounded-xs"></span>Money in</dt>
				<dd class="text-income font-semibold tabular-nums">{formatMoney(selected.money_in)}</dd>
			</div>
			<div>
				<dt class="text-muted-foreground flex items-center gap-1.5 text-xs"><span class="bg-foreground/80 size-2 rounded-xs"></span>Spent</dt>
				<dd class="font-semibold tabular-nums">{formatMoney(selected.spent)}</dd>
			</div>
			{#if !inProgress}
				<div>
					<dt class="text-muted-foreground text-xs">Difference</dt>
					<dd class={cn('font-semibold tabular-nums', difference < 0 && 'text-destructive')}>{formatMoney(difference)}</dd>
				</div>
			{/if}
		</dl>
		<MonthBars label="Money in and spent by month" {period} {columns} />
		{#if sum.length > 1}
			<details class="group border-t pt-3">
				<summary class="text-primary flex w-fit cursor-pointer list-none items-center gap-1 font-medium [&::-webkit-details-marker]:hidden">
					<ChevronRight class="size-4 group-open:rotate-90" aria-hidden="true" />Why accounts changed by a different amount
				</summary>
				<dl class="mt-2 max-w-md">
					{#each sum as row (row.label)}
						<div class="flex justify-between gap-4 py-1">
							<dt>{row.label}</dt>
							<dd class="tabular-nums">{formatMoney(row.amount)}</dd>
						</div>
					{/each}
					<div class="mt-1 flex justify-between gap-4 border-t pt-2 font-semibold">
						<dt>Change in {period.currency} accounts{inProgress ? ' through today' : ''}</dt>
						<dd class="tabular-nums">{formatMoney(sum.reduce((total, row) => total + row.amount, 0))}</dd>
					</div>
				</dl>
			</details>
		{/if}
	</Card.Content>
</Card.Root>
