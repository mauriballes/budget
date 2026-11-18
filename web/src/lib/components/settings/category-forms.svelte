<script lang="ts">
	import { createCategory, createGroup } from '#lib/api/categories.js';
	import { CURRENCIES, type Currency } from '#lib/api/types.js';
	import FieldSelect from '#lib/components/field-select.svelte';
	import { Button } from '#lib/components/ui/button/index.js';
	import { Input } from '#lib/components/ui/input/index.js';
	import { Label } from '#lib/components/ui/label/index.js';
	import { attempt } from '#lib/notify.js';
	import { budget } from '#lib/state/budget.svelte.js';

	// Groups organise the plan; each category holds one currency for good.
	let groupName = $state('');
	let groupId = $state('');
	let categoryName = $state('');
	let currency = $state('BOB');

	const groups = $derived(budget.plan?.groups ?? []);

	async function addGroup(e: SubmitEvent) {
		e.preventDefault();
		const g = await attempt(() => createGroup(groupName), `Added group ${groupName}`);
		if (!g) return;
		groupName = '';
		groupId = String(g.id);
		await attempt(() => budget.refresh());
	}

	async function addCategory(e: SubmitEvent) {
		e.preventDefault();
		if (!groupId) return;
		const c = await attempt(
			() => createCategory(Number(groupId), categoryName, currency as Currency),
			`Added ${categoryName}`
		);
		if (!c) return;
		categoryName = '';
		await attempt(() => budget.refresh());
	}
</script>

<div class="flex flex-col gap-6">
	<form class="flex flex-wrap items-end gap-4" onsubmit={addGroup}>
		<div class="grid min-w-48 flex-1 gap-2">
			<Label for="group-name">Group name</Label>
			<Input id="group-name" bind:value={groupName} required />
		</div>
		<Button type="submit" variant="outline">Add group</Button>
	</form>

	<form class="grid gap-4 sm:grid-cols-[1fr_1fr_7rem_auto] sm:items-end" onsubmit={addCategory}>
		<div class="grid gap-2">
			<Label for="category-group">Group</Label>
			<FieldSelect
				id="category-group"
				bind:value={groupId}
				placeholder={groups.length ? 'Choose…' : 'Add a group first'}
				items={groups.map((g) => ({ value: String(g.id), label: g.name }))}
			/>
		</div>
		<div class="grid gap-2">
			<Label for="category-name">Category name</Label>
			<Input id="category-name" bind:value={categoryName} required />
		</div>
		<div class="grid gap-2">
			<Label for="category-currency">Currency</Label>
			<FieldSelect id="category-currency" bind:value={currency} items={CURRENCIES.map((c) => ({ value: c, label: c }))} />
		</div>
		<Button type="submit" disabled={!groupId}>Add category</Button>
	</form>
</div>
