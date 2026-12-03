<script setup lang="ts">
import type { MaterialCategory, MaterialCategoryPayload } from '@/types';
import {
  Delete,
  Edit,
  FolderAdd,
  MoreFilled,
  Plus,
  Refresh,
  Setting,
} from '@element-plus/icons-vue';
import { computed, nextTick, onMounted, ref, useTemplateRef, watch } from 'vue';
import * as materialsApi from '@/api/materials';
import {
  BatchActionBar,
  CategoryMaterialCount,
  EmptyState,
  FilterChips,
  FormDialog,
  I18nNameFields,
  type FormField,
} from '@/components';
import { ElMessage, ElMessageBox, type TableInstance } from 'element-plus';
import {
  checkBatchLimit,
  runBatchSequential,
  showBatchResult,
  type BatchFailure,
} from '@/utils/batch';
import { useRouter } from 'vue-router';
import { getDictLabel } from '@/constants/dict';
import { formatTime } from '@/utils/tools';
import { useAuthStore } from '@/stores';
import { useUrlQueryState } from '@/composables/useUrlQueryState';

const router = useRouter();
const { state: urlState } = useUrlQueryState(['keyword', 'expanded']);

watch(
  () => urlState.keyword,
  () => clearSelection(),
);

const authStore = useAuthStore();

const goI18n = (row: MaterialCategory) => {
  router.push({ name: 'MaterialCategoryI18n', params: { id: row.id } });
};

// ! ----- 数据 -----
//#region
const treeData = ref<MaterialCategory[]>([]);
const loading = ref(false);

const loadTree = async () => {
  loading.value = true;
  try {
    // withCount：返回每个分类直接关联的材料数，用于列表展示与删除前置校验
    treeData.value = await materialsApi.getCategoryTree({ withCount: true });
  } catch {
    treeData.value = [];
  } finally {
    loading.value = false;
  }
};
//#endregion

// ! ----- 层级（分类最多保留两级）-----
//#region
/** 一级（根分类）id 集合 */
const rootCategoryIds = computed(() => new Set(treeData.value.map((n) => n.id)));

/**
 * 是否允许在该行新增子分类：
 * 仅一级（根分类）可以新增，二级分类下不能再新增
 */
const canAddChild = (row: MaterialCategory) => rootCategoryIds.value.has(row.id);
//#endregion

// ! ----- 多选与批量删除 -----
//#region
const tableRef = useTemplateRef<TableInstance>('tableRef');
const selectedRows = ref<MaterialCategory[]>([]);
const batchDeleting = ref(false);
const batchDeleteFailures = ref<BatchFailure<MaterialCategory>[]>([]);

const handleSelectionChange = (rows: MaterialCategory[]) => {
  selectedRows.value = rows;
};

const clearSelection = () => {
  selectedRows.value = [];
  tableRef.value?.clearSelection?.();
};
//#endregion

// ! ----- FormDialog -----
//#region
const dialogRef = useTemplateRef('dialogRef');
const formInitial = ref<Partial<MaterialCategoryPayload>>({});
const currentEditId = ref<number | null>(null);

/** 新增时的英文名称（多语言翻译）；仅新增模式生效 */
const i18nEn = ref('');

const onI18nEnInput = (value: string) => {
  i18nEn.value = value;
};

const fields: FormField[] = [
  { prop: 'parentId', label: '父分类', type: 'slot', slot: 'field-parentId' },
  {
    prop: 'name',
    label: '分类名称',
    span: 12,
    rules: [
      { required: true, message: '请输入分类名称', trigger: 'blur' },
      { max: 50, message: '不超过 50 个字符', trigger: 'blur' },
    ],
  },
  {
    prop: 'sortOrder',
    label: '排序值',
    type: 'number',
    span: 12,
    min: 0,
    defaultValue: 0,
    placeholder: '数值越小越靠前',
  },
  {
    prop: 'vendorKey',
    label: '供应商 key',
    span: 12,
    placeholder: '可选',
  },
  {
    // 仅新增时填写：中文与「分类名称」绑定，英文作为多语言翻译
    prop: 'i18nEn',
    label: '多语言名称',
    type: 'slot',
    slot: 'field-i18n',
    span: 24,
    hidden: (mode) => mode !== 'create',
  },
];

/**
 * 父级选项：分类最多保留两级，父分类只能是根分类（一级）
 * 编辑时排除自身（其子节点随父消失，等价于排除自身及后代）
 */
const parentOptions = computed(() => {
  const roots = treeData.value.map((n) => ({ id: n.id, name: n.name }));
  if (currentEditId.value === null) return roots;
  return roots.filter((n) => n.id !== currentEditId.value);
});
//#endregion

