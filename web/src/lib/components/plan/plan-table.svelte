<script lang="ts">
	import type { Group } from '#lib/api/types.js';
	import AvailableBadge from '#lib/components/available-badge.svelte';
	import * as Table from '#lib/components/ui/table/index.js';
	import { formatMoney } from '#lib/money.js';
	import AssignCell from './assign-cell.svelte';

	let { groups }: { groups: Group[] } = $props();
</script>

<div class="overflow-x-auto rounded-md border">
	<Table.Root>
		<Table.Header>
			<Table.Row>
				<Table.Head>Category</Table.Head>
				<Table.Head class="text-right">Assigned</Table.Head>
				<Table.Head class="text-right">Activity</Table.Head>
				<Table.Head class="text-right">Available</Table.Head>
				<Table.Head class="text-right">Assign</Table.Head>
			</Table.Row>
		</Table.Header>
		<Table.Body>
			{#each groups as group (group.id)}
				<Table.Row class="bg-muted/50 hover:bg-muted/50">
					<Table.Cell colspan={5} class="font-semibold">{group.name}</Table.Cell>
				</Table.Row>
				{#each group.categories as c (c.id)}
					<Table.Row aria-label={c.name}>
						<Table.Cell>
							{c.name} <span class="text-muted-foreground text-xs">{c.currency}</span>
						</Table.Cell>
						<Table.Cell class="text-right tabular-nums">{formatMoney(c.assigned)}</Table.Cell>
						<Table.Cell class="text-right tabular-nums">{formatMoney(c.activity)}</Table.Cell>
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
