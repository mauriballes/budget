<script lang="ts">
	import { useForm } from '@inertiajs/svelte';
	import FormError from '#components/form-error.svelte';
	import { CURRENCIES, type Group } from '#lib/types.js';
	import FieldSelect from '#components/field-select.svelte';
	import SimilarCategoryWarning from './similar-category-warning.svelte';
	import { Button } from '#components/ui/button/index.js';
	import { Input } from '#components/ui/input/index.js';
	import { Label } from '#components/ui/label/index.js';

	let groupName = $state('');
	let groupId = $state('');
	let categoryName = $state('');
	let currency = $state('BOB');

	let { groups }: { groups: Group[] } = $props();
	const groupForm = useForm({});
	const categoryForm = useForm({});

	function addGroup(e: SubmitEvent) {
		e.preventDefault();
		groupForm
			.transform(() => ({ name: groupName }))
			.post('/category-groups', {
				preserveScroll: true,
				onSuccess: (page) => {
					groupName = '';
					const id = (page.flash as { group_id?: number }).group_id;
					if (id) groupId = String(id);
				}
			});
	}

	function addCategory(e: SubmitEvent) {
		e.preventDefault();
		if (!groupId) return;
		categoryForm
			.transform(() => ({ group_id: Number(groupId), name: categoryName, currency }))
			.post('/categories', { preserveScroll: true, onSuccess: () => (categoryName = '') });
	}
</script>

<div class="flex flex-col gap-6">
	<form class="flex flex-wrap items-end gap-4" onsubmit={addGroup}>
		<div class="grid min-w-48 flex-1 gap-2">
			<Label for="group-name">Group name</Label>
			<Input id="group-name" bind:value={groupName} required />
		</div>
		<Button type="submit" variant="outline">Add group</Button>
		<FormError errors={groupForm.errors} class="w-full" />
	</form>

	<form class="grid gap-4 sm:grid-cols-[1fr_1fr_7rem_auto] sm:items-end" onsubmit={addCategory}>
		<div class="grid gap-2">
			<Label for="category-group">Group</Label>
			<FieldSelect
				id="category-group"
				bind:value={groupId}
				placeholder={groups.length ? 'Choose' : 'Add a group first'}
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
		<SimilarCategoryWarning {groups} name={categoryName} {currency} class="sm:order-last sm:col-span-4" />
		<Button type="submit" variant="outline" disabled={!groupId}>Add category</Button>
		<FormError errors={categoryForm.errors} class="sm:col-span-4" />
	</form>
</div>
