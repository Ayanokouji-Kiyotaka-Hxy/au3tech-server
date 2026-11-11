import { http } from '@/utils/request';
import type { AuditLog, AuditLogQuery, PageResult } from '@/types';

export function listAuditLogs(params?: AuditLogQuery) {
  return http.get<PageResult<AuditLog>>('/admin/audit-logs', params);
}
