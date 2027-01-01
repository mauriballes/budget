<script lang="ts">
	import { inertia, router } from '@inertiajs/svelte';
	import CalendarRange from '@lucide/svelte/icons/calendar-range';
	import ChartColumn from '@lucide/svelte/icons/chart-column';
	import InboxIcon from '@lucide/svelte/icons/inbox';
	import Landmark from '@lucide/svelte/icons/landmark';
	import PiggyBank from '@lucide/svelte/icons/piggy-bank';
	import Scale from '@lucide/svelte/icons/scale';
	import SettingsIcon from '@lucide/svelte/icons/settings';
	import ShieldCheck from '@lucide/svelte/icons/shield-check';
	import BrandLogo from '#components/brand-logo.svelte';
	import AccountList from '#components/shell/account-list.svelte';
	import BudgetSwitcher from '#components/shell/budget-switcher.svelte';
	import { Badge } from '#components/ui/badge/index.js';
	import { Button } from '#components/ui/button/index.js';
	import { shared } from '#lib/shared.svelte.js';
	import { cn } from '#lib/utils.js';

	let { onnavigate }: { onnavigate?: () => void } = $props();

	const links = $derived([
		{ href: '/', label: 'Plan', icon: PiggyBank },
		{ href: '/inbox', label: 'Inbox', icon: InboxIcon, count: shared.inboxCount },
		{ href: '/accounts', label: 'Accounts', icon: Landmark },
		{ href: '/reflect', label: 'Reflect', icon: ChartColumn },
		...(shared.user?.labs.year_plan ? [{ href: '/year-plan', label: 'Year plan', icon: CalendarRange }] : []),
		...(shared.user?.labs.rebalance ? [{ href: '/rebalance', label: 'Rebalance', icon: Scale }] : []),
		{ href: '/settings', label: 'Settings', icon: SettingsIcon },
		...(shared.user?.is_admin ? [{ href: '/admin', label: 'Users', icon: ShieldCheck }] : [])
	]);

	function active(href: string) {
		const path = shared.path;
		return href === '/' ? path === '/' : path === href || path.startsWith(href + '/');
	}
</script>

<div class="flex h-full flex-col gap-6 overflow-y-auto p-4">
	<div>
		<BrandLogo class="text-xl" />
		<div class="text-muted-foreground mt-1 truncate text-sm">{shared.user?.email}</div>
	</div>

	<BudgetSwitcher {onnavigate} />

	<nav aria-label="Main" class="flex flex-col gap-1">
		{#each links as link (link.href)}
			<a
				href={link.href}
				use:inertia
				onclick={onnavigate}
				aria-current={active(link.href) ? 'page' : undefined}
				class={cn(
					'hover:bg-muted flex items-center gap-3 rounded-md px-3 py-2 text-sm font-medium',
					active(link.href) && 'bg-accent text-accent-foreground hover:bg-accent'
				)}
			>
				<link.icon class="size-4 shrink-0" aria-hidden="true" />
				{link.label}
				{#if link.count}<Badge class="ml-auto" aria-label="{link.count} drafts">{link.count}</Badge>{/if}
			</a>
		{/each}
	</nav>

	<AccountList {onnavigate} />

	<div class="mt-auto">
		<Button variant="outline" class="w-full" onclick={() => router.post('/logout')}>Sign out</Button>
	</div>
</div>
