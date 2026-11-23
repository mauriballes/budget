<script lang="ts">
	import AddAccountForm from '#lib/components/accounts/add-account-form.svelte';
	import TransferForm from '#lib/components/accounts/transfer-form.svelte';
	import { Button } from '#lib/components/ui/button/index.js';
	import * as Card from '#lib/components/ui/card/index.js';
	import * as Table from '#lib/components/ui/table/index.js';
	import { formatMoney } from '#lib/money.js';
	import { budget } from '#lib/state/budget.svelte.js';

	// A transfer needs two open accounts in the same currency.
	const open = $derived(budget.accounts.filter((a) => !a.closed));
	const canTransfer = $derived(open.some((a, i) => open.some((b, j) => j !== i && b.currency === a.currency)));

	// Adding an account is rare: the form starts open only when there are none yet.
	let adding = $state(false);
	let decided = false;
	$effect(() => {
		if (!decided && budget.plan) {
			decided = true;
			adding = budget.accounts.length === 0;
		}
	});
</script>

<svelte:head><title>Accounts · Budget</title></svelte:head>

<div class="flex flex-col gap-6">
	<div class="flex items-center justify-between gap-2">
		<h2 class="text-xl font-semibold">Accounts</h2>
		{#if budget.accounts.length}
			<Button variant="outline" size="sm" aria-expanded={adding} onclick={() => (adding = !adding)}>
				{adding ? 'Close' : 'New account'}
			</Button>
		{/if}
	</div>

	{#if adding}
		<Card.Root>
			<Card.Header><Card.Title>Add account</Card.Title></Card.Header>
			<Card.Content><AddAccountForm /></Card.Content>
		</Card.Root>
	{/if}

	{#if budget.accounts.length}
		<div class="overflow-x-auto rounded-md border">
			<Table.Root>
				<Table.Header>
					<Table.Row>
						<Table.Head>Name</Table.Head>
						<Table.Head>Type</Table.Head>
						<Table.Head>Currency</Table.Head>
						<Table.Head class="text-right">Balance</Table.Head>
					</Table.Row>
				</Table.Header>
				<Table.Body>
					{#each budget.accounts as a (a.id)}
						<Table.Row>
							<Table.Cell><a class="font-medium hover:underline" href="/accounts/{a.id}">{a.name}</a></Table.Cell>
							<Table.Cell class="capitalize">{a.type}</Table.Cell>
							<Table.Cell>{a.currency}</Table.Cell>
							<Table.Cell class="text-right tabular-nums">{formatMoney(a.balance, a.currency)}</Table.Cell>
						</Table.Row>
					{/each}
				</Table.Body>
			</Table.Root>
		</div>
	{:else}
		<p class="text-muted-foreground">No accounts yet. Add one above.</p>
	{/if}

	{#if canTransfer}
		<Card.Root>
			<Card.Header>
				<Card.Title>Transfer</Card.Title>
				<Card.Description>Between accounts of the same currency. Ready to Assign does not change.</Card.Description>
			</Card.Header>
			<Card.Content><TransferForm /></Card.Content>
		</Card.Root>
	{:else if budget.accounts.length}
		<p class="text-muted-foreground text-sm">Transfers appear once you have two accounts in the same currency.</p>
	{/if}
</div>
