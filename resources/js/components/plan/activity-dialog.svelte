<script lang="ts">
	import { inertia } from '@inertiajs/svelte';
	import * as Dialog from '#components/ui/dialog/index.js';
	import { formatMoney, fullDayLabel, monthLabel } from '#lib/money.js';
	import { shared } from '#lib/shared.svelte.js';
	import type { Category, Transaction } from '#lib/types.js';
	import { cn } from '#lib/utils.js';

	let {
		open = $bindable(),
		category,
		transactions
	}: { open: boolean; category: Category; transactions?: Transaction[] } = $props();

	const accountName = (id: number) => shared.accounts.find((a) => a.id === id)?.name ?? 'Account';
</script>

<Dialog.Root bind:open>
	<Dialog.Content>
		<Dialog.Header>
			<Dialog.Title>{category.name} activity</Dialog.Title>
			<Dialog.Description>
				{monthLabel(shared.month)} · {formatMoney(category.activity, category.currency)}
			</Dialog.Description>
		</Dialog.Header>
		{#if !transactions}
			<div role="status" aria-label="Loading transactions" class="animate-pulse divide-y">
				{#each { length: 3 }}
					<div class="flex justify-between py-2.5">
						<div class="grid gap-2 py-1">
							<div class="bg-muted h-3 w-36 rounded"></div>
							<div class="bg-muted h-2.5 w-28 rounded"></div>
						</div>
						<div class="bg-muted my-1 h-3 w-16 rounded"></div>
					</div>
				{/each}
			</div>
		{:else if transactions.length === 0}
			<p class="text-muted-foreground">No transactions this month.</p>
		{:else}
			<ul class="-mx-2 max-h-[60dvh] divide-y overflow-y-auto px-2" aria-label="Transactions">
				{#each transactions as t (t.id)}
					<li class="flex items-start justify-between gap-4 py-2.5">
						<div class="min-w-0">
							<p class="font-medium break-words">{t.payee || t.memo || 'No payee'}</p>
							<p class="text-muted-foreground text-xs tabular-nums">
								{fullDayLabel(t.date)} ·
								<a href="/accounts/{t.account_id}" use:inertia class="underline underline-offset-2">{accountName(t.account_id)}</a>
							</p>
							{#if t.payee && t.memo}
								<p class="text-muted-foreground text-xs break-words">{t.memo}</p>
							{/if}
						</div>
						<span class={cn('shrink-0 tabular-nums', t.amount > 0 && 'text-income')}>{formatMoney(t.amount)}</span>
					</li>
				{/each}
			</ul>
		{/if}
	</Dialog.Content>
</Dialog.Root>
