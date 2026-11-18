<script lang="ts">
	import type { Group } from '#lib/api/types.js';
	import AvailableBadge from '#lib/components/available-badge.svelte';
	import * as Table from '#lib/components/ui/table/index.js';
	import { formatMoney, monthLabel, shiftMonth } from '#lib/money.js';
	import { budget } from '#lib/state/budget.svelte.js';
	import AssignCell from './assign-cell.svelte';

	let { groups }: { groups: Group[] } = $props();

	// Available = carried over from earlier months + this month's Assigned + Activity.
	const previous = $derived(monthLabel(shiftMonth(budget.month, -1)).split(' ')[0]);
</script>

<div class="overflow-x-auto rounded-md border">
	<Table.Root>
		<Table.Header>
			<Table.Row>
				<Table.Head>Category</Table.Head>
				<Table.Head class="hidden text-right sm:table-cell">Assigned</Table.Head>
				<Table.Head class="hidden text-right sm:table-cell">Activity</Table.Head>
				<Table.Head class="text-right">Available</Table.Head>
				<Table.Head class="text-right">Add</Table.Head>
			</Table.Row>
		</Table.Header>
		<Table.Body>
			{#each groups as group (group.id)}
				<Table.Row class="bg-muted/50 hover:bg-muted/50">
					<Table.Cell colspan={5} class="font-semibold">{group.name}</Table.Cell>
				</Table.Row>
				{#each group.categories as c (c.id)}
					<Table.Row aria-label={c.name}>
						<Table.Cell class="whitespace-normal">
							{c.name} <span class="text-muted-foreground text-xs">{c.currency}</span>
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
			{/each}
		</Table.Body>
	</Table.Root>
</div>
