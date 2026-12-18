<script lang="ts">
	import { Input } from '#components/ui/input/index.js';
	import { parseMoney, toInput } from '#lib/money.js';

	let {
		value = $bindable<number | null>(null),
		id,
		placeholder = '0.00',
		required = false,
		class: className = ''
	}: { value?: number | null; id: string; placeholder?: string; required?: boolean; class?: string } = $props();

	let typed = $state('');
	const text = $derived(parseMoney(typed) === value ? typed : value == null ? '' : toInput(value));
	const invalid = $derived(text.trim() !== '' && parseMoney(text) === null);
</script>

<Input
	{id}
	{placeholder}
	{required}
	inputmode="decimal"
	autocomplete="off"
	class={className}
	aria-invalid={invalid}
	bind:value={() => text, (t) => ((typed = t), (value = parseMoney(t)))}
/>
