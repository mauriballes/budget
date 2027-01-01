<script lang="ts">
	import { formatMoney, monthLabel } from '#lib/money.js';
	import type { YearPlan } from '#lib/types.js';
	import { cn } from '#lib/utils.js';

	let { plan }: { plan: YearPlan } = $props();

	const last = $derived(plan.months[plan.months.length - 1]);
	const firstShort = $derived(plan.months.find((m) => m.running_total < 0));
	const lowest = $derived(plan.months.reduce((low, m) => (m.running_total < low.running_total ? m : low)));
</script>

<div class="flex flex-wrap items-baseline justify-between gap-x-6 gap-y-1 text-sm">
	<p class="flex flex-wrap items-baseline gap-x-2">
		<span class="text-muted-foreground">Left at the end of {monthLabel(last.month)}</span>
		<span class={cn('text-xl font-semibold tabular-nums', last.running_total < 0 && 'text-destructive')}>
			{formatMoney(last.running_total, plan.currency)}
		</span>
	</p>
	<p class="text-muted-foreground">
		Starts {monthLabel(plan.start_month)} with {formatMoney(plan.starting_money, plan.currency)}
	</p>
</div>
{#if firstShort}
	<p role="status" class="bg-destructive/10 text-destructive rounded-md px-3 py-2.5 text-sm">
		<span class="font-semibold">
			{monthLabel(firstShort.month)} ends {formatMoney(-firstShort.running_total, plan.currency)} short.
		</span>
		{#if lowest !== firstShort}
			The lowest point is {formatMoney(lowest.running_total, plan.currency)} in {monthLabel(lowest.month)}.
		{/if}
	</p>
{/if}
