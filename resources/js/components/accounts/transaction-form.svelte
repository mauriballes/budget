<script lang="ts">
	import { useForm } from '@inertiajs/svelte';
	import FormError from '#components/form-error.svelte';
	import { suggestCategory } from '#lib/suggest.js';
	import type { Account, Category } from '#lib/types.js';
	import CategoryPicker from '#components/category-picker.svelte';
	import DateInput from '#components/date-input.svelte';
	import FieldSelect from '#components/field-select.svelte';
	import MoneyInput from '#components/money-input.svelte';
	import { Button } from '#components/ui/button/index.js';
	import { Input } from '#components/ui/input/index.js';
	import { Label } from '#components/ui/label/index.js';
	import { today } from '#lib/money.js';
	import { toast } from 'svelte-sonner';
	import Sparkles from '@lucide/svelte/icons/sparkles';

	let { account, allCategories }: { account: Account; allCategories: Category[] } = $props();

	const RTA = 'rta';
	let direction = $state('outflow');
	let categoryId = $state('');
	let amount = $state<number | null>(null);
	let date = $state(today());
	let payee = $state('');

	const categories = $derived(allCategories.filter((c) => c.currency === account.currency && !c.hidden));
	const items = $derived([
		...(direction === 'inflow' ? [{ value: RTA, label: `Ready to Assign (${account.currency})` }] : []),
		...categories.map((c) => ({ value: String(c.id), label: c.name }))
	]);
	$effect(() => {
		if (categoryId && !items.some((i) => i.value === categoryId)) categoryId = '';
	});

	let suggesting = $state(false);
	let request = 0;
	async function suggest() {
		const mine = ++request;
		const asked = { payee, categoryId };
		suggesting = true;
		const res = await suggestCategory(asked.payee, account.currency).catch((e: Error) => {
			toast.error(e.message);
			return null;
		});
		if (mine !== request) return;
		suggesting = false;
		if (!res || payee !== asked.payee || categoryId !== asked.categoryId) return;
		const id = res.category_id == null ? '' : String(res.category_id);
		if (id && items.some((i) => i.value === id)) categoryId = id;
		else toast('No suggestion for this payee');
	}

	const form = useForm({});

	function submit(e: SubmitEvent) {
		e.preventDefault();
		if (amount == null || amount <= 0 || !categoryId) return;
		const signed = direction === 'outflow' ? -amount : amount;
		form
			.transform(() => ({
				account_id: account.id,
				category_id: categoryId === RTA ? null : Number(categoryId),
				amount: signed,
				date,
				payee
			}))
			.post('/transactions', {
				preserveScroll: true,
				onSuccess: () => {
					amount = null;
					payee = '';
					request++;
					suggesting = false;
				}
			});
	}
</script>

<form class="grid gap-4 sm:grid-cols-3 sm:items-end" onsubmit={submit}>
	<div class="grid gap-2">
		<Label for="txn-payee">Payee</Label>
		<Input id="txn-payee" bind:value={payee} />
	</div>
	<div class="grid gap-2">
		<Label for="txn-direction">Type</Label>
		<FieldSelect
			id="txn-direction"
			bind:value={direction}
			items={[
				{ value: 'outflow', label: 'Outflow (spend)' },
				{ value: 'inflow', label: 'Inflow (income)' }
			]}
		/>
	</div>
	<div class="grid gap-2">
		<Label for="txn-category">Category</Label>
		<div class="flex gap-2">
			<div class="min-w-0 flex-1"><CategoryPicker id="txn-category" bind:value={categoryId} {items} /></div>
			<Button
				type="button"
				variant="outline"
				aria-label="Suggest category"
				title="Suggest a category from the payee"
				disabled={!payee.trim() || suggesting}
				onclick={suggest}
			>
				<Sparkles class="size-4" aria-hidden="true" />
				<span class="hidden sm:inline">Suggest</span>
			</Button>
		</div>
	</div>
	<div class="grid gap-2">
		<Label for="txn-amount">Amount ({account.currency})</Label>
		<MoneyInput id="txn-amount" bind:value={amount} required />
	</div>
	<div class="grid gap-2">
		<Label for="txn-date">Date</Label>
		<DateInput id="txn-date" bind:value={date} />
	</div>
	<FormError errors={form.errors} class="sm:col-span-full" />
	<Button type="submit" disabled={!amount || amount <= 0 || !categoryId}>Save transaction</Button>
</form>
