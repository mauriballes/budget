<script lang="ts">
	import { inertia, page, router } from '@inertiajs/svelte';
	import ConfirmForm from '#components/inbox/confirm-form.svelte';
	import CoverPanel from '#components/inbox/cover-panel.svelte';
	import { Button } from '#components/ui/button/index.js';
	import * as Card from '#components/ui/card/index.js';
	import { formatMoney } from '#lib/money.js';
	import type { Category, ConfirmResult, Draft } from '#lib/types.js';

	let { draft, categories }: { id: number; draft: Draft | null; categories: Category[] } = $props();
	const result = $derived((page.flash as { confirmed?: ConfirmResult }).confirmed ?? null);

	function finish() {
		router.visit('/inbox');
	}
</script>

<svelte:head><title>Confirm draft · Budget</title></svelte:head>

<div class="mx-auto max-w-2xl">
	<a href="/inbox" use:inertia class="text-muted-foreground text-sm hover:underline">← Inbox</a>
	<Card.Root class="mt-2">
		<Card.Header><Card.Title>{result ? 'Spend recorded' : 'Confirm draft'}</Card.Title></Card.Header>
		<Card.Content>
			{#if result}
				{@const t = result.transaction}
				<p role="status" class="mb-4 text-emerald-700">
					Saved {formatMoney(Math.abs(t.amount), t.currency)} from
					{result.account_name || 'account'} to {result.category_name || 'category'} on {t.date}.
				</p>
				{#if result.overspent && t.category_id != null}
					<CoverPanel
						categoryId={t.category_id}
						categoryName={result.category_name}
						currency={t.currency}
						month={result.month}
						overspent={-result.available}
						candidates={result.cover_candidates}
						readyToAssign={result.ready_to_assign}
						ondone={finish}
					/>
				{:else}
					<div class="flex flex-col gap-4">
						<p class="text-muted-foreground">
							{result.category_name || 'Category'} has {formatMoney(result.available, t.currency)} available.
						</p>
						<div><Button onclick={finish}>Back to inbox</Button></div>
					</div>
				{/if}
			{:else if draft}
				{#key draft.id}
					<ConfirmForm {draft} allCategories={categories} />
				{/key}
			{:else}
				<p class="text-muted-foreground">This draft is gone. It was confirmed or dismissed.</p>
			{/if}
		</Card.Content>
	</Card.Root>
</div>
