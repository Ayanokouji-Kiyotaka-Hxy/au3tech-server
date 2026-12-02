import type { PageQuery } from './common';
import type { Role } from './auth';

/** 用户实体（用户管理页） */
export interface AdminUser {
  id: number;
  name: string;
  email: string;
  role: Role;
  password?: string;
  createdAt: string;
  updatedAt: string;
}

/** 创建用户 */
export interface CreateUserPayload {
  name: string;
  email: string;
  password: string;
  role: Role;
}

/** 更新用户（状态/角色/名称） */
export interface UpdateUserPayload {
  name: string;
  role: Role;
  email: string;
}

/** 重置密码 */
export interface ResetPasswordPayload {
  password: string;
}

/** 用户列表查询 */
export interface UserQuery extends PageQuery {
  keyword?: string;
}
