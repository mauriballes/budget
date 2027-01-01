<script lang="ts">
	import { untrack } from 'svelte';
	import Rebalancer from '#components/rebalance/rebalancer.svelte';
	import { shared } from '#lib/shared.svelte.js';
	import { CURRENCIES, type Balance, type Currency, type Group } from '#lib/types.js';

	let { groups, balances, fingerprints }: { groups: Group[]; balances: Balance[]; fingerprints: Record<Currency, string> } = $props();

	const used = (currency: Currency) => groups.some((g) => g.categories.some((c) => c.currency === currency));
	let currency = $state<Currency>(untrack(() => CURRENCIES.find(used) ?? 'BOB'));
</script>

<svelte:head><title>Rebalance · Budget</title></svelte:head>

<h2 class="sr-only">Rebalance</h2>
{#key shared.month}<Rebalancer bind:currency {groups} {balances} {fingerprints} />{/key}
