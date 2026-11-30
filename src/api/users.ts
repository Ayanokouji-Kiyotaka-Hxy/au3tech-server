import { http } from '@/utils/request';
import type { AxiosRequestConfig } from 'axios';
import type {
  AdminUser,
  CreateUserPayload,
  PageResult,
  ResetPasswordPayload,
  UpdateUserPayload,
  UserQuery,
} from '@/types';

export function listUsers(params?: UserQuery) {
  return http.get<PageResult<AdminUser>>('/users', params);
}

export function createUser(data: CreateUserPayload) {
  return http.post<AdminUser>('/users', data);
}

export function updateUser(id: number, data: UpdateUserPayload) {
  return http.put<AdminUser>(`/users/${id}`, data);
}

export function resetUserPassword(id: number, data: ResetPasswordPayload) {
  return http.put<void>(`/users/${id}/password`, data);
}

export function deleteUser(id: number, config?: AxiosRequestConfig) {
  return http.delete<void>(`/users/${id}`, config);
}
