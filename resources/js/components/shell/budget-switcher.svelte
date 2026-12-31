<script lang="ts">
	import { router, useForm } from '@inertiajs/svelte';
	import Check from '@lucide/svelte/icons/check';
	import ChevronsUpDown from '@lucide/svelte/icons/chevrons-up-down';
	import Plus from '@lucide/svelte/icons/plus';
	import FormError from '#components/form-error.svelte';
	import { Button } from '#components/ui/button/index.js';
	import { Input } from '#components/ui/input/index.js';
	import { Label } from '#components/ui/label/index.js';
	import * as Popover from '#components/ui/popover/index.js';
	import { toastErrors } from '#lib/notify.js';
	import { shared } from '#lib/shared.svelte.js';

	let { onnavigate }: { onnavigate?: () => void } = $props();

	let open = $state(false);
	let creating = $state(false);
	const form = useForm({ name: '' });

	function close() {
		open = false;
		onnavigate?.();
	}

	function choose(id: number) {
		if (id === shared.budget?.id) return close();
		router.put('/current-budget', { budget_id: id }, { ...toastErrors, onSuccess: close });
	}

	function create(e: SubmitEvent) {
		e.preventDefault();
		form.post('/budgets', { onSuccess: close });
	}

	function reset(isOpen: boolean) {
		if (!isOpen) return;
		creating = false;
		form.reset();
		form.clearErrors();
	}
</script>

<Popover.Root bind:open onOpenChange={reset}>
	<Popover.Trigger>
		{#snippet child({ props })}
			<Button {...props} variant="outline" class="w-full justify-between" aria-label="Budget: {shared.budget?.name}">
				<span class="truncate">{shared.budget?.name}</span>
				<ChevronsUpDown class="text-muted-foreground" aria-hidden="true" />
			</Button>
		{/snippet}
	</Popover.Trigger>
	<Popover.Content align="start" class="w-64 gap-1 p-1">
		<ul aria-label="Budgets" class="max-h-64 overflow-y-auto">
			{#each shared.budgets as budget (budget.id)}
				{@const current = budget.id === shared.budget?.id}
				<li>
					<Button variant="ghost" class="h-auto min-h-8 w-full justify-between py-1.5 text-left" aria-current={current ? 'true' : undefined} onclick={() => choose(budget.id)}>
						<span class="min-w-0">
							<span class="block truncate">{budget.name}</span>
							{#if budget.access !== 'owner'}
								<span class="text-muted-foreground block truncate text-xs font-normal">From {budget.owner_email}</span>
							{/if}
						</span>
						{#if current}<Check aria-hidden="true" />{/if}
					</Button>
				</li>
			{/each}
		</ul>
		<div class="border-t pt-1">
			{#if creating}
				<form class="grid gap-2 p-2" onsubmit={create}>
					<Label for="new-budget-name">Budget name</Label>
					<Input id="new-budget-name" bind:value={form.name} maxlength={60} required />
					<FormError errors={form.errors} />
					<Button type="submit" size="sm" disabled={form.processing}>Create budget</Button>
				</form>
			{:else}
				<Button variant="ghost" class="w-full justify-start" onclick={() => (creating = true)}>
					<Plus aria-hidden="true" />New budget
				</Button>
			{/if}
		</div>
	</Popover.Content>
</Popover.Root>
