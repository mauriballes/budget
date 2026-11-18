<script lang="ts">
	import { goto } from '$app/navigation';
	import InboxIcon from '@lucide/svelte/icons/inbox';
	import Menu from '@lucide/svelte/icons/menu';
	import { onMount } from 'svelte';
	import AppNav from '#lib/components/shell/app-nav.svelte';
	import MonthHeader from '#lib/components/shell/month-header.svelte';
	import { Button } from '#lib/components/ui/button/index.js';
	import * as Sheet from '#lib/components/ui/sheet/index.js';
	import { attempt } from '#lib/notify.js';
	import { budget } from '#lib/state/budget.svelte.js';
	import { session } from '#lib/state/session.svelte.js';
	import type { LayoutProps } from './$types';

	// Signed-in shell. Anyone without a session goes to /login.
	let { children }: LayoutProps = $props();
	let menuOpen = $state(false);

	onMount(async () => {
		if (!session.loaded) await session.load();
		if (!session.user) return goto('/login');
		await attempt(() => budget.refresh());
	});
</script>

{#if session.user}
	<div class="flex min-h-dvh">
		<aside class="bg-muted/40 hidden w-64 shrink-0 border-r md:block">
			<div class="sticky top-0 h-dvh"><AppNav /></div>
		</aside>
		<div class="flex min-w-0 flex-1 flex-col">
			<MonthHeader>
				{#snippet menu()}
					<Sheet.Root bind:open={menuOpen}>
						<Sheet.Trigger>
							{#snippet child({ props })}
								<Button {...props} variant="ghost" size="icon" class="md:hidden" aria-label="Open menu">
									<Menu />
								</Button>
							{/snippet}
						</Sheet.Trigger>
						<Sheet.Content side="left" class="w-72 p-0">
							<Sheet.Title class="sr-only">Menu</Sheet.Title>
							<AppNav onnavigate={() => (menuOpen = false)} />
						</Sheet.Content>
					</Sheet.Root>
					<!-- Phones: keep the daily inbox one tap away, with its draft count. -->
					<a
						href="/inbox"
						aria-label="Inbox, {budget.drafts.length} {budget.drafts.length === 1 ? 'draft' : 'drafts'}"
						class="hover:bg-muted relative inline-flex size-9 items-center justify-center rounded-md md:hidden"
					>
						<InboxIcon class="size-5" />
						{#if budget.drafts.length}
							<span class="bg-primary text-primary-foreground absolute -top-0.5 -right-0.5 min-w-4 rounded-full px-1 text-center text-[10px] leading-4 font-semibold">
								{budget.drafts.length}
							</span>
						{/if}
					</a>
				{/snippet}
			</MonthHeader>
			<main class="mx-auto w-full max-w-5xl flex-1 p-4">
				{@render children()}
			</main>
		</div>
	</div>
{/if}
