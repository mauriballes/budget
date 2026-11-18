<script lang="ts">
	import { createAccount } from '#lib/api/accounts.js';
	import { ACCOUNT_TYPES, CURRENCIES, type AccountType, type Currency } from '#lib/api/types.js';
	import FieldSelect from '#lib/components/field-select.svelte';
	import MoneyInput from '#lib/components/money-input.svelte';
	import { Button } from '#lib/components/ui/button/index.js';
	import { Input } from '#lib/components/ui/input/index.js';
	import { Label } from '#lib/components/ui/label/index.js';
	import { today } from '#lib/money.js';
	import { attempt } from '#lib/notify.js';
	import { budget } from '#lib/state/budget.svelte.js';

	// The starting balance lands in that currency's Ready to Assign.
	let name = $state('');
	let type = $state('checking');
	let currency = $state('BOB');
	let starting = $state<number | null>(null);

	async function submit(e: SubmitEvent) {
		e.preventDefault();
		const ok = await attempt(
			() => createAccount({ name, type: type as AccountType, currency: currency as Currency, starting_balance: starting ?? 0, date: today() }),
			`Added ${name}`
		);
		if (ok === undefined) return;
		name = '';
		starting = null;
		await attempt(() => budget.refresh());
	}
</script>

<form class="grid gap-4 sm:grid-cols-[1fr_9rem_7rem_9rem_auto] sm:items-end" onsubmit={submit}>
	<div class="grid gap-2">
		<Label for="account-name">Name</Label>
		<Input id="account-name" bind:value={name} required />
	</div>
	<div class="grid gap-2">
		<Label for="account-type">Type</Label>
		<FieldSelect
			id="account-type"
			bind:value={type}
			items={ACCOUNT_TYPES.map((t) => ({ value: t, label: t }))}
		/>
	</div>
	<div class="grid gap-2">
		<Label for="account-currency">Currency</Label>
		<FieldSelect id="account-currency" bind:value={currency} items={CURRENCIES.map((c) => ({ value: c, label: c }))} />
	</div>
	<div class="grid gap-2">
		<Label for="account-starting">Starting balance</Label>
		<MoneyInput id="account-starting" bind:value={starting} />
	</div>
	<Button type="submit">Add account</Button>
</form>
