import { reactive, watch } from 'vue';
import { useRoute, useRouter } from 'vue-router';

type QuerySource = Record<string, unknown>;
type UrlQuery = Record<string, string | undefined>;

/**
 * 为非 ProTable 页面提供轻量的字符串查询条件 URL 同步：
 * 从 URL 初始化、回写当前值，并响应浏览器前进后退。
 */
export function useUrlQueryState<K extends string>(keys: readonly K[]) {
  const route = useRoute();
  const router = useRouter();
  const state = reactive<Record<string, string>>({});

  const read = (source: QuerySource) => {
    keys.forEach((key) => {
      const raw = source[key];
      state[key] =
        raw === undefined || raw === null
          ? ''
          : Array.isArray(raw)
            ? String(raw[0] ?? '')
            : String(raw);
    });
  };

  const build = (): UrlQuery => {
    const next: UrlQuery = {};
    Object.entries(route.query).forEach(([key, value]) => {
      if (Array.isArray(value)) next[key] = value.filter(Boolean).join(',');
      else if (value !== null && value !== undefined) next[key] = String(value);
    });
    keys.forEach((key) => {
      if (state[key]) next[key] = state[key];
      else delete next[key];
    });
    return next;
  };

  const isSame = (source: QuerySource, target: UrlQuery) =>
    keys.every((key) => {
      const raw = source[key];
      const current =
        raw === undefined || raw === null
          ? ''
          : Array.isArray(raw)
            ? raw.map(String).join(',')
            : String(raw);
      return current === (target[key] ?? '');
    });

  const sync = () => {
    const target = build();
    if (isSame(route.query as QuerySource, target)) return;
    void router.replace({ query: target });
  };

  watch(
    () => route.query,
    (query) => {
      const source = query as QuerySource;
      if (isSame(source, build())) return;
      read(source);
    },
  );

  watch(state, sync, { deep: true });

  read(route.query as QuerySource);

  return { state: state as Record<K, string>, sync };
}
