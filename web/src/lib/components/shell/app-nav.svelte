<script lang="ts">
	import { goto } from '$app/navigation';
	import { page } from '$app/state';
	import AccountList from '#lib/components/shell/account-list.svelte';
	import { Badge } from '#lib/components/ui/badge/index.js';
	import { Button } from '#lib/components/ui/button/index.js';
	import { attempt } from '#lib/notify.js';
	import { budget } from '#lib/state/budget.svelte.js';
	import { session } from '#lib/state/session.svelte.js';
	import { cn } from '#lib/utils.js';

	// Sidebar contents; rendered in the desktop aside and in the phone menu sheet.
	let { onnavigate }: { onnavigate?: () => void } = $props();

	const links = $derived([
		{ href: '/', label: 'Plan' },
		{ href: '/inbox', label: 'Inbox', count: budget.drafts.length },
		{ href: '/accounts', label: 'Accounts' },
		{ href: '/settings', label: 'Settings' },
		...(session.user?.is_admin ? [{ href: '/admin', label: 'Admin' }] : [])
	]);

	function active(href: string) {
		const path = page.url.pathname;
		return href === '/' ? path === '/' : path === href || path.startsWith(href + '/');
	}

	async function signOut() {
		await attempt(() => session.logout());
		budget.reset();
		await goto('/login');
	}
</script>

<div class="flex h-full flex-col gap-6 overflow-y-auto p-4">
	<div>
		<div class="text-lg font-semibold">Budget</div>
		<div class="text-muted-foreground truncate text-sm">{session.user?.email}</div>
	</div>

	<nav aria-label="Main" class="flex flex-col gap-1">
		{#each links as link (link.href)}
			<a
				href={link.href}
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
		<Button variant="outline" class="w-full" onclick={signOut}>Sign out</Button>
	</div>
</div>
