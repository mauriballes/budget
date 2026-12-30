<script lang="ts">
	import { useForm } from '@inertiajs/svelte';
	import { untrack } from 'svelte';
	import DateInput from '#components/date-input.svelte';
	import FieldSelect from '#components/field-select.svelte';
	import FormError from '#components/form-error.svelte';
	import MoneyInput from '#components/money-input.svelte';
	import { Button } from '#components/ui/button/index.js';
	import { Input } from '#components/ui/input/index.js';
	import { Label } from '#components/ui/label/index.js';
	import type { Category, Group } from '#lib/types.js';
	import SimilarCategoryWarning from './similar-category-warning.svelte';

	let { category, groups, onclose }: { category: Category; groups: Group[]; onclose: () => void } = $props();

	const KINDS = [
		{ value: 'none', label: 'None' },
		{ value: 'monthly', label: 'Every month' },
		{ value: 'goal', label: 'Savings goal' }
	];
	const initial = untrack(() => category);
	let name = $state(initial.name);
	let groupId = $state(String(initial.group_id));
	let kind = $state(initial.goal ? 'goal' : initial.target ? 'monthly' : 'none');
	let target = $state<number | null>(initial.target || null);
	let dueDay = $state<number | null>(initial.due_day || null);
	let goal = $state<number | null>(initial.goal || null);
	let goalDate = $state(initial.goal_date);
	const form = useForm({});

	function save(e: SubmitEvent) {
		e.preventDefault();
		const monthly = kind === 'monthly' && !!target;
		const saving = kind === 'goal' && !!goal;
		form
			.transform(() => ({
				name,
				group_id: Number(groupId),
				target: monthly ? target : 0,
				due_day: monthly ? (dueDay ?? 0) : 0,
				goal: saving ? goal : 0,
				goal_date: saving ? goalDate : ''
			}))
			.patch(`/categories/${category.id}`, { preserveScroll: true, onSuccess: onclose });
	}
</script>

<form class="grid gap-3 p-3 sm:grid-cols-3" onsubmit={save}>
	<div class="grid gap-1">
		<Label for="edit-category-{category.id}">Category name</Label>
		<Input id="edit-category-{category.id}" bind:value={name} required />
	</div>
	<div class="grid gap-1">
		<Label for="edit-category-group-{category.id}">Move to group</Label>
		<FieldSelect
			id="edit-category-group-{category.id}"
			bind:value={groupId}
			items={groups.map((x) => ({ value: String(x.id), label: x.name }))}
		/>
	</div>
	<div class="grid gap-1">
		<Label for="edit-category-kind-{category.id}">Target</Label>
		<FieldSelect id="edit-category-kind-{category.id}" bind:value={kind} items={KINDS} />
	</div>
	{#if name.trim() !== category.name}
		<SimilarCategoryWarning {groups} {name} currency={category.currency} exceptId={category.id} class="sm:col-span-3" />
	{/if}
	{#if kind === 'monthly'}
		<div class="grid gap-1">
			<Label for="edit-category-target-{category.id}">Monthly target</Label>
			<MoneyInput id="edit-category-target-{category.id}" bind:value={target} required />
		</div>
		<div class="grid gap-1">
			<Label for="edit-category-due-{category.id}">Due day</Label>
			<Input
				id="edit-category-due-{category.id}"
				type="number"
				min="1"
				max="31"
				placeholder="None"
				disabled={!target}
				bind:value={dueDay}
			/>
		</div>
	{:else if kind === 'goal'}
		<div class="grid gap-1">
			<Label for="edit-category-goal-{category.id}">Goal amount ({category.currency})</Label>
			<MoneyInput id="edit-category-goal-{category.id}" bind:value={goal} required />
		</div>
		<div class="grid gap-1">
			<Label for="edit-category-goal-date-{category.id}">Goal date</Label>
			<DateInput id="edit-category-goal-date-{category.id}" bind:value={goalDate} emptyLabel="No date" />
		</div>
	{/if}
	<p class="text-muted-foreground text-xs sm:col-span-3">
		Currency stays {category.currency}.
		{#if kind === 'monthly'}
			Leave the due day empty for none. In shorter months, day 31 means the last day.
		{:else if kind === 'goal'}
			With a date, the plan splits what's left across the months. Without one, it shows how much is left. Spending doesn't set the goal back.
		{/if}
	</p>
	<div class="flex flex-wrap gap-2 sm:col-span-3">
		<Button type="submit" size="sm" disabled={form.processing}>Save category</Button>
		<Button type="button" size="sm" variant="ghost" onclick={onclose}>Cancel</Button>
		<FormError errors={form.errors} class="w-full" />
	</div>
</form>
