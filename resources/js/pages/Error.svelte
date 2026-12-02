<script lang="ts">
	import { inertia } from '@inertiajs/svelte';
	import { Toaster } from '#components/ui/sonner/index.js';
	import { shared } from '#lib/shared.svelte.js';

	let { error }: { error: { status: number; message: string } } = $props();
</script>

<svelte:head><title>{error.message} · Budget</title></svelte:head>

{#if shared.user}
	<p class="text-muted-foreground">{error.message}</p>
{:else}
	<Toaster richColors position="top-center" />
	<div class="flex min-h-dvh flex-col items-center justify-center gap-2 p-4">
		<p class="text-muted-foreground"><span class="text-foreground font-semibold">{error.status}</span> · {error.message}</p>
		<a href="/login" use:inertia class="text-sm underline">Sign in</a>
	</div>
{/if}
