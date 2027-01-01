<script lang="ts">
	import { useForm } from '@inertiajs/svelte';
	import { untrack } from 'svelte';
	import FormError from '#components/form-error.svelte';
	import MoneyInput from '#components/money-input.svelte';
	import { Button } from '#components/ui/button/index.js';
	import { Label } from '#components/ui/label/index.js';
	import { shortMonthLabel } from '#lib/money.js';
	import type { YearPlan } from '#lib/types.js';

	let { plan, ondone }: { plan: YearPlan; ondone: () => void } = $props();

	let income = $state<number | null>(untrack(() => plan.monthly_income));
	let own = $state(untrack(() => plan.months.map((m) => ({ month: m.month, amount: m.own_income }))));
	const form = useForm({});

	function save(e: SubmitEvent) {
		e.preventDefault();
		form
			.transform(() => ({ monthly_income: income ?? 0, months: Object.fromEntries(own.map((m) => [m.month, m.amount])) }))
			.put(`/year-plans/${plan.id}/income`, { preserveScroll: true, onSuccess: ondone });
	}
</script>

<form class="grid gap-4" onsubmit={save}>
	<div class="grid gap-2">
		<Label for="year-plan-income">Monthly income</Label>
		<MoneyInput id="year-plan-income" bind:value={income} />
		<p class="text-muted-foreground text-xs">
			If you change money to another currency, count it only in the currency you end up with.
		</p>
	</div>
	<fieldset class="grid grid-cols-3 gap-x-2 gap-y-3">
		<legend class="mb-2 font-medium">Months that are different</legend>
		{#each own as m (m.month)}
			<div class="grid gap-1">
				<Label for="year-income-{m.month}" class="text-xs font-normal">{shortMonthLabel(m.month)}</Label>
				<MoneyInput id="year-income-{m.month}" bind:value={m.amount} placeholder="Same" />
			</div>
		{/each}
	</fieldset>
	<FormError errors={form.errors} />
	<div class="flex gap-2">
		<Button type="submit" disabled={form.processing}>Save income</Button>
		<Button variant="ghost" onclick={ondone}>Cancel</Button>
	</div>
</form>
