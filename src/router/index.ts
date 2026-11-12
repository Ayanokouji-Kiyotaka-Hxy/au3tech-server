import { createRouter, createWebHistory, type RouteRecordRaw } from 'vue-router';
import { setupRouterGuard } from './guard';

declare module 'vue-router' {
  interface RouteMeta {
    title?: string;
    icon?: string;
    public?: boolean;
    hidden?: boolean;
    keepAlive?: boolean;
    permisssion?: string[];
  }
}

const Layout = () => import('@/layout/index.vue');

// * 需要登录的路由
export const asyncRoutes: RouteRecordRaw[] = [
  {
    path: '/',
    component: Layout,
    redirect: '/dashboard',
    meta: {
      title: '首页',
      icon: 'HomeFilled',
    },
    children: [
      {
        path: 'dashboard',
        name: 'Dashboard',
        component: () => import('@/views/dashboard/index.vue'),
        meta: {
          title: '工作台',
          icon: 'HomeFilled',
        },
      },
    ],
  },
];

// * 无需layout的路由
const constantRoutes: RouteRecordRaw[] = [
  {
    path: '/login',
    name: 'Login',
    component: () => import('@/views/login/index.vue'),
    meta: { title: '登录', public: true, hidden: true },
  },
  {
    path: '/404',
    name: 'NotFound',
    component: () => import('@/views/error/404.vue'),
    meta: { title: '页面不存在', public: true, hidden: true },
  },
];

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
