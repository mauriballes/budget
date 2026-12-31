<script lang="ts">
	import { useForm } from '@inertiajs/svelte';
	import FormError from '#components/form-error.svelte';
	import { Button } from '#components/ui/button/index.js';
	import { Input } from '#components/ui/input/index.js';
	import { Label } from '#components/ui/label/index.js';
	import type { Budget } from '#lib/types.js';

	let { budget }: { budget: Budget } = $props();
	const form = useForm({ name: '' });

	function destroy(e: SubmitEvent) {
		e.preventDefault();
		form.delete(`/budgets/${budget.id}`, { preserveScroll: 'errors' });
	}
</script>

<form class="flex flex-wrap items-end gap-4" onsubmit={destroy}>
	<div class="grid min-w-48 flex-1 gap-2">
		<Label for="delete-budget-name" class="block leading-normal break-words">Type {budget.name} to confirm</Label>
		<Input id="delete-budget-name" bind:value={form.name} autocomplete="off" required />
	</div>
	<Button type="submit" variant="destructive" disabled={form.processing || form.name.trim() !== budget.name}>Delete budget</Button>
	<FormError errors={form.errors} class="w-full" />
</form>
