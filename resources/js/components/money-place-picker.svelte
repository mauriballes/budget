<script lang="ts" module>
	import type { Category } from '#lib/types.js';

	export const RTA = 'rta';
	export type MoneyPlace = { key: string; name: string; available: number };

	export const moneyPlaces = (readyToAssign: number, categories: Category[]): MoneyPlace[] => [
		{ key: RTA, name: 'Ready to Assign', available: readyToAssign },
		...categories.map((c) => ({ key: String(c.id), name: c.name, available: c.available }))
	];
</script>

<script lang="ts">
	import Check from '@lucide/svelte/icons/check';
	import ChevronsUpDown from '@lucide/svelte/icons/chevrons-up-down';
	import { Button } from '#components/ui/button/index.js';
	import * as Command from '#components/ui/command/index.js';
	import * as Popover from '#components/ui/popover/index.js';
	import { formatMoney } from '#lib/money.js';
	import { cn } from '#lib/utils.js';

	let {
		value = $bindable(),
		id,
		places,
		currency,
		redBelow
	}: { value: string | null; id: string; places: MoneyPlace[]; currency: string; redBelow: number } = $props();

	let open = $state(false);
	const chosen = $derived(places.find((p) => p.key === value));
</script>

<Popover.Root bind:open>
	<Popover.Trigger>
		{#snippet child({ props })}
			<Button {...props} {id} variant="outline" role="combobox" aria-expanded={open} class="min-w-0 justify-between bg-background">
				<span class="truncate">{chosen ? `${chosen.name} · ${formatMoney(chosen.available, currency)}` : 'Choose a category'}</span>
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
					{#each places as p (p.key)}
						<Command.Item value={p.key} keywords={[p.name]} onSelect={() => ((value = p.key), (open = false))}>
							<Check class={cn(value !== p.key && 'opacity-0')} />
							<span class="flex-1">{p.name}</span>
							<span class={cn('tabular-nums', p.available < redBelow && 'text-destructive')}>
								{formatMoney(p.available, currency)}
							</span>
						</Command.Item>
					{/each}
				</Command.Group>
			</Command.List>
		</Command.Root>
	</Popover.Content>
</Popover.Root>
