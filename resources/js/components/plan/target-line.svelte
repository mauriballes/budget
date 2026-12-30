<script lang="ts">
	import { dayLabel, formatMoney, today } from '#lib/money.js';
	import type { Category } from '#lib/types.js';
	import { cn } from '#lib/utils.js';
	import AssignMissing from './assign-missing.svelte';

	let { category }: { category: Category } = $props();
	const missing = $derived(category.target - category.assigned);
	const pastDue = $derived(!!category.due_date && category.due_date < today() && missing > 0);
</script>

{#if category.due_date}
	<div class={cn('text-xs', pastDue ? 'text-destructive' : 'text-muted-foreground')}>
		{pastDue ? `Was due ${dayLabel(category.due_date)}, still needs money` : `Due ${dayLabel(category.due_date)}`}
	</div>
{/if}
<div class="text-muted-foreground flex flex-wrap items-center gap-x-2 text-xs tabular-nums">
	{#if missing > 0}
		<span>{formatMoney(missing)} more needed of {formatMoney(category.target)}</span>
		<AssignMissing {category} amount={missing} />
	{:else}
		<span>Target of {formatMoney(category.target)} met</span>
	{/if}
</div>
