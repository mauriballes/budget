<script lang="ts">
	import { formatMoney } from '#lib/money.js';
	import { budget } from '#lib/state/budget.svelte.js';

	const nameOf = (id: number | null) => budget.categories.find((c) => c.id === id)?.name;
</script>

<svelte:head><title>Inbox · Budget</title></svelte:head>

<h2 class="mb-4 text-xl font-semibold">
	Inbox{#if budget.drafts.length}<span class="text-muted-foreground font-normal"> · {budget.drafts.length} to confirm</span>{/if}
</h2>
{#if budget.drafts.length === 0}
	<p class="text-muted-foreground">No drafts. Agents add them with <code>POST /v1/notes</code>.</p>
{:else}
	<ul class="flex flex-col gap-2" aria-label="Drafts">
		{#each budget.drafts as d (d.id)}
			<li>
				<a href="/inbox/{d.id}" class="hover:bg-muted block rounded-md border p-3">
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
