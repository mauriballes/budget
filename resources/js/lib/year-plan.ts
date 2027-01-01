import { monthLabel, shiftMonth, shortMonthLabel } from '#lib/money.js';
import type { YearItem } from '#lib/types.js';

export const OPEN_ENDED = 'open';

export function itemMonths(item: YearItem): string {
	const { start_month: start, end_month: end } = item;
	if (!start && !end) return 'Every month';
	if (!start) return `Until ${shortMonthLabel(end)}`;
	if (!end) return `From ${shortMonthLabel(start)}`;
	return start === end ? shortMonthLabel(start) : `${shortMonthLabel(start)} to ${shortMonthLabel(end)}`;
}

export function monthChoices(first: string, count: number, also: string[] = []) {
	const range = Array.from({ length: count }, (_, n) => shiftMonth(first, n));
	const months = [...new Set([...range, ...also.filter(Boolean)])].sort();
	return months.map((month) => ({ value: month, label: monthLabel(month) }));
}
