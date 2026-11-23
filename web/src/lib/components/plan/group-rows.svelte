<script lang="ts">
	import type { Category, Group } from '#lib/api/types.js';
	import AvailableBadge from '#lib/components/available-badge.svelte';
	import { Badge } from '#lib/components/ui/badge/index.js';
	import * as Table from '#lib/components/ui/table/index.js';
	import { formatMoney } from '#lib/money.js';
	import { planView } from '#lib/state/plan-view.svelte.js';
	import { cn } from '#lib/utils.js';
	import ChevronRight from '@lucide/svelte/icons/chevron-right';
	import AssignCell from './assign-cell.svelte';

	// One group's header (a button that folds the group) and its category rows.
	let { group, previous }: { group: Group; previous: string } = $props();

	// A hidden category still shows while it holds money or is overspent.
	const shown = (c: Category) => !c.hidden || c.available !== 0 || planView.showHidden;
	const categories = $derived(group.categories.filter(shown));
	const collapsed = $derived(planView.isCollapsed(group.id));

	// Folded groups still show what they hold, per currency (BOB and USD never add up).
	const totals = $derived.by(() => {
		const sums = new Map<string, number>();
		for (const c of group.categories) sums.set(c.currency, (sums.get(c.currency) ?? 0) + c.available);
		return [...sums].map(([currency, amount]) => ({ currency, amount }));
	});
</script>

<Table.Row class="bg-muted/50 hover:bg-muted/50">
	<Table.Cell colspan={5} class="p-0">
		<button
			type="button"
			class="flex w-full items-center gap-2 px-2 py-2 text-left font-semibold"
			aria-expanded={!collapsed}
			onclick={() => planView.toggle(group.id)}
		>
			<ChevronRight class={cn('size-4 shrink-0 transition-transform', !collapsed && 'rotate-90')} aria-hidden="true" />
			<span class="flex-1">{group.name}</span>
			{#if collapsed}
				<span class="flex flex-wrap justify-end gap-1 font-normal">
					{#each totals as t (t.currency)}
						<AvailableBadge amount={t.amount} currency={t.currency} />
					{/each}
				</span>
			{/if}
		</button>
	</Table.Cell>
</Table.Row>
{#if !collapsed}
	{#each categories as c (c.id)}
		<Table.Row aria-label={c.name} class={cn(c.hidden && 'text-muted-foreground')}>
			<Table.Cell class="whitespace-normal">
				{c.name} <span class="text-muted-foreground text-xs">{c.currency}</span>
				{#if c.hidden}<Badge variant="secondary" class="ml-1">Hidden</Badge>{/if}
				<!-- Phones hide the Assigned and Activity columns; show them here instead. -->
				<div class="text-muted-foreground text-xs tabular-nums sm:hidden">
					Assigned {formatMoney(c.assigned)} · Activity {formatMoney(c.activity)}
				</div>
				{@const carried = c.available - c.assigned - c.activity}
				{#if carried !== 0}
					<div class="text-muted-foreground text-xs tabular-nums">
						{carried > 0 ? 'Carried' : 'Overspent'} from {previous} and earlier: {formatMoney(carried)}
					</div>
				{/if}
			</Table.Cell>
			<Table.Cell class="hidden text-right tabular-nums sm:table-cell">{formatMoney(c.assigned)}</Table.Cell>
			<Table.Cell class="hidden text-right tabular-nums sm:table-cell">{formatMoney(c.activity)}</Table.Cell>
			<Table.Cell class="text-right" data-label="available">
				<AvailableBadge amount={c.available} />
			</Table.Cell>
			<Table.Cell><AssignCell category={c} /></Table.Cell>
		</Table.Row>
	{/each}
{/if}
