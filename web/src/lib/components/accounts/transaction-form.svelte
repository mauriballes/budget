<script lang="ts">
	import { createTransaction } from '#lib/api/accounts.js';
	import { suggestCategory } from '#lib/api/suggest.js';
	import type { Account } from '#lib/api/types.js';
	import DateInput from '#lib/components/date-input.svelte';
	import FieldSelect from '#lib/components/field-select.svelte';
	import MoneyInput from '#lib/components/money-input.svelte';
	import { Button } from '#lib/components/ui/button/index.js';
	import { Input } from '#lib/components/ui/input/index.js';
	import { Label } from '#lib/components/ui/label/index.js';
	import { today } from '#lib/money.js';
	import { attempt } from '#lib/notify.js';
	import { toast } from 'svelte-sonner';
	import { budget } from '#lib/state/budget.svelte.js';
	import Sparkles from '@lucide/svelte/icons/sparkles';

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

	// Jev only fills in the category from the payee; nothing saves until Save.
	// A late answer is dropped if the payee or category changed meanwhile, or a save happened.
	let suggesting = $state(false);
	let request = 0;
	async function suggest() {
		const mine = ++request;
		const asked = { payee, categoryId };
		suggesting = true;
		const res = await attempt(() => suggestCategory(asked.payee, account.currency));
		if (mine !== request) return;
		suggesting = false;
		if (!res || payee !== asked.payee || categoryId !== asked.categoryId) return;
		const id = res.category_id == null ? '' : String(res.category_id);
		if (id && items.some((i) => i.value === id)) categoryId = id;
		else toast('No suggestion for this payee');
	}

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
		request++;
		suggesting = false;
		onsaved();
	}
</script>

<form class="grid gap-4 sm:grid-cols-3 sm:items-end" onsubmit={submit}>
	<div class="grid gap-2">
		<Label for="txn-payee">Payee</Label>
		<Input id="txn-payee" bind:value={payee} />
	</div>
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
		<div class="flex gap-2">
			<div class="min-w-0 flex-1"><FieldSelect id="txn-category" bind:value={categoryId} {items} /></div>
			<Button
				type="button"
				variant="outline"
				aria-label="Suggest category"
				title="Suggest a category from the payee"
				disabled={!payee.trim() || suggesting}
				onclick={suggest}
			>
				<Sparkles class="size-4" aria-hidden="true" />
				<span class="hidden sm:inline">Suggest</span>
			</Button>
		</div>
	</div>
	<div class="grid gap-2">
		<Label for="txn-amount">Amount ({account.currency})</Label>
		<MoneyInput id="txn-amount" bind:value={amount} required />
	</div>
	<div class="grid gap-2">
		<Label for="txn-date">Date</Label>
		<DateInput id="txn-date" bind:value={date} />
	</div>
	<Button type="submit" disabled={!amount || amount <= 0 || !categoryId}>Save transaction</Button>
</form>
