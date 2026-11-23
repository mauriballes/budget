<script lang="ts">
	import { page } from '$app/state';
	import { listTransactions, setAccountClosed } from '#lib/api/accounts.js';
	import type { Transaction } from '#lib/api/types.js';
	import ReconcileForm from '#lib/components/accounts/reconcile-form.svelte';
	import RegisterTable from '#lib/components/accounts/register-table.svelte';
	import TransactionForm from '#lib/components/accounts/transaction-form.svelte';
	import { Badge } from '#lib/components/ui/badge/index.js';
	import { Button } from '#lib/components/ui/button/index.js';
	import * as Card from '#lib/components/ui/card/index.js';
	import { formatMoney } from '#lib/money.js';
	import { attempt } from '#lib/notify.js';
	import { budget } from '#lib/state/budget.svelte.js';

	// One account's register: its transactions, plus add-transaction and reconcile.
	const id = $derived(Number(page.params.id));
	const account = $derived(budget.accounts.find((a) => a.id === id));
	let transactions = $state<Transaction[]>([]);

	async function load() {
		const txns = await attempt(() => listTransactions(id));
		if (txns) transactions = txns;
	}

	$effect(() => {
		void id;
		load();
	});

	async function saved() {
		await Promise.all([load(), attempt(() => budget.refresh())]);
	}

	// Closing only hides the account from pickers; the API refuses a non-zero balance.
	async function toggleClosed() {
		if (!account) return;
		const closed = !account.closed;
		const ok = await attempt(() => setAccountClosed(id, closed), closed ? 'Account closed' : 'Account reopened');
		if (ok) await attempt(() => budget.refresh());
	}
</script>

<svelte:head><title>{account?.name ?? 'Account'} · Budget</title></svelte:head>

{#if account}
	<div class="flex flex-col gap-6">
		<div>
			<a href="/accounts" class="text-muted-foreground text-sm hover:underline">← Accounts</a>
			<div class="mt-1 flex flex-wrap items-baseline justify-between gap-2">
				<h2 class="text-xl font-semibold">{account.name}</h2>
				<p class="text-lg tabular-nums">
					<span class="sr-only">Balance</span>{formatMoney(account.balance, account.currency)}
				</p>
			</div>
			<div class="flex flex-wrap items-center justify-between gap-2">
				<p class="text-muted-foreground text-sm">
					<span class="capitalize">{account.type}</span> · {account.currency}
					{#if account.closed}<Badge variant="secondary" class="ml-1">Closed</Badge>{/if}
				</p>
				<Button size="sm" variant="outline" onclick={toggleClosed}>
					{account.closed ? 'Reopen account' : 'Close account'}
				</Button>
			</div>
		</div>

		{#if account.closed}
			<p class="text-muted-foreground text-sm">This account is closed. Reopen it to add transactions or reconcile.</p>
		{:else}
			<Card.Root>
				<Card.Header><Card.Title>Add transaction</Card.Title></Card.Header>
				<Card.Content><TransactionForm {account} onsaved={saved} /></Card.Content>
			</Card.Root>
		{/if}

		<RegisterTable {transactions} />

		{#if !account.closed}
			<Card.Root>
				<Card.Header>
					<Card.Title>Reconcile</Card.Title>
					<Card.Description>Type what the bank or wallet really holds. The difference adjusts Ready to Assign.</Card.Description>
				</Card.Header>
				<Card.Content><ReconcileForm {account} onsaved={saved} /></Card.Content>
			</Card.Root>
		{/if}
	</div>
{:else if budget.plan}
	<p class="text-muted-foreground">Account not found.</p>
{:else}
	<p class="text-muted-foreground">Loading…</p>
{/if}
