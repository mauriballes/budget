<script lang="ts">
	import { inertia } from '@inertiajs/svelte';
	import ChevronRight from '@lucide/svelte/icons/chevron-right';
	import SpendingRow from './spending-row.svelte';
	import * as Card from '#components/ui/card/index.js';
	import { dayLabel } from '#lib/money.js';
	import { categoryHref } from '#lib/reflect.js';
	import type { Reflection } from '#lib/types.js';
	import { cn } from '#lib/utils.js';

	let { reflection }: { reflection: Reflection } = $props();

	let open = $state<number[]>([]);
	const toggle = (id: number) => (open = open.includes(id) ? open.filter((other) => other !== id) : [...open, id]);

	const period = $derived(reflection.period);
	const top = $derived(Math.max(1, ...reflection.groups.flatMap((g) => [g, ...g.categories]).flatMap((row) => [row.spent, row.usual ?? 0])));
	const line =
		'hover:bg-muted focus-visible:ring-ring/50 flex w-full cursor-pointer items-start gap-2 rounded-md p-2 text-left outline-none focus-visible:ring-3';
</script>

<Card.Root>
	<Card.Header>
		<Card.Title><h3>Where it went</h3></Card.Title>
		{#if reflection.comparable}
			<Card.Description class="flex items-start gap-1.5 text-xs">
				<span class="bg-foreground mt-0.5 h-3 w-0.5 shrink-0"></span>
				{period.month === period.current ? `Usual by ${dayLabel(period.today)}` : 'Usual, the median of the three months before'}
			</Card.Description>
		{/if}
	</Card.Header>
	<Card.Content>
		{#if reflection.groups.length}
			<ul class="-mx-2 -my-2">
				{#each reflection.groups as group (group.id)}
					{@const expanded = open.includes(group.id)}
					<li>
						<button type="button" class={line} aria-expanded={expanded} onclick={() => toggle(group.id)}>
							<ChevronRight class={cn('text-muted-foreground mt-0.5 size-4 shrink-0', expanded && 'rotate-90')} aria-hidden="true" />
							<SpendingRow row={group} {top} />
						</button>
						{#if expanded}
							<ul aria-label={group.name}>
								{#each group.categories as category (categoryHref(category.id, period.month))}
									<li>
										<a href={categoryHref(category.id, period.month)} use:inertia class={line}>
											<span class="size-4 shrink-0"></span>
											<SpendingRow row={category} {top} nested />
										</a>
									</li>
								{/each}
							</ul>
						{/if}
					</li>
				{/each}
			</ul>
		{:else}
			<p class="text-muted-foreground">No spending this month.</p>
		{/if}
	</Card.Content>
</Card.Root>
