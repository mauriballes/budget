<script lang="ts">
	import { createTransaction } from '#lib/api/accounts.js';
	import type { Account } from '#lib/api/types.js';
	import DateInput from '#lib/components/date-input.svelte';
	import FieldSelect from '#lib/components/field-select.svelte';
	import MoneyInput from '#lib/components/money-input.svelte';
	import { Button } from '#lib/components/ui/button/index.js';
	import { Input } from '#lib/components/ui/input/index.js';
	import { Label } from '#lib/components/ui/label/index.js';
	import { today } from '#lib/money.js';
	import { attempt } from '#lib/notify.js';
	import { budget } from '#lib/state/budget.svelte.js';

	// A typed transaction on one account. Outflows need a category; inflows go
	// to Ready to Assign unless a category is picked.
	let { account, onsaved }: { account: Account; onsaved: () => void } = $props();

	const RTA = 'rta';
	let direction = $state('outflow');
	let categoryId = $state('');
	let amount = $state<number | null>(null);
	let date = $state(today());
	let payee = $state('');

	const categories = $derived(budget.categories.filter((c) => c.currency === account.currency && !c.hidden));
	const items = $derived([
		...(direction === 'inflow' ? [{ value: RTA, label: `Ready to Assign (${account.currency})` }] : []),
		...categories.map((c) => ({ value: String(c.id), label: c.name }))
	]);
	$effect(() => {
		if (categoryId && !items.some((i) => i.value === categoryId)) categoryId = '';
	});

	async function submit(e: SubmitEvent) {
		e.preventDefault();
		if (amount == null || amount <= 0 || !categoryId) return;
		const ok = await attempt(
			() =>
				createTransaction({
					account_id: account.id,
					category_id: categoryId === RTA ? null : Number(categoryId),
					amount: direction === 'outflow' ? -amount! : amount!,
					date,
					payee
				}),
			'Transaction saved'
		);
		if (ok === undefined) return;
		amount = null;
		payee = '';
		onsaved();
	}
</script>

<form class="grid gap-4 sm:grid-cols-3 sm:items-end" onsubmit={submit}>
	<div class="grid gap-2">
		<Label for="txn-direction">Type</Label>
		<FieldSelect
			id="txn-direction"
			bind:value={direction}
			items={[
				{ value: 'outflow', label: 'Outflow (spend)' },
				{ value: 'inflow', label: 'Inflow (income)' }
			]}
		/>
	</div>
	<div class="grid gap-2">
		<Label for="txn-category">Category</Label>
		<FieldSelect id="txn-category" bind:value={categoryId} {items} />
	</div>
	<div class="grid gap-2">
		<Label for="txn-amount">Amount ({account.currency})</Label>
		<MoneyInput id="txn-amount" bind:value={amount} required />
	</div>
	<div class="grid gap-2">
		<Label for="txn-date">Date</Label>
		<DateInput id="txn-date" bind:value={date} />
	</div>
	<div class="grid gap-2">
		<Label for="txn-payee">Payee</Label>
		<Input id="txn-payee" bind:value={payee} />
	</div>
	<Button type="submit" disabled={!amount || amount <= 0 || !categoryId}>Save transaction</Button>
</form>
