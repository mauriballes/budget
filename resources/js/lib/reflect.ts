import { monthLabel } from '#lib/money.js';

const STEPS = [1, 1.5, 2, 3, 4, 5, 6, 8, 10];

export function chartTop(values: number[]): number {
	const most = Math.max(100, ...values);
	const power = 10 ** Math.floor(Math.log10(most));
	return (STEPS.find((step) => step * power >= most) ?? 10) * power;
}

export const axisLabel = (minor: number) => (minor / 100).toLocaleString('en-US');

export const share = (value: number, top: number) => `${Math.min(Math.max((value / top) * 100, 0), 100)}%`;

export const aboutUsual = (value: number, usual: number) => Math.abs(value - usual) * 10 <= Math.abs(usual);

export const monthName = (month: string) => monthLabel(month).split(' ')[0];

export const withoutEmoji = (name: string) => name.replace(/^[^\p{L}\p{N}]+/u, '') || name;

export const categoryHref = (id: number, month: string) => `/reflect/categories/${id}?month=${month}`;
