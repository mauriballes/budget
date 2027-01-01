<script lang="ts">
	import MoneyInput from '#components/money-input.svelte';
	import MoneyPlacePicker from '#components/money-place-picker.svelte';
	import { Button } from '#components/ui/button/index.js';
	import { Label } from '#components/ui/label/index.js';
	import { formatMoney } from '#lib/money.js';
	import { filled, missingGoal, missingTarget, type Line, type Place, type Row } from '#lib/rebalance.js';
	import { cn } from '#lib/utils.js';

	let {
		row,
		places,
		after,
		added,
		onchange,
		onremove
	}: {
		row: Row;
		places: Place[];
		after: number;
		added: boolean;
		onchange: (lines: Line[]) => void;
		onremove: () => void;
	} = $props();

	const place = $derived(row.place);
	const missing = $derived(place.need - filled(row));
	const sources = $derived(
		places
			.filter((p) => p.key !== place.key && (!p.category?.hidden || p.available !== 0))
			.sort((a, b) => Number(!!a.category) - Number(!!b.category) || b.available - a.available)
	);
	const reason = $derived.by(() => {
		const over = Math.max(-place.available, 0);
		const target = place.category ? missingTarget(place.category) : 0;
		const goal = place.category ? missingGoal(place.category) : 0;
		const more = target > over ? `${formatMoney(target)} short of its target` : goal > over ? `${formatMoney(goal)} needed this month for its goal` : '';
		if (!place.category) return over ? `${formatMoney(over)} short` : `${formatMoney(place.available)} available`;
		if (over) return `${formatMoney(over)} overspent${more && `, and ${more}`}`;
		return more || `${formatMoney(place.available)} available`;
	});
	const set = (n: number, edit: Partial<Line>) => onchange(row.lines.map((l, i) => (i === n ? { ...l, ...edit } : l)));
</script>

<li class="grid gap-2 border-t px-3 py-2 lg:grid-cols-[minmax(0,1fr)_minmax(0,30rem)] lg:gap-4">
	<div class="min-w-0 self-start">
		<div class="font-medium break-words">{place.name}</div>
		<div class="text-muted-foreground text-xs tabular-nums">
			{reason}
			{#if after !== place.available}
				· <span class={cn(after < 0 ? 'text-destructive' : 'text-foreground')}>{formatMoney(after)} after</span>
			{/if}
		</div>
	</div>
	<div class="grid min-w-0 gap-2">
		{#each row.lines as line, n (n)}
			{@const which = row.lines.length > 1 ? `${place.name}, source ${n + 1}` : place.name}
			{@const id = `${place.key}-${n}`}
			<div class="grid grid-cols-[minmax(0,1fr)_6.5rem] gap-2 sm:grid-cols-[minmax(0,1fr)_7rem_6.5rem]">
				<div class="col-span-2 min-w-0 sm:col-span-1">
					<Label for="from-{id}" class="sr-only">Take from for {which}</Label>
					<MoneyPlacePicker
						id="from-{id}"
						bind:value={() => line.from, (from) => set(n, { from })}
						places={sources}
						redBelow={line.amount ?? 0}
						placeholder="Choose a source"
					/>
				</div>
				<div>
					<Label for="amount-{id}" class="sr-only">Amount for {which}</Label>
					<MoneyInput id="amount-{id}" bind:value={() => line.amount, (amount) => set(n, { amount })} class="bg-card text-right" />
				</div>
				{#if line.amount == null && missing > 0}
					<Button variant="outline" aria-label="Fill {formatMoney(missing)} for {which}" onclick={() => set(n, { amount: missing })}>Fill</Button>
				{:else if n > 0}
					<Button variant="ghost" aria-label="Remove {which}" onclick={() => onchange(row.lines.filter((_, i) => i !== n))}>Remove</Button>
				{:else if added && line.amount == null}
					<Button variant="ghost" aria-label="Remove {which}" onclick={onremove}>Remove</Button>
				{:else}
					<Button variant="ghost" aria-label="Add source for {place.name}" onclick={() => onchange([...row.lines, { from: '', amount: null }])}>
						Add source
					</Button>
				{/if}
			</div>
		{/each}
	</div>
</li>
