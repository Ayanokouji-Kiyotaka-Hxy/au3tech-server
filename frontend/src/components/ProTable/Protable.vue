<script
  setup
  lang="ts"
  generic="T extends Record<string, any> = any, Q extends Record<string, any> = Record<string, any>"
>
import { computed, nextTick, onMounted, ref, shallowRef, useTemplateRef, watch } from 'vue';
import { useRoute, useRouter } from 'vue-router';
import type { ProTableColumn, ProTableRequest, SearchField } from './types';
import {
  COLUMN_CONFIG_VERSION,
  applyColumnConfig,
  columnKey,
  loadColumnConfig,
  resolveColumnDefaults,
  resolveColumnMetas,
  saveColumnConfig,
  type ColumnConfig,
  type ColumnSettingResult,
} from './column-config';
import type { PageResult } from '@/types';
import { Refresh, Search, Setting } from '@element-plus/icons-vue';
import { ElMessage, type TableInstance } from 'element-plus';
import { dictOptions } from '@/constants/dict';
import { BatchActionBar } from '@/components/BatchActionBar';
import { ColumnSettings } from '@/components/ColumnSettings';
import { EmptyState, type EmptyStateType } from '@/components/EmptyState';
import { FilterChips, type FilterChipItem } from '@/components/FilterChips';
import { BATCH_MAX } from '@/utils/batch';

defineOptions({ inheritAttrs: false });

interface Props {
  /** 列定义 */
  columns: ProTableColumn<T>[];
  /** 数据请求函数 */
  request: ProTableRequest<T, Q>;
  /** 搜索字段 */
  searchFields?: SearchField[];
  /** 额外搜索参数(不显示在UI中，合并进请求) */
  initialQuery?: Partial<Q>;
  /** 是否显示搜索表单 */
  showSearch?: boolean;
  /** 是否显示工具栏 */
  showToolbar?: boolean;
  /** 默认每页条数 */
  defaultPageSize?: number;
  /** 分页 size 选项 */
  pageSizes?: number[];
  /** 行主键 */
  rowKey?: string;
  /** 是否显示多选列 */
  selectable?: boolean;
  /** 是否保留跨页选择并支持全选筛选结果 */
  crossPageSelection?: boolean;
  /** 挂载后是否立即请求 */
  immediate?: boolean;
  /** 空态文案 */
  emptyText?: string;
  /** 是否把分页与搜索条件同步到 URL */
  syncUrl?: boolean;
  /** 是否展示已生效筛选条件 chip */
  showFilterChips?: boolean;
  /** 分页大小记忆的存储键，默认按当前路由区分 */
  pageSizeStorageKey?: string;
  /** 手动指定空态类型（如无权限），默认自动判断 */
  emptyType?: EmptyStateType;
  /** 表格最大高度，超出后表格内部滚动；传 0 或 'none' 表示不限制 */
  maxHeight?: number | string;
  /** 是否撑满父容器高度（父容器需为纵向 flex 且高度确定），默认撑满 */
  fillHeight?: boolean;
  /** 是否启用列设置（显隐 / 列宽 / 密度 / 冻结列），默认启用 */
  columnSettings?: boolean;
  /** 列设置的持久化标识，默认按当前路由名区分 */
  columnSettingsKey?: string;
}

const props = withDefaults(defineProps<Props>(), {
  searchFields: () => [],
  initialQuery: () => ({}) as Partial<Q>,
  showSearch: true,
  showToolbar: true,
  defaultPageSize: 10,
  pageSizes: () => [10, 20, 50, 100],
  rowKey: 'id',
  selectable: false,
  crossPageSelection: false,
  immediate: true,
  emptyText: '暂无数据',
  syncUrl: false,
  showFilterChips: false,
  pageSizeStorageKey: undefined,
  emptyType: undefined,
  maxHeight: undefined,
  fillHeight: true,
  columnSettings: true,
  columnSettingsKey: undefined,
});

const emit = defineEmits<{
  /** 数据加载成功 */
  loaded: [result: PageResult<T>];
  /** 选择项变化 */
  'selection-change': [rows: T[]];
}>();

defineSlots<{
  // 为动态列插槽提供类型签名
  [key: `col-${string}`]: (props: { row: T; $index: number }) => unknown;
  toolbar?: () => unknown;
  'toolbar-extra'?: () => unknown;
  'selection-bar'?: (props: {
    selected: T[];
    count: number;
    total: number;
    selectAll: () => Promise<void>;
    selectAllLoading: boolean;
    clear: () => void;
  }) => unknown;
  empty?: (props: { type: EmptyStateType }) => unknown;
  'empty-actions'?: (props: { type: EmptyStateType }) => unknown;
}>();

