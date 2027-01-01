<script lang="ts">
	import { page, router, useForm } from '@inertiajs/svelte';
	import { toast } from 'svelte-sonner';
	import FieldSelect from '#components/field-select.svelte';
	import FormError from '#components/form-error.svelte';
	import { Button } from '#components/ui/button/index.js';
	import { Input } from '#components/ui/input/index.js';
	import { Label } from '#components/ui/label/index.js';
	import { fullDayLabel } from '#lib/money.js';
	import { toastErrors } from '#lib/notify.js';
	import type { Invitation, Member } from '#lib/types.js';

	let { members, invitations }: { members: Member[]; invitations: Invitation[] } = $props();

	const ACCESS = [
		{ value: 'view', label: 'Can view' },
		{ value: 'edit', label: 'Can edit' }
	];
	const label = (access: string) => ACCESS.find((a) => a.value === access)?.label;
	const STATUS = { active: '', pending: ', waiting for admin approval', rejected: ', account rejected', suspended: ', account suspended' };
	const form = useForm({ email: '', access: 'view' });
	const created = $derived((page.flash as { invitation?: { email: string; link: string } }).invitation);

	function invite(e: SubmitEvent) {
		e.preventDefault();
		form.post('/invitations', { preserveScroll: true, onSuccess: () => form.reset() });
	}

	async function copy(link: string) {
		try {
			await navigator.clipboard.writeText(link);
			toast.success('Link copied');
		} catch {
			toast.error('Could not copy. Select the link and copy it by hand.');
		}
	}

	const toggle = (m: Member) =>
		router.patch(`/members/${m.user_id}`, { access: m.access === 'edit' ? 'view' : 'edit' }, toastErrors);
</script>

<div class="flex flex-col gap-4">
	<form class="flex flex-wrap items-end gap-4" onsubmit={invite}>
		<div class="grid min-w-48 flex-1 gap-2">
			<Label for="invite-email">Email</Label>
			<Input id="invite-email" type="email" bind:value={form.email} required />
		</div>
		<div class="grid w-36 gap-2">
			<Label for="invite-access">Access</Label>
			<FieldSelect id="invite-access" bind:value={form.access} items={ACCESS} />
		</div>
		<Button type="submit" variant="outline" disabled={form.processing}>Create link</Button>
		<FormError errors={form.errors} class="w-full" />
	</form>

	{#if created}
		<div role="status" class="border-warning/40 bg-warning/10 rounded-md border p-3 text-sm">
			<p class="mb-1 font-medium break-words">Send this link to {created.email}. It will not be shown again.</p>
			<code aria-label="Invitation link" class="break-all">{created.link}</code>
			<div class="mt-2"><Button size="sm" onclick={() => copy(created.link)}>Copy link</Button></div>
		</div>
	{/if}

	<ul class="divide-y" aria-label="People with access">
		{#each members as m (m.user_id)}
			<li class="flex flex-wrap items-center justify-between gap-2 py-2 text-sm">
				<span class="min-w-0 break-words">
					<span class="font-medium">{m.email}</span>
					<span class="text-muted-foreground ml-1">{label(m.access)}{STATUS[m.status]}</span>
				</span>
				<span class="flex gap-1">
					<Button variant="ghost" size="sm" aria-label="{m.access === 'edit' ? 'Make view only' : 'Allow editing'}: {m.email}" onclick={() => toggle(m)}>
						{m.access === 'edit' ? 'Make view only' : 'Allow editing'}
					</Button>
					<Button variant="ghost" size="sm" aria-label="Remove {m.email}" onclick={() => router.delete(`/members/${m.user_id}`, toastErrors)}>
						Remove
					</Button>
				</span>
			</li>
		{/each}
		{#each invitations as i (i.id)}
			<li class="flex flex-wrap items-center justify-between gap-2 py-2 text-sm">
				<span class="min-w-0 break-words">
					<span class="font-medium">{i.email}</span>
					<span class="text-muted-foreground ml-1">{label(i.access)}, invited until {fullDayLabel(i.expires_at.slice(0, 10))}</span>
				</span>
				<Button variant="ghost" size="sm" aria-label="Cancel invitation for {i.email}" onclick={() => router.delete(`/invitations/${i.id}`, toastErrors)}>
					Cancel
				</Button>
			</li>
		{/each}
		{#if !members.length && !invitations.length}
			<li class="text-muted-foreground py-2 text-sm">Only you can open this budget.</li>
		{/if}
	</ul>
</div>
