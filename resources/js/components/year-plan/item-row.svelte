<script lang="ts">
	import { formatMoney } from '#lib/money.js';
	import { shared } from '#lib/shared.svelte.js';
	import type { YearItem } from '#lib/types.js';
	import { itemMonths } from '#lib/year-plan.js';

	let { item, onedit }: { item: YearItem; onedit: (item: YearItem) => void } = $props();
</script>

{#snippet content()}
	<span class="min-w-0">
		<span class="block font-medium break-words">{item.name}</span>
		<span class="text-muted-foreground block text-xs">{itemMonths(item)}</span>
	</span>
	<span class="shrink-0 text-right tabular-nums">
		{formatMoney(item.amount)}
		<span class="text-muted-foreground block text-xs">{item.kind === 'total' ? 'in total' : 'a month'}</span>
	</span>
{/snippet}

<li class="border-t text-sm">
	{#if shared.canEdit}
		<button
			type="button"
			class="hover:bg-muted focus-visible:ring-ring/50 flex w-full items-center justify-between gap-3 px-3 py-2 text-left outline-none focus-visible:ring-3 focus-visible:ring-inset"
			onclick={() => onedit(item)}
		>
			{@render content()}
		</button>
	{:else}
		<div class="flex items-center justify-between gap-3 px-3 py-2">{@render content()}</div>
	{/if}
</li>
