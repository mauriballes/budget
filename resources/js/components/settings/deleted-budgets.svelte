<script lang="ts">
	import { router } from '@inertiajs/svelte';
	import { Button } from '#components/ui/button/index.js';
	import { fullDayLabel } from '#lib/money.js';
	import { toastErrors } from '#lib/notify.js';
	import type { DeletedBudget } from '#lib/types.js';

	let { budgets }: { budgets: DeletedBudget[] } = $props();
</script>

<ul class="divide-y" aria-label="Deleted budgets">
	{#each budgets as b (b.id)}
		<li class="flex flex-wrap items-center justify-between gap-2 py-2 text-sm">
			<span class="min-w-0 break-words">
				<span class="font-medium">{b.name}</span>
				<span class="text-muted-foreground ml-1">Can be restored until {fullDayLabel(b.restorable_until)}</span>
			</span>
			<Button variant="outline" size="sm" aria-label="Restore {b.name}" onclick={() => router.post(`/budgets/${b.id}/restore`, {}, toastErrors)}>
				Restore
			</Button>
		</li>
	{/each}
</ul>
