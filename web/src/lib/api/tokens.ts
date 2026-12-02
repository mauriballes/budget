import { del, get, post } from './client';
import type { Token } from './types';

export const listTokens = () => get<Token[]>('/v1/tokens');
export const createToken = (name: string) =>
	post<{ token: string; prefix: string; name: string }>('/v1/tokens', { name });
export const deleteToken = (id: number) => del(`/v1/tokens/${id}`);
