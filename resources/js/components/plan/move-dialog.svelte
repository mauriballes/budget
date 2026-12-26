<script lang="ts">
	import * as Dialog from '#components/ui/dialog/index.js';
	import * as Tabs from '#components/ui/tabs/index.js';
	import { formatMoney, monthLabel } from '#lib/money.js';
	import { shared } from '#lib/shared.svelte.js';
	import type { Category } from '#lib/types.js';
	import MoveForm from './move-form.svelte';

	let { open = $bindable(), category, categories }: { open: boolean; category: Category; categories: Category[] } = $props();

	const done = () => (open = false);
</script>

<Dialog.Root bind:open>
	<Dialog.Content>
		<Dialog.Header>
			<Dialog.Title>{category.available > 0 ? 'Move money' : 'Add money'}: {category.name}</Dialog.Title>
			<Dialog.Description>
				{monthLabel(shared.month)} · {formatMoney(category.available, category.currency)} available
			</Dialog.Description>
		</Dialog.Header>
		{#if category.available > 0}
			<Tabs.Root value="out">
				<Tabs.List class="mb-2 w-full">
					<Tabs.Trigger value="out">Move out</Tabs.Trigger>
					<Tabs.Trigger value="in">Bring in</Tabs.Trigger>
				</Tabs.List>
				<Tabs.Content value="out"><MoveForm {category} {categories} direction="out" ondone={done} /></Tabs.Content>
				<Tabs.Content value="in"><MoveForm {category} {categories} direction="in" ondone={done} /></Tabs.Content>
			</Tabs.Root>
		{:else}
			<MoveForm {category} {categories} direction="in" ondone={done} />
		{/if}
	</Dialog.Content>
</Dialog.Root>
