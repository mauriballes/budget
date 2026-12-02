<script lang="ts">
	import { inertia } from '@inertiajs/svelte';
	import { untrack } from 'svelte';
	import AddAccountForm from '#components/accounts/add-account-form.svelte';
	import TransferForm from '#components/accounts/transfer-form.svelte';
	import { Button } from '#components/ui/button/index.js';
	import * as Card from '#components/ui/card/index.js';
	import * as Table from '#components/ui/table/index.js';
	import { formatMoney } from '#lib/money.js';
	import { shared } from '#lib/shared.svelte.js';

	const accounts = $derived(shared.accounts);
	const open = $derived(accounts.filter((a) => !a.closed));
	const canTransfer = $derived(open.some((a, i) => open.some((b, j) => j !== i && b.currency === a.currency)));

	let adding = $state(untrack(() => shared.accounts.length === 0));
</script>

<svelte:head><title>Accounts · Budget</title></svelte:head>

<div class="flex flex-col gap-6">
	<div class="flex items-center justify-between gap-2">
		<h2 class="text-xl font-semibold">Accounts</h2>
		{#if accounts.length}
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

	{#if accounts.length}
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
					{#each accounts as a (a.id)}
						<Table.Row>
							<Table.Cell><a class="font-medium hover:underline" href="/accounts/{a.id}" use:inertia>{a.name}</a></Table.Cell>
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
	{:else if accounts.length}
		<p class="text-muted-foreground text-sm">Transfers appear once you have two accounts in the same currency.</p>
	{/if}
</div>
