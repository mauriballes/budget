<script lang="ts">
	import PlanTable from '#lib/components/plan/plan-table.svelte';
	import { budget } from '#lib/state/budget.svelte.js';

	const groups = $derived(budget.plan?.groups ?? []);
</script>

<svelte:head><title>Plan · Budget</title></svelte:head>

<h2 class="sr-only">Plan</h2>
{#if !budget.plan}
	<p class="text-muted-foreground">Loading…</p>
{:else if groups.length}
	<PlanTable {groups} />
{:else}
	<p class="text-muted-foreground">
		No categories yet. Create groups and categories in <a class="underline" href="/settings">Settings</a>.
	</p>
{/if}
