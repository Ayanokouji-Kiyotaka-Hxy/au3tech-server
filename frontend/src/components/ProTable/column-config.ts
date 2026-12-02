import type { ProTableColumn } from './types';

/** 表格密度 */
export type TableDensity = 'default' | 'small' | 'large';

/** 列冻结方式 */
export type ColumnFixed = 'left' | 'right' | 'none';

/** 列配置（持久化到 localStorage 的结构） */
export interface ColumnConfig {
  /** 配置版本，结构不兼容时丢弃旧数据回退默认 */
  version: number;
  /** 隐藏的列 key */
  hidden: string[];
  /** 列顺序（当前页面全部列 key） */
  order: string[];
  /** 用户调整过的列宽 */
  widths: Record<string, number>;
  /** 用户调整过的冻结方式 */
  fixed: Record<string, ColumnFixed>;
  /** 表格密度 */
  density: TableDensity;
}

/** 列设置面板使用的列元信息 */
export interface ColumnMeta {
  /** 列唯一标识 */
  key: string;
  /** 列标题 */
  label: string;
  /** 是否可见 */
  visible: boolean;
  /** 固定宽度（未设置表示自适应） */
  width?: number;
  /** 最小宽度 */
  minWidth?: number;
  /** 冻结方式 */
  fixed: ColumnFixed;
}

/** 列设置面板确认结果 */
export interface ColumnSettingResult {
  hidden: string[];
  order: string[];
  widths: Record<string, number>;
  fixed: Record<string, ColumnFixed>;
  density: TableDensity;
}

/** 当前配置版本 */
export const COLUMN_CONFIG_VERSION = 1;

/** 创建默认列配置 */
export const createDefaultColumnConfig = (): ColumnConfig => ({
  version: COLUMN_CONFIG_VERSION,
  hidden: [],
  order: [],
  widths: {},
  fixed: {},
  density: 'default',
});

/** 持久化 key：按页面（路由名）区分，不同页面互不影响 */
export const columnConfigStorageKey = (pageKey?: string) =>
  `pro-table:columns:${pageKey || 'default'}`;

/** 把列宽定义规整为正整数 */
export const normalizeWidth = (value: unknown): number | undefined => {
  const num = typeof value === 'number' ? value : Number(value);
  if (!Number.isFinite(num) || num <= 0) return undefined;
  return Math.round(num);
};

/** 把列定义中的 fixed 规整为统一取值 */
export const normalizeFixed = (value: boolean | 'left' | 'right' | undefined): ColumnFixed => {
  if (value === true) return 'left';
  if (value === 'left' || value === 'right') return value;
  return 'none';
};

const isDensity = (value: unknown): value is TableDensity =>
  value === 'default' || value === 'small' || value === 'large';

const isFixed = (value: unknown): value is ColumnFixed =>
  value === 'left' || value === 'right' || value === 'none';

const isStringList = (value: unknown): value is string[] =>
  Array.isArray(value) && value.every((item) => typeof item === 'string');

/** 读取列配置：数据损坏或版本不符时回退默认配置 */
export const loadColumnConfig = (pageKey?: string): ColumnConfig => {
  try {
    const raw = localStorage.getItem(columnConfigStorageKey(pageKey));
    if (!raw) return createDefaultColumnConfig();
    const saved = JSON.parse(raw) as Partial<ColumnConfig>;
    if (saved.version !== COLUMN_CONFIG_VERSION) return createDefaultColumnConfig();

    const widths: Record<string, number> = {};
    if (saved.widths && typeof saved.widths === 'object') {
      Object.entries(saved.widths).forEach(([key, value]) => {
        const width = normalizeWidth(value);
        if (width) widths[key] = width;
      });
    }

    const fixed: Record<string, ColumnFixed> = {};
    if (saved.fixed && typeof saved.fixed === 'object') {
      Object.entries(saved.fixed).forEach(([key, value]) => {
        if (isFixed(value)) fixed[key] = value;
      });
    }

    return {
      version: COLUMN_CONFIG_VERSION,
      hidden: isStringList(saved.hidden) ? saved.hidden : [],
      order: isStringList(saved.order) ? saved.order : [],
      widths,
      fixed,
      density: isDensity(saved.density) ? saved.density : 'default',
    };
  } catch {
    // 本地配置损坏时忽略，使用默认配置
    return createDefaultColumnConfig();
  }
};