// ! ----- 状态 -----
//#region
const tableRef = useTemplateRef<TableInstance>('tableRef');
const loading = ref(false);
const loadFailed = ref(false);
const rows = ref<T[]>([]) as import('vue').Ref<T[]>;
const total = ref(0);
const page = ref(1);
const size = ref(props.defaultPageSize);
const searchForm = ref<Record<string, unknown>>({});
/** 已提交的搜索条件快照，用于展示筛选条件 chip */
const appliedSearchForm = ref<Record<string, unknown>>({});
/** 服务端排序字段（列 prop），仅对 sortable='custom' 的列生效 */
const sortBy = ref('');
/** 服务端排序方向：asc / desc，空表示未排序 */
const sortOrder = ref<'asc' | 'desc' | ''>('');
/** 由代码触发表格排序时，忽略随之而来的 sort-change 事件 */
let ignoreSortChange = 0;
const selectedRows = ref<T[]>([]) as import('vue').Ref<T[]>;
const selectedMap = shallowRef<Map<string, T>>(new Map());
const selectedPositions = new Map<string, number>();
const selectAllLoading = ref(false);
/** 行级 loading：按行主键标记，仅影响该行的操作按钮 */
const rowLoadingMap = shallowRef(new Map<string, boolean>());
let syncingSelection = 0;
//#endregion

// ! ----- URL 查询同步 -----
//#region
type QuerySource = Record<string, unknown>;
const route = useRoute();
const router = useRouter();

const defaultSearchValue = (f: SearchField): unknown =>
  f.defaultValue ?? (f.type === 'daterange' ? null : '');

const decodeQueryValue = (f: SearchField, raw: unknown): unknown => {
  if (raw === undefined || raw === null || raw === '') return defaultSearchValue(f);
  if (f.type === 'number' || f.type === 'cascader') {
    const n = Number(raw);
    return Number.isFinite(n) ? n : defaultSearchValue(f);
  }
  const parts = (Array.isArray(raw) ? raw : String(raw).split(','))
    .map((v) => String(v).trim())
    .filter(Boolean);
  if (f.type === 'daterange') return parts.length === 2 ? parts : defaultSearchValue(f);
  if (f.multiple) return parts.map((v) => (/^-?\d+$/.test(v) ? Number(v) : v));
  return Array.isArray(raw) ? String(raw[0] ?? '') : String(raw);
};

const encodeQueryValue = (f: SearchField, value: unknown): string | undefined => {
  if (value === '' || value === null || value === undefined) return undefined;
  if (Array.isArray(value)) {
    if (value.length === 0) return undefined;
    return value.map((v) => String(v)).join(',');
  }
  if (JSON.stringify(value) === JSON.stringify(defaultSearchValue(f))) return undefined;
  return String(value);
};

const buildUrlQuery = (): Record<string, string | undefined> => {
  const next: Record<string, string | undefined> = {};
  Object.entries(route.query).forEach(([key, value]) => {
    if (Array.isArray(value)) next[key] = value.filter(Boolean).join(',');
    else if (value !== null && value !== undefined) next[key] = String(value);
  });

  if (page.value !== 1) next.page = String(page.value);
  else delete next.page;
  if (size.value !== props.defaultPageSize) next.size = String(size.value);
  else delete next.size;

  if (sortBy.value) next.sortBy = sortBy.value;
  else delete next.sortBy;
  if (sortOrder.value) next.sortOrder = sortOrder.value;
  else delete next.sortOrder;

  for (const f of props.searchFields) {
    const encoded = encodeQueryValue(f, searchForm.value[f.prop]);
    if (encoded === undefined) delete next[f.prop];
    else next[f.prop] = encoded;
  }
  return next;
};

const isRelevantQuerySame = (source: QuerySource, target: Record<string, string | undefined>) => {
  const normalize = (v: unknown) => {
    if (v === undefined || v === null) return undefined;
    return Array.isArray(v) ? v.map(String).join(',') : String(v);
  };
  return ['page', 'size', 'sortBy', 'sortOrder', ...props.searchFields.map((f) => f.prop)].every(
    (key) => normalize(source[key]) === normalize(target[key]),
  );
};

const syncUrlState = () => {
  if (!props.syncUrl) return;
  const target = buildUrlQuery();
  if (isRelevantQuerySame(route.query as QuerySource, target)) return;
  void router.replace({ query: target });
};

