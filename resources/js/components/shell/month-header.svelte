<script lang="ts">
	import { router } from '@inertiajs/svelte';
	import ChevronLeft from '@lucide/svelte/icons/chevron-left';
	import ChevronRight from '@lucide/svelte/icons/chevron-right';
	import type { Snippet } from 'svelte';
	import { Badge } from '#components/ui/badge/index.js';
	import { Button } from '#components/ui/button/index.js';
	import { formatMoney, monthLabel, shiftMonth } from '#lib/money.js';
	import { shared } from '#lib/shared.svelte.js';
	import { CURRENCIES } from '#lib/types.js';
	import { cn } from '#lib/utils.js';

	let { menu }: { menu?: Snippet } = $props();

	const yearPlan = $derived(shared.path === '/year-plan');
	const ownTotals = $derived(yearPlan || shared.path === '/rebalance');
	const move = (delta: number) =>
		router.get(shared.path, { month: shiftMonth(shared.month, delta) }, { preserveState: true, preserveScroll: true });
</script>

<header class="bg-background flex flex-wrap items-center gap-3 border-b px-4 py-3">
	{@render menu?.()}
	{#if yearPlan}
		<h1 class="flex h-9 items-center font-semibold">Year plan</h1>
	{:else}
		<div class="flex items-center gap-1">
			<Button variant="ghost" size="icon" aria-label="Previous month" onclick={() => move(-1)}>
				<ChevronLeft />
			</Button>
			<div class="min-w-36 text-center">
				<h1 class="font-semibold">{monthLabel(shared.month)}</h1>
				{#if shared.budgets.length > 1}
					<p class="text-muted-foreground max-w-36 truncate text-xs md:hidden">{shared.budget?.name}</p>
				{/if}
			</div>
			<Button variant="ghost" size="icon" aria-label="Next month" onclick={() => move(1)}>
				<ChevronRight />
			</Button>
		</div>
	{/if}
	<div class="ml-auto flex gap-2">
		{#if !shared.canEdit}<Badge variant="outline" class="self-center">View only</Badge>{/if}
		{#each ownTotals ? [] : CURRENCIES as cur (cur)}
			{@const amount = shared.readyToAssign(cur)}
			<div
				role="status"
				aria-label="Ready to Assign {cur}"
				class={cn(
					'rounded-md px-3 py-1.5 text-right',
					amount > 0 && 'bg-forest text-white',
					amount === 0 && 'bg-muted',
					amount < 0 && 'bg-destructive text-white'
				)}
			>
				<div class="text-xs opacity-80">Ready to Assign</div>
				<div class="font-semibold tabular-nums">{formatMoney(amount, cur)}</div>
			</div>
		{/each}
	</div>
</header>
