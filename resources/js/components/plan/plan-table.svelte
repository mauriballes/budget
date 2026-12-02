<script lang="ts">
	import { Label } from '#components/ui/label/index.js';
	import { Switch } from '#components/ui/switch/index.js';
	import * as Table from '#components/ui/table/index.js';
	import { monthLabel, shiftMonth } from '#lib/money.js';
	import { planView } from '#lib/plan-view.svelte.js';
	import { shared } from '#lib/shared.svelte.js';
	import type { Group } from '#lib/types.js';
	import GroupRows from './group-rows.svelte';

	let { groups }: { groups: Group[] } = $props();

	const previous = $derived(monthLabel(shiftMonth(shared.month, -1)).split(' ')[0]);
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
