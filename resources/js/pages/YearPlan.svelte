<script lang="ts">
	import { router } from '@inertiajs/svelte';
	import Plus from '@lucide/svelte/icons/plus';
	import { Button } from '#components/ui/button/index.js';
	import * as Dialog from '#components/ui/dialog/index.js';
	import * as Tabs from '#components/ui/tabs/index.js';
	import CreatePlanForm from '#components/year-plan/create-plan-form.svelte';
	import DeletePlan from '#components/year-plan/delete-plan.svelte';
	import IncomeForm from '#components/year-plan/income-form.svelte';
	import ItemForm from '#components/year-plan/item-form.svelte';
	import ItemRow from '#components/year-plan/item-row.svelte';
	import PlanSummary from '#components/year-plan/plan-summary.svelte';
	import StartForm from '#components/year-plan/start-form.svelte';
	import YearLists from '#components/year-plan/year-lists.svelte';
	import YearTable from '#components/year-plan/year-table.svelte';
	import { shared } from '#lib/shared.svelte.js';
	import { CURRENCIES, type Currency, type YearItem, type YearPlan, type YearPlanCategory } from '#lib/types.js';

	let { currency, plan, categories }: { currency: Currency; plan: YearPlan | null; categories: YearPlanCategory[] } = $props();

	let open = $state(false);
	let editing = $state<'item' | 'income' | 'start' | 'delete'>('item');
	let item = $state<YearItem | null>(null);

	function edit(what: typeof editing, chosen: YearItem | null = null) {
		editing = what;
		item = chosen;
		open = true;
	}
	const editItem = (chosen: YearItem) => edit('item', chosen);
	const editIncome = () => edit('income');
	const close = () => (open = false);

	const title = $derived(
		{
			item: item?.name ?? 'Add item',
			income: `Income in ${currency}`,
			start: 'Start of the plan',
			delete: `Delete the ${currency} year plan?`
		}[editing]
	);
	const show = (next: string) => next !== currency && router.get('/year-plan', { currency: next }, { preserveScroll: true });
</script>

<svelte:head><title>Year plan · Budget</title></svelte:head>

<Tabs.Root value={currency} onValueChange={show} class="gap-4">
	<div class="flex flex-wrap items-center justify-between gap-2">
		<Tabs.List aria-label="Currency">
			{#each CURRENCIES as cur (cur)}<Tabs.Trigger value={cur} class="px-3">{cur}</Tabs.Trigger>{/each}
		</Tabs.List>
		{#if plan && shared.canEdit}
			<div class="flex gap-2">
				<Button variant="outline" onclick={() => edit('start')}>Edit start</Button>
				<Button onclick={() => edit('item')}><Plus aria-hidden="true" />Add item</Button>
			</div>
		{/if}
	</div>

	<Tabs.Content value={currency} class="flex flex-col gap-4">
		{#if plan}
			<PlanSummary {plan} />
			<div class="hidden lg:block"><YearTable {plan} onitem={editItem} onincome={editIncome} /></div>
			<div class="lg:hidden"><YearLists {plan} onitem={editItem} onincome={editIncome} /></div>
			{#if plan.outside.length}
				<section class="bg-card rounded-md border">
					<h2 class="px-3 py-2.5 text-sm font-medium">Outside these 12 months</h2>
					<ul aria-label="Outside these 12 months">
						{#each plan.outside as outside (outside.id)}<ItemRow item={outside} onedit={editItem} />{/each}
					</ul>
				</section>
			{/if}
		{:else if shared.canEdit}
			{#key currency}<CreatePlanForm {currency} />{/key}
		{:else}
			<p class="text-muted-foreground text-sm">There is no {currency} year plan yet.</p>
		{/if}
	</Tabs.Content>
</Tabs.Root>

{#if plan}
	<Dialog.Root bind:open>
		<Dialog.Content class="max-h-[calc(100dvh-2rem)] overflow-y-auto">
			<Dialog.Header><Dialog.Title class="pr-8 break-words">{title}</Dialog.Title></Dialog.Header>
			{#if editing === 'item'}
				<ItemForm {plan} {item} {categories} ondone={close} />
			{:else if editing === 'income'}
				<IncomeForm {plan} ondone={close} />
			{:else if editing === 'start'}
				<StartForm {plan} ondone={close} ondelete={() => edit('delete')} />
			{:else}
				<DeletePlan {plan} ondone={close} />
			{/if}
		</Dialog.Content>
	</Dialog.Root>
{/if}
