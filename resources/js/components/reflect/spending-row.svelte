<script lang="ts">
	import UsualBar from './usual-bar.svelte';
	import { formatMoney } from '#lib/money.js';
	import { aboutUsual } from '#lib/reflect.js';
	import type { ReflectSpending } from '#lib/types.js';

	let { row, top, nested = false }: { row: ReflectSpending; top: number; nested?: boolean } = $props();

	const change = $derived.by(() => {
		if (row.usual === null) return '';
		if (aboutUsual(row.spent, row.usual)) return 'about usual';
		const difference = row.spent - row.usual;
		return `${difference > 0 ? '+' : ''}${formatMoney(difference)}`;
	});
</script>

<span class="grid min-w-0 flex-1 grid-cols-[minmax(0,1fr)_5.5rem] items-center gap-x-3 gap-y-0.5">
	<span class={['truncate', nested ? 'pl-3' : 'font-medium']} title={row.name}>{row.name}</span>
	<span class="text-right tabular-nums">{formatMoney(row.spent)}</span>
	<UsualBar value={row.spent} mark={row.usual} {top} light={nested} />
	<span class="text-muted-foreground min-h-4 text-right text-xs tabular-nums">{change}</span>
</span>
