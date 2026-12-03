<script setup lang="ts">
import { materialsApi } from '@/api';
import { checkBatchLimit, runBatch, showBatchResult, type BatchFailure } from '@/utils/batch';
import {
  BatchActionBar,
  DetailDrawer,
  ExportDialog,
  FormDialog,
  I18nNameFields,
  MaterialDetailContent,
  PackageImportDialog,
  ProTable,
  TagList,
  type FormField,
  type ProTableColumn,
  type SearchField,
  type SearchOption,
  type TagListItem,
} from '@/components';
import { getDictLabel } from '@/constants/dict';
import { useAuthStore } from '@/stores';
import type {
  MaterialFeature,
  Material,
  MaterialCategory,
  MaterialPayload,
  MaterialScheme,
  MaterialSchemePayload,
  PackageExportParams,
} from '@/types';
import { formatTime } from '@/utils/tools';
import { downloadBlob } from '@/utils/file';
import type { ExportConfig } from '@/utils/export';
import {
  CopyDocument,
  Delete,
  Download,
  Edit,
  Link,
  MoreFilled,
  Plus,
  Setting,
  Upload,
} from '@element-plus/icons-vue';
import { ElMessage, ElMessageBox } from 'element-plus';
import { computed, onMounted, ref, useTemplateRef } from 'vue';
import { useRouter } from 'vue-router';

const router = useRouter();

const authStore = useAuthStore();

const goI18n = (row: Material) => {
  router.push({ name: 'MaterialI18n', params: { id: row.id } });
};

// ! ----- 分类与特性缓存 -----
//#region
const categoryTree = ref<MaterialCategory[]>([]);
const categoryMap = ref<Map<number, string>>(new Map());
const featureList = ref<MaterialFeature[]>([]);
const featureMap = ref<Map<number, string>>(new Map());

// const flattenCategories = (nodes: MaterialCategory[]) => {
//   const flat: { label: string; value: number }[] = [];
//   const m = new Map<number, string>();
//   const walk = (list: MaterialCategory[], prefix = '') => {
//     for (const n of list) {
//       const label = prefix ? `${prefix} / ${n.name}` : n.name;
//       flat.push({ label, value: n.id });
//       m.set(n.id, n.name);
//       if (n.children) walk(n.children, label);
//     }
//   };
//   walk(nodes);
//   categoryMap.value = m;
//   return flat;
// };

const simplifyCategories = (nodes: MaterialCategory[]): SearchOption[] => {
  const simple: SearchOption[] = [];
  nodes.forEach((node) => {
    const temp: SearchOption = { label: node.name, value: node.id };
    categoryMap.value.set(node.id, node.name);
    if (node.children) temp.children = simplifyCategories(node.children);
    simple.push(temp);
  });

  return simple;
};

const categoryOptions = ref<SearchOption[]>([]);

const loadCategories = async () => {
  try {
    categoryTree.value = await materialsApi.getCategoryTree();
    // categoryOptions.value = flattenCategories(categoryTree.value);
    categoryOptions.value = simplifyCategories(categoryTree.value);
  } catch {
    categoryTree.value = [];
    categoryOptions.value = [];
  }
};

const loadFeatures = async () => {
  try {
    featureList.value = (await materialsApi.listFeatures({ size: 1_000 })).data;
    const m = new Map<number, string>();
    for (const f of featureList.value) m.set(f.id, f.content);
    featureMap.value = m;
  } catch {
    featureList.value = [];
  }
};
//#endregion

// ! ----- ProTable 配置 -----
//#region
const proTableRef = useTemplateRef('proTableRef');

/** 特性标签：最多展示 2 个，其余折叠为 +N，hover 查看全部 */
const featureTagItems = (row: Material): TagListItem[] =>
  (row.featureIds ?? []).map((fid) => ({
    key: fid,
    label: featureMap.value.get(fid) ?? `#${fid}`,
    type: 'success' as const,
  }));

