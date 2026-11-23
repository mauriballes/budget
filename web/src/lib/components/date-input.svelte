<script lang="ts">
	import { parseDate, type DateValue } from '@internationalized/date';
	import { Button } from '#lib/components/ui/button/index.js';
	import { Calendar } from '#lib/components/ui/calendar/index.js';
	import * as Popover from '#lib/components/ui/popover/index.js';
	import { today } from '#lib/money.js';
	import CalendarIcon from '@lucide/svelte/icons/calendar';

	// A date field: a button showing the day that opens a calendar. The value
	// stays a YYYY-MM-DD string. Dates are calendar dates (no time of day), so
	// nothing shifts across time zones. `id` lets a <Label for> name the button.
	let { id, value = $bindable(today()) }: { id: string; value?: string } = $props();

	let open = $state(false);
	const selected = $derived(parseDate(value));
	const label = $derived(
		new Date(Date.UTC(selected.year, selected.month - 1, selected.day)).toLocaleDateString('en', {
			weekday: 'short',
			day: 'numeric',
			month: 'short',
			year: 'numeric',
			timeZone: 'UTC'
		})
	);

	function pick(d: DateValue | undefined) {
		if (!d) return; // clicking the chosen day again keeps it
		value = d.toString();
		open = false;
	}
</script>

<Popover.Root bind:open>
	<Popover.Trigger>
		{#snippet child({ props })}
			<Button {...props} {id} variant="outline" class="bg-background justify-start font-normal">
				<CalendarIcon class="size-4" aria-hidden="true" />
				{label}
			</Button>
		{/snippet}
	</Popover.Trigger>
	<Popover.Content class="w-auto p-0" align="start">
		<Calendar type="single" value={selected} onValueChange={pick} calendarLabel="Date picker" initialFocus />
	</Popover.Content>
</Popover.Root>
