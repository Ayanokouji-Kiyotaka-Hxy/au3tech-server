import { usePermissionStore } from '@/stores';
import type { Directive, DirectiveBinding } from 'vue';

type PermissionValue = string | string[];

interface PermissionEl extends HTMLElement {
  /** 记录元素初始 display */
  __permissionOriginalDisplay?: string;
  /** 是否由指令置为禁用态 */
  __permissionDisabled?: boolean;
}

const normalize = (value: PermissionValue | undefined): string[] => {
  if (Array.isArray(value)) return value.filter(Boolean) as string[];
  if (typeof value === 'string' && value) return [value];
  return [];
};

// 空数组视为无限制
const hasAny = (value: PermissionValue | undefined): boolean => {
  const permissions = normalize(value);
  if (permissions.length === 0) return true;
  const store = usePermissionStore();
  return permissions.some((p) => store.hasPermission(p));
};

const apply = (
  el: PermissionEl,
  binding: DirectiveBinding<PermissionValue>,
  firstMount = false,
) => {
  const pass = hasAny(binding.value);
  const isDisableMode = !!binding.modifiers.disable;

  if (firstMount) el.__permissionOriginalDisplay = el.style.display || '';

  if (isDisableMode) {
    if (pass) {
      if (el.__permissionDisabled) {
        (el as HTMLButtonElement).disabled = false;
        el.style.pointerEvents = '';
        el.style.opacity = '';
        el.__permissionDisabled = false;
      }
    } else if (!el.__permissionDisabled) {
      el.__permissionDisabled = true;
      (el as HTMLButtonElement).disabled = true;
      el.style.pointerEvents = 'none';
      el.style.opacity = '0.5';
    }
    return;
  }

  el.style.display = pass ? el.__permissionOriginalDisplay || '' : 'none';
};

/**
 * v-permission 按钮级权限指令
 *
 * 用法：
 *   v-permission="['admin']"                  角色直配，无权限隐藏
 *   v-permission="['assets:create']"          权限点，无权限隐藏
 *   v-permission.disable="['assets:create']"  无权限时禁用而非隐藏
 *   v-permission="[]"                         空数组视为无限制
 *
 * 说明：
 * - 仅作 UI 层体验优化，不构成安全边界（后端 RequireAdmin 已兜底）
 * - 数据驱动，元素依赖的响应式权限变化会自动触发 updated 重判
 */
export const vPermission: Directive<PermissionEl, PermissionValue> = {
  mounted(el, binding) {
    apply(el, binding, true);
  },
  updated(el, binding) {
    apply(el, binding, false);
  },
};

declare module 'vue' {
  interface GlobalDirectives {
    vPermission: typeof vPermission;
  }
}