const columns: ProTableColumn<Material>[] = [
  { type: 'index', label: '#', width: 40, align: 'center' },
  {
    prop: 'name',
    label: '材料名称',
    minWidth: 150,
    showOverflowTooltip: true,
    sortable: 'custom',
  },
  { prop: 'brand', label: '品牌', width: 80, showOverflowTooltip: true, sortable: 'custom' },
  {
    prop: 'thicknessMm',
    label: '厚度',
    width: 80,
    formatter: (r) => (r.thicknessMm != null ? `${r.thicknessMm} mm` : '—'),
    sortable: 'custom',
  },
  {
    prop: 'categoryId',
    label: '分类',
    width: 100,
    formatter: (r) => categoryMap.value.get(r.categoryId) ?? `#${r.categoryId}`,
  },
  { prop: 'featureIds', label: '特性', minWidth: 400, slot: 'features' },
  {
    prop: 'schemeCount',
    label: '方案',
    width: 90,
    align: 'center',
    formatter: (r) => `${r.schemeCount} 个`,
  },
  { prop: 'locale', label: '国际化', width: 160, slot: 'locale' },
  {
    prop: 'createdAt',
    label: '创建时间',
    width: 150,
    formatter: (r) => formatTime(r.createdAt),
    sortable: 'custom',
  },
  {
    prop: 'updatedAt',
    label: '更新时间',
    width: 150,
    formatter: (r) => formatTime(r.updatedAt),
    sortable: 'custom',
  },
  { label: '操作', width: 300, fixed: 'right', align: 'center', slot: 'actions' },
];

const exportFieldOptions = [
  { value: 'name', label: '材料名称' },
  { value: 'category', label: '分类' },
  { value: 'brand', label: '品牌' },
  { value: 'thicknessMm', label: '厚度(mm)' },
  { value: 'characteristics', label: '特性描述' },
  { value: 'features', label: '特性标签' },
  { value: 'stableMaterialId', label: '稳定ID' },
  { value: 'locale', label: '国际化' },
  { value: 'createdAt', label: '创建时间' },
  { value: 'updatedAt', label: '更新时间' },
];

const searchFields = computed<SearchField[]>(() => [
  { prop: 'keyword', label: '关键词', type: 'input', placeholder: '材料名称', width: 150 },
  {
    prop: 'categoryId',
    label: '分类',
    type: 'cascader',
    options: categoryOptions.value,
    width: 150,
  },
  {
    prop: 'locale',
    label: '语言',
    type: 'select',
    dictType: 'locale',
    defaultValue: 'zh',
    width: 150,
  },
]);
//#endregion

// ! ----- 导入导出（ZIP 包）-----
//#region
const exporting = ref(false);
const exportDialogVisible = ref(false);
const exportInitialScope = ref('current');
const importDialogVisible = ref(false);

/** 导出包命名 */
const exportFileName = (scope: string) => {
  const scopeLabel = { current: '当前页', all: '全部', selected: '选中' }[scope] ?? '导出';
  return `材料_${scopeLabel}_${new Date().toISOString().slice(0, 10)}.zip`;
};

/**
 * 组装导出参数：筛选条件沿用列表当前状态，
 * 范围决定是传当前页分页、选中行 ID 还是全部筛选结果。
 */
const buildExportParams = (scope: string, fields: string[]): PackageExportParams => {
  const query = (proTableRef.value?.getQuery?.() ?? {}) as Record<string, unknown>;
  const params: PackageExportParams = {
    scope: scope === 'current' || scope === 'selected' ? scope : 'all',
    fields,
  };

  if (typeof query.keyword === 'string') params.keyword = query.keyword;
  if (typeof query.locale === 'string') params.locale = query.locale;
  if (typeof query.sortBy === 'string') params.sortBy = query.sortBy;
  if (typeof query.sortOrder === 'string') params.sortOrder = query.sortOrder;
  if (query.categoryId != null && query.categoryId !== '') {
    params.categoryId = Number(query.categoryId);
  }

  if (params.scope === 'current') {
    params.page = Number(query.page) || 1;
    params.size = Number(query.size) || 10;
  } else if (params.scope === 'selected') {
    const rows = proTableRef.value?.getSelection() ?? [];
    if (rows.length === 0) {
      ElMessage.warning('请先选择要导出的材料');
      return { ...params, scope: 'all', ids: [] };
    }
    params.ids = rows.map((row) => row.id);
  }

  return params;
};

