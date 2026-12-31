<script lang="ts">
	import { inertia, page, router } from '@inertiajs/svelte';
	import ChevronLeft from '@lucide/svelte/icons/chevron-left';
	import ConfirmForm from '#components/inbox/confirm-form.svelte';
	import CoverPanel from '#components/inbox/cover-panel.svelte';
	import { Button } from '#components/ui/button/index.js';
	import * as Card from '#components/ui/card/index.js';
	import { formatMoney, fullDayLabel } from '#lib/money.js';
	import { shared } from '#lib/shared.svelte.js';
	import type { Category, ConfirmResult, Draft } from '#lib/types.js';

	let { draft, categories }: { id: number; draft: Draft | null; categories: Category[] } = $props();
	const result = $derived((page.flash as { confirmed?: ConfirmResult }).confirmed ?? null);

	function finish() {
		router.visit('/inbox');
	}
</script>

<svelte:head><title>Confirm draft · Budget</title></svelte:head>

<div>
	<a href="/inbox" use:inertia class="text-muted-foreground inline-flex items-center gap-1 text-sm hover:underline">
		<ChevronLeft class="size-4" aria-hidden="true" />Inbox
	</a>
	<Card.Root class="mt-2">
		<Card.Header><Card.Title>{result ? 'Spend recorded' : shared.canEdit ? 'Confirm draft' : 'Draft'}</Card.Title></Card.Header>
		<Card.Content>
			{#if result}
				{@const t = result.transaction}
				<p role="status" class="text-income mb-4">
					Saved {formatMoney(Math.abs(t.amount), t.currency)} from
					{result.account_name || 'account'} to {result.category_name || 'category'} on {fullDayLabel(t.date)}.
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
			{:else if draft && !shared.canEdit}
				<p class="font-medium break-words">{draft.raw_text}</p>
				<p class="text-muted-foreground text-sm">Someone who can edit this budget has to confirm or dismiss it.</p>
			{:else if draft}
				<ConfirmForm {draft} allCategories={categories} />
			{:else}
				<p class="text-muted-foreground">This draft is gone. It was confirmed or dismissed.</p>
			{/if}
		</Card.Content>
	</Card.Root>
</div>
