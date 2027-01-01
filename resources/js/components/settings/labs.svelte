<script lang="ts">
	import { inertia, router } from '@inertiajs/svelte';
	import { Label } from '#components/ui/label/index.js';
	import { Switch } from '#components/ui/switch/index.js';
	import { toastErrors } from '#lib/notify.js';
	import { shared } from '#lib/shared.svelte.js';
	import type { Lab } from '#lib/types.js';

	const labs: { key: Lab; name: string; about: string; href: string }[] = [
		{
			key: 'year_plan',
			name: 'Year plan',
			about: 'Plan 12 months of income and costs without changing your budget. Turning it off keeps your plans.',
			href: '/year-plan'
		},
		{
			key: 'rebalance',
			name: 'Rebalance',
			about: 'Try several money moves together, then apply them at once.',
			href: '/rebalance'
		}
	];
	const on = (key: Lab) => shared.user?.labs[key] ?? false;
</script>

<div class="grid gap-6">
	{#each labs as lab (lab.key)}
		<div class="flex items-start justify-between gap-6">
			<div class="grid gap-1">
				<Label for="labs-{lab.key}">{lab.name}</Label>
				<p class="text-muted-foreground">{lab.about}</p>
				{#if on(lab.key)}
					<a href={lab.href} use:inertia class="text-primary w-fit font-medium underline-offset-4 hover:underline">Open {lab.name.toLowerCase()}</a>
				{/if}
			</div>
			<Switch
				id="labs-{lab.key}"
				bind:checked={() => on(lab.key), (checked) => router.put('/settings/labs', { [lab.key]: checked }, toastErrors)}
			/>
		</div>
	{/each}
</div>
