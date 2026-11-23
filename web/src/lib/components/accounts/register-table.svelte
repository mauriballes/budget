<script lang="ts">
	import type { Transaction } from '#lib/api/types.js';
	import * as Table from '#lib/components/ui/table/index.js';
	import { formatMoney } from '#lib/money.js';
	import { budget } from '#lib/state/budget.svelte.js';
	import { cn } from '#lib/utils.js';

	let { transactions }: { transactions: Transaction[] } = $props();

	// Newest first: latest date on top, and within a day the latest entered.
	const rows = $derived(
		[...transactions].sort((a, b) => (a.date === b.date ? b.id - a.id : a.date < b.date ? 1 : -1))
	);

	function categoryLabel(t: Transaction) {
		if (t.kind === 'transfer') return 'Transfer';
		if (t.category_id == null) return t.kind === 'adjustment' ? 'Reconciliation' : 'Ready to Assign';
		return budget.categories.find((c) => c.id === t.category_id)?.name ?? '—';
	}
</script>

<div class="overflow-x-auto rounded-md border">
	<Table.Root>
		<Table.Header>
			<Table.Row>
				<Table.Head>Date</Table.Head>
				<Table.Head>Payee</Table.Head>
				<Table.Head>Category</Table.Head>
				<Table.Head class="text-right">Amount</Table.Head>
			</Table.Row>
		</Table.Header>
		<Table.Body>
			{#each rows as t (t.id)}
				<Table.Row>
					<Table.Cell class="whitespace-nowrap tabular-nums">{t.date}</Table.Cell>
					<Table.Cell>{t.payee || t.memo || ''}</Table.Cell>
					<Table.Cell>{categoryLabel(t)}</Table.Cell>
					<Table.Cell class={cn('text-right tabular-nums', t.amount < 0 ? '' : 'text-emerald-700')}>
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
