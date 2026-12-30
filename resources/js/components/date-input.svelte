<script lang="ts">
	import { parseDate, type DateValue } from '@internationalized/date';
	import { Button } from '#components/ui/button/index.js';
	import { Calendar } from '#components/ui/calendar/index.js';
	import * as Popover from '#components/ui/popover/index.js';
	import { today } from '#lib/money.js';
	import CalendarIcon from '@lucide/svelte/icons/calendar';

	let { id, value = $bindable(today()), emptyLabel }: { id: string; value?: string; emptyLabel?: string } = $props();

	let open = $state(false);
	const selected = $derived(value ? parseDate(value) : undefined);
	const label = $derived(
		!selected ? emptyLabel : new Date(Date.UTC(selected.year, selected.month - 1, selected.day)).toLocaleDateString('en', {
			weekday: 'short',
			day: 'numeric',
			month: 'short',
			year: 'numeric',
			timeZone: 'UTC'
		})
	);

	function pick(d: DateValue | undefined) {
		if (d) value = d.toString();
		open = false;
	}
</script>

<Popover.Root bind:open>
	<Popover.Trigger>
		{#snippet child({ props })}
			<Button {...props} {id} variant="outline" class="bg-background justify-start font-normal" aria-describedby="{id}-value">
				<CalendarIcon class="size-4" aria-hidden="true" />
				<span id="{id}-value">{label}</span>
			</Button>
		{/snippet}
	</Popover.Trigger>
	<Popover.Content
		class="max-h-(--bits-popover-content-available-height) w-auto overflow-y-auto p-0"
		align="start"
		collisionPadding={8}
	>
		<Calendar type="single" value={selected} onValueChange={pick} preventDeselect calendarLabel="Date picker" initialFocus />
		{#if emptyLabel && value}
			<Button type="button" variant="ghost" size="sm" class="mx-3 mb-3" onclick={() => ((value = ''), (open = false))}>{emptyLabel}</Button>
		{/if}
	</Popover.Content>
</Popover.Root>
