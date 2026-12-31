<script lang="ts">
	import type { Category, Group } from '#lib/types.js';
	import AvailableBadge from '#components/available-badge.svelte';
	import { Badge } from '#components/ui/badge/index.js';
	import * as Table from '#components/ui/table/index.js';
	import { formatMoney } from '#lib/money.js';
	import { shared } from '#lib/shared.svelte.js';
	import { planView } from '#lib/plan-view.svelte.js';
	import { cn } from '#lib/utils.js';
	import ChevronRight from '@lucide/svelte/icons/chevron-right';
	import AssignCell from './assign-cell.svelte';
	import GoalLine from './goal-line.svelte';
	import TargetLine from './target-line.svelte';

	let {
		group,
		previous,
		onreview,
		onmove
	}: { group: Group; previous: string; onreview: (c: Category) => void; onmove: (c: Category) => void } = $props();

	const shown = (c: Category) => !c.hidden || c.available !== 0 || planView.showHidden;
	const categories = $derived(group.categories.filter(shown));
	const collapsed = $derived(planView.isCollapsed(group.id));

	const totals = $derived.by(() => {
		const sums = new Map<string, number>();
		for (const c of group.categories) sums.set(c.currency, (sums.get(c.currency) ?? 0) + c.available);
		return [...sums].map(([currency, amount]) => ({ currency, amount }));
	});
</script>

{#snippet activityButton(c: Category, label: string)}
	<button
		type="button"
		class="hover:text-primary cursor-pointer underline decoration-dotted underline-offset-4"
		aria-label="Activity in {c.name}: {formatMoney(c.activity)}"
		onclick={() => onreview(c)}
	>
		{label}{formatMoney(c.activity)}
	</button>
{/snippet}

<Table.Row class="bg-muted/50 hover:bg-muted/50">
	<Table.Cell colspan={shared.canEdit ? 5 : 4} class="p-0">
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
				{#if c.hidden}<Badge variant="outline" class="ml-1">Hidden</Badge>{/if}
				<div class="text-muted-foreground text-xs tabular-nums sm:hidden">
					Assigned {formatMoney(c.assigned)} · {@render activityButton(c, 'Activity ')}
				</div>
				{@const carried = c.available - c.assigned - c.activity}
				{#if carried !== 0}
					<div class="text-muted-foreground text-xs tabular-nums">
						{carried > 0 ? 'Carried' : 'Overspent'} from {previous} and earlier: {formatMoney(carried)}
					</div>
				{/if}
				{#if c.target && !c.hidden}<TargetLine category={c} />{/if}
				{#if c.goal_progress && !c.hidden}<GoalLine category={c} progress={c.goal_progress} />{/if}
			</Table.Cell>
			<Table.Cell class="hidden text-right tabular-nums sm:table-cell">{formatMoney(c.assigned)}</Table.Cell>
			<Table.Cell class="hidden text-right tabular-nums sm:table-cell">{@render activityButton(c, '')}</Table.Cell>
			<Table.Cell class="text-right" data-label="available">
				{#if shared.canEdit}
					<button
						type="button"
						class="hover:ring-ring cursor-pointer rounded-full hover:ring-2"
						aria-label="{c.available > 0 ? 'Move money from' : 'Add money to'} {c.name}: {formatMoney(c.available)} available"
						onclick={() => onmove(c)}
					>
						<AvailableBadge amount={c.available} />
					</button>
				{:else}
					<AvailableBadge amount={c.available} />
				{/if}
			</Table.Cell>
			{#if shared.canEdit}<Table.Cell><AssignCell category={c} /></Table.Cell>{/if}
		</Table.Row>
	{/each}
{/if}
