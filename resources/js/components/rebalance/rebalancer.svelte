<script lang="ts">
	import { useForm } from '@inertiajs/svelte';
	import CategoryPicker from '#components/category-picker.svelte';
	import FormError from '#components/form-error.svelte';
	import { Button } from '#components/ui/button/index.js';
	import { Label } from '#components/ui/label/index.js';
	import * as Tabs from '#components/ui/tabs/index.js';
	import { formatMoney, monthLabel, thisMonth } from '#lib/money.js';
	import { emptyDraft, filled, placesIn, rowsFor, tally as tallyOf, type Draft, type Row } from '#lib/rebalance.js';
	import { shared } from '#lib/shared.svelte.js';
	import { CURRENCIES, type Balance, type Currency, type Group } from '#lib/types.js';
	import Givers from './givers.svelte';
	import RebalanceRow from './rebalance-row.svelte';
	import Totals from './totals.svelte';

	let {
		currency = $bindable(),
		groups,
		balances,
		fingerprints
	}: { currency: Currency; groups: Group[]; balances: Balance[]; fingerprints: Record<Currency, string> } = $props();

	let drafts = $state<Record<Currency, Draft>>({ BOB: emptyDraft(), USD: emptyDraft() });
	let round = $state(0);
	const form = useForm({});

	const draft = $derived(drafts[currency]);
	const places = $derived(placesIn(groups, currency, balances.find((b) => b.currency === currency)?.amount ?? 0));
	const rows = $derived(rowsFor(draft, places));
	const tally = $derived(tallyOf(rows, places));
	const isOver = (r: Row) => r.place.available < 0;
	const isNeeded = (r: Row) => !isOver(r) && r.place.need > 0;
	const sections = $derived(
		[
			{ title: 'Assigned too much', rows: rows.filter((r) => isOver(r) && !r.place.category), fill: false },
			{ title: 'Overspent', rows: rows.filter((r) => isOver(r) && r.place.category), fill: true },
			{ title: 'Targets and goals', rows: rows.filter(isNeeded), fill: true },
			{ title: 'Added categories', rows: rows.filter((r) => !isOver(r) && !isNeeded(r)), fill: false }
		].filter((s) => s.rows.length > 0)
	);
	const others = $derived(places.filter((p) => p.category && !p.category.hidden && !rows.some((r) => r.place.key === p.key)));
	const count = $derived(tally.moves.length);
	const counted = $derived(`${count} ${count === 1 ? 'move' : 'moves'}`);
	const dirty = $derived(draft.added.length > 0 || Object.keys(draft.lines).length > 0);

	const canFill = (row: Row) => row.lines.some((l) => l.amount == null) && row.place.need > filled(row);
	function fillAll(list: Row[]) {
		for (const row of list.filter(canFill)) {
			const empty = row.lines.findIndex((l) => l.amount == null);
			draft.lines[row.place.key] = row.lines.map((l, n) => (n === empty ? { ...l, amount: row.place.need - filled(row) } : l));
		}
	}
	function remove(key: string) {
		draft.added = draft.added.filter((k) => k !== key);
		delete draft.lines[key];
	}
	function discard() {
		drafts[currency] = emptyDraft();
		round++;
		form.clearErrors();
	}
	function apply(e: SubmitEvent) {
		e.preventDefault();
		if (!count || tally.problem) return;
		form
			.transform(() => ({ month: shared.month, currency, fingerprint: fingerprints[currency], moves: tally.moves }))
			.post('/rebalance', { preserveScroll: true, onSuccess: discard });
	}
</script>

<form onsubmit={apply}>
	<Tabs.Root bind:value={() => currency, (next) => ((currency = next as Currency), form.clearErrors())} class="gap-4">
		<div class="bg-background sticky top-0 z-20 -mx-4 -mt-4 flex flex-wrap items-center justify-between gap-x-6 gap-y-2 border-b px-4 py-3">
			<Tabs.List aria-label="Currency">
				{#each CURRENCIES as cur (cur)}<Tabs.Trigger value={cur} class="px-3">{cur}</Tabs.Trigger>{/each}
			</Tabs.List>
			<Totals readyToAssign={places[0]} {tally} {currency} />
			{#if form.hasErrors}<div class="bg-destructive/10 w-full rounded-md px-3 py-2.5"><FormError errors={form.errors} /></div>{/if}
		</div>

		<Tabs.Content value={currency} class="flex flex-col gap-4">
			{#key `${currency} ${round}`}
				{#each sections as section (section.title)}
					<section class="bg-card rounded-md border">
						<div class="flex min-h-13 items-center justify-between gap-4 px-3 py-2">
							<h3 class="font-medium">{section.title}</h3>
							{#if section.fill}
								<Button
									variant="outline"
									aria-label="Fill all: {section.title}"
									disabled={!section.rows.some(canFill)}
									onclick={() => fillAll(section.rows)}
								>
									Fill all
								</Button>
							{/if}
						</div>
						<ul aria-label={section.title}>
							{#each section.rows as row (row.place.key)}
								<RebalanceRow
									{row}
									{places}
									after={tally.after(row.place)}
									added={draft.added.includes(row.place.key)}
									onchange={(lines) => (draft.lines[row.place.key] = lines)}
									onremove={() => remove(row.place.key)}
								/>
							{/each}
						</ul>
					</section>
				{:else}
					<p class="text-muted-foreground">Nothing needs money in {currency} this month.</p>
				{/each}
				{#if others.length}
					<div class="w-full sm:w-72">
						<Label for="add-category" class="sr-only">Add a category</Label>
						<CategoryPicker
							id="add-category"
							placeholder="Add a category"
							bind:value={() => '', (key) => draft.added.push(key)}
							items={others.map((p) => ({ value: p.key, label: p.name, amount: formatMoney(p.available) }))}
						/>
					</div>
				{/if}
				<Givers {places} {tally} />
			{/key}
		</Tabs.Content>
	</Tabs.Root>

	<div
		class="bg-background sticky bottom-[calc(3.25rem+env(safe-area-inset-bottom))] z-20 -mx-4 mt-4 flex flex-wrap items-center gap-2 border-t px-4 py-3 md:bottom-0 md:-mb-4"
	>
		<p role="status" aria-label="Moves" class="text-muted-foreground w-full text-xs sm:mr-auto sm:w-auto">
			{#if tally.problem}
				<span class="text-destructive">{tally.problem}</span>
			{:else if !shared.canEdit}
				You can try moves here, but only editors can apply them.
			{:else if count}
				{counted} in {currency}. Nothing is saved yet.
			{:else}
				Nothing to apply yet
			{/if}
		</p>
		<Button variant="ghost" disabled={!dirty || form.processing} onclick={discard}>Discard</Button>
		{#if shared.canEdit}
			<Button type="submit" class="flex-1 sm:flex-none" disabled={!count || !!tally.problem || form.processing}>
				{count ? `Apply ${counted}` : 'Apply'}{shared.month === thisMonth() ? '' : ` to ${monthLabel(shared.month)}`}
			</Button>
		{/if}
	</div>
</form>
