<script lang="ts">
	import { useForm } from '@inertiajs/svelte';
	import { untrack } from 'svelte';
	import FormError from '#components/form-error.svelte';
	import { Button } from '#components/ui/button/index.js';
	import { Input } from '#components/ui/input/index.js';
	import { Label } from '#components/ui/label/index.js';
	import type { Budget } from '#lib/types.js';

	let { budget }: { budget: Budget } = $props();
	const form = useForm({ name: untrack(() => budget.name) });

	function rename(e: SubmitEvent) {
		e.preventDefault();
		form.patch(`/budgets/${budget.id}`, { preserveScroll: true });
	}
</script>

<form class="flex flex-wrap items-end gap-4" onsubmit={rename}>
	<div class="grid min-w-48 flex-1 gap-2">
		<Label for="budget-name">Budget name</Label>
		<Input id="budget-name" bind:value={form.name} maxlength={60} required />
	</div>
	<Button type="submit" variant="outline" disabled={form.processing || form.name.trim() === budget.name}>Rename budget</Button>
	<FormError errors={form.errors} class="w-full" />
</form>
