<script lang="ts">
	import { router } from '@inertiajs/svelte';
	import { Badge } from '#components/ui/badge/index.js';
	import { Button } from '#components/ui/button/index.js';
	import * as Table from '#components/ui/table/index.js';
	import { toastErrors } from '#lib/notify.js';
	import type { ManagedUser } from '#lib/types.js';

	let { users }: { users: ManagedUser[] } = $props();

	const act = (u: ManagedUser, action: 'approve' | 'reject') => router.post(`/admin/users/${u.id}/${action}`, {}, toastErrors);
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
							<Button size="sm" onclick={() => act(u, 'approve')}>Approve</Button>
							<Button size="sm" variant="outline" onclick={() => act(u, 'reject')}>Reject</Button>
						{/if}
					</Table.Cell>
				</Table.Row>
			{/each}
		</Table.Body>
	</Table.Root>
</div>
