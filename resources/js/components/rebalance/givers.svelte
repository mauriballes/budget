<script lang="ts">
	import { formatMoney } from '#lib/money.js';
	import type { Place, Tally } from '#lib/rebalance.js';
	import { cn } from '#lib/utils.js';

	let { places, tally }: { places: Place[]; tally: Tally } = $props();

	const givers = $derived(
		places.flatMap((p) => {
			const taken = -(tally.change[p.key] ?? 0);
			if (!p.category || taken <= 0) return [];
			const after = tally.after(p);
			const { hidden, target, assigned, goal } = p.category;
			const short = target - assigned + taken;
			const note =
				after < 0
					? `Overspent by ${formatMoney(-after)}`
					: !hidden && target > 0 && short > 0
						? `${formatMoney(short)} short of its target`
						: !hidden && goal > 0
							? `Takes ${formatMoney(taken)} from its goal`
							: '';
			return [{ key: p.key, name: p.name, before: p.available, after, note }];
		})
	);
</script>

{#if givers.length}
	<section class="bg-card rounded-md border">
		<h3 class="px-3 py-2.5 font-medium">Categories that give money</h3>
		<ul aria-label="Categories that give money">
			{#each givers as g (g.key)}
				<li class="flex items-center justify-between gap-4 border-t px-3 py-2">
					<div class="min-w-0">
						<div class="font-medium break-words">{g.name}</div>
						{#if g.note}<div class={cn('text-xs tabular-nums', g.after < 0 ? 'text-destructive' : 'text-muted-foreground')}>{g.note}</div>{/if}
					</div>
					<div class="shrink-0 tabular-nums">
						{formatMoney(g.before)} → <span class={cn(g.after < 0 && 'text-destructive')}>{formatMoney(g.after)}</span>
					</div>
				</li>
			{/each}
		</ul>
	</section>
{/if}
