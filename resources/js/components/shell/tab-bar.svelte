<script lang="ts">
	import { inertia } from '@inertiajs/svelte';
	import InboxIcon from '@lucide/svelte/icons/inbox';
	import Landmark from '@lucide/svelte/icons/landmark';
	import PiggyBank from '@lucide/svelte/icons/piggy-bank';
	import SettingsIcon from '@lucide/svelte/icons/settings';
	import { shared } from '#lib/shared.svelte.js';
	import { cn } from '#lib/utils.js';

	const tabs = $derived([
		{ href: '/', label: 'Plan', icon: PiggyBank },
		{ href: '/inbox', label: 'Inbox', icon: InboxIcon, count: shared.inboxCount },
		{ href: '/accounts', label: 'Accounts', icon: Landmark },
		{ href: '/settings', label: 'Settings', icon: SettingsIcon }
	]);
	const active = (href: string) => (href === '/' ? shared.path === '/' : shared.path.startsWith(href));
</script>

<nav aria-label="Tabs" class="bg-background fixed inset-x-0 bottom-0 z-40 grid grid-cols-4 border-t pb-[env(safe-area-inset-bottom)] md:hidden">
	{#each tabs as tab (tab.href)}
		<a
			href={tab.href}
			use:inertia
			aria-current={active(tab.href) ? 'page' : undefined}
			aria-label={tab.count ? `${tab.label}, ${tab.count} ${tab.count === 1 ? 'draft' : 'drafts'}` : tab.label}
			class={cn(
				'flex flex-col items-center gap-0.5 py-2 text-xs',
				active(tab.href) ? 'text-foreground font-semibold' : 'text-muted-foreground'
			)}
		>
			<span class="relative">
				<tab.icon class="size-5" />
				{#if tab.count}
					<span class="bg-primary text-primary-foreground absolute -top-1.5 -right-2.5 min-w-4 rounded-full px-1 text-center text-[10px] leading-4 font-semibold">
						{tab.count}
					</span>
				{/if}
			</span>
			{tab.label}
		</a>
	{/each}
</nav>
