<script lang="ts">
	import { goto } from '$app/navigation';
	import { register } from '#lib/api/auth.js';
	import { Button } from '#lib/components/ui/button/index.js';
	import * as Card from '#lib/components/ui/card/index.js';
	import { Input } from '#lib/components/ui/input/index.js';
	import { Label } from '#lib/components/ui/label/index.js';
	import * as Tabs from '#lib/components/ui/tabs/index.js';
	import { session } from '#lib/state/session.svelte.js';

	let mode = $state<'login' | 'register'>('login');
	let email = $state('');
	let password = $state('');
	let error = $state('');
	let pending = $state(false);
	let busy = $state(false);

	async function submit(e: SubmitEvent) {
		e.preventDefault();
		error = '';
		pending = false;
		busy = true;
		try {
			if (mode === 'register') {
				const user = await register(email, password);
				if (user.status === 'pending') {
					pending = true;
					return;
				}
			}
			await session.login(email, password);
			await goto('/');
		} catch (err) {
			error = err instanceof Error ? err.message : String(err);
		} finally {
			busy = false;
		}
	}
</script>

<div class="flex min-h-dvh items-center justify-center p-4">
	<Card.Root class="w-full max-w-sm">
		<Card.Header>
			<Card.Title class="text-2xl">Budget</Card.Title>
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
					<Input id="email" type="email" autocomplete="email" bind:value={email} required />
				</div>
				<div class="grid gap-2">
					<Label for="password">Password</Label>
					<Input
						id="password"
						type="password"
						autocomplete={mode === 'login' ? 'current-password' : 'new-password'}
						minlength={8}
						bind:value={password}
						required
					/>
				</div>
				{#if error}<p role="alert" class="text-destructive text-sm">{error}</p>{/if}
				{#if pending}
					<p role="status" class="text-sm text-emerald-700">Registered. Wait for admin approval.</p>
				{/if}
				<Button type="submit" disabled={busy}>{mode === 'login' ? 'Sign in' : 'Register'}</Button>
			</form>
		</Card.Content>
	</Card.Root>
</div>
