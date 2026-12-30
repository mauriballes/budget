<script lang="ts">
	import { useForm } from '@inertiajs/svelte';
	import FormError from '#components/form-error.svelte';
	import { Button } from '#components/ui/button/index.js';
	import { Input } from '#components/ui/input/index.js';
	import { Label } from '#components/ui/label/index.js';

	let current = $state('');
	let next = $state('');
	let confirm = $state('');
	const mismatch = $derived(confirm !== '' && confirm !== next);

	const form = useForm({});

	function submit(e: SubmitEvent) {
		e.preventDefault();
		if (mismatch) return;
		form
			.transform(() => ({ current_password: current, new_password: next }))
			.put('/settings/password', { preserveScroll: true, onSuccess: () => (current = next = confirm = '') });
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
	<Button type="submit" variant="outline" disabled={mismatch || next.length < 8 || form.processing}>Change password</Button>
	{#if mismatch}<p role="alert" class="text-destructive text-sm sm:col-span-4">Passwords do not match.</p>{/if}
	<FormError errors={form.errors} class="sm:col-span-4" />
</form>
