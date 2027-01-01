<script lang="ts">
	import { formatMoney } from '#lib/money.js';
	import type { Place, Tally } from '#lib/rebalance.js';
	import type { Currency } from '#lib/types.js';
	import { cn } from '#lib/utils.js';

	let { readyToAssign, tally, currency }: { readyToAssign: Place; tally: Tally; currency: Currency } = $props();
	const left = $derived(tally.after(readyToAssign));
</script>

{#snippet total(name: string, before: number, after: number, bad: boolean)}
	<div role="status" aria-label="{name} {currency}">
		<div class="text-muted-foreground text-xs">{name}</div>
		<div class="tabular-nums">
			{#if before !== after}<span class="text-muted-foreground text-xs sm:text-sm">{formatMoney(before)} →</span>{/if}
			<span class={cn('text-base font-semibold', bad && 'text-destructive')}>{formatMoney(after)}</span>
		</div>
	</div>
{/snippet}

<div class="flex w-full justify-between gap-x-8 sm:w-auto">
	{@render total('Ready to Assign', readyToAssign.available, left, left < 0)}
	{@render total('Overspent', tally.overspentBefore, tally.overspentAfter, tally.overspentAfter > 0)}
</div>
