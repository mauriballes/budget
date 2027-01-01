<script lang="ts">
	import { inertia } from '@inertiajs/svelte';
	import ChevronRight from '@lucide/svelte/icons/chevron-right';
	import * as Card from '#components/ui/card/index.js';
	import { formatMoney } from '#lib/money.js';
	import { categoryHref, monthName, withoutEmoji } from '#lib/reflect.js';
	import type { Reflection, ReflectPoint } from '#lib/types.js';

	let { reflection }: { reflection: Reflection } = $props();

	const month = $derived(reflection.period.month);

	function words(p: ReflectPoint): [string, string] {
		const name = withoutEmoji(p.name ?? '');
		const count = `${p.purchases} ${p.purchases === 1 ? 'purchase' : 'purchases'}`;
		switch (p.kind) {
			case 'bills':
				return [`Bills took ${p.percent}% of the money that came in.`, 'Bills are the categories with a due day.'];
			case 'target':
				return [`${name} passed today’s ${formatMoney(p.amount)} target`, 'by 20% or more, three months in a row.'];
			case 'one_purchase':
				return [
					`One purchase of ${formatMoney(p.amount)} explains ${name}.`,
					`Without it you spent ${formatMoney(p.spent - p.amount)}, close to the usual ${formatMoney(p.usual)}.`
				];
			case 'rise':
				if (p.usual !== 0) return [`${name} rose ${formatMoney(p.amount)}`, `above its usual ${formatMoney(p.usual)}, in ${count}.`];
				if (p.purchases === 1) return [`One purchase of ${formatMoney(p.spent)} in ${name},`, 'which usually has no spending.'];
				return [`${name} took ${formatMoney(p.spent)}`, `in ${count}. It usually has no spending.`];
		}
	}
</script>

{#snippet text(point: ReflectPoint)}
	{@const [main, rest] = words(point)}
	<span class="flex-1"><span class="font-semibold">{main}</span> {rest}</span>
{/snippet}

<Card.Root>
	<Card.Header>
		<Card.Title><h3>Worth a look in {monthName(month)}</h3></Card.Title>
		{#if !reflection.comparable}
			<Card.Description class="text-xs">Comparisons with usual start after three full months.</Card.Description>
		{/if}
	</Card.Header>
	<Card.Content>
		{#if reflection.points.length}
			<ul class="-mx-2 -my-2">
				{#each reflection.points as point (`${month} ${point.kind} ${point.category_id}`)}
					<li>
						{#if point.category_id}
							<a
								href={categoryHref(point.category_id, month)}
								use:inertia
								class="hover:bg-muted focus-visible:ring-ring/50 flex items-center gap-3 rounded-md p-2 outline-none focus-visible:ring-3"
							>
								{@render text(point)}
								<ChevronRight class="text-muted-foreground size-4 shrink-0" aria-hidden="true" />
							</a>
						{:else}
							<p class="p-2">{@render text(point)}</p>
						{/if}
					</li>
				{/each}
			</ul>
		{:else}
			<p>Nothing stands out.</p>
		{/if}
	</Card.Content>
</Card.Root>
