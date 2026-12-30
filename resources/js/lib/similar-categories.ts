import type { Group } from '#lib/types.js';

const words = (name: string) =>
	name
		.normalize('NFD')
		.replace(/\p{M}/gu, '')
		.toLowerCase()
		.replace(/[^\p{L}\p{N}]+/gu, ' ')
		.trim();

export const matchesName = (name: string, search: string) =>
	words(search)
		.split(' ')
		.every((word) => words(name).includes(word));

const contains = (a: string, b: string) => ` ${a} `.includes(` ${b} `);

export function similarCategories(groups: Group[], name: string, currency: string, exceptId?: number) {
	const wanted = words(name);
	if (!wanted) return [];
	return groups.flatMap((group) =>
		group.categories
			.filter((c) => {
				const existing = words(c.name);
				return (
					c.id !== exceptId &&
					c.currency === currency &&
					existing !== '' &&
					(contains(existing, wanted) || contains(wanted, existing))
				);
			})
			.map((category) => ({ category, group }))
	);
}
