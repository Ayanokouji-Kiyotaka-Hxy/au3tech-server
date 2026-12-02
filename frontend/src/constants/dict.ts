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
export type DictType =
  'locale' | 'assetType' | 'operatingMode' | 'processType' | 'laserType' | 'role';

/** 本地字典常量。未来接后端字典接口后，此处可保留为"兜底值"。 */
const LOCAL_DICT: Record<DictType, DictItem[]> = {
  /** 语言；文档假设 zh 主、en 可选 */
  locale: [
    { label: '中文', value: 'zh', tagType: 'primary' },
    { label: '英文', value: 'en', tagType: 'info' },
    { label: '日文', value: 'ja', tagType: 'success' },
    { label: '韩文', value: 'ko', tagType: 'warning' },
    { label: '法文', value: 'fr', tagType: 'danger' },
    { label: '德文', value: 'de', tagType: 'info' },
  ],

  /** 素材类型（待对齐：后端 GET /api/assets 的 type 字段取值未在文档中列出） */
  assetType: [
    { label: '位图', value: 'image', tagType: 'warning' },
    { label: 'SVG', value: 'svg', tagType: 'success' },
  ],

  /** 工作模式 */
  operatingMode: [
    { label: '平面(2d)', value: '2d', tagType: 'warning' },
    { label: '立体(3d)', value: '3d', tagType: 'success' },
  ],

  /** 工艺方案 processType */
  processType: [
    { label: '线条雕刻', value: 'line', tagType: 'primary' },
    { label: '填充雕刻', value: 'fill', tagType: 'warning' },
    { label: '位图雕刻', value: 'bitmap', tagType: 'success' },
  ],

  /** 激光类型 */
  laserType: [
    { label: '蓝光', value: 'blue', tagType: 'primary' },
    { label: '红光', value: 'red', tagType: 'danger' },
  ],

  /** 角色（当前仅 admin，预留扩展） */
  role: [
    { label: '管理员', value: 'admin', tagType: 'danger' },
    { label: '普通用户', value: 'user', tagType: 'info' },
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
