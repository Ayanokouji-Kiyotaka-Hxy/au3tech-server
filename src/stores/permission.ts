import { asyncRoutes } from '@/router/routes';
import type { Role } from '@/types';
import { defineStore } from 'pinia';
import { ref } from 'vue';
import type { RouteRecordRaw } from 'vue-router';

const WILDCARD = '*';

export const usePermissionStore = defineStore('permission', () => {
  /** 当前角色可访问路由 */
  const accessibleRoutes = ref<RouteRecordRaw[]>([]);
  /** 侧边菜单栏 */
  const menus = ref<RouteRecordRaw[]>([]);
  /** 当前用户持有的权限集合 */
  const permissions = ref<string[]>([]);
  /** 是否已生成过 */
  const loaded = ref(false);

  /** 按角色递归过滤路由 */
  const filterRoutesByRole = (routes: RouteRecordRaw[], role: Role): RouteRecordRaw[] => {
    return routes
      .filter((r) => {
        const required = r.meta?.permisssion;
        if (!required || required.length === 0) return true;
        if (role === 'admin') return true;
        return required.includes(role);
      })
      .map((r): RouteRecordRaw => {
        if (!r.children || r.children.length === 0) return r;

        const filteredChildren = filterRoutesByRole(r.children, role);
        if (filteredChildren.length === 0) return r;

        return {
          ...r,
          children: filteredChildren,
        };
      });
  };

  /** 生成可访问路由和菜单 */
  const generateRoutes = async (role: Role) => {
    if (loaded.value) return;
    const routes = filterRoutesByRole(asyncRoutes, role);
    accessibleRoutes.value = routes;

    const layout = routes.find((r) => r.path === '/');
    menus.value = (layout?.children || []).filter((c) => !c.meta?.hidden);

    permissions.value = role === 'admin' ? [WILDCARD] : [];
    loaded.value = true;
  };

  /** 是否拥有某权限点 */
  const hasPermission = (permission: string): boolean => {
    if (permissions.value.includes(WILDCARD)) return true;
    return permissions.value.includes(permission);
  };

  const reset = () => {
    accessibleRoutes.value = [];
    menus.value = [];
    permissions.value = [];
    loaded.value = false;
  };

  return {
    accessibleRoutes,
    menus,
    permissions,
    loaded,
    generateRoutes,
    hasPermission,
    reset,
  };
});