watch(
  () => route.query,
  (query) => {
    if (!props.syncUrl) return;
    const source = query as QuerySource;
    if (isRelevantQuerySame(source, buildUrlQuery())) return;
    applyUrlState(source);
    applyStoredPageSize(source.size);
    fetchData();
  },
);
//#endregion

// ! ----- 服务端排序 -----
//#region
/** 表格初始排序（URL 恢复时生效；el-table 的 default-sort 仅在挂载时应用一次） */
const tableDefaultSort = computed(() => ({
  prop: sortBy.value,
  order: sortOrder.value === 'desc' ? 'descending' : sortOrder.value === 'asc' ? 'ascending' : '',
}));

/** 从 URL 还原排序状态 */
const applySortState = (source: QuerySource) => {
  const rawBy = source.sortBy;
  const rawOrder = String(source.sortOrder ?? '').toLowerCase();
  const by = typeof rawBy === 'string' ? rawBy.trim() : '';
  const order = rawOrder === 'asc' || rawOrder === 'desc' ? rawOrder : '';

  sortBy.value = by && order ? by : '';
  sortOrder.value = by && order ? (order as 'asc' | 'desc') : '';
};

/** 把排序状态同步到表头（浏览器前进后退时使用） */
const applyTableSort = () => {
  const table = tableRef.value;
  if (!table) return;

  ignoreSortChange++;
  try {
    if (sortBy.value && sortOrder.value) {
      table.sort(sortBy.value, sortOrder.value === 'desc' ? 'descending' : 'ascending');
    } else {
      table.clearSort();
    }
  } finally {
    void nextTick(() => {
      ignoreSortChange = Math.max(0, ignoreSortChange - 1);
    });
  }
};

/**
 * 表头排序变化：仅处理 sortable='custom' 的列（服务端排序），
 * 本地排序（sortable=true）由 el-table 自行完成，不触发请求。
 */
const handleSortChange = (payload: { prop?: string | null; order?: string | null }) => {
  if (ignoreSortChange > 0) return;

  const prop = payload.prop ?? '';
  const order = payload.order ?? '';
  const column = resolvedColumns.value.find((col) => col.prop === prop);
  if (!column || column.sortable !== 'custom') return;

  if (!prop || !order) {
    sortBy.value = '';
    sortOrder.value = '';
  } else {
    sortBy.value = prop;
    sortOrder.value = order === 'descending' ? 'desc' : 'asc';
  }

  page.value = 1;
  clearSelection();
  fetchData();
};
//#endregion

// ! ----- 列设置（显隐 / 列宽 / 密度 / 冻结列） -----
//#region
/** 持久化标识：默认按路由名区分，不同页面互不影响 */
const columnConfigKey = computed(() => props.columnSettingsKey ?? String(route.name ?? 'default'));
/** 当前列配置（读写 localStorage） */
const columnConfig = ref<ColumnConfig>(loadColumnConfig(columnConfigKey.value));
/** 列设置弹窗可见性 */
const columnSettingsVisible = ref(false);
/** 列定义默认值，用于"恢复默认" */
const columnDefaults = computed(() => resolveColumnDefaults(props.columns));
/** 当前生效的列状态（含隐藏列，按显示顺序） */
const columnMetas = computed(() => resolveColumnMetas(props.columns, columnConfig.value));
/** 按配置渲染的列（顺序 / 显隐 / 列宽 / 冻结） */
const resolvedColumns = computed(() => applyColumnConfig(props.columns, columnConfig.value));
/** 表格密度（映射到 el-table 的 size：small / default / large） */
const tableSize = computed(() => {
  const density = columnConfig.value.density;
  return density === 'default' ? undefined : density;
});

/** 应用列设置并持久化 */
const handleColumnSetting = (result: ColumnSettingResult) => {
  columnConfig.value = {
    version: COLUMN_CONFIG_VERSION,
    hidden: result.hidden,
    order: result.order,
    widths: result.widths,
    fixed: result.fixed,
    density: result.density,
  };
  saveColumnConfig(columnConfigKey.value, columnConfig.value);
};
//#endregion

// ! ----- 初始化搜索表单 -----
//#region
const initSearchForm = (source?: QuerySource) => {
  for (const f of props.searchFields) {
    searchForm.value[f.prop] =
      props.syncUrl && source && source[f.prop] !== undefined
        ? decodeQueryValue(f, source[f.prop])
        : defaultSearchValue(f);
  }
  appliedSearchForm.value = { ...searchForm.value };
};

