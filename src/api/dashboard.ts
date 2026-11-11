import { http } from '@/utils/request';
import type { DashboardStats } from '@/types';

export function getDashboard() {
  return http.get<DashboardStats>('/dashboard');
}
