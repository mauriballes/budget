import { get, post } from './client';
import type { User } from './types';

export const me = () => get<User>('/v1/me');
export const login = (email: string, password: string) =>
	post<User>('/v1/auth/login', { email, password });
export const register = (email: string, password: string) =>
	post<User>('/v1/auth/register', { email, password });
export const logout = () => post('/v1/auth/logout');
