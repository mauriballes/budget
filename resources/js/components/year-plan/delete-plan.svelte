<script lang="ts">
	import { router } from '@inertiajs/svelte';
	import { Button } from '#components/ui/button/index.js';
	import { toastErrors } from '#lib/notify.js';
	import type { YearPlan } from '#lib/types.js';

	let { plan, ondone }: { plan: YearPlan; ondone: () => void } = $props();

	const remove = () => router.delete(`/year-plans/${plan.id}`, { ...toastErrors, onSuccess: ondone });
</script>

<div class="grid gap-4">
	<p>
		Your budget and the other currency's plan stay as they are. Creating this one again copies your targets and goals as they are
		then.
	</p>
	<div class="flex gap-2">
		<Button variant="destructive" onclick={remove}>Delete plan</Button>
		<Button variant="ghost" onclick={ondone}>Keep plan</Button>
	</div>
</div>