const onExportConfirm = async (config: ExportConfig) => {
  if (exporting.value) return;

  if (config.fields.length === 0) {
    ElMessage.warning('请至少选择一个导出字段');
    return;
  }

  const params = buildExportParams(config.scope, config.fields);
  if (params.scope === 'selected' && (!params.ids || params.ids.length === 0)) return;

  exporting.value = true;
  try {
    const blob = await materialsApi.exportMaterialPackage(params);
    downloadBlob(exportFileName(config.scope), blob);
    ElMessage.success('导出完成');
  } catch (error) {
    ElMessage.error((error as Error)?.message || '导出失败');
  } finally {
    exporting.value = false;
  }
};

/** 下载导入示例包（由导入弹窗触发，组件内负责保存与提示） */
const downloadImportTemplate = () => materialsApi.downloadMaterialImportTemplate();

/** 导入预览（不写库） */
const previewImportPackage = (file: File) => materialsApi.previewMaterialPackage(file);

/** 导入提交（整批事务） */
const submitImportPackage = (file: File) => materialsApi.importMaterialPackage(file);

/** 导入成功后刷新列表 */
const onPackageImported = async () => {
  await proTableRef.value?.refresh();
};

/** 打开导出弹窗（可指定范围） */
const openExportDialog = (scope: string) => {
  exportInitialScope.value = scope;
  exportDialogVisible.value = true;
};
//#endregion

// ! ----- 材料表单 -----
//#region
const dialogRef = useTemplateRef('dialogRef');

/** 新增时的英文名称（多语言翻译）；仅新增模式生效 */
const i18nEn = ref('');

const onI18nEnInput = (value: string) => {
  i18nEn.value = value;
};

const fields: FormField[] = [
  { prop: 'categoryId', label: '分类', type: 'slot', slot: 'field-categoryId', span: 24 },
  {
    prop: 'name',
    label: '材料名称',
    span: 24,
    rules: [
      { required: true, message: '请输入材料名称', trigger: 'blur' },
      { max: 100, message: '不超过 100 个字符', trigger: 'blur' },
    ],
  },
  { prop: 'brand', label: '品牌', span: 12, placeholder: '可选' },
  {
    prop: 'thicknessMm',
    label: '厚度(mm)',
    type: 'number',
    span: 12,
    min: 0,
    step: 0.1,
    precision: 2,
  },
  {
    prop: 'featureIds',
    label: '特性标签',
    type: 'slot',
    slot: 'field-featureIds',
    defaultValue: [],
  },
  {
    // 仅新增时填写：中文与「材料名称」绑定，英文作为多语言翻译
    prop: 'i18nEn',
    label: '多语言名称',
    type: 'slot',
    slot: 'field-i18n',
    span: 24,
    hidden: (mode) => mode !== 'create',
  },
];
//#endregion

// ! ----- 提交处理 -----
//#region
const schemesToPayload = (schemes?: MaterialScheme[]): MaterialSchemePayload[] => {
  if (!schemes || schemes.length === 0) return [];
  return schemes.map((s) => ({
    schemeName: s.schemeName,
    machineId: s.machineId,
    modeId: s.modeId,
    processType: s.processType,
    laserType: s.laserType,
    isDefault: s.isDefault,
    paramsList: s.paramsList,
  }));
};

