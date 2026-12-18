<script lang="ts">
	import { useForm, usePage } from '@inertiajs/svelte';
	import BrandLogo from '#components/brand-logo.svelte';
	import { Button } from '#components/ui/button/index.js';
	import * as Card from '#components/ui/card/index.js';
	import { Input } from '#components/ui/input/index.js';
	import { Label } from '#components/ui/label/index.js';
	import { Toaster } from '#components/ui/sonner/index.js';
	import * as Tabs from '#components/ui/tabs/index.js';

	const page = usePage();
	let mode = $state<'login' | 'register'>('login');
	const form = useForm({ email: '', password: '' });
	const pending = $derived(page.flash.registered === true);

	function submit(e: SubmitEvent) {
		e.preventDefault();
		form.clearErrors();
		form.post(mode === 'login' ? '/login' : '/register', { preserveScroll: true });
	}
</script>

<svelte:head><title>Sign in · Budget</title></svelte:head>

<Toaster richColors position="top-center" />
<div class="flex min-h-dvh items-center justify-center p-4">
	<Card.Root class="w-full max-w-sm">
		<Card.Header>
			<Card.Title><BrandLogo class="text-3xl" /></Card.Title>
			<Card.Description>Give every boliviano and dollar a job. Agents write in; you confirm.</Card.Description>
		</Card.Header>
		<Card.Content>
			<Tabs.Root bind:value={mode} class="mb-4">
				<Tabs.List class="w-full">
					<Tabs.Trigger value="login">Sign in</Tabs.Trigger>
					<Tabs.Trigger value="register">Register</Tabs.Trigger>
				</Tabs.List>
			</Tabs.Root>
			<form class="flex flex-col gap-4" onsubmit={submit}>
				<div class="grid gap-2">
					<Label for="email">Email</Label>
					<Input id="email" type="email" autocomplete="email" bind:value={form.email} required />
				</div>
				<div class="grid gap-2">
					<Label for="password">Password</Label>
					<Input
						id="password"
						type="password"
						autocomplete={mode === 'login' ? 'current-password' : 'new-password'}
						minlength={8}
						bind:value={form.password}
						required
					/>
				</div>
				{#if form.errors.email || form.errors.password}
					<p role="alert" class="text-destructive text-sm">{form.errors.email ?? form.errors.password}</p>
				{/if}
				{#if pending && mode === 'register'}
					<p role="status" class="text-income text-sm">Registered. Wait for admin approval.</p>
				{/if}
				<Button type="submit" disabled={form.processing}>{mode === 'login' ? 'Sign in' : 'Register'}</Button>
			</form>
		</Card.Content>
	</Card.Root>
</div>
