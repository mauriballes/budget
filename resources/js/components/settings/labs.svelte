<script lang="ts">
	import { inertia, router } from '@inertiajs/svelte';
	import { Label } from '#components/ui/label/index.js';
	import { Switch } from '#components/ui/switch/index.js';
	import { toastErrors } from '#lib/notify.js';
	import { shared } from '#lib/shared.svelte.js';

	const yearPlan = $derived(shared.user?.labs.year_plan ?? false);
</script>

<div class="flex items-start justify-between gap-6">
	<div class="grid gap-1">
		<Label for="labs-year-plan">Year plan</Label>
		<p class="text-muted-foreground">
			Plan 12 months of income and costs without changing your budget. Turning it off keeps your plans.
		</p>
		{#if yearPlan}<a href="/year-plan" use:inertia class="text-primary w-fit font-medium underline-offset-4 hover:underline">Open year plan</a>{/if}
	</div>
	<Switch
		id="labs-year-plan"
		bind:checked={() => yearPlan, (on) => router.put('/settings/labs', { year_plan: on }, toastErrors)}
	/>
</div>
