<script lang="ts">
	import { inertia } from '@inertiajs/svelte';
	import ChevronLeft from '@lucide/svelte/icons/chevron-left';
	import MonthBars from '#components/reflect/month-bars.svelte';
	import * as Card from '#components/ui/card/index.js';
	import { dayLabel, formatMoney, fullDayLabel, monthLabel } from '#lib/money.js';
	import { axisLabel, monthName } from '#lib/reflect.js';
	import type { CategoryReflection } from '#lib/types.js';
	import { cn } from '#lib/utils.js';

	let { category }: { category: CategoryReflection } = $props();

	const period = $derived(category.period);
	const inProgress = $derived(period.month === period.current);
	const back = $derived(`/reflect?month=${period.month}&currency=${period.currency}`);
	const spent = $derived(category.months[category.months.length - 1].spent);
	const columns = $derived(
		category.months.map((m) => ({
			month: m.month,
			hasData: m.has_data,
			bars: [{ label: 'spent', amount: m.spent }],
			notes: [`${m.purchases}×`, m.purchases ? axisLabel(Math.round(m.typical / 100) * 100) : '–']
		}))
	);
</script>

<svelte:head><title>{category.name} · Reflect · Budget</title></svelte:head>

<div class="flex flex-col gap-4">
	{#key back}
		<a href={back} use:inertia class="text-muted-foreground inline-flex w-fit items-center gap-1 text-sm hover:underline">
			<ChevronLeft class="size-4" aria-hidden="true" />Reflect
		</a>
	{/key}
	<Card.Root>
		<Card.Content class="flex flex-col gap-4">
			<div>
				<h2 class="text-xl font-semibold break-words">{category.name}</h2>
				<p class="tabular-nums">
					{formatMoney(spent, period.currency)} in {monthName(period.month)}{inProgress ? ' so far' : ''}{#if category.usual !== null}, usually {formatMoney(
							category.usual
						)}{inProgress ? ` by ${dayLabel(period.today)}` : ''}{/if}
				</p>
				{#if category.target}
					<p class="text-muted-foreground mt-2 flex items-center gap-1.5 text-xs tabular-nums">
						<span class="border-foreground w-4 border-t border-dashed"></span>Today’s target {formatMoney(category.target)}
					</p>
				{/if}
			</div>
			<MonthBars
				label="Spent by month"
				{period}
				{columns}
				line={category.target || undefined}
			/>
			<p class="text-muted-foreground text-xs">Under each month: the number of purchases and the typical size of one.</p>
		</Card.Content>
	</Card.Root>
	<Card.Root>
		<Card.Header><Card.Title><h3>{monthLabel(period.month)}</h3></Card.Title></Card.Header>
		<Card.Content>
			{#if category.transactions.length}
				<ul class="-my-2.5 divide-y" aria-label="Transactions">
					{#each category.transactions as t (t.id)}
						<li class="flex items-start justify-between gap-4 py-2.5">
							<div class="min-w-0">
								<p class="font-medium break-words">{t.payee || t.memo || 'No payee'}</p>
								<p class="text-muted-foreground text-xs">{fullDayLabel(t.date)}{t.amount > 0 ? ' · Refund' : ''}</p>
							</div>
							<span class={cn('shrink-0 tabular-nums', t.amount > 0 && 'text-income')}>{formatMoney(t.amount)}</span>
						</li>
					{/each}
				</ul>
			{:else}
				<p class="text-muted-foreground">No transactions this month.</p>
			{/if}
		</Card.Content>
	</Card.Root>
</div>
