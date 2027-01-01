<script lang="ts">
	import MoneyFlow from '#components/reflect/money-flow.svelte';
	import SpendingPace from '#components/reflect/spending-pace.svelte';
	import TargetFit from '#components/reflect/target-fit.svelte';
	import WhereItWent from '#components/reflect/where-it-went.svelte';
	import WorthALook from '#components/reflect/worth-a-look.svelte';
	import type { Reflection } from '#lib/types.js';

	let { reflection }: { reflection: Reflection } = $props();

	const period = $derived(reflection.period);
</script>

<svelte:head><title>Reflect · Budget</title></svelte:head>

{#if period.first}
	<div class="grid grid-cols-1 items-start gap-4 lg:grid-cols-[1.15fr_1fr] lg:grid-rows-[auto_auto_1fr]">
		<div class="lg:col-span-2"><MoneyFlow {reflection} /></div>
		<div class="lg:col-start-2 lg:row-start-2">
			{#if period.month === period.current}
				<SpendingPace pace={reflection.pace} {period} />
			{:else}
				<WorthALook {reflection} />
			{/if}
		</div>
		<div class="lg:col-start-1 lg:row-span-2 lg:row-start-2"><WhereItWent {reflection} /></div>
		<div class="lg:col-start-2 lg:row-start-3"><TargetFit {reflection} /></div>
	</div>
{:else}
	<h2 class="sr-only">Reflect</h2>
	<p class="text-muted-foreground">No {period.currency} transactions yet. Reflect shows where your money goes once you add some.</p>
{/if}
