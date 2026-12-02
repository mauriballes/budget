<script lang="ts">
	import { Input } from '#lib/components/ui/input/index.js';
	import { parseMoney, toInput } from '#lib/money.js';

	let {
		value = $bindable<number | null>(null),
		id,
		placeholder = '0.00',
		required = false,
		class: className = ''
	}: { value?: number | null; id: string; placeholder?: string; required?: boolean; class?: string } = $props();

	let text = $state(value == null ? '' : toInput(value));
	const invalid = $derived(text.trim() !== '' && parseMoney(text) === null);

	$effect(() => {
		const v = value;
		if (v == null ? parseMoney(text) !== null : parseMoney(text) !== v) text = v == null ? '' : toInput(v);
	});
</script>

<Input
	{id}
	{placeholder}
	{required}
	inputmode="decimal"
	autocomplete="off"
	class={className}
	aria-invalid={invalid}
	bind:value={() => text, (t) => ((text = t), (value = parseMoney(t)))}
/>
