<script lang="ts">
	import { changePassword } from '#lib/api/auth.js';
	import { Button } from '#lib/components/ui/button/index.js';
	import { Input } from '#lib/components/ui/input/index.js';
	import { Label } from '#lib/components/ui/label/index.js';
	import { attempt } from '#lib/notify.js';

	// Changing the password keeps this session and signs out every other one.
	let current = $state('');
	let next = $state('');
	let confirm = $state('');
	const mismatch = $derived(confirm !== '' && confirm !== next);

	async function submit(e: SubmitEvent) {
		e.preventDefault();
		if (mismatch) return;
		const ok = await attempt(() => changePassword(current, next), 'Password changed');
		if (ok === undefined) return;
		current = next = confirm = '';
	}
</script>

<form class="grid gap-4 sm:grid-cols-[1fr_1fr_1fr_auto] sm:items-end" onsubmit={submit}>
	<div class="grid gap-2">
		<Label for="current-password">Current password</Label>
		<Input id="current-password" type="password" autocomplete="current-password" bind:value={current} required />
	</div>
	<div class="grid gap-2">
		<Label for="new-password">New password</Label>
		<Input id="new-password" type="password" autocomplete="new-password" minlength={8} bind:value={next} required />
	</div>
	<div class="grid gap-2">
		<Label for="confirm-password">Confirm new password</Label>
		<Input
			id="confirm-password"
			type="password"
			autocomplete="new-password"
			aria-invalid={mismatch}
			bind:value={confirm}
			required
		/>
	</div>
	<Button type="submit" disabled={mismatch || next.length < 8}>Change password</Button>
	{#if mismatch}<p role="alert" class="text-destructive text-sm sm:col-span-4">Passwords do not match.</p>{/if}
</form>
