import { RTA } from '#components/money-place-picker.svelte';
import type { Category, Currency, Group } from '#lib/types.js';

export type Line = { from: string; amount: number | null };
export type Draft = { lines: Record<string, Line[]>; added: string[] };
export type Place = { key: string; name: string; available: number; need: number; category?: Category };
export type Row = { place: Place; lines: Line[] };
export type Move = { from: number; to: number; amount: number };

export const emptyDraft = (): Draft => ({ lines: {}, added: [] });

export const missingTarget = (c: Category) => (c.hidden ? 0 : Math.max(c.target - c.assigned, 0));
export const missingGoal = (c: Category) => (c.hidden ? 0 : (c.goal_progress?.needed ?? 0));

export function placesIn(groups: Group[], currency: Currency, readyToAssign: number): Place[] {
	const categories = groups.flatMap((g) => g.categories).filter((c) => c.currency === currency);
	return [
		{ key: RTA, name: 'Ready to Assign', available: readyToAssign, need: Math.max(-readyToAssign, 0) },
		...categories.map((c) => ({
			key: String(c.id),
			name: c.name,
			available: c.available,
			need: Math.max(-c.available, missingTarget(c), missingGoal(c), 0),
			category: c
		}))
	];
}

export function rowsFor(draft: Draft, places: Place[]): Row[] {
	const source = places[0].available > 0 ? RTA : '';
	const touched = (key: string) => draft.lines[key]?.some((l) => l.amount != null);
	return places
		.filter((p) => p.need > 0 || draft.added.includes(p.key) || touched(p.key))
		.sort((a, b) => a.available - b.available)
		.map((place) => ({ place, lines: draft.lines[place.key] ?? [{ from: place.key === RTA ? '' : source, amount: null }] }));
}

export const filled = (row: Row) => row.lines.reduce((sum, l) => sum + (l.amount ?? 0), 0);

export function tally(rows: Row[], places: Place[]) {
	const change: Record<string, number> = {};
	const moves: Move[] = [];
	const id = (key: string) => (key === RTA ? 0 : Number(key));
	let problem = '';
	for (const { place, lines } of rows) {
		for (const { from, amount } of lines) {
			if (!amount) continue;
			if (amount < 0) problem ||= `Enter an amount above zero for ${place.name}`;
			else if (!from) problem ||= `Choose where the money for ${place.name} comes from`;
			else {
				moves.push({ from: id(from), to: id(place.key), amount });
				change[from] = (change[from] ?? 0) - amount;
				change[place.key] = (change[place.key] ?? 0) + amount;
			}
		}
	}
	const after = (p: Place) => p.available + (change[p.key] ?? 0);
	const overspent = (amount: (p: Place) => number) => places.reduce((sum, p) => sum + (p.category ? Math.max(-amount(p), 0) : 0), 0);
	return { moves, change, problem, after, overspentBefore: overspent((p) => p.available), overspentAfter: overspent(after) };
}

export type Tally = ReturnType<typeof tally>;