const applyUrlState = (source: QuerySource) => {
  initSearchForm(source);
  const n = Number(source.page);
  page.value = Number.isInteger(n) && n > 0 ? n : 1;
  const s = Number(source.size);
  size.value = Math.min(Number.isInteger(s) && s > 0 ? s : props.defaultPageSize, 100);
  applySortState(source);
  applyTableSort();
  clearSelection();
};
//#endregion

// ! ----- 请求 -----
//#region
let requestSeq = 0;
const buildRequestParams = (targetPage: number, targetSize: number) => {
  const raw: Record<string, unknown> = {
    ...props.initialQuery,
    ...searchForm.value,
    page: targetPage,
    size: targetSize,
  };

  // 服务端排序参数：仅在用户主动排序后下发，未排序时沿用后端默认顺序
  if (sortBy.value) {
    raw.sortBy = sortBy.value;
    raw.sortOrder = sortOrder.value || 'asc';
  }

  return Object.fromEntries(
    Object.entries(raw).filter(([, v]) => {
      if (v === '' || v === null || v === undefined) return false;
      if (Array.isArray(v) && v.length === 0) return false;
      return true;
    }),
  ) as Q & { page: number; size: number };
};

const fetchData = async () => {
  syncUrlState();
  const seq = ++requestSeq;
  loading.value = true;
  loadFailed.value = false;
  try {
    const params = buildRequestParams(page.value, size.value);
    const res = await props.request(params);
    if (seq !== requestSeq) return;

    rows.value = res.data;
    total.value = res.total || 0;
    if (!props.crossPageSelection) {
      clearSelection();
    } else {
      rows.value.forEach((row, index) => {
        const key = getRowKey(row);
        if (selectedMap.value.has(key)) {
          selectedMap.value.set(key, row);
          selectedPositions.set(key, (params.page - 1) * params.size + index);
        }
      });
      syncSelection();
      await restoreVisibleSelection();
    }

    if (seq !== requestSeq) return;

    emit('loaded', res);
  } catch {
    if (seq !== requestSeq) return;
    rows.value = [];
    total.value = 0;
    loadFailed.value = true;
  } finally {
    if (seq === requestSeq) loading.value = false;
  }
};
//#endregion

// ! ----- 交互 -----
//#region
const handleSearch = () => {
  appliedSearchForm.value = { ...searchForm.value };
  page.value = 1;
  clearSelection();
  fetchData();
};

const handleReset = () => {
  initSearchForm();
  page.value = 1;
  clearSelection();
  fetchData();
};

const handlePageChange = (p: number) => {
  page.value = p;
  if (!props.crossPageSelection) clearSelection();
  fetchData();
};

const handleSizeChange = (s: number) => {
  size.value = Math.min(s, 100);
  page.value = 1;
  if (!props.crossPageSelection) clearSelection();
  writeStoredPageSize(size.value);
  fetchData();
};

// ! ----- 分页大小记忆 -----
//#region
const pageSizeStorageKey = computed(
  () => `pro-table:page-size:${props.pageSizeStorageKey ?? String(route.name ?? 'default')}`,
);

const readStoredPageSize = (): number | null => {
  try {
    const raw = localStorage.getItem(pageSizeStorageKey.value);
    const n = Number(raw);
    if (!Number.isInteger(n) || n <= 0) return null;
    return props.pageSizes.includes(n) ? n : null;
  } catch {
    return null;
  }
};

const writeStoredPageSize = (value: number) => {
  try {
    localStorage.setItem(pageSizeStorageKey.value, String(value));
  } catch {
    // 隐私模式或存储已满时忽略
  }
};

/** 应用记忆的分页大小；URL 显式指定 size 时以 URL 为准 */
const applyStoredPageSize = (urlSize?: unknown) => {
  const explicit = Number(urlSize);
  if (Number.isInteger(explicit) && explicit > 0) {
    size.value = Math.min(explicit, 100);
    writeStoredPageSize(size.value);
    return;
  }
  const stored = readStoredPageSize();
  if (stored) size.value = stored;
};
//#endregion

const getRowKey = (row: T) => String((row as Record<string, unknown>)[props.rowKey]);

// ! ----- 筛选条件 chip -----
//#region
interface ChipOption {
  label?: string;
  value?: string | number;
  children?: ChipOption[];
}

const isEmptyFilterValue = (value: unknown) =>
  value === '' ||
  value === null ||
  value === undefined ||
  (Array.isArray(value) && value.length === 0);

const isDefaultFilterValue = (f: SearchField, value: unknown) => {
  const def = defaultSearchValue(f);
  if (Array.isArray(value) || Array.isArray(def))
    return JSON.stringify(value ?? []) === JSON.stringify(def ?? []);
  return String(value ?? '') === String(def ?? '');
};

