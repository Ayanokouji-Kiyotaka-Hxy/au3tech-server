import { http } from '@/utils/request';
import type { DictItem } from '@/types';

export function listDicts(type: string) {
  return http.get<DictItem[]>('/admin/dicts', { type });
}
