<script lang="ts">
	import type { Group } from '#lib/api/types.js';
	import { Label } from '#lib/components/ui/label/index.js';
	import { Switch } from '#lib/components/ui/switch/index.js';
	import * as Table from '#lib/components/ui/table/index.js';
	import { monthLabel, shiftMonth } from '#lib/money.js';
	import { budget } from '#lib/state/budget.svelte.js';
	import { planView } from '#lib/state/plan-view.svelte.js';
	import GroupRows from './group-rows.svelte';

	let { groups }: { groups: Group[] } = $props();

	// Available = carried over from earlier months + this month's Assigned + Activity.
	const previous = $derived(monthLabel(shiftMonth(budget.month, -1)).split(' ')[0]);
	const anyHidden = $derived(groups.some((g) => g.categories.some((c) => c.hidden)));
</script>

{#if anyHidden}
	<div class="mb-3 flex items-center justify-end gap-2">
		<Switch
			id="show-hidden"
			checked={planView.showHidden}
			onCheckedChange={(on) => planView.setShowHidden(on)}
		/>
		<Label for="show-hidden">Show hidden</Label>
	</div>
{/if}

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
				<GroupRows {group} {previous} />
			{/each}
		</Table.Body>
	</Table.Root>
</div>
