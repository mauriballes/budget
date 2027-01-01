<script lang="ts">
	import { fullDayLabel, today } from '#lib/money.js';

	let { registrationOpen, jev, lastBackup }: { registrationOpen: boolean; jev: boolean; lastBackup: string | null } = $props();

	const rows = $derived([
		{ label: 'Registration', value: registrationOpen ? 'Open' : 'Closed', hint: registrationOpen ? 'New accounts wait for your approval.' : 'Nobody can create an account.' },
		{ label: 'Jev suggestions', value: jev ? 'Set up' : 'Not set up', hint: 'Suggests a category for each note.' },
		{
			label: 'Last backup before a database update',
			value: lastBackup ? fullDayLabel(today(new Date(lastBackup))) : 'None yet',
			hint: 'Kept on the same server as the database.'
		}
	]);
</script>

<svelte:head><title>Platform · Budget admin</title></svelte:head>

<h1 class="mb-4 text-xl font-semibold">Platform</h1>
<dl class="bg-card divide-y rounded-md border text-sm">
	{#each rows as row (row.label)}
		<div class="flex items-center justify-between gap-4 p-3">
			<dt>
				{row.label}
				<div class="text-muted-foreground text-xs">{row.hint}</div>
			</dt>
			<dd class="shrink-0 font-medium">{row.value}</dd>
		</div>
	{/each}
</dl>
