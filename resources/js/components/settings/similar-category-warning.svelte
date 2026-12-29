<script lang="ts">
	import TriangleAlert from '@lucide/svelte/icons/triangle-alert';
	import { similarCategories } from '#lib/similar-categories.js';
	import type { Group } from '#lib/types.js';

	let {
		groups,
		name,
		currency,
		exceptId,
		class: className = ''
	}: { groups: Group[]; name: string; currency: string; exceptId?: number; class?: string } = $props();

	const similar = $derived(similarCategories(groups, name, currency, exceptId));
</script>

{#if similar.length}
	<div role="status" class="bg-muted flex gap-2 rounded-md border p-3 text-sm {className}">
		<TriangleAlert class="mt-0.5 size-4 shrink-0" aria-hidden="true" />
		<div>
			<p class="font-medium">You already have a similar {currency} category</p>
			<ul class="text-muted-foreground">
				{#each similar as { category, group } (category.id)}
					<li>{category.name} in {group.name}{category.hidden ? ' (hidden)' : ''}</li>
				{/each}
			</ul>
		</div>
	</div>
{/if}
