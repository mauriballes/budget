<script lang="ts">
	import { untrack } from 'svelte';
	import { useForm } from '@inertiajs/svelte';
	import FormError from '#components/form-error.svelte';
	import type { Category } from '#lib/types.js';
	import MoneyInput from '#components/money-input.svelte';
	import MoneyPlacePicker, { moneyPlaces, RTA } from '#components/money-place-picker.svelte';
	import { Button } from '#components/ui/button/index.js';
	import { Label } from '#components/ui/label/index.js';
	import { formatMoney } from '#lib/money.js';
	import { cn } from '#lib/utils.js';

	let {
		categoryId,
		categoryName,
		currency,
		month,
		overspent,
		candidates,
		readyToAssign,
		ondone
	}: {
		categoryId: number;
		categoryName: string;
		currency: string;
		month: string;
		overspent: number;
		candidates: Category[];
		readyToAssign: number;
		ondone: () => void;
	} = $props();

	const sorted = $derived(moneyPlaces(readyToAssign, [...candidates].sort((a, b) => b.available - a.available)));
	let fromId = $state<string | null>(null);
	let amount = $state<number | null>(untrack(() => overspent));
	const form = useForm({});
	const from = $derived(sorted.find((c) => c.key === fromId));
	const fmt = (n: number) => formatMoney(n, currency);

	function submit(e: SubmitEvent) {
		e.preventDefault();
		if (!from || amount == null || amount <= 0) return;
		const rta = from.key === RTA;
		form
			.transform(() =>
				rta
					? { category_id: categoryId, month, amount, message: 'cover' }
					: { from_category_id: Number(from.key), to_category_id: categoryId, month, amount }
			)
			.post(rta ? '/assignments' : '/covers', { preserveScroll: true, onSuccess: ondone });
	}
</script>

<section aria-labelledby="cover-title" class="flex flex-col gap-4 rounded-md border-destructive/30 bg-destructive/5 border p-4">
	<div>
		<h3 id="cover-title" class="text-destructive font-semibold">
			{categoryName} is overspent by {formatMoney(overspent, currency)}
		</h3>
		<p class="text-muted-foreground text-sm">
			Optional: the spend is already saved. Cover it from Ready to Assign or another {currency} category, or keep it overspent.
		</p>
	</div>

	{#if sorted.length}
		<form class="grid gap-4 sm:grid-cols-[1fr_10rem_auto] sm:items-end" onsubmit={submit}>
			<div class="grid gap-2">
				<Label for="cover-from">Cover from</Label>
				<MoneyPlacePicker id="cover-from" bind:value={fromId} places={sorted} {currency} redBelow={amount ?? 0} />
			</div>
			<div class="grid gap-2">
				<Label for="cover-amount">Amount</Label>
				<MoneyInput id="cover-amount" bind:value={amount} required class="bg-background" />
			</div>
			<Button type="submit" disabled={form.processing || !from || !amount || amount <= 0}>Cover</Button>
			{#if from && amount != null && amount > 0}
				<p role="status" class="text-sm tabular-nums sm:col-span-3">
					{from.name}: {fmt(from.available)} → <span class={cn(from.available - amount < 0 && 'text-destructive')}>{fmt(from.available - amount)}</span>
					· {categoryName}: {fmt(-overspent)} → {fmt(amount - overspent)}
				</p>
			{/if}
		</form>
		<FormError errors={form.errors} />
	{/if}

	<div>
		<Button variant="ghost" onclick={ondone}>Keep it overspent</Button>
	</div>
</section>
