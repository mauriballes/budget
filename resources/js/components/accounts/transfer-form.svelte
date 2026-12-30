<script lang="ts">
	import { useForm } from '@inertiajs/svelte';
	import FormError from '#components/form-error.svelte';
	import FieldSelect from '#components/field-select.svelte';
	import MoneyInput from '#components/money-input.svelte';
	import { Button } from '#components/ui/button/index.js';
	import { Label } from '#components/ui/label/index.js';
	import { today } from '#lib/money.js';
	import { shared } from '#lib/shared.svelte.js';

	let fromId = $state('');
	let toId = $state('');
	let amount = $state<number | null>(null);

	const from = $derived(shared.accounts.find((a) => String(a.id) === fromId));
	const targets = $derived(
		shared.accounts.filter((a) => from && !a.closed && a.id !== from.id && a.currency === from.currency)
	);
	$effect(() => {
		if (toId && !targets.some((a) => String(a.id) === toId)) toId = '';
	});

	const form = useForm({});

	function submit(e: SubmitEvent) {
		e.preventDefault();
		if (!from || !toId || amount == null || amount <= 0) return;
		form
			.transform(() => ({ from_account_id: from.id, to_account_id: Number(toId), amount, date: today() }))
			.post('/transfers', { preserveScroll: true, onSuccess: () => (amount = null) });
	}
</script>

<form class="grid gap-4 sm:grid-cols-[1fr_1fr_9rem_auto] sm:items-end" onsubmit={submit}>
	<div class="grid gap-2">
		<Label for="transfer-from">From</Label>
		<FieldSelect
			id="transfer-from"
			bind:value={fromId}
			items={shared.accounts.filter((a) => !a.closed).map((a) => ({ value: String(a.id), label: `${a.name} (${a.currency})` }))}
		/>
	</div>
	<div class="grid gap-2">
		<Label for="transfer-to">To</Label>
		<FieldSelect
			id="transfer-to"
			bind:value={toId}
			placeholder={from && !targets.length ? `No other ${from.currency} account` : 'Choose'}
			items={targets.map((a) => ({ value: String(a.id), label: a.name }))}
		/>
	</div>
	<div class="grid gap-2">
		<Label for="transfer-amount">Amount</Label>
		<MoneyInput id="transfer-amount" bind:value={amount} required />
	</div>
	<FormError errors={form.errors} class="sm:col-span-full" />
	<Button type="submit" variant="outline" disabled={!from || !toId || !amount || amount <= 0}>Transfer</Button>
</form>
