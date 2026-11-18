import { get, post } from './client';
import type { Category, Currency, Group } from './types';

export const listCategories = () => get<Category[]>('/v1/categories');
export const createGroup = (name: string) => post<Group>('/v1/category-groups', { name });
export const createCategory = (group_id: number, name: string, currency: Currency) =>
	post<Category>('/v1/categories', { group_id, name, currency });

/** Moves amount from that currency's Ready to Assign into the category (negative takes it back). */
export const assign = (category_id: number, month: string, amount: number) =>
	post('/v1/assign', { category_id, month, amount });

/** Moves amount between two same-currency categories in one month, atomically. */
export const cover = (from_category_id: number, to_category_id: number, month: string, amount: number) =>
	post('/v1/cover', { from_category_id, to_category_id, month, amount });
