<script lang="ts">
	import { useForm } from '@inertiajs/svelte';
	import { untrack } from 'svelte';
	import FieldSelect from '#components/field-select.svelte';
	import FormError from '#components/form-error.svelte';
	import MoneyInput from '#components/money-input.svelte';
	import { Button } from '#components/ui/button/index.js';
	import { Label } from '#components/ui/label/index.js';
	import { shiftMonth } from '#lib/money.js';
	import type { YearPlan } from '#lib/types.js';
	import { monthChoices } from '#lib/year-plan.js';

	let { plan, ondone, ondelete }: { plan: YearPlan; ondone: () => void; ondelete: () => void } = $props();

	let start = $state(untrack(() => plan.start_month));
	let starting = $state<number | null>(untrack(() => plan.starting_money));
	const months = $derived(monthChoices(shiftMonth(plan.start_month, -12), 36));
	const form = useForm({});

	function save(e: SubmitEvent) {
		e.preventDefault();
		form
			.transform(() => ({ start_month: start, starting_money: starting ?? 0 }))
			.patch(`/year-plans/${plan.id}`, { preserveScroll: true, onSuccess: ondone });
	}
</script>

<form class="grid grid-cols-2 gap-4" onsubmit={save}>
	<div class="grid min-w-0 gap-2">
		<Label for="year-plan-start">First month</Label>
		<FieldSelect id="year-plan-start" bind:value={start} items={months} />
	</div>
	<div class="grid gap-2">
		<Label for="year-plan-starting">Starting money</Label>
		<MoneyInput id="year-plan-starting" bind:value={starting} />
	</div>
	<p class="text-muted-foreground col-span-2 text-xs">Starting money is what you have free at the beginning of the first month.</p>
	<FormError errors={form.errors} class="col-span-2" />
	<div class="col-span-2 flex flex-wrap gap-2">
		<Button type="submit" disabled={form.processing}>Save start</Button>
		<Button variant="ghost" onclick={ondone}>Cancel</Button>
		<Button variant="destructive" class="ml-auto" onclick={ondelete}>Delete plan</Button>
	</div>
</form>
