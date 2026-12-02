<script lang="ts">
	import { inertia, router } from '@inertiajs/svelte';
	import AccountList from '#components/shell/account-list.svelte';
	import { Badge } from '#components/ui/badge/index.js';
	import { Button } from '#components/ui/button/index.js';
	import { shared } from '#lib/shared.svelte.js';
	import { cn } from '#lib/utils.js';

	let { onnavigate }: { onnavigate?: () => void } = $props();

	const links = $derived([
		{ href: '/', label: 'Plan' },
		{ href: '/inbox', label: 'Inbox', count: shared.inboxCount },
		{ href: '/accounts', label: 'Accounts' },
		{ href: '/settings', label: 'Settings' },
		...(shared.user?.is_admin ? [{ href: '/admin', label: 'Admin' }] : [])
	]);

	function active(href: string) {
		const path = shared.path;
		return href === '/' ? path === '/' : path === href || path.startsWith(href + '/');
	}
</script>

<div class="flex h-full flex-col gap-6 overflow-y-auto p-4">
	<div>
		<div class="text-lg font-semibold">Budget</div>
		<div class="text-muted-foreground truncate text-sm">{shared.user?.email}</div>
	</div>

	<nav aria-label="Main" class="flex flex-col gap-1">
		{#each links as link (link.href)}
			<a
				href={link.href}
				use:inertia
				onclick={onnavigate}
				aria-current={active(link.href) ? 'page' : undefined}
				class={cn(
					'hover:bg-muted flex items-center justify-between rounded-md px-3 py-2 text-sm font-medium',
					active(link.href) && 'bg-muted'
				)}
			>
				{link.label}
				{#if link.count}<Badge aria-label="{link.count} drafts">{link.count}</Badge>{/if}
			</a>
		{/each}
	</nav>

	<AccountList {onnavigate} />

	<div class="mt-auto">
		<Button variant="outline" class="w-full" onclick={() => router.post('/logout')}>Sign out</Button>
	</div>
</div>