// ! ----- 对话框 -----
//#region
const openCreateRoot = () => {
  currentEditId.value = null;
  formInitial.value = {};
  i18nEn.value = '';
  void nextTick(() => dialogRef.value?.open('create'));
};

const openCreateChild = (parentId: number) => {
  currentEditId.value = null;
  formInitial.value = { parentId };
  i18nEn.value = '';
  void nextTick(() => dialogRef.value?.open('create'));
};

const openEdit = (row: MaterialCategory) => {
  currentEditId.value = row.id;
  i18nEn.value = '';
  void nextTick(() => dialogRef.value?.open('edit', row));
};

const onRowAction = (command: string, row: MaterialCategory) => {
  if (command === 'i18n') goI18n(row);
  else if (command === 'delete') void onDelete(row);
};
//#endregion

// ! ----- 提交 -----
//#region
const onSubmit = async (
  data: MaterialCategoryPayload,
  ctx: { mode: 'create' | 'edit'; original?: MaterialCategory },
) => {
  const name = (data.name || '').trim();
  const enName = i18nEn.value.trim();

  const payload: MaterialCategoryPayload = {
    parentId: data.parentId || null,
    name,
    sortOrder: data.sortOrder ?? 0,
    source: authStore.user?.role ?? 'user',
    vendorKey: data.vendorKey || null,
  };

  if (ctx.mode === 'create') {
    // 中文与主名称绑定，英文作为多语言翻译；编辑时不在此覆盖多语言（由「国际化」页维护）
    payload.i18n = {
      zh: { name },
      ...(enName ? { en: { name: enName } } : {}),
    };
    await materialsApi.createCategory(payload);
  } else if (ctx.original) {
    await materialsApi.updateCategory(ctx.original.id, payload);
  }

  await loadTree();
};
//#endregion

// ! ----- 删除 -----
//#region
const onDelete = async (row: MaterialCategory) => {
  // 预检
  if (row.children && row.children.length > 0)
    return ElMessage.warning('该分类下有子分类，请先删除或移动子分类');
  // 列表已带该分类直接关联的材料数，与后端删除校验口径一致，提前拦截避免只报 409
  // （materialCount 是子树累计，删除校验只看本级，故用 directMaterialCount）
  if ((row.directMaterialCount ?? 0) > 0)
    return ElMessage.warning(`该分类下有 ${row.directMaterialCount} 个材料，请先移除关联材料`);

  try {
    await ElMessageBox.confirm(`确认删除分类 [${row.name}] ?`, '删除确认', {
      confirmButtonText: '删除',
      cancelButtonText: '取消',
      type: 'warning',
    });
  } catch {
    return;
  }

  try {
    await materialsApi.deleteCategory(row.id);
    ElMessage.success('删除成功');
    await loadTree();
  } catch {
    // 409（被材料引用等）由 request.ts 统一提示；如后端返回 {error} 文案则展示具体原因
  }
};
//#endregion

// ! ----- 批量删除 -----
//#region
interface CategoryTreeNode {
  row: MaterialCategory;
  depth: number;
}

const flattenCategoryTree = (nodes: MaterialCategory[], depth = 0): CategoryTreeNode[] =>
  nodes.flatMap<CategoryTreeNode>((node) => [
    { row: node, depth },
    ...flattenCategoryTree(node.children ?? [], depth + 1),
  ]);

const categoryTreeNodes = computed(() => flattenCategoryTree(treeData.value));
const allCategoryIds = computed(() => categoryTreeNodes.value.map((n) => String(n.row.id)));
const expandableCategoryIds = computed(() =>
  categoryTreeNodes.value
    .filter((n) => (n.row.children?.length ?? 0) > 0)
    .map((n) => String(n.row.id)),
);

const visibleTreeData = computed(() => {
  const keyword = urlState.keyword.trim().toLowerCase();
  if (!keyword) return treeData.value;

  const filterNodes = (nodes: MaterialCategory[]): MaterialCategory[] =>
    nodes.flatMap((node) => {
      const children = filterNodes(node.children ?? []);
      if ((node.name ?? '').toLowerCase().includes(keyword) || children.length > 0)
        return [{ ...node, children: node.children ? children : undefined }];
      return [];
    });
  return filterNodes(treeData.value);
});

const filterChips = computed(() =>
  urlState.keyword ? [{ prop: 'keyword', label: '关键词', text: urlState.keyword }] : [],
);

const clearKeyword = () => {
  urlState.keyword = '';
};

const expandedRowKeys = computed(() => {
  const expandableIds = expandableCategoryIds.value;
  const raw = urlState.expanded;
  const selected = raw === 'all' ? expandableIds : raw ? raw.split(',').filter(Boolean) : [];
  const available = new Set(allCategoryIds.value);
  return selected.filter((id) => available.has(id));
});

