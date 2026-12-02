<script lang="ts">
	import { inertia } from '@inertiajs/svelte';
	import { formatMoney } from '#lib/money.js';
	import type { Category, Draft } from '#lib/types.js';

	let { drafts, categories }: { drafts: Draft[]; categories: Category[] } = $props();
	const nameOf = (id: number | null) => categories.find((c) => c.id === id)?.name;
</script>

<svelte:head><title>Inbox · Budget</title></svelte:head>

<h2 class="mb-4 text-xl font-semibold">
	Inbox{#if drafts.length}<span class="text-muted-foreground font-normal"> · {drafts.length} to confirm</span>{/if}
</h2>
{#if drafts.length === 0}
	<p class="text-muted-foreground">No drafts. Agents add them with <code>POST /v1/notes</code>.</p>
{:else}
	<ul class="flex flex-col gap-2" aria-label="Drafts">
		{#each drafts as d (d.id)}
			<li>
				<a href="/inbox/{d.id}" use:inertia class="hover:bg-muted block rounded-md border p-3">
					<div class="font-medium">{d.raw_text}</div>
					<div class="text-muted-foreground text-sm">
						{d.amount != null ? formatMoney(d.amount, d.currency) : 'unparsed'}
						{#if d.parse_error}· {d.parse_error}{/if}
						{#if nameOf(d.suggested_category_id)}· suggested {nameOf(d.suggested_category_id)}{/if}
					</div>
				</a>
			</li>
		{/each}
	</ul>
{/if}
