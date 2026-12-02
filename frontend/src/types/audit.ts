import type { PageQuery } from './common';

/** 操作日志条目 */
export interface AuditLog {
  id: number;
  operatorId: number;
  operatorName: string;
  module: string;
  action: string;
  ip: string;
  createdAt: string;
}

/** 日志列表查询 */
export interface AuditLogQuery extends PageQuery {
  keyword?: string;
  module?: string;
}
