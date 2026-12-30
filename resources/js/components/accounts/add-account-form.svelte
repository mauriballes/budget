<script lang="ts">
	import { useForm } from '@inertiajs/svelte';
	import FormError from '#components/form-error.svelte';
	import { ACCOUNT_TYPES, CURRENCIES } from '#lib/types.js';
	import FieldSelect from '#components/field-select.svelte';
	import MoneyInput from '#components/money-input.svelte';
	import { Button } from '#components/ui/button/index.js';
	import { Input } from '#components/ui/input/index.js';
	import { Label } from '#components/ui/label/index.js';
	import { today } from '#lib/money.js';

	let name = $state('');
	let type = $state('checking');
	let currency = $state('BOB');
	let starting = $state<number | null>(null);

	const form = useForm({});

	function submit(e: SubmitEvent) {
		e.preventDefault();
		form
			.transform(() => ({ name, type, currency, starting_balance: starting ?? 0, date: today() }))
			.post('/accounts', {
				preserveScroll: true,
				onSuccess: () => {
					name = '';
					starting = null;
				}
			});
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
			items={ACCOUNT_TYPES.map((t) => ({ value: t, label: t[0].toUpperCase() + t.slice(1) }))}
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
	<FormError errors={form.errors} class="sm:col-span-full" />
	<Button type="submit">Add account</Button>
</form>
