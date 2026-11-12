import { http } from '@/utils/request';
import type {
  ChangePasswordParams,
  CurrentUser,
  LoginParams,
  LoginResult,
  RegisterParams,
} from '@/types';
import type { AxiosRequestConfig } from 'axios';

/** 登录换 token */
export function login(data: LoginParams) {
  return http.post<LoginResult>('/auth/login', data);
}

/** 注册（公开，上线建议关闭） */
export function register(data: RegisterParams) {
  return http.post<unknown>('/auth/register', data);
}

/** 当前用户信息（B1 新增） */
export function getCurrentUser(config?: AxiosRequestConfig) {
  return http.get<CurrentUser>('/auth/me', undefined, config);
}

/** 修改自己密码（可裁剪） */
export function changePassword(data: ChangePasswordParams) {
  return http.put<void>('/auth/password', data);
}
