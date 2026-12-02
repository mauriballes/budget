<script lang="ts">
	import { useForm } from '@inertiajs/svelte';
	import Check from '@lucide/svelte/icons/check';
	import FormError from '#components/form-error.svelte';
	import MoneyInput from '#components/money-input.svelte';
	import { Button } from '#components/ui/button/index.js';
	import { shared } from '#lib/shared.svelte.js';
	import type { Category } from '#lib/types.js';

	let { category }: { category: Category } = $props();
	const form = useForm({ amount: null as number | null });

	function submit(e: SubmitEvent) {
		e.preventDefault();
		if (form.amount == null || form.amount === 0) return;
		form
			.transform((data) => ({ category_id: category.id, month: shared.month, amount: data.amount }))
			.post('/assignments', { preserveScroll: true, onSuccess: () => form.reset() });
	}
</script>

<form onsubmit={submit} class="flex flex-col items-end gap-1">
	<div class="flex items-center justify-end gap-1">
		<label for="assign-{category.id}" class="sr-only">Assign to {category.name}</label>
		<MoneyInput id="assign-{category.id}" bind:value={form.amount} class="h-8 w-20 text-right sm:w-28" />
		<Button
			type="submit"
			size="icon"
			variant="outline"
			class="size-8 shrink-0"
			aria-label="Apply to {category.name}"
			disabled={form.amount == null || form.amount === 0 || form.processing}
		>
			<Check />
		</Button>
	</div>
	<FormError errors={form.errors} class="text-xs" />
</form>
