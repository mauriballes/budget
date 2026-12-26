<script lang="ts">
	import { inertia } from '@inertiajs/svelte';
	import OverspentSummary from '#components/plan/overspent-summary.svelte';
	import PlanTable from '#components/plan/plan-table.svelte';
	import type { Group } from '#lib/types.js';

	let { groups }: { groups: Group[] } = $props();
</script>

<svelte:head><title>Plan · Budget</title></svelte:head>

<h2 class="sr-only">Plan</h2>
{#if groups.length}
	<OverspentSummary {groups} />
	<PlanTable {groups} />
{:else}
	<p class="text-muted-foreground">
		No categories yet. Create groups and categories in <a class="underline" href="/settings" use:inertia>Settings</a>.
	</p>
{/if}
