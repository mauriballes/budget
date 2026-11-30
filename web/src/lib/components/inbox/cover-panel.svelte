<script lang="ts">
	import { untrack } from 'svelte';
	import Check from '@lucide/svelte/icons/check';
	import ChevronsUpDown from '@lucide/svelte/icons/chevrons-up-down';
	import { assign, cover } from '#lib/api/categories.js';
	import type { Category } from '#lib/api/types.js';
	import MoneyInput from '#lib/components/money-input.svelte';
	import { Button } from '#lib/components/ui/button/index.js';
	import * as Command from '#lib/components/ui/command/index.js';
	import { Label } from '#lib/components/ui/label/index.js';
	import * as Popover from '#lib/components/ui/popover/index.js';
	import { formatMoney } from '#lib/money.js';
	import { attempt } from '#lib/notify.js';
	import { cn } from '#lib/utils.js';

	// Shown after a confirm overspends a category: move money in from Ready to
	// Assign (POST /v1/assign) or another same-currency category (POST /v1/cover),
	// or leave the category red.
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

	// Ready to Assign first, then categories with the most available; the user picks one.
	const RTA = 'rta';
	type Source = { key: string; name: string; available: number };
	const sorted: Source[] = $derived([
		{ key: RTA, name: 'Ready to Assign', available: readyToAssign },
		...[...candidates]
			.sort((a, b) => b.available - a.available)
			.map((c) => ({ key: String(c.id), name: c.name, available: c.available }))
	]);
	let fromId = $state<string | null>(null);
	let amount = $state<number | null>(untrack(() => overspent));
	let open = $state(false);
	let busy = $state(false);
	const from = $derived(sorted.find((c) => c.key === fromId));
	const fmt = (n: number) => formatMoney(n, currency);

	async function submit(e: SubmitEvent) {
		e.preventDefault();
		if (!from || amount == null || amount <= 0) return;
		busy = true;
		const ok = await attempt(
			() => (from.key === RTA ? assign(categoryId, month, amount!) : cover(Number(from.key), categoryId, month, amount!)),
			`Covered ${formatMoney(amount, currency)} from ${from.name}`
		);
		busy = false;
		if (ok !== undefined) ondone();
	}
</script>

<section aria-labelledby="cover-title" class="flex flex-col gap-4 rounded-md border border-red-300 bg-red-50 p-4 dark:bg-red-950/30">
	<div>
		<h3 id="cover-title" class="font-semibold text-red-800 dark:text-red-200">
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
				<Popover.Root bind:open>
					<Popover.Trigger>
						{#snippet child({ props })}
							<Button {...props} id="cover-from" variant="outline" role="combobox" aria-expanded={open} class="justify-between bg-background">
								{from ? `${from.name} · ${formatMoney(from.available, currency)}` : 'Choose a category'}
								<ChevronsUpDown class="opacity-50" />
							</Button>
						{/snippet}
					</Popover.Trigger>
					<Popover.Content class="w-(--bits-popover-anchor-width) p-0">
						<Command.Root>
							<Command.Input placeholder="Search categories…" />
							<Command.List>
								<Command.Empty>No category found.</Command.Empty>
								<Command.Group>
									{#each sorted as c (c.key)}
										<Command.Item value={c.key} keywords={[c.name]} onSelect={() => ((fromId = c.key), (open = false))}>
											<Check class={cn(fromId !== c.key && 'text-transparent')} />
											<span class="flex-1">{c.name}</span>
											<span class={cn('tabular-nums', c.available < amount! && 'text-red-700')}>
												{formatMoney(c.available, currency)}
											</span>
										</Command.Item>
									{/each}
								</Command.Group>
							</Command.List>
						</Command.Root>
					</Popover.Content>
				</Popover.Root>
			</div>
			<div class="grid gap-2">
				<Label for="cover-amount">Amount</Label>
				<MoneyInput id="cover-amount" bind:value={amount} required class="bg-background" />
			</div>
			<Button type="submit" disabled={busy || !from || !amount || amount <= 0}>Cover</Button>
			{#if from && amount != null && amount > 0}
				<p role="status" class="text-sm tabular-nums sm:col-span-3">
					{from.name}: {fmt(from.available)} → <span class={cn(from.available - amount < 0 && 'text-red-700')}>{fmt(from.available - amount)}</span>
					· {categoryName}: {fmt(-overspent)} → {fmt(amount - overspent)}
				</p>
			{/if}
		</form>
	{/if}

	<div>
		<Button variant="ghost" onclick={ondone}>Keep it overspent</Button>
	</div>
</section>
