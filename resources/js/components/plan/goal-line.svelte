<script lang="ts">
	import { fullDayLabel, formatMoney, today } from '#lib/money.js';
	import type { Category, GoalProgress } from '#lib/types.js';
	import { cn } from '#lib/utils.js';
	import AssignMissing from './assign-missing.svelte';

	let { category, progress }: { category: Category; progress: GoalProgress } = $props();
	const pastDue = $derived(!!category.goal_date && category.goal_date < today());
	const goal = $derived(formatMoney(category.goal));
</script>

{#if progress.to_go === 0}
	<div class="text-muted-foreground text-xs tabular-nums">Goal of {goal} reached</div>
{:else}
	{#if category.goal_date}
		<div class={cn('text-xs', pastDue ? 'text-destructive' : 'text-muted-foreground')}>
			{pastDue ? `Goal was for ${fullDayLabel(category.goal_date)}` : `Goal for ${fullDayLabel(category.goal_date)}`}
		</div>
	{/if}
	<div class="text-muted-foreground flex flex-wrap items-center gap-x-2 text-xs tabular-nums">
		<span>
			{formatMoney(progress.saved)} of {goal} ·
			{#if !category.goal_date}
				{formatMoney(progress.to_go)} to go
			{:else if progress.needed > 0}
				{formatMoney(progress.needed)} needed this month
			{:else}
				nothing more needed this month
			{/if}
		</span>
		{#if progress.needed > 0}<AssignMissing {category} amount={progress.needed} />{/if}
	</div>
{/if}
