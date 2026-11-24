import { ref, watch, type Ref } from 'vue';

export interface UseI18nConfigOptions<T> {
  /** 资源 id（来自路由 params 的 computed） */
  resourceId: Ref<number>;
  /** 加载详情，通常直接传 api 函数 */
  loader: (id: number) => Promise<T>;
  /** 从详情中提取 i18n map（把后端结构规整为 I18nMap） */
  extractI18n: (data: T) => Record<string, Record<string, unknown>> | null;
  /** 组装更新 payload（主字段 + 新 i18n） */
  buildPayload: (data: T, i18n: Record<string, Record<string, unknown>>) => unknown;
  /** 保存，通常传 (id, payload) => api.update(id, payload) */
  saver: (id: number, payload: unknown) => Promise<unknown>;
  /** 可选：加载成功后回调 */
  onLoaded?: (data: T) => void;
}

/**
 * 通用国际化页逻辑：
 * - 自动监听 resourceId 变化重新加载
 * - 将详情中的 i18n 规整成编辑用的 I18nMap
 * - 保存时组装完整 payload（保留主字段，替换 i18n）
 *
 * 使用方只需提供四个适配函数，无需关心加载/保存的时序与异常。
 */
export function useI18nConfig<T>(options: UseI18nConfigOptions<T>) {
  const loading = ref(false);
  const saving = ref(false);
  const data = ref<T | null>(null) as Ref<T | null>;
  const i18nMap = ref<Record<string, Record<string, unknown>>>({});

  async function load() {
    const id = options.resourceId.value;
    if (!id || Number.isNaN(id)) {
      data.value = null;
      i18nMap.value = {};
      return;
    }
    loading.value = true;
    try {
      const result = await options.loader(id);
      data.value = result;
      const extracted = options.extractI18n(result);
      i18nMap.value = extracted ? { ...extracted } : {};
      options.onLoaded?.(result);
    } catch {
      data.value = null;
      i18nMap.value = {};
    } finally {
      loading.value = false;
    }
  }

  /**
   * 保存：返回 true 表示成功。
   * 失败时 request.ts 已统一弹错，本函数只返回 false。
   */
  async function save(): Promise<boolean> {
    if (!data.value) return false;
    saving.value = true;
    try {
      const payload = options.buildPayload(data.value, i18nMap.value);
      await options.saver(options.resourceId.value, payload);
      return true;
    } catch {
      return false;
    } finally {
      saving.value = false;
    }
  }

  watch(
    options.resourceId,
    (id) => {
      if (id) load();
    },
    { immediate: true },
  );

  return { loading, saving, data, i18nMap, load, save };
}