const findOptionLabel = (options: ChipOption[], value: unknown): string | undefined => {
  const target = String(value);
  for (const opt of options) {
    if (String(opt.value) === target) return opt.label ?? target;
    if (opt.children) {
      const hit = findOptionLabel(opt.children, value);
      if (hit) return hit;
    }
  }
  return undefined;
};

const formatFilterValue = (f: SearchField, value: unknown): string => {
  if (f.type === 'daterange' && Array.isArray(value)) return value.join(' ~ ');
  const options = resolveSelectOptions(f) as ChipOption[];
  if (Array.isArray(value))
    return value.map((v) => findOptionLabel(options, v) ?? String(v)).join(' / ');
  return findOptionLabel(options, value) ?? String(value);
};

const filterChips = computed<FilterChipItem[]>(() => {
  const items: FilterChipItem[] = [];
  for (const f of props.searchFields) {
    const value = appliedSearchForm.value[f.prop];
    if (isEmptyFilterValue(value) || isDefaultFilterValue(f, value)) continue;
    items.push({ prop: f.prop, label: f.label, text: formatFilterValue(f, value) });
  }
  return items;
});

/** 空态类型：加载失败 > 有筛选条件无结果 > 无数据 */
const resolvedEmptyType = computed<EmptyStateType>(() => {
  if (props.emptyType) return props.emptyType;
  if (loadFailed.value) return 'error';
  if (filterChips.value.length > 0) return 'no-result';
  return 'empty';
});

const emptyTitle = computed(() =>
  resolvedEmptyType.value === 'empty' ? props.emptyText : undefined,
);

const removeFilter = (prop: string) => {
  const field = props.searchFields.find((f) => f.prop === prop);
  if (!field) return;
  const value = defaultSearchValue(field);
  searchForm.value[prop] = value;
  appliedSearchForm.value[prop] = value;
  handleSearch();
};

const clearFilters = () => {
  initSearchForm();
  handleSearch();
};
//#endregion

const syncSelection = () => {
  selectedRows.value = Array.from(selectedMap.value.values());
  emit('selection-change', selectedRows.value);
};

const restoreVisibleSelection = async () => {
  syncingSelection++;
  try {
    await nextTick();
    tableRef.value?.clearSelection();
    rows.value.forEach((row) => {
      if (selectedMap.value.has(getRowKey(row))) tableRef.value?.toggleRowSelection(row, true);
    });
    await nextTick();
  } finally {
    syncingSelection--;
  }
};

const handleSelectionChange = (visibleRows: T[]) => {
  if (syncingSelection > 0 || loading.value) return;
  if (!props.crossPageSelection) {
    selectedRows.value = visibleRows;
    emit('selection-change', visibleRows);
    return;
  }

  const selectedKeys = new Set(visibleRows.map(getRowKey));
  rows.value.forEach((row, index) => {
    const key = getRowKey(row);
    if (selectedKeys.has(key)) {
      selectedMap.value.set(key, row);
      selectedPositions.set(key, (page.value - 1) * size.value + index);
    } else {
      selectedMap.value.delete(key);
      selectedPositions.delete(key);
    }
  });
  syncSelection();
};
//#endregion

// ! ----- 对外 -----
//#region
const refresh = () => {
  return fetchData();
};

const reload = () => {
  page.value = 1;
  return fetchData();
};

const getSelection = (): T[] => {
  return selectedRows.value;
};

const getCurrentRows = (): T[] => {
  if (loading.value) throw new Error('列表正在加载，请稍后导出');
  return rows.value;
};

const getSelectionInListOrder = (): T[] => {
  if (loading.value || selectAllLoading.value) throw new Error('列表正在加载，请稍后导出');
  if (!props.crossPageSelection) {
    const keys = new Set(selectedRows.value.map(getRowKey));
    return rows.value.filter((row) => keys.has(getRowKey(row)));
  }
  return [...selectedRows.value].sort(
    (a, b) =>
      (selectedPositions.get(getRowKey(a)) ?? Infinity) -
      (selectedPositions.get(getRowKey(b)) ?? Infinity),
  );
};

const clearSelection = () => {
  selectedMap.value = new Map();
  selectedPositions.clear();
  selectedRows.value = [];
  tableRef.value?.clearSelection?.();
};

const setRowLoading = (key: string | number, value: boolean) => {
  const next = new Map(rowLoadingMap.value);
  if (value) next.set(String(key), true);
  else next.delete(String(key));
  rowLoadingMap.value = next;
};

const isRowLoading = (key: string | number) => rowLoadingMap.value.get(String(key)) === true;

