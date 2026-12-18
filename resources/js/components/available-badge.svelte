<script lang="ts">
	import { cn } from '#lib/utils.js';
	import { formatMoney } from '#lib/money.js';

	let { amount, currency }: { amount: number; currency?: string } = $props();
</script>

<span
	class={cn(
		'inline-flex rounded-full px-2 py-0.5 text-sm font-medium tabular-nums',
		amount < 0 && 'bg-destructive/10 text-destructive',
		amount === 0 && 'bg-muted text-muted-foreground',
		amount > 0 && 'bg-mint text-forest'
	)}
>
	{formatMoney(amount, currency)}
</span>
