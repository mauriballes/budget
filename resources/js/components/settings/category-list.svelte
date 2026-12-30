<script lang="ts">
	import { router, useForm } from '@inertiajs/svelte';
	import FormError from '#components/form-error.svelte';
	import { formatMoney, fullDayLabel } from '#lib/money.js';
	import { toastErrors } from '#lib/notify.js';
	import type { Category, Group } from '#lib/types.js';
	import CategoryEditForm from './category-edit-form.svelte';
	import { Badge } from '#components/ui/badge/index.js';
	import { Button } from '#components/ui/button/index.js';
	import { Input } from '#components/ui/input/index.js';
	import { Label } from '#components/ui/label/index.js';

	let { groups }: { groups: Group[] } = $props();
	const form = useForm({});
	let editing = $state<{ kind: 'group' | 'category'; id: number } | null>(null);
	let name = $state('');

	function editGroup(g: Group) {
		editing = { kind: 'group', id: g.id };
		name = g.name;
	}
	function editCategory(c: Category) {
		editing = { kind: 'category', id: c.id };
	}
	const isEditing = (kind: 'group' | 'category', id: number) => editing?.kind === kind && editing.id === id;

	function saveGroup(e: SubmitEvent) {
		e.preventDefault();
		if (!editing) return;
		form.transform(() => ({ name })).patch(`/category-groups/${editing.id}`, { preserveScroll: true, onSuccess: () => (editing = null) });
	}

	function toggleHidden(c: Category) {
		router.patch(`/categories/${c.id}`, { hidden: !c.hidden }, toastErrors);
	}
</script>

{#if groups.length === 0}
	<p class="text-muted-foreground text-sm">No groups yet. Add one below.</p>
{:else}
	<ul class="flex flex-col gap-2" aria-label="Categories by group">
		{#each groups as g (g.id)}
			<li aria-label={g.name}>
				{#if isEditing('group', g.id)}
					<form class="bg-muted/50 flex flex-wrap items-end gap-2 rounded-md p-3" onsubmit={saveGroup}>
						<div class="grid min-w-40 flex-1 gap-1">
							<Label for="edit-group-{g.id}">Group name</Label>
							<Input id="edit-group-{g.id}" bind:value={name} required />
						</div>
						<Button type="submit" size="sm" disabled={form.processing}>Save group</Button>
						<Button type="button" size="sm" variant="ghost" onclick={() => (editing = null)}>Cancel</Button>
						<FormError errors={form.errors} class="w-full" />
					</form>
				{:else}
					<div class="bg-muted/50 flex items-center justify-between gap-2 rounded-md px-3 py-1.5">
						<span class="font-semibold">{g.name}</span>
						<Button size="sm" variant="ghost" aria-label="Rename {g.name}" onclick={() => editGroup(g)}>Rename</Button>
					</div>
				{/if}
				<ul class="divide-y">
					{#each g.categories as c (c.id)}
						<li>
							{#if isEditing('category', c.id)}
								<CategoryEditForm category={c} {groups} onclose={() => (editing = null)} />
							{:else}
								<div class="flex items-center justify-between gap-2 px-3 py-1.5 text-sm">
									<span class={c.hidden ? 'text-muted-foreground' : ''}>
										{c.name} <span class="text-muted-foreground text-xs">{c.currency}</span>
										{#if c.hidden}<Badge variant="outline" class="ml-1">Hidden</Badge>{/if}
										{#if c.target}
											<span class="text-muted-foreground ml-1 text-xs tabular-nums">{formatMoney(c.target)} a month{c.due_day ? `, due day ${c.due_day}` : ''}</span>
										{:else if c.goal}
											<span class="text-muted-foreground ml-1 text-xs tabular-nums">Goal of {formatMoney(c.goal)}{c.goal_date ? ` for ${fullDayLabel(c.goal_date)}` : ''}</span>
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
