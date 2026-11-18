<script lang="ts">
	import AddAccountForm from '#lib/components/accounts/add-account-form.svelte';
	import TransferForm from '#lib/components/accounts/transfer-form.svelte';
	import * as Card from '#lib/components/ui/card/index.js';
	import * as Table from '#lib/components/ui/table/index.js';
	import { formatMoney } from '#lib/money.js';
	import { budget } from '#lib/state/budget.svelte.js';
</script>

<svelte:head><title>Accounts · Budget</title></svelte:head>

<div class="flex flex-col gap-6">
	<h2 class="text-xl font-semibold">Accounts</h2>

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
		<p class="text-muted-foreground">No accounts yet. Add one below.</p>
	{/if}

	<Card.Root>
		<Card.Header><Card.Title>Add account</Card.Title></Card.Header>
		<Card.Content><AddAccountForm /></Card.Content>
	</Card.Root>

	<Card.Root>
		<Card.Header>
			<Card.Title>Transfer</Card.Title>
			<Card.Description>Between accounts of the same currency. Ready to Assign does not change.</Card.Description>
		</Card.Header>
		<Card.Content><TransferForm /></Card.Content>
	</Card.Root>
</div>
