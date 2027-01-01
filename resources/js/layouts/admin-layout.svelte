<script lang="ts">
	import { inertia } from '@inertiajs/svelte';
	import type { Snippet } from 'svelte';
	import BrandLogo from '#components/brand-logo.svelte';
	import { Button } from '#components/ui/button/index.js';
	import { Toaster } from '#components/ui/sonner/index.js';
	import { shared } from '#lib/shared.svelte.js';
	import { cn } from '#lib/utils.js';

	let { children }: { children: Snippet } = $props();

	const links = [
		{ href: '/admin', label: 'Users' },
		{ href: '/admin/platform', label: 'Platform' }
	];
</script>

<Toaster richColors position="top-center" />
<header class="bg-sidebar border-b">
	<div class="mx-auto flex w-full max-w-5xl flex-wrap items-center gap-x-6 gap-y-3 px-4 py-3">
		<div class="flex items-center gap-2">
			<BrandLogo class="text-xl" />
			<span class="text-muted-foreground text-sm">Admin</span>
		</div>
		<nav aria-label="Admin" class="flex gap-1 max-sm:order-last max-sm:w-full">
			{#each links as link (link.href)}
				<a
					href={link.href}
					use:inertia
					aria-current={shared.path === link.href ? 'page' : undefined}
					class={cn(
						'hover:bg-muted rounded-md px-3 py-2 text-sm font-medium',
						shared.path === link.href && 'bg-accent text-accent-foreground hover:bg-accent'
					)}
				>
					{link.label}
				</a>
			{/each}
		</nav>
		<Button variant="outline" href="/" class="ml-auto">Back to budget</Button>
	</div>
</header>
<main class="mx-auto w-full max-w-5xl p-4">
	{@render children()}
</main>
