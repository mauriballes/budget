<script lang="ts">
	import { useForm } from '@inertiajs/svelte';
	import { Button } from '#components/ui/button/index.js';
	import { formatMoney } from '#lib/money.js';
	import { toastErrors } from '#lib/notify.js';
	import { shared } from '#lib/shared.svelte.js';
	import type { Category } from '#lib/types.js';

	let { category }: { category: Category } = $props();
	const form = useForm({});
	const missing = $derived(category.target - category.assigned);

	function assignMissing() {
		form
			.transform(() => ({ category_id: category.id, month: shared.month, amount: missing }))
			.post('/assignments', toastErrors);
	}
</script>

<div class="text-muted-foreground flex flex-wrap items-center gap-x-2 text-xs tabular-nums">
	{#if missing > 0}
		<span>{formatMoney(missing)} more needed of {formatMoney(category.target)}</span>
		<Button
			size="sm"
			variant="outline"
			class="my-1 h-7 px-2 text-xs"
			aria-label="Assign {formatMoney(missing)} to {category.name}"
			disabled={form.processing}
			onclick={assignMissing}
		>
			Assign {formatMoney(missing)}
		</Button>
	{:else}
		<span>Target of {formatMoney(category.target)} met</span>
	{/if}
</div>
