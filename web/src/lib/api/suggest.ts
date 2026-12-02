import { post } from './client';
import type { Currency } from './types';

export const suggestCategory = (text: string, currency: Currency) =>
	post<{ category_id: number | null }>('/v1/suggest', { text, currency });
