<script lang="ts">
	import { untrack } from 'svelte';
	import { router, useForm } from '@inertiajs/svelte';
	import FormError from '#components/form-error.svelte';
	import type { Category, Draft } from '#lib/types.js';
	import CategoryPicker from '#components/category-picker.svelte';
	import DateInput from '#components/date-input.svelte';
	import FieldSelect from '#components/field-select.svelte';
	import MoneyInput from '#components/money-input.svelte';
	import * as Alert from '#components/ui/alert/index.js';
	import { Button } from '#components/ui/button/index.js';
	import { Label } from '#components/ui/label/index.js';
	import { formatMoney, today } from '#lib/money.js';
	import { shared } from '#lib/shared.svelte.js';

	let { draft, allCategories }: { draft: Draft; allCategories: Category[] } = $props();

	const draftId = $derived(draft.id);
	const initial = $derived.by(() => {
		draftId;
		return untrack(() => ({
			accountId: String(
				(shared.accounts.find((a) => a.id === draft.account_id && !a.closed) ??
					shared.accounts.find((a) => !a.closed && (!draft.currency || a.currency === draft.currency)))?.id ?? ''
			),
			categoryId: draft.suggested_category_id ? String(draft.suggested_category_id) : '',
			amount: draft.amount,
			date: today()
		}));
	});
	let accountId = $derived(initial.accountId);
	const account = $derived(shared.accounts.find((a) => String(a.id) === accountId && !a.closed));
	const categories = $derived(allCategories.filter((c) => !c.hidden && (!account || c.currency === account.currency)));
	let categoryId = $derived(initial.categoryId);
	$effect(() => {
		if (categoryId && !categories.some((c) => String(c.id) === categoryId)) categoryId = '';
	});
	let amount = $derived<number | null>(initial.amount);
	let date = $derived(initial.date);
	const form = useForm({});

	const category = $derived(categories.find((c) => String(c.id) === categoryId));
	const suggested = $derived(!!category && category.id === draft.suggested_category_id);
	const after = $derived(
		category && amount != null && date.slice(0, 7) === shared.month ? category.available - amount : null
	);

	function confirm(e: SubmitEvent) {
		e.preventDefault();
		if (!account || !category || amount == null || amount <= 0) return;
		form
			.transform(() => ({ account_id: account.id, category_id: category.id, amount, date }))
			.post(`/inbox/${draft.id}/confirm`, { preserveScroll: true });
	}

	function dismiss() {
		router.delete(`/inbox/${draft.id}`);
	}
</script>

<form class="flex flex-col gap-4" onsubmit={confirm}>
	<blockquote class="bg-muted rounded-md p-3 text-base">{draft.raw_text}</blockquote>
	{#if draft.parse_error}
		<Alert.Root variant="destructive">
			<Alert.Title class="first-letter:uppercase">{draft.parse_error}</Alert.Title>
			<Alert.Description>
				{draft.amount == null ? 'Enter the amount below.' : 'Check that the account below is in the right currency.'}
			</Alert.Description>
		</Alert.Root>
	{/if}

	<div class="grid gap-4 sm:grid-cols-2">
		<div class="grid gap-2">
			<Label for="confirm-account">Account</Label>
			<FieldSelect
				id="confirm-account"
				bind:value={accountId}
				items={shared.accounts.filter((a) => !a.closed).map((a) => ({ value: String(a.id), label: `${a.name} (${a.currency})` }))}
			/>
		</div>
		<div class="grid gap-2">
			<Label for="confirm-category">
				Category
				{#if suggested}<span class="bg-muted text-muted-foreground -my-1 rounded px-1.5 py-0.5 text-xs font-normal">Suggested</span>{/if}
			</Label>
			<CategoryPicker
				id="confirm-category"
				bind:value={categoryId}
				items={categories.map((c) => ({ value: String(c.id), label: c.name }))}
			/>
		</div>
		<div class="grid gap-2">
			<Label for="confirm-amount">Amount {account ? `(${account.currency})` : ''}</Label>
			<MoneyInput id="confirm-amount" bind:value={amount} required />
		</div>
		<div class="grid gap-2">
			<Label for="confirm-date">Date</Label>
			<DateInput id="confirm-date" bind:value={date} />
		</div>
	</div>

	{#if category && after != null}
		<p role="status" class={after < 0 ? 'text-destructive' : 'text-muted-foreground'}>
			{category.name} has {formatMoney(category.available, category.currency)} available;
			after this spend {formatMoney(after, category.currency)}{after < 0 ? ' (overspent)' : ''}.
		</p>
	{/if}

	<FormError errors={form.errors} />

	<div class="flex flex-wrap gap-2">
		<Button type="submit" disabled={form.processing || !category || !amount || amount <= 0}>Confirm spend</Button>
		<Button type="button" variant="outline" onclick={dismiss}>Dismiss draft</Button>
	</div>
</form>
