<script lang="ts">
	import type { Category, Transaction } from '#lib/types.js';
	import EditTransactionForm from '#components/accounts/edit-transaction-form.svelte';
	import * as Dialog from '#components/ui/dialog/index.js';
	import * as Table from '#components/ui/table/index.js';
	import { formatMoney, fullDayLabel } from '#lib/money.js';
	import { cn } from '#lib/utils.js';
	import PencilLine from '@lucide/svelte/icons/pencil-line';

	let {
		transactions,
		categories,
		editable = false
	}: { transactions: Transaction[]; categories: Category[]; editable?: boolean } = $props();

	const rows = $derived(
		[...transactions].sort((a, b) => (a.date === b.date ? b.id - a.id : a.date < b.date ? 1 : -1))
	);

	let editing = $state<Transaction | null>(null);

	function categoryLabel(t: Transaction) {
		if (t.kind === 'transfer') return 'Transfer';
		if (t.category_id == null) return t.kind === 'adjustment' ? 'Reconciliation' : 'Ready to Assign';
		return categories.find((c) => c.id === t.category_id)?.name ?? 'Unknown category';
	}

	const canEdit = (t: Transaction) => editable && (t.kind === 'inflow' || t.kind === 'outflow');
</script>

<div class="bg-card overflow-x-auto rounded-md border">
	<Table.Root>
		<Table.Header>
			<Table.Row class="hover:bg-transparent">
				<Table.Head>Date</Table.Head>
				<Table.Head>Payee</Table.Head>
				<Table.Head class="hidden sm:table-cell">Category</Table.Head>
				<Table.Head class="text-right">Amount</Table.Head>
			</Table.Row>
		</Table.Header>
		<Table.Body>
			{#each rows as t (t.id)}
				<Table.Row
					class={canEdit(t) ? 'cursor-pointer' : 'hover:bg-transparent'}
					onclick={canEdit(t) ? () => (editing = t) : undefined}
				>
					<Table.Cell class="tabular-nums">{fullDayLabel(t.date)}</Table.Cell>
					<Table.Cell class="whitespace-normal">
						{#if canEdit(t)}
							<button
								type="button"
								class="inline-flex cursor-pointer items-center gap-1.5 text-left"
								aria-label="Edit {t.payee || t.memo || 'transaction'} on {fullDayLabel(t.date)}"
							>
								{t.payee || t.memo || 'No payee'}
								<PencilLine class="text-muted-foreground size-3.5 shrink-0" aria-hidden="true" />
							</button>
						{:else}
							{t.payee || t.memo || ''}
						{/if}
						<div class="text-muted-foreground text-xs sm:hidden">{categoryLabel(t)}</div>
					</Table.Cell>
					<Table.Cell class="hidden sm:table-cell">{categoryLabel(t)}</Table.Cell>
					<Table.Cell class={cn('text-right tabular-nums', t.kind === 'transfer' ? 'text-info' : t.amount >= 0 && 'text-income')}>
						{formatMoney(t.amount, t.currency)}
					</Table.Cell>
				</Table.Row>
			{:else}
				<Table.Row>
					<Table.Cell colspan={4} class="text-muted-foreground">No transactions yet.</Table.Cell>
				</Table.Row>
			{/each}
		</Table.Body>
	</Table.Root>
</div>

<Dialog.Root open={editing !== null} onOpenChange={(open) => !open && (editing = null)}>
	<Dialog.Content>
		<Dialog.Header>
			<Dialog.Title>Edit transaction</Dialog.Title>
		</Dialog.Header>
		{#if editing}
			<EditTransactionForm transaction={editing} allCategories={categories} onsaved={() => (editing = null)} />
		{/if}
	</Dialog.Content>
</Dialog.Root>
