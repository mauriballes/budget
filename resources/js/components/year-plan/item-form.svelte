<script lang="ts">
	import { router, useForm } from '@inertiajs/svelte';
	import { untrack } from 'svelte';
	import CategoryPicker from '#components/category-picker.svelte';
	import FieldSelect from '#components/field-select.svelte';
	import FormError from '#components/form-error.svelte';
	import MoneyInput from '#components/money-input.svelte';
	import { Button } from '#components/ui/button/index.js';
	import { Input } from '#components/ui/input/index.js';
	import { Label } from '#components/ui/label/index.js';
	import { shiftMonth } from '#lib/money.js';
	import { toastErrors } from '#lib/notify.js';
	import type { YearItem, YearPlan, YearPlanCategory } from '#lib/types.js';
	import { monthChoices, OPEN_ENDED } from '#lib/year-plan.js';

	let {
		plan,
		item,
		categories,
		ondone
	}: { plan: YearPlan; item: YearItem | null; categories: YearPlanCategory[]; ondone: () => void } = $props();

	const NO_CATEGORY = 'none';
	const KINDS = [
		{ value: 'monthly', label: 'Monthly' },
		{ value: 'total', label: 'Total to split' }
	];
	const initial = untrack(() => item);
	const offered = untrack(() => categories.filter((c) => !c.hidden || c.id === initial?.category_id));

	let category = $state(initial ? String(initial.category_id ?? NO_CATEGORY) : offered.length ? '' : NO_CATEGORY);
	let name = $state(initial && !initial.category_id ? initial.name : '');
	let kind = $state<string>(initial?.kind ?? 'monthly');
	let amount = $state<number | null>(initial?.amount ?? null);
	let start = $state(initial?.start_month || OPEN_ENDED);
	let end = $state(initial?.end_month || OPEN_ENDED);
	const form = useForm({});

	const isTotal = $derived(kind === 'total');
	const months = $derived(monthChoices(plan.start_month, 24, [initial?.start_month ?? '', initial?.end_month ?? '']));
	const openEnded = (label: string) => (isTotal ? months : [{ value: OPEN_ENDED, label }, ...months]);

	function setKind(next: string) {
		kind = next;
		if (next !== 'total') return;
		if (start === OPEN_ENDED) start = plan.start_month;
		if (end === OPEN_ENDED) end = shiftMonth(start, 11);
	}

	function save(e: SubmitEvent) {
		e.preventDefault();
		const values = form.transform(() => ({
			category_id: category === NO_CATEGORY ? null : Number(category),
			name,
			kind,
			amount: amount ?? 0,
			start_month: start === OPEN_ENDED ? '' : start,
			end_month: end === OPEN_ENDED ? '' : end
		}));
		const done = { preserveScroll: true, onSuccess: ondone };
		if (initial) values.patch(`/year-plan-items/${initial.id}`, done);
		else values.post(`/year-plans/${plan.id}/items`, done);
	}

	const remove = (id: number) => router.delete(`/year-plan-items/${id}`, { ...toastErrors, onSuccess: ondone });
</script>

<form class="grid grid-cols-2 gap-4" onsubmit={save}>
	<div class="col-span-2 grid gap-2">
		<Label for="year-item-category">Category</Label>
		<CategoryPicker
			id="year-item-category"
			bind:value={category}
			items={[{ value: NO_CATEGORY, label: 'Not a category yet' }, ...offered.map((c) => ({ value: String(c.id), label: c.name }))]}
		/>
	</div>
	{#if category === NO_CATEGORY}
		<div class="col-span-2 grid gap-2">
			<Label for="year-item-name">Name</Label>
			<Input id="year-item-name" bind:value={name} maxlength={60} required />
		</div>
	{/if}
	<div class="grid gap-2">
		<Label for="year-item-kind">Amount is</Label>
		<FieldSelect id="year-item-kind" bind:value={() => kind, setKind} items={KINDS} />
	</div>
	<div class="grid gap-2">
		<Label for="year-item-amount">{isTotal ? 'Total' : 'Monthly amount'}</Label>
		<MoneyInput id="year-item-amount" bind:value={amount} required />
	</div>
	<div class="grid min-w-0 gap-2">
		<Label for="year-item-start">First month</Label>
		<FieldSelect id="year-item-start" bind:value={start} items={openEnded('Start of the plan')} />
	</div>
	<div class="grid min-w-0 gap-2">
		<Label for="year-item-end">Last month</Label>
		<FieldSelect id="year-item-end" bind:value={end} items={openEnded('No end')} />
	</div>
	<FormError errors={form.errors} class="col-span-2" />
	<div class="col-span-2 flex flex-wrap gap-2">
		<Button type="submit" disabled={form.processing || !category}>{initial ? 'Save item' : 'Add item'}</Button>
		<Button variant="ghost" onclick={ondone}>Cancel</Button>
		{#if initial}<Button variant="destructive" class="ml-auto" onclick={() => remove(initial.id)}>Delete item</Button>{/if}
	</div>
</form>
