import type { PageQuery } from './common';
import type { Role } from './auth';

/** 用户状态：1 启用，0 禁用 */
export type UserStatus = 0 | 1;

/** 用户实体（用户管理页） */
export interface AdminUser {
  id: number;
  name: string;
  email: string;
  role: Role;
  status: UserStatus;
  password?: string;
  createdAt: string;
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
  status?: UserStatus;
}

/** 重置密码 */
export interface ResetPasswordPayload {
  password: string;
}

/** 用户列表查询 */
export interface UserQuery extends PageQuery {
  keyword?: string;
}
