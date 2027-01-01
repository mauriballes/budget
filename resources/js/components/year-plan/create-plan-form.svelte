<script lang="ts">
	import { useForm } from '@inertiajs/svelte';
	import FormError from '#components/form-error.svelte';
	import MoneyInput from '#components/money-input.svelte';
	import { Button } from '#components/ui/button/index.js';
	import * as Card from '#components/ui/card/index.js';
	import { Label } from '#components/ui/label/index.js';
	import type { Currency } from '#lib/types.js';

	let { currency }: { currency: Currency } = $props();
	let income = $state<number | null>(null);
	let starting = $state<number | null>(null);
	const form = useForm({});

	function create(e: SubmitEvent) {
		e.preventDefault();
		form.transform(() => ({ currency, monthly_income: income ?? 0, starting_money: starting ?? 0 })).post('/year-plans');
	}
</script>

<Card.Root class="max-w-lg">
	<Card.Header>
		<Card.Title>Plan 12 months in {currency}</Card.Title>
		<Card.Description>
			Starts with your monthly targets and goals in {currency}. Changing the year plan never changes your budget.
		</Card.Description>
	</Card.Header>
	<Card.Content>
		<form class="grid grid-cols-2 gap-4" onsubmit={create}>
			<div class="grid gap-2">
				<Label for="year-income">Monthly income</Label>
				<MoneyInput id="year-income" bind:value={income} />
			</div>
			<div class="grid gap-2">
				<Label for="year-starting">Starting money</Label>
				<MoneyInput id="year-starting" bind:value={starting} />
			</div>
			<FormError errors={form.errors} class="col-span-2" />
			<Button type="submit" class="w-fit" disabled={form.processing}>Create plan</Button>
		</form>
	</Card.Content>
</Card.Root>
