import { authApi } from '@/api';
import type { CurrentUser, LoginParams } from '@/types';
import { decodeJwt, isTokenExpired } from '@/utils/jwt';
import { defineStore } from 'pinia';
import { computed, ref } from 'vue';
import { usePermissionStore } from './permission';

export const useAuthStore = defineStore(
  'auth',
  () => {
    const token = ref('');
    const user = ref<CurrentUser | null>(null);

    const isLoggedIn = computed(() => !!token.value && !isTokenExpired(token.value));
    const isAdmin = computed(() => {
      if (user.value) return user.value.role === 'admin';
      const p = token.value ? decodeJwt(token.value) : null;
      return p?.role === 'admin';
    });
    const displayName = computed(
      () => user.value?.name || `用户 ${decodeJwt(token.value)?.userId ?? ''}`,
    );

    const setToken = (t: string) => {
      token.value = t;
    };

    const clearAuth = () => {
      token.value = '';
      user.value = null;
      usePermissionStore().reset();
    };

    const fetchUser = async () => {
      if (!token.value) return null;
      try {
        user.value = await authApi.getCurrentUser({ slient: true });
      } catch {
        const p = decodeJwt(token.value);
        if (p) user.value = { id: p.userId, name: '', email: '', role: p.role };
        else user.value = null;
      }
      return user.value;
    };

    const login = async (params: LoginParams) => {
      const { token: t } = await authApi.login(params);
      setToken(t);
      return fetchUser();
    };

    const logout = () => {
      clearAuth();
    };

    return {
      token,
      user,
      isLoggedIn,
      isAdmin,
      displayName,
      setToken,
      clearAuth,
      fetchUser,
      login,
      logout,
    };
  },
  {
    persist: {
      key: 'auth',
      storage: localStorage,
      pick: ['token'],
    },
  },
);
