<script lang="ts">
	import { CURRENCIES } from '#lib/api/types.js';
	import { formatMoney } from '#lib/money.js';
	import { budget } from '#lib/state/budget.svelte.js';
	import { cn } from '#lib/utils.js';

	// Sidebar balances, one section per currency with the total of its open
	// accounts. Closed accounts sit greyed at the bottom, outside the total.
	let { onnavigate }: { onnavigate?: () => void } = $props();

	const sections = $derived(
		CURRENCIES.map((currency) => {
			const accounts = budget.accounts.filter((a) => a.currency === currency);
			const open = accounts.filter((a) => !a.closed);
			return {
				currency,
				total: open.reduce((sum, a) => sum + a.balance, 0),
				accounts: [...open, ...accounts.filter((a) => a.closed)]
			};
		}).filter((s) => s.accounts.length > 0)
	);
</script>

<section aria-label="Account balances" class="flex flex-col gap-3">
	<h2 class="text-muted-foreground px-3 text-xs font-semibold tracking-wide uppercase">Accounts</h2>
	{#each sections as s (s.currency)}
		<div class="flex flex-col">
			<div class="flex items-baseline justify-between gap-2 px-3 pb-1 text-xs font-semibold">
				<span class="text-muted-foreground">{s.currency}</span>
				<span class={cn('tabular-nums', s.total < 0 && 'text-red-700 dark:text-red-300')}>{formatMoney(s.total)}</span>
			</div>
			{#each s.accounts as a (a.id)}
				<a
					href="/accounts/{a.id}"
					onclick={onnavigate}
					class={cn(
						'hover:bg-muted flex min-w-0 items-baseline justify-between gap-3 rounded-md px-3 py-1.5 text-sm',
						a.closed && 'text-muted-foreground'
					)}
				>
					<span class="min-w-0 truncate" title={a.name}>
						{a.name}{#if a.closed}<span class="sr-only"> (closed)</span>{/if}
					</span>
					<span class={cn('shrink-0 tabular-nums', a.balance < 0 && 'text-red-700 dark:text-red-300')}>
						{formatMoney(a.balance)}
					</span>
				</a>
			{/each}
		</div>
	{:else}
		<p class="text-muted-foreground px-3 text-sm">No accounts yet.</p>
	{/each}
</section>
