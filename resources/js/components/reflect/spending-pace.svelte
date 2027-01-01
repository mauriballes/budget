<script lang="ts">
	import * as Card from '#components/ui/card/index.js';
	import { dayLabel, formatMoney } from '#lib/money.js';
	import { aboutUsual, axisLabel, chartTop, monthName } from '#lib/reflect.js';
	import type { ReflectPace, ReflectPeriod } from '#lib/types.js';

	let { pace, period }: { pace: ReflectPace | null; period: ReflectPeriod } = $props();

	const WIDTH = 440;
	const HEIGHT = 200;
	const LEFT = 52;
	const BOTTOM = 26;

	const spent = $derived(pace?.spent.at(-1) ?? 0);
	const usual = $derived(pace?.usual[pace.spent.length - 1] ?? 0);
	const title = $derived.by(() => {
		const day = dayLabel(period.today);
		if (!pace) return 'Spending pace';
		if (aboutUsual(spent, usual)) return `Spending is about usual by ${day}`;
		return `${formatMoney(Math.abs(spent - usual), period.currency)} ${spent > usual ? 'more' : 'less'} than usual by ${day}`;
	});
	const top = $derived(chartTop([...(pace?.spent ?? []), ...(pace?.usual ?? [])]));
	const days = $derived(pace?.usual.length ?? 31);
	const x = (day: number) => LEFT + ((day - 1) / (days - 1)) * (WIDTH - LEFT - 8);
	const y = (amount: number) => HEIGHT - BOTTOM - (Math.max(amount, 0) / top) * (HEIGHT - BOTTOM - 20);
	const path = (amounts: number[]) => amounts.map((amount, n) => `${n ? 'L' : 'M'}${x(n + 1).toFixed(1)} ${y(amount).toFixed(1)}`).join('');
</script>

<Card.Root>
	<Card.Header>
		<Card.Title><h3>{title}</h3></Card.Title>
		<Card.Description class="text-xs">
			{pace ? 'Total spent by day. Usual is the median of the three months before.' : 'The comparison starts after three full months.'}
		</Card.Description>
	</Card.Header>
	{#if pace}
		<Card.Content>
			<svg
				viewBox="0 0 {WIDTH} {HEIGHT}"
				class="w-full text-xs tabular-nums"
				role="img"
				aria-label="Spent {formatMoney(spent, period.currency)} by {dayLabel(period.today)}, usually {formatMoney(usual, period.currency)}"
			>
				{#each [0, 0.5, 1] as part (part)}
					<line x1={LEFT} x2={WIDTH} y1={y(top * part)} y2={y(top * part)} class="stroke-border" />
					<text x="0" y={y(top * part) + 4} class="fill-muted-foreground">{axisLabel(top * part)}</text>
				{/each}
				<path d={path(pace.usual)} fill="none" stroke-width="1.5" stroke-linejoin="round" class="stroke-muted-foreground/70" />
				<path d={path(pace.spent)} fill="none" stroke-width="2.5" stroke-linejoin="round" class="stroke-foreground" />
				<circle cx={x(pace.spent.length)} cy={y(spent)} r="3.5" class="fill-foreground" />
				{#each [1, 10, 20, days] as day (day)}
					<text x={x(day)} y={HEIGHT - 6} text-anchor={day === 1 ? 'start' : day === days ? 'end' : 'middle'} class="fill-muted-foreground">{day}</text>
				{/each}
			</svg>
			<p class="mt-2 flex gap-4 text-xs">
				<span class="flex items-center gap-1.5"><span class="bg-foreground h-0.5 w-4"></span>{monthName(period.month)}</span>
				<span class="text-muted-foreground flex items-center gap-1.5"><span class="bg-muted-foreground/70 h-0.5 w-4"></span>Usual</span>
			</p>
		</Card.Content>
	{/if}
</Card.Root>
