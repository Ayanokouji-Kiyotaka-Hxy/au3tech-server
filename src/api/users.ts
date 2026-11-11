import { http } from '@/utils/request';
import type {
  AdminUser,
  CreateUserPayload,
  PageResult,
  ResetPasswordPayload,
  UpdateUserPayload,
  UserQuery,
} from '@/types';

export function listUsers(params?: UserQuery) {
  return http.get<PageResult<AdminUser>>('/admin/users', params);
}

export function createUser(data: CreateUserPayload) {
  return http.post<AdminUser>('/admin/users', data);
}

export function updateUser(id: number, data: UpdateUserPayload) {
  return http.put<AdminUser>(`/admin/users/${id}`, data);
}

export function resetUserPassword(id: number, data: ResetPasswordPayload) {
  return http.put<void>(`/admin/users/${id}/password`, data);
}
