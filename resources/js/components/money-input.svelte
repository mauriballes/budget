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

	let ref = $state<HTMLInputElement | null>(null);
	let typed = $state('');
	const text = $derived(parseMoney(typed) === value ? typed : value == null ? '' : toInput(value));
	const invalid = $derived(text.trim() !== '' && parseMoney(text) === null);
	$effect(() => ref?.setCustomValidity(invalid ? 'Enter an amount like 40.00' : ''));
</script>

<Input
	bind:ref
	{id}
	{placeholder}
	{required}
	inputmode="decimal"
	autocomplete="off"
	class={className}
	aria-invalid={invalid}
	bind:value={() => text, (t) => ((typed = t), (value = parseMoney(t)))}
/>
