<script lang="ts">
	import { goto } from '$app/navigation';
	import { approveUser, listUsers, rejectUser } from '#lib/api/admin.js';
	import type { User } from '#lib/api/types.js';
	import { Badge } from '#lib/components/ui/badge/index.js';
	import { Button } from '#lib/components/ui/button/index.js';
	import * as Table from '#lib/components/ui/table/index.js';
	import { attempt } from '#lib/notify.js';
	import { session } from '#lib/state/session.svelte.js';

	// Admin only: approve or reject registrations.
	let users = $state<User[]>([]);

	const load = async () => {
		const u = await attempt(listUsers);
		if (u) users = u;
	};

	$effect(() => {
		if (!session.user) return;
		if (!session.user.is_admin) goto('/');
		else load();
	});

	async function act(fn: (id: number) => Promise<unknown>, u: User, done: string) {
		if ((await attempt(() => fn(u.id), done)) !== undefined) await load();
	}
</script>

<svelte:head><title>Users · Budget</title></svelte:head>

<h2 class="mb-4 text-xl font-semibold">Users</h2>
<div class="overflow-x-auto rounded-md border">
	<Table.Root>
		<Table.Header>
			<Table.Row>
				<Table.Head>Email</Table.Head>
				<Table.Head>Status</Table.Head>
				<Table.Head class="text-right">Actions</Table.Head>
			</Table.Row>
		</Table.Header>
		<Table.Body>
			{#each users as u (u.id)}
				<Table.Row aria-label={u.email}>
					<Table.Cell>{u.email}</Table.Cell>
					<Table.Cell>
						<Badge variant={u.status === 'active' ? 'secondary' : u.status === 'pending' ? 'default' : 'destructive'}>
							{u.status}
						</Badge>
						{#if u.is_admin}<Badge variant="outline">admin</Badge>{/if}
					</Table.Cell>
					<Table.Cell class="text-right">
						{#if u.status === 'pending'}
							<Button size="sm" onclick={() => act(approveUser, u, `Approved ${u.email}`)}>Approve</Button>
							<Button size="sm" variant="outline" onclick={() => act(rejectUser, u, `Rejected ${u.email}`)}>Reject</Button>
						{/if}
					</Table.Cell>
				</Table.Row>
			{/each}
		</Table.Body>
	</Table.Root>
</div>
