<script lang="ts">
	import { goto } from '$app/navigation';
	import Menu from '@lucide/svelte/icons/menu';
	import { onMount } from 'svelte';
	import AppNav from '#lib/components/shell/app-nav.svelte';
	import TabBar from '#lib/components/shell/tab-bar.svelte';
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
				{/snippet}
			</MonthHeader>
			<!-- pb-20 keeps content clear of the phone tab bar. -->
			<main class="mx-auto w-full max-w-5xl flex-1 p-4 pb-20 md:pb-4">
				{@render children()}
			</main>
			<TabBar />
		</div>
	</div>
{/if}
