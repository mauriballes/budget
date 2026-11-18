import { get } from './client';
import type { Plan } from './types';

export const getPlan = (month: string) => get<Plan>(`/v1/plan?month=${month}`);
