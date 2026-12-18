<script lang="ts">
	import Menu from '@lucide/svelte/icons/menu';
	import type { Snippet } from 'svelte';
	import AppNav from '#components/shell/app-nav.svelte';
	import MonthHeader from '#components/shell/month-header.svelte';
	import TabBar from '#components/shell/tab-bar.svelte';
	import { Button } from '#components/ui/button/index.js';
	import * as Sheet from '#components/ui/sheet/index.js';
	import { Toaster } from '#components/ui/sonner/index.js';

	let { children }: { children: Snippet } = $props();
	let menuOpen = $state(false);
</script>

<Toaster richColors position="top-center" />
<div class="flex min-h-dvh">
	<aside class="bg-sidebar hidden w-64 shrink-0 border-r md:block">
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
		<main class="mx-auto w-full max-w-5xl flex-1 p-4 pb-[calc(5rem+env(safe-area-inset-bottom))] md:pb-4">
			{@render children()}
		</main>
		<TabBar />
	</div>
</div>
