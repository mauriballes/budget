<script lang="ts">
	import { router } from '@inertiajs/svelte';
	import { Button } from '#components/ui/button/index.js';
	import * as Table from '#components/ui/table/index.js';
	import { toastErrors } from '#lib/notify.js';
	import type { ManagedUser } from '#lib/types.js';

	let { users }: { users: ManagedUser[] } = $props();

	const act = (u: ManagedUser, action: 'approve' | 'reject') => router.post(`/admin/users/${u.id}/${action}`, {}, toastErrors);
</script>

<svelte:head><title>Users · Budget</title></svelte:head>

<h2 class="mb-4 text-xl font-semibold">Users</h2>
<div class="bg-card overflow-x-auto rounded-md border">
	<Table.Root>
		<Table.Header>
			<Table.Row class="hover:bg-transparent">
				<Table.Head>Email</Table.Head>
				<Table.Head><span class="sr-only">Actions</span></Table.Head>
			</Table.Row>
		</Table.Header>
		<Table.Body>
			{#each users as u (u.id)}
				<Table.Row aria-label={u.email} class="hover:bg-transparent">
					<Table.Cell class="break-all whitespace-normal">
						{u.email}
						<div class="text-muted-foreground text-xs first-letter:uppercase">{u.status}{u.is_admin ? ', admin' : ''}</div>
					</Table.Cell>
					<Table.Cell class="text-right">
						{#if u.status === 'pending'}
							<Button size="sm" variant="outline" onclick={() => act(u, 'approve')}>Approve</Button>
							<Button size="sm" variant="ghost" onclick={() => act(u, 'reject')}>Reject</Button>
						{/if}
					</Table.Cell>
				</Table.Row>
			{/each}
		</Table.Body>
	</Table.Root>
</div>
