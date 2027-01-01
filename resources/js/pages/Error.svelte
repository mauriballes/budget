<script lang="ts">
	import BrandLogo from '#components/brand-logo.svelte';
	import { Button } from '#components/ui/button/index.js';
	import * as Card from '#components/ui/card/index.js';
	import { Toaster } from '#components/ui/sonner/index.js';
	import { shared } from '#lib/shared.svelte.js';

	let { error }: { error: { status: number; message: string } } = $props();

	const plain: Record<string, string> = {
		'Not Found': 'Page not found.',
		'Server Error': 'Budget could not load this page. Try again in a minute.'
	};
	const message = $derived(plain[error.message] ?? error.message);
</script>

<svelte:head><title>{message.replace(/\.$/, '')} · Budget</title></svelte:head>

{#if shared.user}
	<p class="text-muted-foreground">{message}</p>
{:else}
	<Toaster richColors position="top-center" />
	<div class="flex min-h-dvh items-center justify-center p-4">
		<Card.Root class="w-full max-w-sm">
			<Card.Header>
				<Card.Title><BrandLogo class="text-3xl" /></Card.Title>
			</Card.Header>
			<Card.Content class="flex flex-col gap-4">
				<h1 class="font-semibold">{message}</h1>
				<Button variant="outline" href="/login">Sign in</Button>
			</Card.Content>
		</Card.Root>
	</div>
{/if}