const onSubmit = async (
  data: MaterialPayload,
  ctx: { mode: 'create' | 'edit'; original?: Material },
) => {
  console.log(authStore.user?.role ?? 'user');

  const name = (data.name || '').trim();
  const enName = i18nEn.value.trim();

  const payload: MaterialPayload = {
    categoryId: data.categoryId,
    name,
    brand: data.brand || '',
    source: authStore.user?.role ?? 'user',
    thicknessMm: Number(data.thicknessMm),
    characteristics: data.characteristics || '',
    featureIds: data.featureIds || [],
    // 编辑时保留原方案（避免 PUT 全量覆盖语义下丢失）；新建时不传
    schemes:
      ctx.mode === 'edit' && ctx.original ? schemesToPayload(ctx.original.schemes) : undefined,
  };

  console.log(payload);

  if (ctx.mode === 'create') {
    // 中文与主名称绑定，英文作为多语言翻译；编辑时不在此覆盖多语言（由「国际化」页维护）
    payload.i18n = {
      zh: { name },
      ...(enName ? { en: { name: enName } } : {}),
    };
    await materialsApi.createMaterial(payload);
  } else if (ctx.original) {
    await materialsApi.updateMaterial(ctx.original.id, payload);
  }

  await proTableRef.value?.refresh();
  // 详情抽屉打开时同步刷新抽屉内容
  detailContentRef.value?.reload();
};

const openCreate = () => {
  i18nEn.value = '';
  dialogRef.value?.open('create');
};

const openEdit = (row: Material) => {
  i18nEn.value = '';
  dialogRef.value?.open('edit', row);
};

/** 复制新增：保留可复用字段，去掉 id / 时间等唯一字段 */
const openCopyMaterial = (row: Material) => {
  // 列表已带 i18n，英文翻译可一并复制
  i18nEn.value = row.i18n?.en?.name ?? '';
  dialogRef.value?.open('create', {
    categoryId: row.categoryId,
    name: `${row.name}-副本`,
    brand: row.brand,
    thicknessMm: row.thicknessMm,
    characteristics: row.characteristics,
    featureIds: [...(row.featureIds ?? [])],
  });
};

const onRowAction = (command: string, row: Material) => {
  if (command === 'copy') openCopyMaterial(row);
  else if (command === 'i18n') goI18n(row);
  else if (command === 'delete') void onDelete(row);
};

//#endregion

// ! ----- 详情抽屉 -----
//#region
const detailVisible = ref(false);
const detailId = ref<number | null>(null);
const detailMaterial = ref<Material | null>(null);
const detailContentRef = useTemplateRef('detailContentRef');

/** 打开详情抽屉：不离开列表，筛选 / 分页 / 滚动位置保持不变 */
const goDetail = (row: Material) => {
  detailId.value = row.id;
  // 先用行数据占位，避免抽屉标题闪烁
  detailMaterial.value = row;
  detailVisible.value = true;
};

const onDetailLoaded = (value: Material) => {
  detailMaterial.value = value;
};

/** 抽屉内方案变动后刷新列表（方案数量列） */
const onDetailRefresh = async () => {
  await proTableRef.value?.refresh();
};

/** 在完整详情页打开（保留原路由） */
const openDetailPage = () => {
  if (!detailId.value) return;
  router.push({ name: 'MaterialDetail', params: { id: detailId.value } });
};

/** 抽屉内编辑材料（复用列表编辑弹窗） */
const onDetailEdit = () => {
  if (!detailMaterial.value) return;
  openEdit(detailMaterial.value);
};
//#endregion

// ! ----- 删除 -----
//#region
const onDelete = async (row: Material) => {
  try {
    await ElMessageBox.confirm(`确认删除材料 [${row.name}] ?`, '删除确认', {
      confirmButtonText: '删除',
      cancelButtonText: '取消',
      type: 'warning',
    });
  } catch {
    return;
  }

  proTableRef.value?.setRowLoading(row.id, true);
  try {
    await materialsApi.deleteMaterial(row.id);
    ElMessage.success('删除成功');
  } finally {
    proTableRef.value?.setRowLoading(row.id, false);
  }
  await proTableRef.value?.refresh();
};
//#endregion

