<script lang="ts">
	import { page, router, useForm } from '@inertiajs/svelte';
	import FieldSelect from '#components/field-select.svelte';
	import FormError from '#components/form-error.svelte';
	import { toastErrors } from '#lib/notify.js';
	import { toast } from 'svelte-sonner';
	import type { Token } from '#lib/types.js';
	import { Badge } from '#components/ui/badge/index.js';
	import { Button } from '#components/ui/button/index.js';
	import { Input } from '#components/ui/input/index.js';
	import { Label } from '#components/ui/label/index.js';

	let { tokens }: { tokens: Token[] } = $props();
	const form = useForm({});
	const PERMISSIONS = [
		{ value: 'notes', label: 'Notes only' },
		{ value: 'full', label: 'Full access' }
	];
	let name = $state('agent');
	let permission = $state('notes');
	let hidden = $state<string | null>(null);
	const flashed = $derived((page.flash as { token?: string }).token ?? '');
	const created = $derived(flashed && flashed !== hidden ? flashed : '');
	let copied = $state(false);

	async function copy() {
		try {
			await navigator.clipboard.writeText(created);
			copied = true;
			toast.success('Token copied');
		} catch {
			toast.error('Could not copy. Select the token and copy it by hand.');
		}
	}

	function create(e: SubmitEvent) {
		e.preventDefault();
		form.transform(() => ({ name, permission })).post('/tokens', { preserveScroll: true, onSuccess: () => (copied = false) });
	}

	function remove(t: Token) {
		router.delete(`/tokens/${t.id}`, toastErrors);
	}
</script>

<div class="flex flex-col gap-4">
	<form class="flex flex-wrap items-end gap-4" onsubmit={create}>
		<div class="grid min-w-48 flex-1 gap-2">
			<Label for="token-name">Token name</Label>
			<Input id="token-name" bind:value={name} />
		</div>
		<div class="grid w-36 gap-2">
			<Label for="token-permission">Permission</Label>
			<FieldSelect id="token-permission" bind:value={permission} items={PERMISSIONS} />
		</div>
		<Button type="submit" disabled={form.processing}>New token</Button>
		<FormError errors={form.errors} class="w-full" />
	</form>

	{#if created}
		<div role="status" class="rounded-md border-warning/40 bg-warning/10 border p-3 text-sm">
			<p class="mb-1 font-medium">Copy this token now. It will not be shown again.</p>
			<code aria-label="New token" class="break-all">{created}</code>
			<div class="mt-2 flex gap-2">
				<Button size="sm" onclick={copy}>{copied ? 'Copied' : 'Copy'}</Button>
				<Button size="sm" variant="ghost" onclick={() => (hidden = created)}>Hide</Button>
			</div>
		</div>
	{/if}

	<ul class="divide-y rounded-md border" aria-label="Agent tokens">
		{#each tokens as t (t.id)}
			<li class="flex items-center justify-between gap-2 p-3 text-sm">
				<span class="flex flex-wrap items-center gap-2">
					<span class="font-medium">{t.name}</span>
					<code class="text-muted-foreground">{t.prefix}…</code>
					<Badge variant={t.permission === 'full' ? 'default' : 'secondary'}>
						{PERMISSIONS.find((p) => p.value === t.permission)?.label}
					</Badge>
				</span>
				<Button variant="ghost" size="sm" aria-label="Revoke {t.name}" onclick={() => remove(t)}>Revoke</Button>
			</li>
		{:else}
			<li class="text-muted-foreground p-3 text-sm">No tokens yet.</li>
		{/each}
	</ul>
</div>