const handleExpandChange = (row: MaterialCategory, expanded: boolean) => {
  const current = new Set(expandedRowKeys.value);
  const id = String(row.id);
  if (expanded) current.add(id);
  else current.delete(id);
  const ids = expandableCategoryIds.value;
  urlState.expanded = ids.every((item) => current.has(item))
    ? 'all'
    : ids.filter((item) => current.has(item)).join(',');
};

const buildDeleteOrder = (selected: MaterialCategory[]) => {
  const selectedIds = new Set(selected.map((row) => row.id));
  const unique = new Map<number, { row: MaterialCategory; depth: number }>();

  flattenCategoryTree(treeData.value).forEach((node) => {
    if (selectedIds.has(node.row.id) && !unique.has(node.row.id)) unique.set(node.row.id, node);
  });

  return Array.from(unique.values())
    .sort((a, b) => b.depth - a.depth)
    .map((node) => node.row);
};

const executeBatchDelete = async (items: MaterialCategory[]) => {
  const result = await runBatchSequential(
    items,
    (row) => materialsApi.deleteCategory(row.id, { slient: true }),
    (row) => row.name || `#${row.id}`,
  );

  batchDeleteFailures.value = result.failed;
  clearSelection();
  await loadTree();
  await showBatchResult(
    '删除',
    result,
    '分类',
    result.failed.length > 0 ? retryBatchDelete : undefined,
  );
};

const retryBatchDelete = async () => {
  const items = batchDeleteFailures.value.flatMap((failure) =>
    failure.item ? [failure.item] : [],
  );
  if (items.length === 0) return;
  await executeBatchDelete(items);
};

const onBatchDelete = async () => {
  if (selectedRows.value.length === 0 || batchDeleting.value) return;

  const targets = buildDeleteOrder(selectedRows.value);
  if (targets.length === 0) return;
  if (!checkBatchLimit('删除', targets.length, '分类')) return;

  try {
    const extra =
      targets.length > selectedRows.value.length
        ? `，将自动包含 ${targets.length - selectedRows.value.length} 个子分类，并按子分类优先、父分类最后的顺序删除`
        : '，将按子分类优先、父分类最后的顺序删除';
    // 列表已带各分类直接关联的材料数，提前告知会被后端拒绝的分类
    const blocked = targets.filter((row) => (row.directMaterialCount ?? 0) > 0).length;
    const blockedTip = blocked > 0 ? `其中 ${blocked} 个分类下仍有关联材料，删除时会被拒绝。` : '';
    await ElMessageBox.confirm(
      `确认删除选中的 ${targets.length} 个分类${extra}？${blockedTip}此操作不可撤销。`,
      '批量删除确认',
      { confirmButtonText: '删除', cancelButtonText: '取消', type: 'warning' },
    );
  } catch {
    return;
  }

  batchDeleting.value = true;
  try {
    await executeBatchDelete(targets);
  } finally {
    batchDeleting.value = false;
  }
};
//#endregion

onMounted(loadTree);
</script>

