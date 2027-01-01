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
	import CategoryPicker from '#components/category-picker.svelte';
	import { formatMoney } from '#lib/money.js';

	let {
		value = $bindable(),
		id,
		places,
		currency,
		redBelow,
		placeholder
	}: { value: string; id: string; places: MoneyPlace[]; currency?: string; redBelow: number; placeholder?: string } = $props();
</script>

<CategoryPicker
	{id}
	{placeholder}
	bind:value
	items={places.map((p) => ({
		value: p.key,
		label: p.name,
		amount: formatMoney(p.available, currency),
		red: p.available < redBelow
	}))}
/>
