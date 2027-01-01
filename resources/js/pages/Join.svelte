<script lang="ts">
	import { page, router, useForm } from '@inertiajs/svelte';
	import BrandLogo from '#components/brand-logo.svelte';
	import FormError from '#components/form-error.svelte';
	import { Button } from '#components/ui/button/index.js';
	import * as Card from '#components/ui/card/index.js';
	import { Input } from '#components/ui/input/index.js';
	import { Label } from '#components/ui/label/index.js';
	import { shared } from '#lib/shared.svelte.js';
	import type { Invitation } from '#lib/types.js';

	let {
		invitation,
		hasAccount = false,
		canRegister = false
	}: { invitation: Invitation | null; hasAccount?: boolean; canRegister?: boolean } = $props();
	const form = useForm({ password: '' });
	const registered = $derived(page.flash.registered === true);
	const wrongUser = $derived(!!shared.user && shared.user.email.toLowerCase() !== invitation?.email.toLowerCase());

	function join(e: SubmitEvent) {
		e.preventDefault();
		form.post(page.url);
	}
</script>

<svelte:head><title>Join a budget · Budget</title></svelte:head>

<div class="flex min-h-dvh items-center justify-center p-4">
	<Card.Root class="w-full max-w-sm">
		<Card.Header>
			<Card.Title><BrandLogo class="text-3xl" /></Card.Title>
		</Card.Header>
		<Card.Content class="flex flex-col gap-4">
			{#if registered}
				<div role="status" class="grid gap-1">
					<h1 class="font-semibold">Account created</h1>
					<p class="text-muted-foreground text-sm">You can open the budget after an admin approves you.</p>
				</div>
				<Button variant="outline" href="/login">Go to sign in</Button>
			{:else if !invitation}
				<h1 class="font-semibold">This invitation is no longer valid</h1>
				<p class="text-muted-foreground text-sm">It was used, cancelled, or expired. Ask the budget's owner for a new link.</p>
				<Button variant="outline" href="/">Open Budget</Button>
			{:else}
				<div class="grid gap-1">
					<h1 class="font-semibold break-words">Join {invitation.budget_name}</h1>
					<p class="text-muted-foreground text-sm break-words">
						{invitation.owner_email} invited {invitation.email} to {invitation.access} this budget.
					</p>
				</div>
				{#if wrongUser}
					<p class="text-sm break-words">
						You are signed in as {shared.user?.email}. Sign out, then open this link again.
					</p>
					<Button variant="outline" onclick={() => router.post('/logout')}>Sign out</Button>
				{:else if !shared.user && !hasAccount && !canRegister}
					<p class="text-sm">Signups are closed, so you can't create an account right now. Ask the budget's owner for help.</p>
				{:else}
					<form class="flex flex-col gap-4" onsubmit={join}>
						{#if !shared.user}
							<div class="grid gap-2">
								<Label for="email">Email</Label>
								<Input id="email" type="email" autocomplete="username" value={invitation.email} readonly />
							</div>
							<div class="grid gap-2">
								<Label for="password">{hasAccount ? 'Your password' : 'Choose a password'}</Label>
								<Input
									id="password"
									type="password"
									autocomplete={hasAccount ? 'current-password' : 'new-password'}
									minlength={8}
									bind:value={form.password}
									required
								/>
							</div>
						{/if}
						<FormError errors={form.errors} />
						<Button type="submit" disabled={form.processing}>
							{shared.user ? 'Join budget' : hasAccount ? 'Sign in and join' : 'Create account and ask for approval'}
						</Button>
					</form>
				{/if}
			{/if}
		</Card.Content>
	</Card.Root>
</div>
