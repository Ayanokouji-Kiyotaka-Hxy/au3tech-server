<script
  setup
  lang="ts"
  generic="T extends Record<string, any> = any, Q extends Record<string, any> = Record<string, any>"
>
import { computed, onMounted, ref, useTemplateRef } from 'vue';
import type { ProTableColumn, ProTableRequest, SearchField } from './types';
import type { PageResult } from '@/types';
import { Refresh, Search } from '@element-plus/icons-vue';
import type { TableInstance } from 'element-plus';
import { dictOptions } from '@/constants/dict';
import { BatchActionBar } from '@/components/BatchActionBar';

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
  /** 挂载后是否立即请求 */
  immediate?: boolean;
  /** 空态文案 */
  emptyText?: string;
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
  immediate: true,
  emptyText: '暂无数据',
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
  'selection-bar'?: (props: { selected: T[]; count: number; clear: () => void }) => unknown;
  empty?: () => unknown;
}>();

// ! ----- 状态 -----
//#region
const tableRef = useTemplateRef<TableInstance>('tableRef');
const loading = ref(false);
const rows = ref<T[]>([]) as import('vue').Ref<T[]>;
const total = ref(0);
const page = ref(1);
const size = ref(props.defaultPageSize);
const searchForm = ref<Record<string, unknown>>({});
const selectedRows = ref<T[]>([]) as import('vue').Ref<T[]>;
//#endregion

// ! ----- 初始化搜索表单 -----
//#region
const initSearchForm = () => {
  for (const f of props.searchFields) {
    searchForm.value[f.prop] = f.defaultValue ?? (f.type === 'daterange' ? null : '');
  }
};
//#endregion

// ! ----- 请求 -----
//#region
let requestSeq = 0;
const fetchData = async () => {
  const seq = ++requestSeq;
  loading.value = true;
  try {
    const raw = {
      ...props.initialQuery,
      ...searchForm.value,
      page: page.value,
      size: size.value,
    };

    const params = Object.fromEntries(
      Object.entries(raw).filter(([, v]) => {
        if (v === '' || v === null || v === undefined) return false;
        if (Array.isArray(v) && v.length === 0) return false;
        return true;
      }),
    ) as Q & { page: number; size: number };

    const res = await props.request(params);
    if (seq !== requestSeq) return;

    rows.value = res.data;
    total.value = res.total || 0;
    clearSelection();

    emit('loaded', res);
  } catch {
    if (seq !== requestSeq) return;
    rows.value = [];
    total.value = 0;
  } finally {
    if (seq === requestSeq) loading.value = false;
  }
};
//#endregion

// ! ----- 交互 -----
//#region
const handleSearch = () => {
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
  clearSelection();
  fetchData();
};

const handleSizeChange = (s: number) => {
  size.value = Math.min(s, 100);
  page.value = 1;
  clearSelection();
  fetchData();
};

const handleSelectionChange = (rows: T[]) => {
  selectedRows.value = rows;
  emit('selection-change', rows);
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

const clearSelection = () => {
  selectedRows.value = [];
  tableRef.value?.clearSelection?.();
};

defineExpose({
  refresh,
  reload,
  getSelection,
  clearSelection,
});
//#endregion

// ! ----- 计算属性 -----
//#region
const visibleColumns = computed(() => props.columns.filter((c) => c.visible !== false));
const selectedCount = computed(() => selectedRows.value.length);

const colKey = (col: ProTableColumn<T>, i: number) => {
  return col.prop || col.type || col.label || `col-${i}`;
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
  initSearchForm();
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

    <!-- 工具栏 -->
    <div v-if="showToolbar" class="pro-table__toolbar">
      <div class="pro-table__toolbar-left">
        <slot name="toolbar" />
      </div>
      <div class="pro-table__toolbar-right">
        <slot name="toolbar-extra" />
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
      :clear="clearSelection"
    >
      <BatchActionBar :count="selectedCount" :total="total" @clear="clearSelection" />
    </slot>

    <!-- 表格 -->
    <el-table
      ref="tableRef"
      v-bind="{ stripe: true, ...$attrs }"
      v-loading="loading"
      :data="rows"
      :row-key="rowKey"
      class="pro-table__table"
      @selection-change="handleSelectionChange"
    >
      <el-table-column v-if="selectable" type="selection" width="48" fixed="left" align="center" />
      <el-table-column
        v-for="(col, i) in visibleColumns"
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
        <slot name="empty">
          <el-empty :description="emptyText" :image-size="80"></el-empty>
        </slot>
      </template>
    </el-table>

    <!-- 分页 -->
    <div class="pro-table__pagination">
      <el-pagination
        :current-page="page"
        :page-size="size"
        :page-sizes="pageSizes"
        :total="total"
        background
        layout="total, sizes, prev, pager, next, jumper"
        @current-change="handlePageChange"
        @size-change="handleSizeChange"
      ></el-pagination>
    </div>
  </div>
</template>

<style scoped lang="less">
.pro-table {
  background: var(--color-bg-container);
  padding: @spacing-md;
  border-radius: @border-radius-base;
  transition: background-color 0.3s;

  .pro-table__search {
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

  .pro-table__table {
    width: 100%;
  }

  .pro-table__pagination {
    display: flex;
    justify-content: flex-end;
    margin-top: @spacing-md;
  }
}
</style>
