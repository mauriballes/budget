<script lang="ts">
	import { transfer } from '#lib/api/accounts.js';
	import FieldSelect from '#lib/components/field-select.svelte';
	import MoneyInput from '#lib/components/money-input.svelte';
	import { Button } from '#lib/components/ui/button/index.js';
	import { Label } from '#lib/components/ui/label/index.js';
	import { formatMoney, today } from '#lib/money.js';
	import { attempt } from '#lib/notify.js';
	import { budget } from '#lib/state/budget.svelte.js';

	// Same-currency only: the "To" list holds accounts in the "From" account's currency.
	let fromId = $state('');
	let toId = $state('');
	let amount = $state<number | null>(null);

	const from = $derived(budget.accounts.find((a) => String(a.id) === fromId));
	const targets = $derived(
		budget.accounts.filter((a) => from && !a.closed && a.id !== from.id && a.currency === from.currency)
	);
	$effect(() => {
		if (toId && !targets.some((a) => String(a.id) === toId)) toId = '';
	});

	async function submit(e: SubmitEvent) {
		e.preventDefault();
		if (!from || !toId || amount == null || amount <= 0) return;
		const ok = await attempt(
			() => transfer({ from_account_id: from.id, to_account_id: Number(toId), amount: amount!, date: today() }),
			`Transferred ${formatMoney(amount, from.currency)}`
		);
		if (ok === undefined) return;
		amount = null;
		await attempt(() => budget.refresh());
	}
</script>

<form class="grid gap-4 sm:grid-cols-[1fr_1fr_9rem_auto] sm:items-end" onsubmit={submit}>
	<div class="grid gap-2">
		<Label for="transfer-from">From</Label>
		<FieldSelect
			id="transfer-from"
			bind:value={fromId}
			items={budget.accounts.filter((a) => !a.closed).map((a) => ({ value: String(a.id), label: `${a.name} (${a.currency})` }))}
		/>
	</div>
	<div class="grid gap-2">
		<Label for="transfer-to">To</Label>
		<FieldSelect
			id="transfer-to"
			bind:value={toId}
			placeholder={from && !targets.length ? `No other ${from.currency} account` : 'Choose…'}
			items={targets.map((a) => ({ value: String(a.id), label: a.name }))}
		/>
	</div>
	<div class="grid gap-2">
		<Label for="transfer-amount">Amount</Label>
		<MoneyInput id="transfer-amount" bind:value={amount} required />
	</div>
	<Button type="submit" disabled={!from || !toId || !amount || amount <= 0}>Transfer</Button>
</form>
