<script lang="ts">
	import { assign } from '#lib/api/categories.js';
	import type { Category } from '#lib/api/types.js';
	import MoneyInput from '#lib/components/money-input.svelte';
	import { attempt } from '#lib/notify.js';
	import { budget } from '#lib/state/budget.svelte.js';

	// Enter an amount and press Enter to move it from Ready to Assign into the category.
	let { category }: { category: Category } = $props();
	let amount = $state<number | null>(null);

	async function submit(e: SubmitEvent) {
		e.preventDefault();
		if (amount == null || amount === 0) return;
		const ok = await attempt(() => assign(category.id, budget.month, amount!));
		if (ok === undefined) return;
		amount = null;
		await attempt(() => budget.refresh());
	}
</script>

<form onsubmit={submit} class="flex justify-end">
	<label for="assign-{category.id}" class="sr-only">Assign to {category.name}</label>
	<MoneyInput id="assign-{category.id}" bind:value={amount} class="h-8 w-28 text-right" />
</form>
