import { useAuthStore, usePermissionStore } from '@/stores';
import type { Role } from '@/types';
import type { Router } from 'vue-router';

export const setupRouterGuard = (router: Router) => {
  router.beforeEach(async (to) => {
    const auth = useAuthStore();
    const permission = usePermissionStore();
    const isPublic = to.meta.public === true;

    // 已登录访问登录页 -> 跳转到首页
    if (to.path === '/login' && auth.isLoggedIn) return { path: '/' };

    if (isPublic) return true;

    // 未登录或 token 过期 -> 跳登录带重定向 redirect
    if (!auth.isLoggedIn) {
      auth.clearAuth();
      permission.reset();
      return {
        path: '/login',
        query: to.fullPath && to.fullPath !== '/' ? { redirect: to.fullPath } : undefined,
      };
    }

    // 已登录，但用户信息尚未加载 -> 拉去一次
    if (!auth.user) await auth.fetchUser();

    // 首次进入生成可访问路由
    if (!permission.loaded) {
      const role = (auth.user?.role as Role) || 'admin';
      await permission.generateRoutes(role);
    }

    // 路由级权限兜底
    const required = to.meta.permisssion;
    if (required && required.length > 0) {
      const ok = required.some((p) => permission.hasPermission(p));
      if (!ok) return { path: '/403' };
    }

    return true;
  });
};
