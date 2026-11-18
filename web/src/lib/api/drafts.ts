import { del, get, post } from './client';
import type { ConfirmResult, Draft } from './types';

export const listDrafts = () => get<Draft[]>('/v1/drafts');

/** Posts the draft as an outflow. Covering overspend is a separate call (categories.cover). */
export const confirmDraft = (
	id: number,
	body: { account_id: number; category_id: number; amount: number; date: string; payee?: string; memo?: string }
) => post<ConfirmResult>(`/v1/drafts/${id}/confirm`, body);

export const dismissDraft = (id: number) => del(`/v1/drafts/${id}`);
