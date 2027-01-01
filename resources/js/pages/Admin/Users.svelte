<script lang="ts">
	import UserTable from '#components/admin/user-table.svelte';
	import type { ManagedUser } from '#lib/types.js';

	let { users }: { users: ManagedUser[] } = $props();

	const pending = $derived(users.filter((u) => u.status === 'pending'));
	const decided = $derived(users.filter((u) => u.status !== 'pending'));
</script>

<svelte:head><title>Users · Budget admin</title></svelte:head>

<h1 class="mb-4 text-xl font-semibold">Users</h1>
<div class="flex flex-col gap-6">
	{#if pending.length}<UserTable title="Waiting for approval" users={pending} />{/if}
	<UserTable title="User accounts" users={decided} />
</div>
