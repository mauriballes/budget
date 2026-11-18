<script lang="ts">
	import ChevronLeft from '@lucide/svelte/icons/chevron-left';
	import ChevronRight from '@lucide/svelte/icons/chevron-right';
	import type { Snippet } from 'svelte';
	import type { Currency } from '#lib/api/types.js';
	import { Button } from '#lib/components/ui/button/index.js';
	import { formatMoney, monthLabel, shiftMonth } from '#lib/money.js';
	import { attempt } from '#lib/notify.js';
	import { budget } from '#lib/state/budget.svelte.js';
	import { cn } from '#lib/utils.js';

	// Month switcher plus one Ready to Assign card per currency (they never mix).
	let { menu }: { menu?: Snippet } = $props();

	const currencies: Currency[] = ['BOB', 'USD'];
	const move = (delta: number) => attempt(() => budget.setMonth(shiftMonth(budget.month, delta)));
</script>

<header class="bg-background flex flex-wrap items-center gap-3 border-b px-4 py-3">
	{@render menu?.()}
	<div class="flex items-center gap-1">
		<Button variant="ghost" size="icon" aria-label="Previous month" onclick={() => move(-1)}>
			<ChevronLeft />
		</Button>
		<h1 class="min-w-36 text-center font-semibold">{monthLabel(budget.month)}</h1>
		<Button variant="ghost" size="icon" aria-label="Next month" onclick={() => move(1)}>
			<ChevronRight />
		</Button>
	</div>
	<div class="ml-auto flex gap-2">
		{#each currencies as cur (cur)}
			{@const amount = budget.readyToAssign(cur)}
			<div
				role="status"
				aria-label="Ready to Assign {cur}"
				class={cn(
					'rounded-md px-3 py-1.5 text-right',
					amount > 0 && 'bg-emerald-600 text-white',
					amount === 0 && 'bg-muted',
					amount < 0 && 'bg-red-600 text-white'
				)}
			>
				<div class="text-xs opacity-80">Ready to Assign · {cur}</div>
				<div class="font-semibold tabular-nums">{formatMoney(amount, cur)}</div>
			</div>
		{/each}
	</div>
</header>