// ! ----- 批量删除 -----
//#region
const batchDeleting = ref(false);
const batchDeleteFailures = ref<BatchFailure<Material>[]>([]);

const executeBatchDelete = async (items: Material[]) => {
  const result = await runBatch(
    items,
    (row) => materialsApi.deleteMaterial(row.id, { slient: true }),
    (row) => row.name || `#${row.id}`,
  );

  batchDeleteFailures.value = result.failed;
  proTableRef.value?.clearSelection();
  await proTableRef.value?.refresh();
  await showBatchResult(
    '删除',
    result,
    '材料',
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

const onBatchDelete = async (selected: Material[]) => {
  if (selected.length === 0 || batchDeleting.value) return;
  if (!checkBatchLimit('删除', selected.length, '材料')) return;

  try {
    await ElMessageBox.confirm(
      `确认删除选中的 ${selected.length} 个材料？此操作不可撤销。`,
      '批量删除确认',
      {
        confirmButtonText: '删除',
        cancelButtonText: '取消',
        type: 'warning',
      },
    );
  } catch {
    return;
  }

  batchDeleting.value = true;
  try {
    await executeBatchDelete(selected);
  } finally {
    batchDeleting.value = false;
  }
};
//#endregion

onMounted(() => {
  loadCategories();
  loadFeatures();
});
</script>

<template>
  <div class="materials-page">
    <pro-table
      ref="proTableRef"
      :columns="columns"
      :request="materialsApi.listMaterials"
      :search-fields="searchFields"
      :selectable="true"
      :cross-page-selection="true"
      :sync-url="true"
      show-filter-chips
    >
      <!-- 空态操作 -->
      <template #empty-actions="{ type }">
        <el-button v-if="type === 'empty'" type="primary" :icon="Plus" @click="openCreate">
          新建材料
        </el-button>
      </template>

      <template #toolbar>
        <el-button type="primary" :icon="Plus" @click="openCreate">新建材料</el-button>
      </template>

      <template #toolbar-extra>
        <el-button text :icon="Upload" @click="importDialogVisible = true">导入</el-button>
        <el-button text :icon="Download" :loading="exporting" @click="openExportDialog('current')">
          导出
        </el-button>
      </template>

      <!-- 批量操作栏 -->
      <template #selection-bar="{ count, selected, clear, selectAllLoading }">
        <BatchActionBar :count="count" :loading="batchDeleting" @clear="clear">
          <el-button
            text
            type="primary"
            :icon="Download"
            :disabled="batchDeleting || selectAllLoading"
            @click="openExportDialog('selected')"
          >
            导出选中
          </el-button>
          <el-button
            text
            type="danger"
            :icon="Delete"
            :loading="batchDeleting"
            @click="onBatchDelete(selected)"
          >
            批量删除
          </el-button>
        </BatchActionBar>
      </template>

      <!-- 特性列：最多 2 个标签，其余折叠为 +N，hover 展示全部 -->
      <template #col-features="{ row }">
        <TagList :items="featureTagItems(row)" :max="2" />
      </template>

      <!-- 多语言列 -->
      <template #col-locale="{ row }">
        <el-space v-if="row.locale && row.locale.length > 0" :size="4">
          <el-tag v-for="loc in row.locale" :key="loc" size="small" effect="plain" type="primary">
            {{ getDictLabel('locale', loc, loc) }}
          </el-tag>
        </el-space>
        <span v-else class="placeholder">仅主名称</span>
      </template>

      <!-- 操作列 -->
      <template #col-actions="{ row }">
        <el-button text type="primary" :icon="Link" @click="goDetail(row)">详情</el-button>
        <el-button text type="warning" :icon="Edit" @click="openEdit(row)">编辑</el-button>
        <el-dropdown trigger="click" @command="onRowAction($event, row)">
          <el-button text type="info" :icon="MoreFilled">更多</el-button>
          <template #dropdown>
            <el-dropdown-menu>
              <el-dropdown-item command="copy" :icon="CopyDocument">复制</el-dropdown-item>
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
    </pro-table>

    <!-- ZIP 导入包弹窗 -->
    <PackageImportDialog
      v-model="importDialogVisible"
      entity="材料"
      structure-tip="导入包结构：materials.xlsx（材料数据表 + i18n 多语言表）。材料名称与分类为必填项，分类填写已有分类名称（二级分类可写成「一级/二级」），特性标签填写已有特性名称。工艺方案暂不支持通过导入包维护。"
      :on-preview="previewImportPackage"
      :on-import="submitImportPackage"
      :download-template="downloadImportTemplate"
      template-file-name="材料导入示例包.zip"
      @imported="onPackageImported"
    />

    <!-- 导出配置弹窗 -->
    <ExportDialog
      v-model="exportDialogVisible"
      :fields="exportFieldOptions"
      storage-key="materials.list.package.export"
      :initial-scope="exportInitialScope"
      @confirm="onExportConfirm"
    />

    <form-dialog
      ref="dialogRef"
      title="材料"
      :fields="fields"
      :submit-handler="onSubmit"
      width="900px"
    >
      <template #field-categoryId="{ model }">
        <!-- <el-tree-select
          v-model="model.categoryId"
          :data="categoryTree"
          :props="{ label: 'name', value: 'id', children: 'children' }"
          check-strictly
          clearable
          default-expand-all
          placeholder="选择分类"
          style="width: 100%"
        /> -->
        <el-cascader
          :options="categoryTree"
          v-model="model.categoryId"
          :props="{
            label: 'name',
            value: 'id',
            children: 'children',
            checkStrictly: true,
            emitPath: false,
          }"
          clearable
          placeholder="选择分类"
          style="width: 100%"
        />
      </template>

      <template #field-featureIds="{ model }">
        <el-select
          v-model="model.featureIds"
          multiple
          filterable
          collapse-tags
          collapse-tags-tooltip
          :max-collapse-tags="5"
          placeholder="选择特性标签"
          style="width: 100%"
        >
          <el-option v-for="f in featureList" :key="f.id" :label="f.content" :value="f.id" />
        </el-select>
      </template>

      <template #field-i18n="{ model }">
        <I18nNameFields
          :zh="model.name"
          :en="i18nEn"
          zh-placeholder="中文材料名称（与材料名称同步）"
          en-placeholder="英文材料名称（可选）"
          :maxlength="100"
          @update:zh="model.name = $event"
          @update:en="onI18nEnInput"
        />
      </template>
    </form-dialog>

    <!-- 详情抽屉：不离开列表，筛选 / 分页 / 滚动位置保持不变 -->
    <DetailDrawer v-model="detailVisible" :title="detailMaterial?.name || '材料详情'" size="75%">
      <MaterialDetailContent
        v-if="detailId"
        ref="detailContentRef"
        :material-id="detailId"
        @loaded="onDetailLoaded"
        @refresh="onDetailRefresh"
      />

      <template #footer>
        <el-button text type="primary" @click="openDetailPage">在完整页面打开</el-button>
        <el-button @click="detailVisible = false">关闭</el-button>
        <el-button type="primary" :icon="Edit" :disabled="!detailMaterial" @click="onDetailEdit">
          编辑材料
        </el-button>
      </template>
    </DetailDrawer>
  </div>
</template>

<style lang="less" scoped>
.materials-page {
  // 撑满内容区：表格占满剩余高度，超出部分在表格内部滚动
  display: flex;
  flex-direction: column;
  flex: 1 1 auto;
  min-height: 0;

  .placeholder {
    color: var(--color-text-placeholder);
    font-size: @font-size-sm;
  }

  .i18n-editor {
    display: flex;
    flex-direction: column;
    gap: @spacing-sm;
    width: 100%;
  }
}
</style>
