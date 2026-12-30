<script lang="ts">
	import { useForm } from '@inertiajs/svelte';
	import { untrack } from 'svelte';
	import FormError from '#components/form-error.svelte';
	import MoneyInput from '#components/money-input.svelte';
	import MoneyPlacePicker, { moneyPlaces, RTA } from '#components/money-place-picker.svelte';
	import { Button } from '#components/ui/button/index.js';
	import { Label } from '#components/ui/label/index.js';
	import { formatMoney } from '#lib/money.js';
	import { shared } from '#lib/shared.svelte.js';
	import type { Category } from '#lib/types.js';
	import { cn } from '#lib/utils.js';

	let {
		category,
		categories,
		direction,
		ondone
	}: { category: Category; categories: Category[]; direction: 'out' | 'in'; ondone: () => void } = $props();

	const needed = (c: Category) => Math.max(-c.available, c.target - c.assigned, c.goal_progress?.needed ?? 0, 0);
	let amount = $state<number | null>(untrack(() => (direction === 'out' ? category.available : needed(category) || null)));
	let otherKey = $state('');

	const places = $derived(
		moneyPlaces(
			shared.readyToAssign(category.currency),
			categories
				.filter((c) => c.id !== category.id && c.currency === category.currency && (!c.hidden || c.available !== 0))
				.sort((a, b) => (direction === 'out' ? a.available - b.available : b.available - a.available))
		)
	);
	const other = $derived(places.find((p) => p.key === otherKey));
	const from = $derived(direction === 'out' ? category : other);
	const to = $derived(direction === 'out' ? other : category);

	const form = useForm({});

	function submit(e: SubmitEvent) {
		e.preventDefault();
		if (!other || amount == null || amount <= 0) return;
		const month = shared.month;
		const otherId = Number(other.key);
		const signed = direction === 'out' ? -amount : amount;
		form
			.transform(() =>
				other.key === RTA
					? { category_id: category.id, month, amount: signed }
					: {
							from_category_id: direction === 'out' ? category.id : otherId,
							to_category_id: direction === 'out' ? otherId : category.id,
							month,
							amount
						}
			)
			.post(other.key === RTA ? '/assignments' : '/covers', { preserveScroll: true, onSuccess: ondone });
	}
</script>

{#snippet change(name: string, before: number, after: number)}
	<span class="flex justify-between gap-4">
		<span class="min-w-0 truncate">{name}</span>
		<span class="shrink-0">
			{formatMoney(before)} → <span class={cn(after < 0 && 'text-destructive')}>{formatMoney(after)}</span>
		</span>
	</span>
{/snippet}

<form class="grid gap-4" onsubmit={submit}>
	<div class="grid gap-2">
		<Label for="move-{direction}-other">{direction === 'out' ? 'Move to' : 'Take from'}</Label>
		<MoneyPlacePicker
			id="move-{direction}-other"
			bind:value={otherKey}
			{places}
			currency={category.currency}
			redBelow={direction === 'out' ? 0 : (amount ?? 0)}
		/>
	</div>
	<div class="grid gap-2">
		<Label for="move-{direction}-amount">Amount ({category.currency})</Label>
		<MoneyInput id="move-{direction}-amount" bind:value={amount} required />
	</div>
	{#if from && to && amount != null && amount > 0}
		<div role="status" class="bg-muted grid gap-1 rounded-md px-3 py-2 tabular-nums">
			{@render change(from.name, from.available, from.available - amount)}
			{@render change(to.name, to.available, to.available + amount)}
		</div>
	{/if}
	<FormError errors={form.errors} />
	<Button type="submit" disabled={form.processing || !other || !amount || amount <= 0}>Move money</Button>
</form>