/** 当前服务端排序状态 */
const getSort = (): { sortBy: string; sortOrder: 'asc' | 'desc' | '' } => ({
  sortBy: sortBy.value,
  sortOrder: sortOrder.value,
});

const fetchAllRows = async (action: string) => {
  if (total.value === 0) return [];

  if (total.value > BATCH_MAX) {
    ElMessage.warning(`筛选结果超过 ${BATCH_MAX} 条，请缩小范围后再${action}`);
    return [];
  }

  const all: T[] = [];
  const pageCount = Math.ceil(total.value / 100);
  for (let p = 1; p <= pageCount; p += 1) {
    const res = await props.request(buildRequestParams(p, 100));
    all.push(...res.data);
  }
  return all;
};

const getAllData = () => fetchAllRows('导出');

const selectAllFiltered = async () => {
  if (!props.selectable || total.value === 0 || selectAllLoading.value) return;

  selectAllLoading.value = true;
  try {
    const all = await fetchAllRows('全选');
    if (all.length === 0) return;

    selectedMap.value = new Map(all.map((row) => [getRowKey(row), row]));
    selectedPositions.clear();
    all.forEach((row, index) => selectedPositions.set(getRowKey(row), index));
    selectedRows.value = all;
    emit('selection-change', all);

    await restoreVisibleSelection();
  } finally {
    selectAllLoading.value = false;
  }
};

/**
 * 当前列表查询参数（导出等场景复用）
 * 包含分页、排序与已生效的搜索条件
 */
const getQuery = () => ({
  page: page.value,
  size: size.value,
  sortBy: sortBy.value,
  sortOrder: sortOrder.value,
  ...appliedSearchForm.value,
});

defineExpose({
  refresh,
  reload,
  getSelection,
  getCurrentRows,
  getSelectionInListOrder,
  clearSelection,
  getAllData,
  selectAllFiltered,
  getQuery,
  setRowLoading,
  isRowLoading,
  getSort,
});
//#endregion

// ! ----- 计算属性 -----
//#region
const selectedCount = computed(() => selectedRows.value.length);
const totalPages = computed(() => (size.value > 0 ? Math.ceil(total.value / size.value) : 0));
/** 首屏无数据时展示骨架屏，避免白屏 */
const showSkeleton = computed(() => loading.value && rows.value.length === 0);
/**
 * 表格最大高度：默认按视口计算，超出后由表格内部滚动（表头吸顶），
 * 避免整页出现纵向滚动条；传 0 / 'none' 可关闭限制
 */
const tableMaxHeight = computed<number | string | undefined>(() => {
  const value = props.maxHeight;
  if (value === 0 || value === 'none' || value === '') return undefined;
  // 撑满模式默认不再限制最大高度（高度由父容器分配），显式传入时仍以传入值为准
  if (props.fillHeight && value === undefined) return undefined;
  if (typeof value === 'number') return value;
  return value ?? 'max(280px, calc(100vh - 330px))';
});

/**
 * 表格高度：撑满父容器时使用 100%，
 * 高度由父级 flex 布局分配，超出部分在表格内部滚动（表头吸顶）
 */
const tableHeight = computed<number | string | undefined>(() => {
  if (!props.fillHeight) return undefined;
  return '100%';
});

const colKey = (col: ProTableColumn<T>, i: number) => {
  return columnKey(col, i);
};
//#endregion

// ! ----- 工具 -----
//#region
const resolveSelectOptions = (f: SearchField) => {
  return f.dictType ? dictOptions(f.dictType) : f.options || [];
};
//#endregion

// ! ----- 生命周期 -----
//#region
onMounted(() => {
  if (props.syncUrl) {
    const source = route.query as QuerySource;
    applyUrlState(source);
    applyStoredPageSize(source.size);
  } else {
    initSearchForm();
    applyStoredPageSize();
  }
  if (props.immediate) fetchData();
});
//#endregion
</script>

