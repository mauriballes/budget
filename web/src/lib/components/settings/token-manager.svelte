<script lang="ts">
	import { onMount } from 'svelte';
	import { toast } from 'svelte-sonner';
	import { createToken, deleteToken, listTokens } from '#lib/api/tokens.js';
	import type { Token } from '#lib/api/types.js';
	import { Button } from '#lib/components/ui/button/index.js';
	import { Input } from '#lib/components/ui/input/index.js';
	import { Label } from '#lib/components/ui/label/index.js';
	import { attempt } from '#lib/notify.js';

	// Agent tokens for POST /v1/notes. The plain token is shown once, right after creation.
	let tokens = $state<Token[]>([]);
	let name = $state('agent');
	let created = $state('');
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

	const load = async () => {
		const t = await attempt(listTokens);
		if (t) tokens = t;
	};
	onMount(load);

	async function create(e: SubmitEvent) {
		e.preventDefault();
		const t = await attempt(() => createToken(name));
		if (!t) return;
		created = t.token;
		copied = false;
		await load();
	}

	async function remove(t: Token) {
		if ((await attempt(() => deleteToken(t.id), `Revoked ${t.name}`)) === undefined) return;
		await load();
	}
</script>

<div class="flex flex-col gap-4">
	<form class="flex flex-wrap items-end gap-4" onsubmit={create}>
		<div class="grid min-w-48 flex-1 gap-2">
			<Label for="token-name">Token name</Label>
			<Input id="token-name" bind:value={name} />
		</div>
		<Button type="submit">New token</Button>
	</form>

	{#if created}
		<div role="status" class="rounded-md border border-amber-300 bg-amber-50 p-3 text-sm dark:bg-amber-950/30">
			<p class="mb-1 font-medium">Copy this token now. It will not be shown again.</p>
			<code aria-label="New token" class="break-all">{created}</code>
			<div class="mt-2 flex gap-2">
				<Button size="sm" onclick={copy}>{copied ? 'Copied' : 'Copy'}</Button>
				<Button size="sm" variant="ghost" onclick={() => (created = '')}>Hide</Button>
			</div>
		</div>
	{/if}

	<ul class="divide-y rounded-md border" aria-label="Agent tokens">
		{#each tokens as t (t.id)}
			<li class="flex items-center justify-between gap-2 p-3 text-sm">
				<span><span class="font-medium">{t.name}</span> <code class="text-muted-foreground">{t.prefix}…</code></span>
				<Button variant="ghost" size="sm" aria-label="Revoke {t.name}" onclick={() => remove(t)}>Revoke</Button>
			</li>
		{:else}
			<li class="text-muted-foreground p-3 text-sm">No tokens yet.</li>
		{/each}
	</ul>
</div>
