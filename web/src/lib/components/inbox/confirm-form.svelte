<script lang="ts">
	import { untrack } from 'svelte';
	import { confirmDraft, dismissDraft } from '#lib/api/drafts.js';
	import type { ConfirmResult, Draft } from '#lib/api/types.js';
	import FieldSelect from '#lib/components/field-select.svelte';
	import MoneyInput from '#lib/components/money-input.svelte';
	import * as Alert from '#lib/components/ui/alert/index.js';
	import { Button } from '#lib/components/ui/button/index.js';
	import { Input } from '#lib/components/ui/input/index.js';
	import { Label } from '#lib/components/ui/label/index.js';
	import { formatMoney, today } from '#lib/money.js';
	import { attempt } from '#lib/notify.js';
	import { budget } from '#lib/state/budget.svelte.js';

	// Edit a draft and post it. Nothing reaches the ledger until Confirm.
	let {
		draft,
		onconfirmed,
		ondismissed
	}: {
		draft: Draft;
		onconfirmed: (result: ConfirmResult, month: string) => void;
		ondismissed: () => void;
	} = $props();

	// Initial values come from the draft once; the page re-creates this form per draft.
	const initial = untrack(() => ({
		accountId: String(
			(budget.accounts.find((a) => a.id === draft.account_id && !a.closed) ??
				budget.accounts.find((a) => !a.closed && (!draft.currency || a.currency === draft.currency)))?.id ?? ''
		),
		// Only Jev's suggestion preselects a category; otherwise the user must pick one.
		categoryId: draft.suggested_category_id ? String(draft.suggested_category_id) : '',
		amount: draft.amount
	}));
	let accountId = $state(initial.accountId);
	const account = $derived(budget.accounts.find((a) => String(a.id) === accountId && !a.closed));
	// A category only takes spending in its own currency.
	const categories = $derived(budget.categories.filter((c) => !c.hidden && (!account || c.currency === account.currency)));
	let categoryId = $state(initial.categoryId);
	$effect(() => {
		if (categoryId && !categories.some((c) => String(c.id) === categoryId)) categoryId = '';
	});
	let amount = $state<number | null>(initial.amount);
	let date = $state(today());
	let busy = $state(false);

	const category = $derived(categories.find((c) => String(c.id) === categoryId));
	const suggested = $derived(!!category && category.id === draft.suggested_category_id);
	// Preview only: the server recomputes on confirm.
	const after = $derived(
		category && amount != null && date.slice(0, 7) === budget.month ? category.available - amount : null
	);

	async function confirm(e: SubmitEvent) {
		e.preventDefault();
		if (!account || !category || amount == null || amount <= 0) return;
		busy = true;
		const result = await attempt(() =>
			confirmDraft(draft.id, { account_id: account.id, category_id: category.id, amount: amount!, date })
		);
		busy = false;
		if (result) onconfirmed(result, date.slice(0, 7));
	}

	async function dismiss() {
		if ((await attempt(() => dismissDraft(draft.id), 'Draft dismissed')) !== undefined) ondismissed();
	}
</script>

<form class="flex flex-col gap-4" onsubmit={confirm}>
	<blockquote class="bg-muted rounded-md p-3 text-lg">{draft.raw_text}</blockquote>
	{#if draft.parse_error}
		<Alert.Root variant="destructive">
			<Alert.Title>Could not read this note</Alert.Title>
			<Alert.Description>{draft.parse_error}. Fill in the amount yourself.</Alert.Description>
		</Alert.Root>
	{/if}

	<div class="grid gap-4 sm:grid-cols-2">
		<div class="grid gap-2">
			<Label for="confirm-account">Account</Label>
			<FieldSelect
				id="confirm-account"
				bind:value={accountId}
				items={budget.accounts.filter((a) => !a.closed).map((a) => ({ value: String(a.id), label: `${a.name} (${a.currency})` }))}
			/>
		</div>
		<div class="grid gap-2">
			<Label for="confirm-category">
				Category
				{#if suggested}<span class="bg-muted text-muted-foreground rounded px-1.5 py-0.5 text-xs font-normal">Suggested</span>{/if}
			</Label>
			<FieldSelect
				id="confirm-category"
				bind:value={categoryId}
				placeholder="Choose category"
				items={categories.map((c) => ({ value: String(c.id), label: c.name }))}
			/>
		</div>
		<div class="grid gap-2">
			<Label for="confirm-amount">Amount {account ? `(${account.currency})` : ''}</Label>
			<MoneyInput id="confirm-amount" bind:value={amount} required />
		</div>
		<div class="grid gap-2">
			<Label for="confirm-date">Date</Label>
			<Input id="confirm-date" type="date" bind:value={date} required />
		</div>
	</div>

	{#if category && after != null}
		<p role="status" class={after < 0 ? 'text-red-700' : 'text-muted-foreground'}>
			{category.name} has {formatMoney(category.available, category.currency)} available;
			after this spend {formatMoney(after, category.currency)}{after < 0 ? ' (overspent)' : ''}.
		</p>
	{/if}

	<div class="flex flex-wrap gap-2">
		<Button type="submit" disabled={busy || !category || !amount || amount <= 0}>Confirm</Button>
		<Button type="button" variant="outline" onclick={dismiss}>Dismiss</Button>
	</div>
</form>
