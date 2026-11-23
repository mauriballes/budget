import { post } from './client';
import type { Currency } from './types';

/** Asks Jev which of the user's visible categories in currency fits text. Never saves anything. */
export const suggestCategory = (text: string, currency: Currency) =>
	post<{ category_id: number | null }>('/v1/suggest', { text, currency });