<template>
  <div class="pro-table">
    <!-- 搜索表单 -->
    <el-form
      v-if="showSearch && searchFields.length > 0"
      class="pro-table__search"
      :model="searchForm"
      inline
      @submit.prevent="handleSearch"
    >
      <el-form-item v-for="f in searchFields" :key="f.prop" :label="f.label">
        <el-input
          v-if="!f.type || f.type === 'input'"
          v-model="searchForm[f.prop] as string"
          :placeholder="f.placeholder || `请输入${f.label}`"
          :clearable="f.clearable !== false"
          :style="{ width: typeof f.width === 'number' ? `${f.width}px` : f.width || '200px' }"
          @keyup.enter="handleSearch"
        />
        <el-select
          v-else-if="f.type === 'select'"
          v-model="searchForm[f.prop]"
          :multiple="f.multiple"
          :collapse-tags="f.multiple"
          :max-collapse-tags="3"
          :placeholder="f.placeholder || `请选择${f.label}`"
          :clearable="f.clearable !== false"
          :style="{
            width:
              typeof f.width === 'number'
                ? `${f.width}px`
                : f.width || (f.multiple ? '260px' : '200px'),
          }"
        >
          <el-option
            v-for="opt in resolveSelectOptions(f)"
            :key="opt.value"
            :label="opt.label"
            :value="opt.value"
          />
        </el-select>
        <el-cascader
          v-else-if="f.type === 'cascader'"
          :options="resolveSelectOptions(f)"
          v-model="searchForm[f.prop] as number"
          :props="{
            label: 'label',
            value: 'value',
            children: 'children',
            checkStrictly: true,
            emitPath: false,
          }"
          clearable
          placeholder="选择分类"
          :style="{
            width:
              typeof f.width === 'number'
                ? `${f.width}px`
                : f.width || (f.multiple ? '260px' : '200px'),
          }"
        />
        <el-input-number
          v-else-if="f.type === 'number'"
          v-model="searchForm[f.prop] as number"
          :placeholder="f.placeholder"
          :style="{ width: typeof f.width === 'number' ? `${f.width}px` : f.width || '200px' }"
        />
        <el-date-picker
          v-else-if="f.type === 'date'"
          v-model="searchForm[f.prop]"
          type="date"
          :placeholder="f.placeholder || '选择日期'"
          value-format="YYYY-MM-DD"
          :style="{ width: typeof f.width === 'number' ? `${f.width}px` : f.width || '200px' }"
        />
        <el-date-picker
          v-else-if="f.type === 'daterange'"
          v-model="searchForm[f.prop]"
          type="daterange"
          unlink-panels
          range-separator="至"
          start-placeholder="开始日期"
          end-placeholder="结束日期"
          value-format="YYYY-MM-DD"
          :style="{ width: typeof f.width === 'number' ? `${f.width}px` : f.width || '280px' }"
        />
      </el-form-item>
      <el-form-item>
        <el-button type="primary" :icon="Search" @click="handleSearch">查询</el-button>
        <el-button :icon="Refresh" @click="handleReset">重置</el-button>
      </el-form-item>
    </el-form>

    <!-- 已生效筛选条件 -->
    <FilterChips
      v-if="showFilterChips"
      :items="filterChips"
      @remove="removeFilter"
      @clear="clearFilters"
    />

    <!-- 工具栏 -->
    <div v-if="showToolbar" class="pro-table__toolbar">
      <div class="pro-table__toolbar-left">
        <slot name="toolbar" />
      </div>
      <div class="pro-table__toolbar-right">
        <slot name="toolbar-extra" />
        <el-button
          v-if="selectable && crossPageSelection"
          text
          type="primary"
          :loading="selectAllLoading"
          :disabled="loading"
          @click="selectAllFiltered"
        >
          全选
        </el-button>
        <el-tooltip v-if="columnSettings" content="列设置" placement="top">
          <el-button circle :icon="Setting" @click="columnSettingsVisible = true" />
        </el-tooltip>
        <el-tooltip content="刷新" placement="top">
          <el-button circle :icon="Refresh" :loading="loading" @click="refresh" />
        </el-tooltip>
      </div>
    </div>

    <!-- 批量操作栏 -->
    <slot
      v-if="selectable && selectedCount > 0"
      name="selection-bar"
      :selected="selectedRows"
      :count="selectedCount"
      :total="total"
      :select-all="selectAllFiltered"
      :select-all-loading="selectAllLoading"
      :clear="clearSelection"
    >
      <BatchActionBar :count="selectedCount" :total="total" @clear="clearSelection" />
    </slot>

    <!-- 表格 -->
    <div class="pro-table__body">
      <div v-if="showSkeleton" class="pro-table__skeleton">
        <el-skeleton :rows="6" animated />
      </div>
      <el-table
        ref="tableRef"
        v-bind="{ stripe: true, ...$attrs }"
        v-show="!showSkeleton"
        v-loading="loading"
        :data="rows"
        :row-key="rowKey"
        :height="tableHeight"
        :max-height="tableMaxHeight"
        :size="tableSize"
        :default-sort="tableDefaultSort"
        class="pro-table__table"
        @selection-change="handleSelectionChange"
        @sort-change="handleSortChange"
      >
        <el-table-column
          v-if="selectable"
          type="selection"
          width="48"
          fixed="left"
          align="center"
        />
        <el-table-column
          v-for="(col, i) in resolvedColumns"
          :key="colKey(col, i)"
          :type="col.type"
          :prop="col.prop"
          :label="col.label"
          :width="col.width"
          :min-width="col.minWidth"
          :fixed="col.fixed"
          :align="col.align || 'left'"
          :sortable="col.sortable"
          :show-overflow-tooltip="col.showOverflowTooltip"
        >
          <template v-if="col.slot || col.formatter" #default="scope">
            <slot v-if="col.slot" :name="`col-${col.slot}`" v-bind="scope" />
            <template v-else-if="col.formatter">{{ col.formatter(scope.row) }}</template>
          </template>
        </el-table-column>

        <template #empty>
          <slot name="empty" :type="resolvedEmptyType">
            <EmptyState :type="resolvedEmptyType" :title="emptyTitle">
              <template #actions>
                <slot name="empty-actions" :type="resolvedEmptyType" />
                <el-button v-if="resolvedEmptyType === 'no-result'" @click="handleReset">
                  重置筛选
                </el-button>
                <el-button
                  v-else-if="resolvedEmptyType === 'error'"
                  type="primary"
                  @click="fetchData"
                >
                  重试
                </el-button>
              </template>
            </EmptyState>
          </slot>
        </template>
      </el-table>
    </div>

    <!-- 分页 -->
    <div class="pro-table__pagination">
      <span v-if="totalPages > 1" class="pro-table__pagination-tip">共 {{ totalPages }} 页</span>
      <el-pagination
        :current-page="page"
        :page-size="size"
        :page-sizes="pageSizes"
        :total="total"
        :pager-count="5"
        background
        layout="total, sizes, prev, pager, next, jumper"
        @current-change="handlePageChange"
        @size-change="handleSizeChange"
      ></el-pagination>
    </div>

    <!-- 列设置 -->
    <ColumnSettings
      v-if="columnSettings"
      v-model="columnSettingsVisible"
      :columns="columnMetas"
      :defaults="columnDefaults"
      :density="columnConfig.density"
      @confirm="handleColumnSetting"
    />
  </div>
