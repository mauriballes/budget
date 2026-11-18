<script lang="ts">
	import Check from '@lucide/svelte/icons/check';
	import { assign } from '#lib/api/categories.js';
	import type { Category } from '#lib/api/types.js';
	import MoneyInput from '#lib/components/money-input.svelte';
	import { Button } from '#lib/components/ui/button/index.js';
	import { formatMoney } from '#lib/money.js';
	import { attempt } from '#lib/notify.js';
	import { budget } from '#lib/state/budget.svelte.js';

	// Adds the amount (negative removes) from Ready to Assign to the category; Enter or ✓ applies it.
	let { category }: { category: Category } = $props();
	let amount = $state<number | null>(null);

	async function submit(e: SubmitEvent) {
		e.preventDefault();
		if (amount == null || amount === 0) return;
		const ok = await attempt(
			() => assign(category.id, budget.month, amount!),
			`Saved: ${formatMoney(amount!, category.currency)} added to ${category.name}`
		);
		if (ok === undefined) return;
		amount = null;
		await attempt(() => budget.refresh());
	}
</script>

<form onsubmit={submit} class="flex items-center justify-end gap-1">
	<label for="assign-{category.id}" class="sr-only">Assign to {category.name}</label>
	<MoneyInput id="assign-{category.id}" bind:value={amount} class="h-8 w-20 text-right sm:w-28" />
	<Button
		type="submit"
		size="icon"
		variant="outline"
		class="size-8 shrink-0"
		aria-label="Apply to {category.name}"
		disabled={amount == null || amount === 0}
	>
		<Check />
	</Button>
</form>
