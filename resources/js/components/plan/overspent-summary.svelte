<script lang="ts">
	import { formatMoney } from '#lib/money.js';
	import { CURRENCIES, type Group } from '#lib/types.js';

	let { groups }: { groups: Group[] } = $props();

	const overspent = $derived(groups.flatMap((g) => g.categories).filter((c) => c.available < 0));
	const totals = $derived(
		CURRENCIES.map((currency) => {
			const categories = overspent.filter((c) => c.currency === currency);
			return { currency, count: categories.length, amount: categories.reduce((sum, c) => sum + c.available, 0) };
		}).filter((t) => t.count > 0)
	);
</script>

{#if totals.length}
	<div class="mb-3 flex flex-wrap gap-2">
		{#each totals as t (t.currency)}
			<div
				role="status"
				aria-label="Overspent {t.currency}"
				class="bg-destructive/10 text-destructive rounded-md px-3 py-1.5"
			>
				<div class="text-xs">
					Overspent · {t.count} {t.count === 1 ? 'category' : 'categories'}
				</div>
				<div class="font-semibold tabular-nums">{formatMoney(t.amount, t.currency)}</div>
			</div>
		{/each}
	</div>
{/if}
