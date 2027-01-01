<script lang="ts">
	import { inertia } from '@inertiajs/svelte';
	import UsualBar from './usual-bar.svelte';
	import * as Card from '#components/ui/card/index.js';
	import { formatMoney } from '#lib/money.js';
	import { categoryHref } from '#lib/reflect.js';
	import type { Reflection } from '#lib/types.js';

	let { reflection }: { reflection: Reflection } = $props();

	const some = $derived(reflection.targets.length > 0);
	const close = $derived(reflection.targets_close);
	const closeText = $derived.by(() => {
		if (!some) return close === 1 ? 'Your target is within 10% of what you spend.' : `All ${close} targets are within 10% of what you spend.`;
		return close === 1 ? '1 other target is within 10% of what you spend.' : `${close} other targets are within 10% of what you spend.`;
	});
</script>

<Card.Root>
	<Card.Header>
		<Card.Title><h3>Do your targets still fit?</h3></Card.Title>
		{#if !reflection.targets_ready}
			<Card.Description class="text-xs">This starts after three full months of spending.</Card.Description>
		{:else if some}
			<Card.Description class="flex items-start gap-1.5 text-xs">
				<span class="bg-foreground mt-0.5 h-3 w-0.5 shrink-0"></span>Today’s target, against a typical month of the last three
			</Card.Description>
		{/if}
	</Card.Header>
	{#if reflection.targets_ready}
		<Card.Content class="flex flex-col gap-3">
			{#if some}
				<ul class="-mx-2 -my-2">
					{#each reflection.targets as t (categoryHref(t.category_id, reflection.period.month))}
						<li>
							<a
								href={categoryHref(t.category_id, reflection.period.month)}
								use:inertia
								class="hover:bg-muted focus-visible:ring-ring/50 flex flex-col gap-1 rounded-md p-2 outline-none focus-visible:ring-3"
							>
								<span class="flex justify-between gap-3">
									<span class="truncate font-medium" title={t.name}>{t.name}</span>
									<span class="tabular-nums">{formatMoney(t.typical)}</span>
								</span>
								<UsualBar value={t.typical} mark={t.target} top={Math.max(t.typical, t.target) * 1.05} />
								<span class="text-muted-foreground text-xs tabular-nums">
									{formatMoney(Math.abs(t.typical - t.target))}
									{t.typical > t.target ? 'above' : 'below'} the {formatMoney(t.target)} target
								</span>
							</a>
						</li>
					{/each}
				</ul>
			{/if}
			{#if close > 0}
				<p class={some ? 'text-muted-foreground text-xs' : ''}>{closeText}</p>
			{:else if !some}
				<p class="text-muted-foreground">No category has both a monthly target and spending in each of the last three months.</p>
			{/if}
		</Card.Content>
	{/if}
</Card.Root>
