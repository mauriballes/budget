<script lang="ts">
	import * as Select from '#lib/components/ui/select/index.js';

	// Single-choice select with a visible label for the trigger (so getByLabel works).
	type Item = { value: string; label: string };
	let {
		value = $bindable(''),
		id,
		items,
		placeholder = 'Choose…',
		class: className = 'w-full'
	}: { value?: string; id: string; items: Item[]; placeholder?: string; class?: string } = $props();

	const selected = $derived(items.find((i) => i.value === value)?.label);
</script>

<Select.Root type="single" bind:value>
	<Select.Trigger {id} class={className}>
		<span class={selected ? '' : 'text-muted-foreground'}>{selected ?? placeholder}</span>
	</Select.Trigger>
	<Select.Content>
		{#each items as item (item.value)}
			<Select.Item value={item.value} label={item.label}>{item.label}</Select.Item>
		{/each}
	</Select.Content>
</Select.Root>
