export type Role = 'admin' | 'user';

/** 登录请求 */
export interface LoginParams {
  email: string;
  password: string;
}

/** 登录响应 */
export interface LoginResult {
  token: string;
}

/** 注册请求 */
export interface RegisterParams {
  name: string;
  email: string;
  password: string;
}

/** 当前用户信息 */
export interface CurrentUser {
  id: number;
  name: string;
  email: string;
  role: Role;
}

/** JWT 载荷 */
export interface JwtPayload {
  userId: number;
  role: Role;
  exp: number;
  iat?: number;
}

/** 修改自己的密码 */
export interface ChangePasswordParams {
  oldPassword: string;
  newPassword: string;
}
