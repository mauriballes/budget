<script lang="ts">
	import { router } from '@inertiajs/svelte';
	import { Label } from '#components/ui/label/index.js';
	import { Switch } from '#components/ui/switch/index.js';
	import * as Table from '#components/ui/table/index.js';
	import { monthLabel, shiftMonth } from '#lib/money.js';
	import { planView } from '#lib/plan-view.svelte.js';
	import { shared } from '#lib/shared.svelte.js';
	import type { Activity, Category, Group } from '#lib/types.js';
	import ActivityDialog from './activity-dialog.svelte';
	import GroupRows from './group-rows.svelte';
	import MoveDialog from './move-dialog.svelte';

	let { groups, activity }: { groups: Group[]; activity?: Activity } = $props();

	let reviewing = $state<Category | null>(null);
	let reviewOpen = $state(false);

	function review(c: Category) {
		reviewing = c;
		reviewOpen = true;
		router.reload({ only: ['activity'], data: { activity: c.id }, preserveUrl: true });
	}

	let moving = $state<Category | null>(null);
	let moveOpen = $state(false);

	function move(c: Category) {
		moving = c;
		moveOpen = true;
	}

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

<div class="bg-card overflow-x-auto rounded-md border">
	<Table.Root>
		<Table.Header>
			<Table.Row>
				<Table.Head>Category</Table.Head>
				<Table.Head class="hidden text-right sm:table-cell">Assigned</Table.Head>
				<Table.Head class="hidden text-right sm:table-cell">Activity</Table.Head>
				<Table.Head class="text-right">Available</Table.Head>
				{#if shared.canEdit}<Table.Head class="text-right">Add</Table.Head>{/if}
			</Table.Row>
		</Table.Header>
		<Table.Body>
			{#each groups as group (group.id)}
				<GroupRows {group} {previous} onreview={review} onmove={move} />
			{/each}
		</Table.Body>
	</Table.Root>
</div>

{#if reviewing}
	<ActivityDialog
		bind:open={reviewOpen}
		category={reviewing}
		transactions={activity?.category_id === reviewing.id ? activity.transactions : undefined}
	/>
{/if}

{#if moving}
	<MoveDialog bind:open={moveOpen} category={moving} categories={groups.flatMap((g) => g.categories)} />
{/if}
