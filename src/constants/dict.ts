import type { FormFieldOption } from '@/components';

export type DictTagType = 'primary' | 'success' | 'info' | 'warning' | 'danger';

export interface DictItem {
  label: string;
  value: string | number;
  /** 展示标签颜色（DictTag 自动取色） */
  tagType?: DictTagType;
  disabled?: boolean;
}

/**
 * 字典类型枚举。新增字典先在此登记，再在 DICT 中补充条目。
 * 注意：所有枚举值需与后端最终对齐，标注「待对齐」的为占位假设。
 */
export type DictType = 'locale' | 'assetType' | 'processType' | 'laserType' | 'role' | 'userStatus';

/** 本地字典常量。未来接后端字典接口后，此处可保留为"兜底值"。 */
const LOCAL_DICT: Record<DictType, DictItem[]> = {
  /** 语言；文档假设 zh 主、en 可选 */
  locale: [
    { label: '中文', value: 'zh', tagType: 'primary' },
    { label: 'English', value: 'en', tagType: 'info' },
  ],

  /** 素材类型（待对齐：后端 GET /api/assets 的 type 字段取值未在文档中列出） */
  assetType: [
    { label: 'jpg', value: 'jpg', tagType: 'warning' },
    { label: 'png', value: 'png', tagType: 'warning' },
    { label: 'webp', value: 'webp', tagType: 'warning' },
    { label: 'svg', value: 'svg', tagType: 'success' },
  ],

  /** 工艺方案 processType（待对齐：常见切/刻/打标/打孔，具体值以后端为准） */
  processType: [
    { label: '切割', value: 'cutting', tagType: 'primary' },
    { label: '雕刻', value: 'engraving', tagType: 'warning' },
    { label: '打标', value: 'marking', tagType: 'success' },
    { label: '打孔', value: 'drilling', tagType: 'danger' },
  ],

  /** 激光类型（待对齐） */
  laserType: [
    { label: '光纤', value: 'fiber', tagType: 'primary' },
    { label: 'CO₂', value: 'co2', tagType: 'success' },
    { label: '紫外', value: 'uv', tagType: 'warning' },
    { label: '半导体', value: 'diode', tagType: 'info' },
  ],

  /** 角色（当前仅 admin，预留扩展） */
  role: [
    { label: '管理员', value: 'admin', tagType: 'danger' },
    { label: '普通用户', value: 'user', tagType: 'info' },
  ],

  /** 用户状态；后端约定 1 启用、0 禁用 */
  userStatus: [
    { label: '启用', value: 1, tagType: 'success' },
    { label: '禁用', value: 0, tagType: 'info' },
  ],
};

/** 远程字典缓存（B8 接入后由 setRemoteDict 填充） */
const remoteDictCache = new Map<string, DictItem[]>();

/** 唯一读取入口：远程优先，本地兜底 */
export const getDict = (type: DictType | string): DictItem[] => {
  return remoteDictCache.get(type) ?? (LOCAL_DICT as Record<string, DictItem[]>)[type] ?? [];
};

/** 远程字典注入（接后端字典接口后调用） */
export const setRemoteDict = (type: string, items: DictItem[]) => {
  remoteDictCache.set(type, items);
};

/** 按值取字典项 */
export const getDictItem = (
  type: DictType | string,
  value: string | number | null | undefined,
): DictItem | undefined => {
  if (value === null || value === undefined) return undefined;
  return getDict(type).find((i) => i.value === value);
};

/** 按值取标签文案；找不到时返回 fallback，再无则 String(value) */
export const getDictLabel = (
  type: DictType | string,
  value: string | number | null | undefined,
  fallback = '-',
): string => {
  const item = getDictItem(type, value);
  if (item) return item.label;
  if (value === null || value === undefined || value === '') return fallback;
  return String(value);
};

/** 转成 FormFieldOption[]（DictSelect / select schema 复用） */
export const dictOptions = (type: DictType | string): FormFieldOption[] => {
  return getDict(type).map((i) => ({
    label: i.label,
    value: i.value,
    disabled: i.disabled,
  }));
};
