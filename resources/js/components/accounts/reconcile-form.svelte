<script lang="ts">
	import { useForm } from '@inertiajs/svelte';
	import FormError from '#components/form-error.svelte';
	import type { Account } from '#lib/types.js';
	import MoneyInput from '#components/money-input.svelte';
	import { Button } from '#components/ui/button/index.js';
	import { Label } from '#components/ui/label/index.js';
	import { today } from '#lib/money.js';

	let { account }: { account: Account } = $props();
	let balance = $state<number | null>(null);

	const form = useForm({});

	function submit(e: SubmitEvent) {
		e.preventDefault();
		if (balance == null) return;
		form
			.transform(() => ({ balance, date: today() }))
			.post(`/accounts/${account.id}/reconcile`, { preserveScroll: true, onSuccess: () => (balance = null) });
	}
</script>

<form class="flex flex-wrap items-end gap-4" onsubmit={submit}>
	<div class="grid gap-2">
		<Label for="reconcile-balance">Actual balance ({account.currency})</Label>
		<MoneyInput id="reconcile-balance" bind:value={balance} required />
	</div>
	<FormError errors={form.errors} class="sm:col-span-full" />
	<Button type="submit" variant="outline" disabled={balance == null}>Set balance</Button>
</form>
