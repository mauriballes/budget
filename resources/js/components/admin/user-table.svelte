<script lang="ts">
	import { router } from '@inertiajs/svelte';
	import { Button } from '#components/ui/button/index.js';
	import * as Table from '#components/ui/table/index.js';
	import { fullDayLabel, today } from '#lib/money.js';
	import { toastErrors } from '#lib/notify.js';
	import type { ManagedUser } from '#lib/types.js';

	let { title, users }: { title: string; users: ManagedUser[] } = $props();

	const options = { ...toastErrors, preserveScroll: true };
	const act = (u: ManagedUser, action: 'approve' | 'reject' | 'suspend') => router.post(`/admin/users/${u.id}/${action}`, {}, options);
	const restore = (u: ManagedUser) => router.delete(`/admin/users/${u.id}/suspend`, options);
</script>

<section aria-label={title}>
	<h2 class="mb-2 text-base font-medium">{title}</h2>
	<div class="bg-card overflow-x-auto rounded-md border">
		<Table.Root>
			<Table.Header>
				<Table.Row class="hover:bg-transparent">
					<Table.Head>Email</Table.Head>
					<Table.Head class="w-40 max-sm:hidden">Registered</Table.Head>
					<Table.Head class="w-48"><span class="sr-only">Actions</span></Table.Head>
				</Table.Row>
			</Table.Header>
			<Table.Body>
				{#each users as u (u.id)}
					{@const registered = fullDayLabel(today(new Date(u.created_at)))}
					<Table.Row aria-label={u.email} class="hover:bg-transparent">
						<Table.Cell class="break-all whitespace-normal">
							{u.email}
							<div class="text-muted-foreground text-xs first-letter:uppercase">{u.status}{u.is_admin ? ', admin' : ''}</div>
							<div class="text-muted-foreground text-xs sm:hidden">Registered {registered}</div>
						</Table.Cell>
						<Table.Cell class="max-sm:hidden">{registered}</Table.Cell>
						<Table.Cell class="text-right">
							{#if u.status === 'pending'}
								<Button size="sm" variant="outline" onclick={() => act(u, 'approve')}>Approve</Button>
								<Button size="sm" variant="ghost" onclick={() => act(u, 'reject')}>Reject</Button>
							{:else if u.status === 'rejected'}
								<Button size="sm" variant="outline" onclick={() => act(u, 'approve')}>Approve</Button>
							{:else if u.status === 'suspended'}
								<Button size="sm" variant="outline" onclick={() => restore(u)}>Restore</Button>
							{:else if !u.is_admin}
								<Button size="sm" variant="ghost" onclick={() => act(u, 'suspend')}>Suspend</Button>
							{/if}
						</Table.Cell>
					</Table.Row>
				{/each}
			</Table.Body>
		</Table.Root>
	</div>
</section>
