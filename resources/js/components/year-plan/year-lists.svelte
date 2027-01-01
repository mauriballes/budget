<script lang="ts">
	import * as Table from '#components/ui/table/index.js';
	import { formatMoney, shortMonthLabel } from '#lib/money.js';
	import { shared } from '#lib/shared.svelte.js';
	import type { YearItem, YearPlan } from '#lib/types.js';
	import { cn } from '#lib/utils.js';
	import ItemRow from './item-row.svelte';

	let { plan, onitem, onincome }: { plan: YearPlan; onitem: (item: YearItem) => void; onincome: () => void } = $props();

	const tone = (amount: number) => (amount < 0 ? 'text-destructive' : amount === 0 ? 'text-muted-foreground' : '');
	const incomeVaries = $derived(plan.months.some((m) => m.own_income !== null));
</script>

{#snippet income()}
	<span>
		<span class="block font-medium">Income</span>
		<span class="text-muted-foreground block text-xs">{incomeVaries ? 'Some months differ' : 'Every month'}</span>
	</span>
	<span class="text-income tabular-nums">{formatMoney(plan.monthly_income)}</span>
{/snippet}

<div class="flex flex-col gap-4">
	<section class="bg-card rounded-md border text-sm">
		<h2 class="px-3 py-2.5 font-medium">Income and items</h2>
		<ul aria-label="Income and items">
			<li class="border-t">
				{#if shared.canEdit}
					<button
						type="button"
						class="hover:bg-muted focus-visible:ring-ring/50 flex w-full items-center justify-between gap-3 px-3 py-2 text-left outline-none focus-visible:ring-3 focus-visible:ring-inset"
						onclick={onincome}
					>
						{@render income()}
					</button>
				{:else}
					<div class="flex items-center justify-between gap-3 px-3 py-2">{@render income()}</div>
				{/if}
			</li>
			{#each plan.items as item (item.id)}<ItemRow {item} onedit={onitem} />{/each}
		</ul>
	</section>

	<div class="bg-card overflow-x-auto rounded-md border">
		<Table.Root>
			<Table.Header>
				<Table.Row>
					<Table.Head class="pl-3">Month</Table.Head>
					<Table.Head class="text-right">Left</Table.Head>
					<Table.Head class="pr-3 text-right">Running total</Table.Head>
				</Table.Row>
			</Table.Header>
			<Table.Body>
				{#each plan.months as m (m.month)}
					<Table.Row aria-label={shortMonthLabel(m.month)}>
						<Table.Cell class="pl-3">
							{shortMonthLabel(m.month)}
							<span class="text-muted-foreground block text-xs tabular-nums">{formatMoney(m.income)} in</span>
							<span class="text-muted-foreground block text-xs tabular-nums">{formatMoney(m.planned)} planned</span>
						</Table.Cell>
						<Table.Cell class={cn('text-right tabular-nums', tone(m.left))}>{formatMoney(m.left)}</Table.Cell>
						<Table.Cell class={cn('pr-3 text-right font-semibold tabular-nums', tone(m.running_total))}>
							{formatMoney(m.running_total)}
						</Table.Cell>
					</Table.Row>
				{/each}
			</Table.Body>
		</Table.Root>
	</div>
</div>
