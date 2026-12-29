<script lang="ts">
	import { router, useForm } from '@inertiajs/svelte';
	import FormError from '#components/form-error.svelte';
	import MoneyInput from '#components/money-input.svelte';
	import { formatMoney } from '#lib/money.js';
	import { toastErrors } from '#lib/notify.js';
	import type { Category, Group } from '#lib/types.js';
	import FieldSelect from '#components/field-select.svelte';
	import SimilarCategoryWarning from './similar-category-warning.svelte';
	import { Badge } from '#components/ui/badge/index.js';
	import { Button } from '#components/ui/button/index.js';
	import { Input } from '#components/ui/input/index.js';
	import { Label } from '#components/ui/label/index.js';

	let { groups }: { groups: Group[] } = $props();
	const form = useForm({});
	let editing = $state<{ kind: 'group' | 'category'; id: number } | null>(null);
	let name = $state('');
	let groupId = $state('');
	let target = $state<number | null>(null);
	let dueDay = $state<number | null>(null);

	function editGroup(g: Group) {
		editing = { kind: 'group', id: g.id };
		name = g.name;
	}
	function editCategory(c: Category) {
		editing = { kind: 'category', id: c.id };
		name = c.name;
		groupId = String(c.group_id);
		target = c.target || null;
		dueDay = c.due_day || null;
	}
	const isEditing = (kind: 'group' | 'category', id: number) => editing?.kind === kind && editing.id === id;

	function save(e: SubmitEvent) {
		e.preventDefault();
		if (!editing) return;
		const { kind, id } = editing;
		form
			.transform(() => (kind === 'group' ? { name } : { name, group_id: Number(groupId), target: target ?? 0, due_day: target ? (dueDay ?? 0) : 0 }))
			.patch(kind === 'group' ? `/category-groups/${id}` : `/categories/${id}`, {
				preserveScroll: true,
				onSuccess: () => (editing = null)
			});
	}

	function toggleHidden(c: Category) {
		router.patch(`/categories/${c.id}`, { hidden: !c.hidden }, toastErrors);
	}
</script>

{#snippet actions()}
	<Button type="submit" size="sm" disabled={form.processing}>Save</Button>
	<Button type="button" size="sm" variant="ghost" onclick={() => (editing = null)}>Cancel</Button>
	<FormError errors={form.errors} class="w-full" />
{/snippet}

{#if groups.length === 0}
	<p class="text-muted-foreground text-sm">No groups yet. Add one below.</p>
{:else}
	<ul class="divide-y rounded-md border" aria-label="Categories by group">
		{#each groups as g (g.id)}
			<li aria-label={g.name}>
				{#if isEditing('group', g.id)}
					<form class="bg-muted/50 flex flex-wrap items-end gap-2 p-3" onsubmit={save}>
						<div class="grid min-w-40 flex-1 gap-1">
							<Label for="edit-group-{g.id}">Group name</Label>
							<Input id="edit-group-{g.id}" bind:value={name} required />
						</div>
						{@render actions()}
					</form>
				{:else}
					<div class="bg-muted/50 flex items-center justify-between gap-2 px-3 py-2">
						<span class="font-semibold">{g.name}</span>
						<Button size="sm" variant="ghost" aria-label="Rename {g.name}" onclick={() => editGroup(g)}>Rename</Button>
					</div>
				{/if}
				<ul class="divide-y">
					{#each g.categories as c (c.id)}
						<li>
							{#if isEditing('category', c.id)}
								<form class="grid gap-2 p-3 sm:grid-cols-[1fr_1fr_8rem_5rem_auto] sm:items-end" onsubmit={save}>
									<div class="grid gap-1">
										<Label for="edit-category-{c.id}">Category name</Label>
										<Input id="edit-category-{c.id}" bind:value={name} required />
									</div>
									<div class="grid gap-1">
										<Label for="edit-category-group-{c.id}">Move to group</Label>
										<FieldSelect
											id="edit-category-group-{c.id}"
											bind:value={groupId}
											items={groups.map((x) => ({ value: String(x.id), label: x.name }))}
										/>
									</div>
									<div class="grid gap-1">
										<Label for="edit-category-target-{c.id}">Monthly target</Label>
										<MoneyInput id="edit-category-target-{c.id}" bind:value={target} placeholder="None" />
									</div>
									<div class="grid gap-1">
										<Label for="edit-category-due-{c.id}">Due day</Label>
										<Input
											id="edit-category-due-{c.id}"
											type="number"
											min="1"
											max="31"
											placeholder="None"
											disabled={!target}
											bind:value={dueDay}
										/>
									</div>
									{#if name.trim() !== c.name}
										<SimilarCategoryWarning {groups} {name} currency={c.currency} exceptId={c.id} class="sm:order-last sm:col-span-5" />
									{/if}
									<div class="flex flex-wrap gap-2">{@render actions()}</div>
									<p class="text-muted-foreground text-xs sm:col-span-5">Currency stays {c.currency}. Leave the target or due day empty for none. In shorter months, day 31 means the last day.</p>
								</form>
							{:else}
								<div class="flex items-center justify-between gap-2 py-1.5 pr-3 pl-6 text-sm">
									<span class={c.hidden ? 'text-muted-foreground' : ''}>
										{c.name} <Badge variant="outline" class="ml-1">{c.currency}</Badge>
										{#if c.hidden}<Badge variant="secondary" class="ml-1">Hidden</Badge>{/if}
										{#if c.target}
											<span class="text-muted-foreground ml-1 text-xs tabular-nums">{formatMoney(c.target)} a month{c.due_day ? `, due day ${c.due_day}` : ''}</span>
										{/if}
									</span>
									<div class="flex gap-1">
										<Button size="sm" variant="ghost" aria-label="{c.hidden ? 'Unhide' : 'Hide'} {c.name}" onclick={() => toggleHidden(c)}>
											{c.hidden ? 'Unhide' : 'Hide'}
										</Button>
										<Button size="sm" variant="ghost" aria-label="Edit {c.name}" onclick={() => editCategory(c)}>Edit</Button>
									</div>
								</div>
							{/if}
						</li>
					{:else}
						<li class="text-muted-foreground py-1.5 pl-6 text-sm">No categories in this group.</li>
					{/each}
				</ul>
			</li>
		{/each}
	</ul>
{/if}
