<script lang="ts">
	import { inertia } from '@inertiajs/svelte';
	import DuePayments from '#components/plan/due-payments.svelte';
	import OverspentSummary from '#components/plan/overspent-summary.svelte';
	import PlanTable from '#components/plan/plan-table.svelte';
	import { shared } from '#lib/shared.svelte.js';
	import type { Activity, DuePayment, Group } from '#lib/types.js';

	let { groups, due, activity }: { groups: Group[]; due: DuePayment[]; activity?: Activity } = $props();
</script>

<svelte:head><title>Plan · Budget</title></svelte:head>

<h2 class="sr-only">Plan</h2>
{#if groups.length}
	<OverspentSummary {groups} />
	<DuePayments {due} />
	<PlanTable {groups} {activity} />
{:else}
	<p class="text-muted-foreground">
		No categories yet.
		{#if shared.canEdit}Create groups and categories in <a class="underline" href="/settings" use:inertia>Settings</a>.{/if}
	</p>
{/if}