/** 写入列配置 */
export const saveColumnConfig = (pageKey: string | undefined, config: ColumnConfig): void => {
  try {
    localStorage.setItem(columnConfigStorageKey(pageKey), JSON.stringify(config));
  } catch {
    // 隐私模式或存储已满时忽略
  }
};

/** 清除列配置（恢复默认） */
export const clearColumnConfig = (pageKey?: string): void => {
  try {
    localStorage.removeItem(columnConfigStorageKey(pageKey));
  } catch {
    // 忽略
  }
};

/** 列唯一标识：优先使用显式 key，其次 prop / type / label */
export const columnKey = <T>(col: ProTableColumn<T>, index: number): string =>
  col.key || col.prop || col.type || col.label || `col-${index}`;

/** 按配置对列排序：已排序的列在前，新增的列按定义顺序追加到末尾 */
const orderedColumns = <T>(columns: ProTableColumn<T>[], config: ColumnConfig) => {
  const entries = columns.map((col, index) => ({ col, key: columnKey(col, index) }));
  const keySet = new Set(entries.map((entry) => entry.key));
  const orderIndex = new Map<string, number>();
  config.order.forEach((key) => {
    if (keySet.has(key) && !orderIndex.has(key)) orderIndex.set(key, orderIndex.size);
  });
  entries.forEach((entry) => {
    if (!orderIndex.has(entry.key)) orderIndex.set(entry.key, orderIndex.size);
  });
  return entries.sort((a, b) => (orderIndex.get(a.key) ?? 0) - (orderIndex.get(b.key) ?? 0));
};

/** 列定义默认值（用于列设置面板的"恢复默认"） */
export const resolveColumnDefaults = <T>(columns: ProTableColumn<T>[]): ColumnMeta[] =>
  columns.map((col, index) => {
    const key = columnKey(col, index);
    return {
      key,
      label: col.label ?? key,
      visible: col.visible !== false,
      width: normalizeWidth(col.width),
      minWidth: normalizeWidth(col.minWidth),
      fixed: normalizeFixed(col.fixed),
    };
  });

/** 按配置计算每列的最终状态（含隐藏列，供列设置面板使用） */
export const resolveColumnMetas = <T>(
  columns: ProTableColumn<T>[],
  config: ColumnConfig,
): ColumnMeta[] =>
  orderedColumns(columns, config).map(({ col, key }) => ({
    key,
    label: col.label ?? key,
    visible: col.visible !== false && !config.hidden.includes(key),
    width: config.widths[key] ?? normalizeWidth(col.width),
    minWidth: normalizeWidth(col.minWidth),
    fixed: config.fixed[key] ?? normalizeFixed(col.fixed),
  }));

/** 按配置输出最终渲染的列 */
export const applyColumnConfig = <T>(
  columns: ProTableColumn<T>[],
  config: ColumnConfig,
): ProTableColumn<T>[] =>
  orderedColumns(columns, config)
    .filter(({ col, key }) => col.visible !== false && !config.hidden.includes(key))
    .map(({ col, key }) => {
      const next: ProTableColumn<T> = { ...col, key };

      // 列宽：用户设置优先，未设置时跟随列定义
      const width = config.widths[key] ?? normalizeWidth(col.width);
      if (width) next.width = width;
      else delete next.width;

      // 冻结：用户设置优先，'none' 表示取消冻结
      const fixed = config.fixed[key] ?? normalizeFixed(col.fixed);
      if (fixed === 'left' || fixed === 'right') next.fixed = fixed;
      else delete next.fixed;

      return next;
    });
