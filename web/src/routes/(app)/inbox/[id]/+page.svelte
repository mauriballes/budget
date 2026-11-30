<script lang="ts">
	import { goto } from '$app/navigation';
	import { page } from '$app/state';
	import type { ConfirmResult } from '#lib/api/types.js';
	import ConfirmForm from '#lib/components/inbox/confirm-form.svelte';
	import CoverPanel from '#lib/components/inbox/cover-panel.svelte';
	import { Button } from '#lib/components/ui/button/index.js';
	import * as Card from '#lib/components/ui/card/index.js';
	import { formatMoney } from '#lib/money.js';
	import { attempt } from '#lib/notify.js';
	import { budget } from '#lib/state/budget.svelte.js';

	// Confirm one draft, then cover any overspend it caused.
	const id = $derived(Number(page.params.id));
	const draft = $derived(budget.drafts.find((d) => d.id === id));
	let result = $state<{ res: ConfirmResult; month: string } | null>(null);

	async function confirmed(res: ConfirmResult, month: string) {
		result = { res, month };
		await attempt(() => budget.refresh());
	}

	async function finish() {
		await attempt(() => budget.refresh());
		await goto('/inbox');
	}
</script>

<svelte:head><title>Confirm draft · Budget</title></svelte:head>

<div class="mx-auto max-w-2xl">
	<a href="/inbox" class="text-muted-foreground text-sm hover:underline">← Inbox</a>
	<Card.Root class="mt-2">
		<Card.Header><Card.Title>{result ? 'Spend recorded' : 'Confirm draft'}</Card.Title></Card.Header>
		<Card.Content>
			{#if result}
				{@const { res, month } = result}
				{@const cat = budget.categories.find((c) => c.id === res.transaction.category_id)}
				{@const acct = budget.accounts.find((a) => a.id === res.transaction.account_id)}
				<p role="status" class="mb-4 text-emerald-700">
					Saved {formatMoney(Math.abs(res.transaction.amount), res.transaction.currency)} from
					{acct?.name ?? 'account'} to {cat?.name ?? 'category'} on {res.transaction.date}.
				</p>
				{#if res.overspent && cat}
					<CoverPanel
						categoryId={cat.id}
						categoryName={cat.name}
						currency={cat.currency}
						{month}
						overspent={-res.available}
						candidates={res.cover_candidates}
						readyToAssign={res.ready_to_assign}
						ondone={finish}
					/>
				{:else}
					<div class="flex flex-col gap-4">
						<p class="text-muted-foreground">
							{cat?.name ?? 'Category'} has {formatMoney(res.available, res.transaction.currency)} available.
						</p>
						<div><Button onclick={finish}>Back to inbox</Button></div>
					</div>
				{/if}
			{:else if draft}
				{#key draft.id}
					<ConfirmForm {draft} onconfirmed={confirmed} ondismissed={finish} />
				{/key}
			{:else if budget.plan}
				<p class="text-muted-foreground">This draft is gone. It was confirmed or dismissed.</p>
			{:else}
				<p class="text-muted-foreground">Loading…</p>
			{/if}
		</Card.Content>
	</Card.Root>
</div>
