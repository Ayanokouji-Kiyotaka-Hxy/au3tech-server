import { createRouter, createWebHistory, type RouteRecordRaw } from 'vue-router';
import { setupRouterGuard } from './guard';
import { asyncRoutes, constantRoutes } from './routes';

declare module 'vue-router' {
  interface RouteMeta {
    title?: string;
    icon?: string;
    /** true 表示无需登录即可访问 */
    public?: boolean;
    /** true 表示不出现在侧边栏菜单 */
    hidden?: boolean;
    keepAlive?: boolean;
    /** 路由/按钮权限点（如 ['assets:create']） */
    permisssion?: string[];
  }
}

const routes: RouteRecordRaw[] = [
  ...constantRoutes,
  ...asyncRoutes,
  {
    path: '/:pathMatch(.*)*',
    redirect: '/404',
  },
];

const router = createRouter({
  history: createWebHistory(import.meta.env.BASE_URL),
  routes,
});

setupRouterGuard(router);

export default router;