<template>
  <div class="categories-page">
    <el-card>
      <template #header>
        <div class="header">
          <span>材料分类管理</span>
          <div class="header-actions">
            <el-input
              v-model="urlState.keyword"
              placeholder="搜索分类名称"
              clearable
              style="width: 200px"
            />
            <el-button :icon="Refresh" :loading="loading" @click="loadTree">刷新</el-button>
            <el-button type="primary" :icon="Plus" @click="openCreateRoot">新增根分类</el-button>
          </div>
        </div>
      </template>

      <FilterChips :items="filterChips" @remove="clearKeyword" @clear="clearKeyword" />

      <BatchActionBar
        v-if="selectedRows.length > 0"
        :count="selectedRows.length"
        :loading="batchDeleting"
        @clear="clearSelection"
      >
        <el-button
          text
          type="danger"
          :icon="Delete"
          :loading="batchDeleting"
          @click="onBatchDelete"
        >
          批量删除
        </el-button>
      </BatchActionBar>

      <el-table
        ref="tableRef"
        v-loading="loading"
        :data="visibleTreeData"
        row-key="id"
        :max-height="'max(280px, calc(100vh - 300px))'"
        :tree-props="{ children: 'children' }"
        :expand-row-keys="expandedRowKeys"
        stripe
        @selection-change="handleSelectionChange"
        @expand-change="handleExpandChange"
      >
        <template #empty>
          <EmptyState :type="urlState.keyword ? 'no-result' : 'empty'">
            <template #actions>
              <el-button v-if="urlState.keyword" @click="clearKeyword">重置关键词</el-button>
              <el-button v-else type="primary" :icon="Plus" @click="openCreateRoot">
                新增根分类
              </el-button>
            </template>
          </EmptyState>
        </template>

        <el-table-column type="selection" width="48" fixed="left" />
        <el-table-column prop="name" label="分类名称" min-width="100" />
        <el-table-column width="150" align="center">
          <template #header>
            <el-tooltip
              content="该分类及其所有子分类关联的材料总数；展开后补充显示本级数量"
              placement="top"
            >
              <span>材料数</span>
            </el-tooltip>
          </template>
          <template #default="{ row }: { row: MaterialCategory }">
            <CategoryMaterialCount
              :total="row.materialCount"
              :direct="row.directMaterialCount"
              :has-children="(row.children?.length ?? 0) > 0"
              :expanded="expandedRowKeys.includes(String(row.id))"
            />
          </template>
        </el-table-column>
        <el-table-column label="国际化" width="160">
          <template #default="{ row }: { row: MaterialCategory }">
            <el-space v-if="row.locale && row.locale.length > 0" :size="4">
              <el-tag
                v-for="loc in row.locale"
                :key="loc"
                size="small"
                effect="plain"
                type="primary"
              >
                {{ getDictLabel('locale', loc, loc) }}
              </el-tag>
            </el-space>
            <span v-else class="placeholder">仅主名称</span>
          </template>
        </el-table-column>
        <el-table-column label="创建时间" width="150">
          <template #default="{ row }">{{ formatTime(row.createdAt) }}</template>
        </el-table-column>
        <el-table-column label="更新时间" width="150">
          <template #default="{ row }">{{ formatTime(row.updatedAt) }}</template>
        </el-table-column>
        <el-table-column label="操作" width="300" fixed="right" align="center">
          <template #default="{ row }: { row: MaterialCategory }">
            <el-button
              class="add-child-btn"
              text
              type="primary"
              size="small"
              :icon="FolderAdd"
              :disabled="!canAddChild(row)"
              @click="openCreateChild(row.id)"
            >
              新增
            </el-button>
            <el-button text type="warning" size="small" :icon="Edit" @click="openEdit(row)">
              编辑
            </el-button>
            <el-dropdown trigger="click" @command="onRowAction($event, row)">
              <el-button text type="info" size="small" :icon="MoreFilled">更多</el-button>
              <template #dropdown>
                <el-dropdown-menu>
                  <el-dropdown-item command="i18n" :icon="Setting">国际化</el-dropdown-item>
                  <el-dropdown-item
                    command="delete"
                    divided
                    :icon="Delete"
                    class="dropdown-item--danger"
                  >
                    删除
                  </el-dropdown-item>
                </el-dropdown-menu>
              </template>
            </el-dropdown>
          </template>
        </el-table-column>
      </el-table>
    </el-card>

    <form-dialog
      ref="dialogRef"
      title="分类"
      width="900px"
      :fields="fields"
      :initial-data="formInitial"
      :submit-handler="onSubmit"
    >
      <template #field-parentId="{ model }">
        <el-tree-select
          v-model="model.parentId"
          :data="parentOptions"
          :props="{ label: 'name', value: 'id', children: 'children' }"
          check-strictly
          clearable
          default-expand-all
          placeholder="不选则为根分类"
          style="width: 100%"
        />
        <div class="field-tip">分类最多保留两级，父分类仅可选择一级分类</div>
      </template>

      <template #field-i18n="{ model }">
        <I18nNameFields
          :zh="model.name"
          :en="i18nEn"
          zh-placeholder="中文分类名称（与分类名称同步）"
          en-placeholder="英文分类名称（可选）"
          :maxlength="50"
          @update:zh="model.name = $event"
          @update:en="onI18nEnInput"
        />
      </template>
    </form-dialog>
  </div>
</template>

<style lang="less" scoped>
.categories-page {
  .header {
    display: flex;
    align-items: center;
    justify-content: space-between;

    .header-actions {
      display: flex;
      gap: @spacing-sm;
    }
  }

  .placeholder {
    color: var(--color-text-placeholder);
    font-size: @font-size-sm;
  }

  .field-tip {
    width: 100%;
    margin-top: @spacing-xs;
    font-size: @font-size-xs;
    color: var(--color-text-placeholder);
  }

  // element-plus 的 primary + text 按钮禁用时文字仍是白色（--el-button-disabled-text-color 被 primary 覆写），
  // 这里改回灰色，保证「不可用」在视觉上可辨（cursor 由组件自身处理）
  .add-child-btn.is-disabled {
    --el-button-disabled-text-color: var(--el-text-color-placeholder);
  }

  .i18n-editor {
    display: flex;
    flex-direction: column;
    gap: @spacing-sm;
    width: 100%;
  }
}
</style>
