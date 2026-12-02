import { defineStore } from 'pinia';
import { ref } from 'vue';

export type ThemeMode = 'light' | 'dark' | 'auto';

const getSystemTheme = () => {
  return window.matchMedia('(prefers-color-scheme: dark)').matches ? 'dark' : 'light';
};

const resolveTheme = (mode: ThemeMode): 'light' | 'dark' => {
  return mode === 'auto' ? getSystemTheme() : mode;
};

const applyThemeToDom = (resolved: 'light' | 'dark') => {
  document.documentElement.dataset.theme = resolved;
  document.documentElement.classList.toggle('dark', resolved === 'dark');
};

export const useAppStore = defineStore(
  'app',
  () => {
    const sidebarCollapsed = ref(false);

    const toggleSidebar = () => {
      sidebarCollapsed.value = !sidebarCollapsed.value;
    };

    const themeMode = ref<ThemeMode>('light');
    const resolvedTheme = ref<'light' | 'dark'>(resolveTheme(themeMode.value));

    const setTheme = (mode: ThemeMode) => {
      themeMode.value = mode;
      resolvedTheme.value = resolveTheme(mode);
      applyThemeToDom(resolvedTheme.value);
    };

    const initTheme = () => {
      resolvedTheme.value = resolveTheme(themeMode.value);
      applyThemeToDom(resolvedTheme.value);

      window.matchMedia('(prefers-color-scheme: dark)').addEventListener('change', () => {
        if (themeMode.value === 'auto') {
          resolvedTheme.value = getSystemTheme();
          applyThemeToDom(resolvedTheme.value);
        }
      });
    };

    return {
      sidebarCollapsed,
      toggleSidebar,
      themeMode,
      resolvedTheme,
      setTheme,
      initTheme,
    };
  },
  {
    persist: {
      key: 'app',
      storage: localStorage,
      pick: ['sidebarCollapsed', 'themeMode'],
    },
  },
);
