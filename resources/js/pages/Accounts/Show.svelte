<script lang="ts">
	import { inertia, router } from '@inertiajs/svelte';
	import ChevronLeft from '@lucide/svelte/icons/chevron-left';
	import ReconcileForm from '#components/accounts/reconcile-form.svelte';
	import RegisterTable from '#components/accounts/register-table.svelte';
	import TransactionForm from '#components/accounts/transaction-form.svelte';
	import { Badge } from '#components/ui/badge/index.js';
	import { Button } from '#components/ui/button/index.js';
	import * as Card from '#components/ui/card/index.js';
	import { formatMoney } from '#lib/money.js';
	import { toastErrors } from '#lib/notify.js';
	import { shared } from '#lib/shared.svelte.js';
	import type { Account, Category, Transaction } from '#lib/types.js';

	let { account, transactions, categories }: { account: Account; transactions: Transaction[]; categories: Category[] } = $props();

	function toggleClosed() {
		router.patch(`/accounts/${account.id}`, { closed: !account.closed }, toastErrors);
	}
</script>

<svelte:head><title>{account.name} · Budget</title></svelte:head>

<div class="flex flex-col gap-6">
	<div>
		<a href="/accounts" use:inertia class="text-muted-foreground inline-flex items-center gap-1 text-sm hover:underline">
			<ChevronLeft class="size-4" aria-hidden="true" />Accounts
		</a>
		<div class="mt-1 flex flex-wrap items-baseline justify-between gap-2">
			<h2 class="text-xl font-semibold">{account.name}</h2>
			<p class="text-lg tabular-nums">
				<span class="sr-only">Balance</span>{formatMoney(account.balance, account.currency)}
			</p>
		</div>
		<div class="flex flex-wrap items-center justify-between gap-2">
			<p class="text-muted-foreground text-sm">
				<span class="capitalize">{account.type}</span> · {account.currency}
				{#if account.closed}<Badge variant="outline" class="ml-1">Closed</Badge>{/if}
			</p>
			{#if shared.canEdit}
				<Button size="sm" variant="outline" onclick={toggleClosed}>
					{account.closed ? 'Reopen account' : 'Close account'}
				</Button>
			{/if}
		</div>
	</div>

	{#if account.closed}
		<p class="text-muted-foreground text-sm">This account is closed.{shared.canEdit ? ' Reopen it to add transactions or reconcile.' : ''}</p>
	{:else if shared.canEdit}
		<Card.Root>
			<Card.Header><Card.Title>Add transaction</Card.Title></Card.Header>
			<Card.Content>
				{#key account.id}<TransactionForm {account} allCategories={categories} />{/key}
			</Card.Content>
		</Card.Root>
	{/if}

	<RegisterTable {transactions} {categories} editable={shared.canEdit && !account.closed} />

	{#if shared.canEdit && !account.closed}
		<Card.Root>
			<Card.Header>
				<Card.Title>Reconcile</Card.Title>
				<Card.Description>Enter the balance your bank or wallet shows. The difference adjusts Ready to Assign.</Card.Description>
			</Card.Header>
			<Card.Content><ReconcileForm {account} /></Card.Content>
		</Card.Root>
	{/if}
</div>
