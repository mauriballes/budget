<script lang="ts">
	import { router, useForm } from '@inertiajs/svelte';
	import { untrack } from 'svelte';
	import CategoryPicker from '#components/category-picker.svelte';
	import DateInput from '#components/date-input.svelte';
	import FieldSelect from '#components/field-select.svelte';
	import FormError from '#components/form-error.svelte';
	import MoneyInput from '#components/money-input.svelte';
	import { Button } from '#components/ui/button/index.js';
	import { Input } from '#components/ui/input/index.js';
	import { Label } from '#components/ui/label/index.js';
	import { toastErrors } from '#lib/notify.js';
	import { shared } from '#lib/shared.svelte.js';
	import type { Category, Transaction } from '#lib/types.js';

	let { transaction, allCategories, onsaved }: { transaction: Transaction; allCategories: Category[]; onsaved: () => void } =
		$props();

	const RTA = 'rta';
	const transactionId = $derived(transaction.id);
	const initial = $derived.by(() => {
		transactionId;
		return untrack(() => ({
			accountId: String(transaction.account_id),
			direction: transaction.amount < 0 ? 'outflow' : 'inflow',
			categoryId: transaction.category_id == null ? RTA : String(transaction.category_id),
			amount: Math.abs(transaction.amount),
			date: transaction.date,
			payee: transaction.payee,
			memo: transaction.memo
		}));
	});
	let accountId = $derived(initial.accountId);
	let direction = $derived(initial.direction);
	let categoryId = $derived(initial.categoryId);
	let amount = $derived<number | null>(initial.amount);
	let date = $derived(initial.date);
	let payee = $derived(initial.payee);
	let memo = $derived(initial.memo);

	const accounts = $derived(
		shared.accounts.filter((a) => a.currency === transaction.currency && (!a.closed || a.id === transaction.account_id))
	);
	const categories = $derived(
		allCategories.filter((c) => c.currency === transaction.currency && (!c.hidden || c.id === transaction.category_id))
	);
	const items = $derived([
		...(direction === 'inflow' ? [{ value: RTA, label: `Ready to Assign (${transaction.currency})` }] : []),
		...categories.map((c) => ({ value: String(c.id), label: c.name }))
	]);
	$effect(() => {
		if (categoryId && !items.some((i) => i.value === categoryId)) categoryId = '';
	});

	const form = useForm({});
	let confirmingDelete = $state(false);

	function remove() {
		router.delete(`/transactions/${transaction.id}`, { ...toastErrors, onSuccess: onsaved });
	}

	function submit(e: SubmitEvent) {
		e.preventDefault();
		if (amount == null || amount <= 0 || !categoryId) return;
		form
			.transform(() => ({
				account_id: Number(accountId),
				category_id: categoryId === RTA ? null : Number(categoryId),
				amount: direction === 'outflow' ? -amount! : amount,
				date,
				payee,
				memo
			}))
			.patch(`/transactions/${transaction.id}`, { preserveScroll: true, onSuccess: onsaved });
	}
</script>

<form class="grid gap-4" onsubmit={submit}>
	<div class="grid gap-2">
		<Label for="edit-account">Account</Label>
		<FieldSelect id="edit-account" bind:value={accountId} items={accounts.map((a) => ({ value: String(a.id), label: a.name }))} />
	</div>
	<div class="grid gap-2">
		<Label for="edit-payee">Payee</Label>
		<Input id="edit-payee" bind:value={payee} />
	</div>
	<div class="grid gap-4 sm:grid-cols-2">
		<div class="grid gap-2">
			<Label for="edit-direction">Type</Label>
			<FieldSelect
				id="edit-direction"
				bind:value={direction}
				items={[
					{ value: 'outflow', label: 'Outflow (spend)' },
					{ value: 'inflow', label: 'Inflow (income)' }
				]}
			/>
		</div>
		<div class="grid gap-2">
			<Label for="edit-category">Category</Label>
			<CategoryPicker id="edit-category" bind:value={categoryId} {items} />
		</div>
		<div class="grid gap-2">
			<Label for="edit-amount">Amount ({transaction.currency})</Label>
			<MoneyInput id="edit-amount" bind:value={amount} required />
		</div>
		<div class="grid gap-2">
			<Label for="edit-date">Date</Label>
			<DateInput id="edit-date" bind:value={date} />
		</div>
	</div>
	<div class="grid gap-2">
		<Label for="edit-memo">Memo</Label>
		<Input id="edit-memo" bind:value={memo} />
	</div>
	<FormError errors={form.errors} />
	<Button type="submit" disabled={!amount || amount <= 0 || !categoryId || form.processing}>Save changes</Button>
	{#if confirmingDelete}
		<div role="group" aria-label="Confirm delete" class="grid gap-2 rounded-md border border-destructive/40 p-3">
			<p class="text-sm">Delete this transaction? Its account balance and category update.</p>
			<div class="flex gap-2">
				<Button type="button" variant="destructive" class="flex-1" onclick={remove}>Yes, delete</Button>
				<Button type="button" variant="outline" class="flex-1" onclick={() => (confirmingDelete = false)}>Keep it</Button>
			</div>
		</div>
	{:else}
		<Button type="button" variant="ghost" class="text-destructive" onclick={() => (confirmingDelete = true)}>Delete transaction</Button>
	{/if}
</form>
