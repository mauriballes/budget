<script lang="ts">
	import { reconcile } from '#lib/api/accounts.js';
	import type { Account } from '#lib/api/types.js';
	import MoneyInput from '#lib/components/money-input.svelte';
	import { Button } from '#lib/components/ui/button/index.js';
	import { Label } from '#lib/components/ui/label/index.js';
	import { formatMoney, today } from '#lib/money.js';
	import { attempt } from '#lib/notify.js';

	// "This account is actually X": the difference posts as an adjustment to
	// Ready to Assign, never to a category.
	let { account, onsaved }: { account: Account; onsaved: () => void } = $props();
	let balance = $state<number | null>(null);

	async function submit(e: SubmitEvent) {
		e.preventDefault();
		if (balance == null) return;
		const ok = await attempt(
			() => reconcile(account.id, balance!, today()),
			`Balance set to ${formatMoney(balance, account.currency)}`
		);
		if (ok === undefined) return;
		balance = null;
		onsaved();
	}
</script>

<form class="flex flex-wrap items-end gap-4" onsubmit={submit}>
	<div class="grid gap-2">
		<Label for="reconcile-balance">Actual balance ({account.currency})</Label>
		<MoneyInput id="reconcile-balance" bind:value={balance} required />
	</div>
	<Button type="submit" variant="outline" disabled={balance == null}>Set balance</Button>
</form>
