import { useAuthStore } from '@/stores';
import axios, {
  AxiosError,
  type AxiosInstance,
  type AxiosRequestConfig,
  type InternalAxiosRequestConfig,
} from 'axios';
import { ElMessage } from 'element-plus';

/** 后端失败响应体形态：{ error: string } */
interface ApiErrorBody {
  error?: string;
}

declare module 'axios' {
  export interface AxiosRequestConfig {
    slient?: boolean;
  }
}

const STATUS_TEXT: Record<number, string> = {
  400: '请求参数有误',
  401: '登录已过期，请重新登录',
  403: '没有操作权限',
  404: '资源不存在',
  409: '数据冲突，请刷新后重试',
  422: '数据校验失败',
  500: '服务器内部错误',
};

const service: AxiosInstance = axios.create({
  baseURL: import.meta.env.VITE_API_BASE_URL || '/api',
  timeout: 15000,
});

// 请求拦截, 注入 Bearer token
service.interceptors.request.use((config: InternalAxiosRequestConfig) => {
  const authStore = useAuthStore();
  const token = authStore.token;

  if (token) {
    config.headers.Authorization = `Bearer ${token}`;
  }
  return config;
});

// 401 统一跳登录
let redirecting = false;
const redirectToLogin = () => {
  // 已在登录页，不再跳转
  if (window.location.pathname === '/login') return;
  if (redirecting) return;
  redirecting = true;

  const authStore = useAuthStore();
  authStore.clearAuth();

  const current = window.location.pathname + window.location.search;
  const redirect = encodeURIComponent(current);
  window.location.href = `/login?redirect=${redirect}`;
  // 页面即将跳转
  setTimeout(() => (redirecting = false), 1500);
};

// 响应拦截
service.interceptors.response.use(
  (response) => {
    // 无返回值
    if (response.status === 204) return undefined;

    return response.data;
  },
  (error: AxiosError<ApiErrorBody>) => {
    const status = error.response?.status;
    const silent = error.config?.slient === true;
    // 登录接口自身 401 属于"账号密码错误"，不能触发跳登录
    const isLoginApi = (error.config?.url || '').includes('/auth/login');

    if (status === 401 && !isLoginApi) {
      // 并发401
      if (redirecting) return Promise.reject(error);
      if (!silent)
        ElMessage.error({
          message: STATUS_TEXT[401],
          grouping: true,
        });

      redirectToLogin();
      return Promise.reject(error);
    }

    if (!silent) {
      let message;
      if (isLoginApi && status === 401) message = '账号或者密码错误';
      else if (error.code === 'ECONNABORTED') message = '请求超时，请稍后重试';
      else if (!error.response) message = '网络异常，请检查网络或服务是否可以用';
      else message = STATUS_TEXT[status ?? 0] || `请求失败 ${status}`;
      ElMessage.error(message);
    }
    return Promise.reject(error);
  },
);

// 泛型封装: 返回值即响应体类型
export const request = <T = unknown>(config: AxiosRequestConfig): Promise<T> => {
  return service.request<T, T>(config) as unknown as Promise<T>;
};

export const http = {
  get<T = unknown>(url: string, params?: object, config?: AxiosRequestConfig) {
    return request<T>({ url, method: 'get', params, ...config });
  },
  post<T = unknown>(url: string, data?: object, config?: AxiosRequestConfig) {
    return request<T>({ url, method: 'post', data, ...config });
  },
  put<T = unknown>(url: string, data?: object, config?: AxiosRequestConfig) {
    return request<T>({ url, method: 'put', data, ...config });
  },
  delete<T = unknown>(url: string, config?: AxiosRequestConfig) {
    return request<T>({ url, method: 'delete', ...config });
  },
};

export default http;
