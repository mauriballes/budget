<script lang="ts">
	import { cn } from '#lib/utils.js';
	import { formatMoney } from '#lib/money.js';

	// Red when overspent, green when funded, grey at zero.
	let { amount, currency }: { amount: number; currency?: string } = $props();
</script>

<span
	class={cn(
		'inline-flex rounded-full px-2 py-0.5 text-sm font-medium tabular-nums',
		amount < 0 && 'bg-red-100 text-red-800 dark:bg-red-950 dark:text-red-200',
		amount === 0 && 'bg-muted text-muted-foreground',
		amount > 0 && 'bg-emerald-100 text-emerald-800 dark:bg-emerald-950 dark:text-emerald-200'
	)}
>
	{formatMoney(amount, currency)}
</span>
