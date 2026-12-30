<script lang="ts">
	import { inertia } from '@inertiajs/svelte';
	import { formatMoney } from '#lib/money.js';
	import type { Category, Draft } from '#lib/types.js';

	let { drafts, categories }: { drafts: Draft[]; categories: Category[] } = $props();

	function details(d: Draft) {
		const suggested = categories.find((c) => c.id === d.suggested_category_id)?.name;
		return [d.amount != null && formatMoney(d.amount, d.currency), d.parse_error, suggested && `suggested ${suggested}`]
			.filter(Boolean)
			.join(' · ');
	}
</script>

<svelte:head><title>Inbox · Budget</title></svelte:head>

<h2 class="mb-4 text-xl font-semibold">Inbox</h2>
{#if drafts.length === 0}
	<p class="text-muted-foreground">No drafts. Notes from your agents show up here.</p>
{:else}
	<ul class="bg-card divide-y overflow-hidden rounded-md border" aria-label="Drafts">
		{#each drafts as d (d.id)}
			<li>
				<a href="/inbox/{d.id}" use:inertia class="hover:bg-muted block p-3">
					<div class="font-medium">{d.raw_text}</div>
					<div class="text-muted-foreground text-sm first-letter:uppercase">{details(d)}</div>
				</a>
			</li>
		{/each}
	</ul>
{/if}