</template>

<style scoped lang="less">
.pro-table {
  background: var(--color-bg-container);
  padding: @spacing-md;
  border-radius: @border-radius-base;
  transition: background-color 0.3s;
  // 表格自身不撑宽外层容器，超宽内容由表格内部横向滚动
  width: 100%;
  min-width: 0;
  overflow: hidden;
  // 撑满父容器：纵向 flex 布局，占据父级剩余高度
  display: flex;
  flex-direction: column;
  flex: 1 1 auto;
  min-height: 0;

  .pro-table__search {
    flex: none;
    display: flex;
    flex-wrap: wrap;
    gap: @spacing-sm;
    margin-bottom: @spacing-md;
    padding: @spacing-md @spacing-md 0;
    background: var(--color-bg-page);
    border-radius: @border-radius-small;

    :deep(.el-form-item) {
      margin-bottom: @spacing-md;
      margin-right: 0;
    }
  }

  .pro-table__toolbar {
    flex: none;
    display: flex;
    align-items: center;
    justify-content: space-between;
    margin-bottom: @spacing-sm;
    min-height: 32px;

    .pro-table__toolbar-left,
    .pro-table__toolbar-right {
      display: flex;
      align-items: center;
      gap: @spacing-sm;
    }
  }

  // 表格区域占满剩余高度，超出部分由表格内部滚动
  .pro-table__body {
    display: flex;
    flex-direction: column;
    flex: 1 1 auto;
    min-height: 0;
  }

  .pro-table__table {
    width: 100%;
    max-width: 100%;
    flex: 1 1 auto;
    min-height: 0;

    // 表格内部的横向滚动条更细一些，避免和页面滚动条混淆
    :deep(.el-table__body-wrapper .el-scrollbar__bar.is-horizontal) {
      height: 8px;
    }
  }

  .pro-table__skeleton {
    flex: 1 1 auto;
    min-height: 0;
    overflow: hidden;
    padding: @spacing-md;
    background: var(--color-bg-container);
    border-radius: @border-radius-small;
  }

  .pro-table__pagination {
    flex: none;
    display: flex;
    justify-content: flex-end;
    align-items: center;
    gap: @spacing-sm;
    margin-top: @spacing-md;

    .pro-table__pagination-tip {
      color: var(--color-text-placeholder);
      font-size: @font-size-sm;
    }
  }
}
</style>
