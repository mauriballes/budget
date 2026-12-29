<script lang="ts">
	import { dayLabel, formatMoney, today } from '#lib/money.js';
	import type { DuePayment } from '#lib/types.js';
	import { cn } from '#lib/utils.js';

	let { due }: { due: DuePayment[] } = $props();

	const lists = $derived(
		[
			{ title: 'Past due, still needs money', color: 'text-destructive', payments: due.filter((p) => p.date < today()) },
			{ title: 'Needs money in the next 7 days', color: 'text-warning', payments: due.filter((p) => p.date >= today()) }
		].filter((l) => l.payments.length > 0)
	);
</script>

{#if lists.length}
	<div class="bg-card mb-3 grid gap-x-6 gap-y-3 rounded-md border px-3 py-2.5 md:grid-flow-col md:auto-cols-fr">
		{#each lists as l (l.title)}
			<section class="min-w-0">
				<h3 class={cn('mb-1 text-xs font-semibold', l.color)}>{l.title}</h3>
				<ul aria-label={l.title}>
					{#each l.payments as p (`${p.category_id} ${p.date}`)}
						<li class="flex gap-2 py-0.5 text-sm tabular-nums">
							<span class="text-muted-foreground w-13 shrink-0">{dayLabel(p.date)}</span>
							<span class="min-w-0 flex-1 break-words">{p.name}</span>
							<span class="shrink-0">{formatMoney(p.missing, p.currency)}</span>
						</li>
					{/each}
				</ul>
			</section>
		{/each}
	</div>
{/if}
