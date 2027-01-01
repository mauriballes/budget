<script lang="ts">
	import * as Table from '#components/ui/table/index.js';
	import { formatMoney, shortMonthLabel } from '#lib/money.js';
	import { shared } from '#lib/shared.svelte.js';
	import type { YearItem, YearMonth, YearPlan } from '#lib/types.js';
	import { cn } from '#lib/utils.js';

	let { plan, onitem, onincome }: { plan: YearPlan; onitem: (item: YearItem) => void; onincome: () => void } = $props();

	const tone = (amount: number) => (amount < 0 ? 'text-destructive' : amount === 0 ? 'text-muted-foreground' : '');
	const TOTALS: { label: string; of: (m: YearMonth) => number }[] = [
		{ label: 'Left', of: (m) => m.left },
		{ label: 'Running total', of: (m) => m.running_total }
	];
	const cell = 'px-1.5 text-right text-xs tabular-nums last:pr-3';
	const heading = 'bg-card sticky left-0 max-w-44 truncate pl-3';
	const rowHeading = cn(heading, 'transition-colors group-hover:bg-[color-mix(in_oklab,var(--muted)_50%,var(--card))]');
</script>

{#snippet name(text: string, onedit: () => void)}
	<Table.Head scope="row" class={rowHeading} title={text}>
		{#if shared.canEdit}
			<button
				type="button"
				class="focus-visible:ring-ring/50 max-w-full cursor-pointer truncate rounded-sm align-middle outline-none focus-visible:ring-3"
				onclick={(e) => (e.stopPropagation(), onedit())}>{text}</button
			>
		{:else}{text}{/if}
	</Table.Head>
{/snippet}

<div class="bg-card overflow-x-auto rounded-md border">
	<Table.Root aria-label="Year plan in {plan.currency}">
		<Table.Header>
			<Table.Row>
				<Table.Head class={cn(heading, 'pb-2 align-bottom')}>Item</Table.Head>
				{#each plan.months as m, n (m.month)}
					{@const [short, year] = shortMonthLabel(m.month).split(' ')}
					<Table.Head class="h-12 px-1.5 pb-2 text-right align-bottom last:pr-3" aria-label="{short} {year}">
						{#if n === 0 || short === 'Jan'}<span class="text-muted-foreground block text-xs font-normal">{year}</span>{/if}
						{short}
					</Table.Head>
				{/each}
			</Table.Row>
		</Table.Header>
		<Table.Body>
			<Table.Row class={cn('group', shared.canEdit && 'cursor-pointer')} onclick={shared.canEdit ? onincome : undefined}>
				{@render name('Income', onincome)}
				{#each plan.months as m (m.month)}
					<Table.Cell class={cn(cell, 'text-income')}>{formatMoney(m.income)}</Table.Cell>
				{/each}
			</Table.Row>
			{#each plan.items as item (item.id)}
				<Table.Row class={cn('group', shared.canEdit && 'cursor-pointer')} onclick={shared.canEdit ? () => onitem(item) : undefined}>
					{@render name(item.name, () => onitem(item))}
					{#each item.months as amount, n (n)}
						<Table.Cell class={cell}>
							{#if amount !== null}<span class="bg-muted -mx-1 block rounded-md p-1">{formatMoney(amount)}</span>{/if}
						</Table.Cell>
					{/each}
				</Table.Row>
			{/each}
			{#each TOTALS as total (total.label)}
				<Table.Row class="group">
					<Table.Head scope="row" class={cn(rowHeading, 'font-semibold')}>{total.label}</Table.Head>
					{#each plan.months as m (m.month)}
						{@const amount = total.of(m)}
						<Table.Cell
							class={cn(cell, 'font-semibold', tone(amount), total.label === 'Running total' && amount < 0 && 'bg-destructive/10')}
						>
							{formatMoney(amount)}
						</Table.Cell>
					{/each}
				</Table.Row>
			{/each}
		</Table.Body>
	</Table.Root>
</div>
