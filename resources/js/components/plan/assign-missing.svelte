<script lang="ts">
	import { useForm } from '@inertiajs/svelte';
	import { Button } from '#components/ui/button/index.js';
	import { formatMoney } from '#lib/money.js';
	import { toastErrors } from '#lib/notify.js';
	import { shared } from '#lib/shared.svelte.js';
	import type { Category } from '#lib/types.js';

	let { category, amount }: { category: Category; amount: number } = $props();
	const form = useForm({});

	function assign() {
		form.transform(() => ({ category_id: category.id, month: shared.month, amount })).post('/assignments', toastErrors);
	}
</script>

{#if shared.canEdit}
	<Button
		size="sm"
		variant="outline"
		class="my-1 h-7 px-2 text-xs"
		aria-label="Assign {formatMoney(amount)} to {category.name}"
		disabled={form.processing}
		onclick={assign}
	>
		Assign {formatMoney(amount)}
	</Button>
{/if}
