<script lang="ts">
	import Check from '@lucide/svelte/icons/check';
	import ChevronDown from '@lucide/svelte/icons/chevron-down';
	import { Button } from '#components/ui/button/index.js';
	import * as Command from '#components/ui/command/index.js';
	import * as Popover from '#components/ui/popover/index.js';
	import { matchesName } from '#lib/similar-categories.js';
	import { cn } from '#lib/utils.js';

	type Item = { value: string; label: string; amount?: string; red?: boolean };
	let {
		value = $bindable(''),
		id,
		items,
		placeholder = 'Choose a category'
	}: { value?: string; id: string; items: Item[]; placeholder?: string } = $props();

	let open = $state(false);
	const chosen = $derived(items.find((i) => i.value === value));
</script>

<Popover.Root bind:open>
	<Popover.Trigger>
		{#snippet child({ props })}
			<Button
				{...props}
				{id}
				variant="outline"
				role="combobox"
				aria-expanded={open}
				class="bg-background w-full min-w-0 justify-between font-normal"
			>
				<span class={cn('truncate', !chosen && 'text-muted-foreground')}>
					{chosen ? [chosen.label, chosen.amount].filter(Boolean).join(' · ') : placeholder}
				</span>
				<ChevronDown class="text-muted-foreground" aria-hidden="true" />
			</Button>
		{/snippet}
	</Popover.Trigger>
	<Popover.Content class="w-(--bits-popover-anchor-width) min-w-64 p-0" align="start" collisionPadding={8}>
		<Command.Root {value} filter={(_, search, keywords) => (matchesName(keywords?.[0] ?? '', search) ? 1 : 0)}>
			<Command.Input placeholder="Search categories…" />
			<Command.List>
				<Command.Empty>No category found.</Command.Empty>
				<Command.Group>
					{#each items as item (item.value)}
						<Command.Item value={item.value} keywords={[item.label]} onSelect={() => ((value = item.value), (open = false))}>
							<Check class={cn(value !== item.value && 'opacity-0')} />
							<span class="flex-1">{item.label}</span>
							{#if item.amount}
								<span class={cn('tabular-nums', item.red && 'text-destructive')}>{item.amount}</span>
							{/if}
						</Command.Item>
					{/each}
				</Command.Group>
			</Command.List>
		</Command.Root>
	</Popover.Content>
</Popover.Root>
