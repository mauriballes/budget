import { get, post } from './client';
import type { User } from './types';

export const listUsers = () => get<User[]>('/v1/admin/users');
export const approveUser = (id: number) => post(`/v1/admin/users/${id}/approve`);
export const rejectUser = (id: number) => post(`/v1/admin/users/${id}/reject`);
