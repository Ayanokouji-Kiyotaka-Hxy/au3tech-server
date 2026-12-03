<script setup lang="ts">
import {
  BatchActionBar,
  DictTag,
  ExportDialog,
  I18nNameFields,
  PackageImportDialog,
  ProTable,
  UploadButton,
  type FormField,
  type ProTableColumn,
  type SearchField,
} from '@/components';
import type { AssetTag, DesignAsset, DesignAssetPayload, PackageExportParams } from '@/types';
import * as assetsApi from '@/api/assets';
import { checkBatchLimit, runBatch, showBatchResult, type BatchFailure } from '@/utils/batch';
import { computed, onMounted, ref, useTemplateRef } from 'vue';
import {
  CopyDocument,
  Delete,
  Download,
  Edit,
  MoreFilled,
  Plus,
  PriceTag,
  Setting,
  Upload,
} from '@element-plus/icons-vue';
import FormDialog from '@/components/FormDialog/FormDialog.vue';
import { ElMessage, ElMessageBox } from 'element-plus';
import { formatSize, formatTime, localeLabel } from '@/utils/tools';
import { downloadBlob } from '@/utils/file';
import type { ExportConfig } from '@/utils/export';
import { useRouter } from 'vue-router';
import JsonEditor from '@/components/JsonEditor/JsonEditor.vue';

const router = useRouter();

// ! ----- 标签数据 -----
const tagList = ref<AssetTag[]>([]);
const tagLoading = ref(false);

const loadTags = async () => {
  tagLoading.value = true;
  try {
    tagList.value = await assetsApi.listTags();
  } catch {
    tagList.value = [];
  } finally {
    tagLoading.value = false;
  }
};

const tagOptions = computed(() => tagList.value.map((t) => ({ label: t.name, value: t.id })));

// ! ----- ProTable 配置 -----
//#region
const proTableRef = useTemplateRef('proTableRef');

const columns: ProTableColumn<DesignAsset>[] = [
  { type: 'index', label: '#', width: 40, align: 'center' },
  { prop: 'thumbnail', label: '缩略图', width: 90, align: 'center', slot: 'thumbnail' },
  { prop: 'name', label: '名称', minWidth: 180, showOverflowTooltip: true, sortable: 'custom' },
  { prop: 'type', label: '类型', width: 100, slot: 'type', sortable: 'custom' },
  {
    prop: 'size',
    label: '大小',
    width: 100,
    formatter: (r) => formatSize(r.size),
    sortable: 'custom',
  },
  { prop: 'tagIds', label: '标签', minWidth: 200, slot: 'tags' },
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
  { label: '操作', width: 200, fixed: 'right', align: 'center', slot: 'actions' },
];

const searchFields = computed<SearchField[]>(() => [
  { prop: 'keyword', label: '关键词', type: 'input', placeholder: '素材名', width: 150 },
  {
    prop: 'type',
    label: '类型',
    type: 'select',
    dictType: 'assetType',
    placeholder: '图片类型',
    width: 150,
  },
  {
    prop: 'tagIds',
    label: '标签',
    type: 'select',
    multiple: true,
    options: tagOptions.value,
    defaultValue: [],
    width: 300,
  },
  {
    prop: 'tagMatch',
    label: '标签匹配',
    type: 'select',
    options: [
      { label: '全部标签', value: 'all' },
      { label: '任一标签', value: 'any' },
    ],
    defaultValue: 'all',
    clearable: false,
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

const goTagsPage = () => {
  router.push({ name: 'AssetTags' });
};
//#endregion

// ! ----- 导出（ZIP 包）-----
//#region
const exporting = ref(false);
const exportDialogVisible = ref(false);

/** 可选导出列（key 与后端 Excel 列一致） */
const exportFieldOptions = [
  { value: 'name', label: '名称' },
  { value: 'file', label: '素材文件' },
  { value: 'thumbnail', label: '缩略图' },
  { value: 'tags', label: '标签' },
  { value: 'type', label: '类型' },
  { value: 'size', label: '大小(字节)' },
  { value: 'locale', label: '语言' },
  { value: 'createdAt', label: '创建时间' },
  { value: 'updatedAt', label: '更新时间' },
  { value: 'metadata', label: '扩展信息' },
];

const importDialogVisible = ref(false);

/** 导出包命名 */
const exportFileName = (scope: string) => {
  const scopeLabel = { current: '当前页', all: '全部', selected: '选中' }[scope] ?? '导出';
  return `素材_${scopeLabel}_${new Date().toISOString().slice(0, 10)}.zip`;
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
  if (typeof query.type === 'string') params.type = query.type;
  if (typeof query.tagMatch === 'string') params.tagMatch = query.tagMatch as 'all' | 'any';
  if (typeof query.locale === 'string') params.locale = query.locale;
  if (typeof query.sortBy === 'string') params.sortBy = query.sortBy;
  if (typeof query.sortOrder === 'string') params.sortOrder = query.sortOrder;
  if (Array.isArray(query.tagIds)) {
    params.tagIds = query.tagIds.map((id) => Number(id)).filter((id) => Number.isFinite(id));
  }

  if (params.scope === 'current') {
    params.page = Number(query.page) || 1;
    params.size = Number(query.size) || 20;
  } else if (params.scope === 'selected') {
    const rows = proTableRef.value?.getSelection() ?? [];
    if (rows.length === 0) {
      ElMessage.warning('请先选择要导出的素材');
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
    const blob = await assetsApi.exportAssetPackage(params);
    downloadBlob(exportFileName(config.scope), blob);
    ElMessage.success('导出完成');
  } catch (error) {
    ElMessage.error((error as Error)?.message || '导出失败');
  } finally {
    exporting.value = false;
  }
};

/** 下载导入示例包（由导入弹窗触发，组件内负责保存与提示） */
const downloadImportTemplate = () => assetsApi.downloadAssetImportTemplate();

/** 导入预览（不写库） */
const previewImportPackage = (file: File, autoCreateTags: boolean) =>
  assetsApi.previewAssetPackage(file, autoCreateTags);

/** 导入提交（整批事务） */
const submitImportPackage = (file: File, autoCreateTags: boolean) =>
  assetsApi.importAssetPackage(file, autoCreateTags);

/** 导入包导入成功后刷新列表与标签 */
const onPackageImported = async () => {
  await proTableRef.value?.refresh();
  await loadTags();
};
//#endregion

// ! ----- 素材新增编辑 -----
//#region
const assetDialogRef = useTemplateRef('assetDialogRef');

/** 新增时的英文名称（多语言翻译）；仅新增模式生效 */
const i18nEn = ref('');

const onI18nEnInput = (value: string) => {
  i18nEn.value = value;
};

const assetFields = computed<FormField[]>(() => [
  {
    prop: 'name',
    label: '名称',
    rules: [
      { required: true, message: '请输入素材名称', trigger: 'blur' },
      { max: 100, message: '不超过 100 个字符', trigger: 'blur' },
    ],
    span: 24,
  },
  {
    prop: 'fileURL',
    label: '素材文件',
    type: 'slot',
    slot: 'field-fileURL',
    rules: [{ required: true, message: '请上传素材文件', trigger: 'change' }],
    span: 12,
  },
  {
    prop: 'thumbnail',
    label: '缩略图',
    type: 'slot',
    slot: 'field-thumbnail',
    span: 12,
  },
  {
    prop: 'tagIds',
    label: '标签',
    type: 'slot',
    slot: 'field-tagIds',
    defaultValue: [],
  },
  {
    prop: 'metadata',
    label: '扩展信息',
    type: 'slot',
    slot: 'field-metadata',
    defaultValue: null,
  },
  {
    // 仅新增时填写：中文与「名称」绑定，英文作为多语言翻译
    prop: 'i18nEn',
    label: '多语言名称',
    type: 'slot',
    slot: 'field-i18n',
    span: 24,
    hidden: (mode) => mode !== 'create',
  },
]);

const onSubmitAsset = async (
  data: DesignAssetPayload,
  ctx: { mode: 'create' | 'edit'; original?: DesignAsset },
) => {
  const name = (data.name || '').trim();
  const enName = i18nEn.value.trim();

  const payload: DesignAssetPayload = {
    name,
    fileURL: data.fileURL,
    tagIds: data.tagIds || [],
    thumbnail: data.thumbnail || null,
  };

  if (ctx.mode === 'create') {
    // 中文与主名称绑定，英文作为多语言翻译；编辑时不在此覆盖多语言（由「国际化」页维护）
    payload.i18n = {
      zh: { name },
      ...(enName ? { en: { name: enName } } : {}),
    };
    await assetsApi.createAsset(payload);
  } else if (ctx.original) {
    await assetsApi.updateAsset(ctx.original.id, payload);
  }

  await proTableRef.value?.refresh();
  await loadTags();
};

const openCreateAsset = () => {
  i18nEn.value = '';
  assetDialogRef.value?.open('create');
};

const openEditAsset = (row: DesignAsset) => {
  i18nEn.value = '';
  assetDialogRef.value?.open('edit', row);
};

/** 复制新增：保留可复用字段，去掉 id / 时间等唯一字段 */
const openCopyAsset = (row: DesignAsset) => {
  i18nEn.value = '';
  assetDialogRef.value?.open('create', {
    name: `${row.name}-副本`,
    fileURL: row.fileURL,
    thumbnail: row.thumbnail,
    tagIds: [...(row.tagIds ?? [])],
  });
};

const onRowAction = (command: string, row: DesignAsset) => {
  if (command === 'copy') openCopyAsset(row);
  else if (command === 'i18n') goI18n(row);
  else if (command === 'delete') void onDeleteAsset(row);
};

const onDeleteAsset = async (row: DesignAsset) => {
  try {
    await ElMessageBox.confirm(`确认删除素材 [${row.name}] ?`, '删除确认', {
      confirmButtonText: '删除',
      cancelButtonText: '取消',
      type: 'warning',
    });
  } catch {
    return;
  }

  proTableRef.value?.setRowLoading(row.id, true);
  try {
    await assetsApi.deleteAsset(row.id);
    ElMessage.success('删除成功');
  } finally {
    proTableRef.value?.setRowLoading(row.id, false);
  }
  await proTableRef.value?.refresh();
};
//#endregion

// ! ----- 批量操作 -----
//#region
const batchDeleting = ref(false);
const batchEditing = ref(false);
const batchEditVisible = ref(false);
const batchEditRows = ref<DesignAsset[]>([]);
const batchEditField = ref<'tagIds' | 'name' | 'metadata'>('tagIds');
const batchEditTagIds = ref<number[]>([]);
const batchEditName = ref('');
const batchEditMetadata = ref<Record<string, unknown> | null>(null);

const batchEditFieldOptions = [
  { value: 'tagIds', label: '标签' },
  { value: 'name', label: '名称' },
  { value: 'metadata', label: '扩展信息' },
] as const;

const batchEditFieldLabel = computed(
  () => batchEditFieldOptions.find((item) => item.value === batchEditField.value)?.label ?? '',
);

const assetLabel = (row: DesignAsset) => row.name || `#${row.id}`;
const batchDeleteFailures = ref<BatchFailure<DesignAsset>[]>([]);

const executeBatchDelete = async (items: DesignAsset[]) => {
  const result = await runBatch(
    items,
    (row) => assetsApi.deleteAsset(row.id, { slient: true }),
    assetLabel,
  );

  batchDeleteFailures.value = result.failed;
  proTableRef.value?.clearSelection();
  await proTableRef.value?.refresh();
  await showBatchResult(
    '删除',
    result,
    '素材',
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

const onBatchDelete = async (selected: DesignAsset[]) => {
  if (selected.length === 0 || batchDeleting.value) return;
  if (!checkBatchLimit('删除', selected.length, '素材')) return;

  try {
    await ElMessageBox.confirm(
      `确认删除选中的 ${selected.length} 个素材？此操作不可撤销。`,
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

const openBatchEdit = (selected: DesignAsset[]) => {
  if (selected.length === 0 || batchEditing.value || batchDeleting.value) return;
  if (!checkBatchLimit('编辑', selected.length, '素材')) return;

  batchEditRows.value = selected;
  batchEditField.value = 'tagIds';
  batchEditTagIds.value = [];
  batchEditName.value = '';
  batchEditMetadata.value = null;
  batchEditVisible.value = true;
};

const buildAssetPayload = (row: DesignAsset): DesignAssetPayload => ({
  name: row.name,
  fileURL: row.fileURL,
  tagIds: [...row.tagIds],
  thumbnail: row.thumbnail,
  metadata: row.metadata,
  i18n: row.i18n,
});

const buildBatchEditPayload = (row: DesignAsset): DesignAssetPayload => {
  const payload = buildAssetPayload(row);

  if (batchEditField.value === 'tagIds') payload.tagIds = [...batchEditTagIds.value];
  else if (batchEditField.value === 'name') payload.name = batchEditName.value.trim();
  else payload.metadata = batchEditMetadata.value;

  return payload;
};

const onSubmitBatchEdit = async () => {
  if (batchEditing.value || batchEditRows.value.length === 0) return;

  if (batchEditField.value === 'tagIds' && batchEditTagIds.value.length === 0) {
    ElMessage.warning('请选择要统一设置的标签');
    return;
  }
  if (batchEditField.value === 'name' && !batchEditName.value.trim()) {
    ElMessage.warning('请输入统一名称');
    return;
  }

  batchEditing.value = true;
  try {
    const result = await runBatch(
      batchEditRows.value,
      (row) =>
        assetsApi
          .updateAsset(row.id, buildBatchEditPayload(row), { slient: true })
          .then(() => undefined),
      assetLabel,
    );

    batchEditVisible.value = false;
    proTableRef.value?.clearSelection();
    await proTableRef.value?.refresh();
    await showBatchResult('编辑', result, '素材');
  } finally {
    batchEditing.value = false;
  }
};

const batchTagging = ref(false);
const batchTagVisible = ref(false);
const batchTagRows = ref<DesignAsset[]>([]);
const batchTagMode = ref<'add' | 'replace' | 'remove'>('add');
const batchTagIds = ref<number[]>([]);

const batchTagModeOptions = [
  { value: 'add', label: '追加', description: '保留原有标签，添加所选标签' },
  { value: 'replace', label: '替换', description: '用所选标签覆盖原有标签' },
  { value: 'remove', label: '移除', description: '从原有标签中移除所选标签' },
] as const;

const batchTagModeDetail = computed(() =>
  batchTagModeOptions.find((item) => item.value === batchTagMode.value),
);

const resolveBatchTagIds = (row: DesignAsset) => {
  const current = row.tagIds ?? [];
  if (batchTagMode.value === 'replace') return [...batchTagIds.value];
  if (batchTagMode.value === 'remove') {
    return current.filter((id) => !batchTagIds.value.includes(id));
  }
  return Array.from(new Set([...current, ...batchTagIds.value]));
};

const batchTagAffectedCount = computed(
  () =>
    batchTagRows.value.filter((row) => {
      const current = row.tagIds ?? [];
      const next = resolveBatchTagIds(row);
      return next.length !== current.length || next.some((id, index) => id !== current[index]);
    }).length,
);

const openBatchTag = (selected: DesignAsset[]) => {
  if (selected.length === 0 || batchTagging.value || batchEditing.value || batchDeleting.value)
    return;
  if (!checkBatchLimit('关联标签', selected.length, '素材')) return;

  batchTagRows.value = selected;
  batchTagMode.value = 'add';
  batchTagIds.value = [];
  batchTagVisible.value = true;
};

const onSubmitBatchTag = async () => {
  if (batchTagging.value || batchTagRows.value.length === 0) return;

  if (batchTagIds.value.length === 0) {
    ElMessage.warning('请选择要操作的标签');
    return;
  }
  if (batchTagAffectedCount.value === 0) {
    ElMessage.warning('所选标签不会造成变更，请调整后重试');
    return;
  }

  batchTagging.value = true;
  try {
    const result = await runBatch(
      batchTagRows.value,
      (row) =>
        assetsApi
          .updateAsset(
            row.id,
            { ...buildAssetPayload(row), tagIds: resolveBatchTagIds(row) },
            { slient: true },
          )
          .then(() => undefined),
      assetLabel,
    );

    batchTagVisible.value = false;
    proTableRef.value?.clearSelection();
    await proTableRef.value?.refresh();
    await loadTags();
    await showBatchResult('关联标签', result, '素材');
  } finally {
    batchTagging.value = false;
  }
};
//#endregion

const goI18n = (row: DesignAsset) => {
  router.push({ name: 'AssetI18n', params: { id: row.id } });
};

onMounted(() => {
  loadTags();
});
</script>

<template>
  <div class="assets-page">
    <ProTable
      ref="proTableRef"
      :columns="columns"
      :request="assetsApi.listAssets"
      :search-fields="searchFields"
      :selectable="true"
      :cross-page-selection="true"
      :sync-url="true"
      show-filter-chips
    >
      <!-- 空态操作 -->
      <template #empty-actions="{ type }">
        <template v-if="type === 'empty'">
          <el-button type="primary" :icon="Plus" @click="openCreateAsset">新建素材</el-button>
          <el-button @click="importDialogVisible = true">导入素材</el-button>
        </template>
      </template>

      <!-- 工具栏 -->
      <template #toolbar>
        <el-button type="primary" :icon="Plus" @click="openCreateAsset">新建素材</el-button>
        <el-button :icon="PriceTag" @click="goTagsPage">标签管理</el-button>
      </template>

      <template #toolbar-extra>
        <el-button text :icon="Upload" @click="importDialogVisible = true">导入</el-button>
        <el-button text :icon="Download" :loading="exporting" @click="exportDialogVisible = true">
          导出
        </el-button>
      </template>

      <!-- 批量操作栏 -->
      <template #selection-bar="{ count, selected, clear, selectAllLoading }">
        <BatchActionBar
          :count="count"
          :loading="batchDeleting || batchEditing || batchTagging || selectAllLoading"
          @clear="clear"
        >
          <el-button
            text
            type="primary"
            :icon="Edit"
            :disabled="selectAllLoading || batchDeleting || batchTagging"
            @click="openBatchEdit(selected)"
          >
            批量编辑
          </el-button>
          <el-button
            text
            type="success"
            :icon="PriceTag"
            :disabled="selectAllLoading || batchDeleting || batchEditing"
            @click="openBatchTag(selected)"
          >
            批量标签
          </el-button>
          <el-button
            text
            type="danger"
            :icon="Delete"
            :loading="batchDeleting"
            :disabled="selectAllLoading || batchEditing || batchTagging"
            @click="onBatchDelete(selected)"
          >
            批量删除
          </el-button>
        </BatchActionBar>
      </template>

      <!-- 缩略图列 -->
      <template #col-thumbnail="{ row }">
        <el-image
          v-if="row.thumbnail"
          :src="row.thumbnail"
          :preview-src-list="[row.thumbnail]"
          fit="cover"
          class="thumb"
          preview-teleported
          hide-on-click-modal
        />
        <span v-else class="placeholder">-</span>
      </template>

      <!-- 类型列 -->
      <template #col-type="{ row }">
        <DictTag type="assetType" :value="row.type" />
      </template>

      <!-- 标签列 -->
      <template #col-tags="{ row }">
        <el-space v-if="row.tagIds && row.tagIds.length > 0" :size="4">
          <el-tag v-for="tid in row.tagIds" :key="tid" size="small" effect="plain" type="info">
            {{ tagList.find((t) => t.id === tid)?.name ?? `#${tid}` }}
          </el-tag>
        </el-space>
        <span v-else class="placeholder">-</span>
      </template>

      <template #col-locale="{ row }">
        <el-space v-if="row.locale && row.locale.length > 0" :size="4">
          <el-tag v-for="loc in row.locale" :key="loc" size="small" effect="plain" type="primary">
            {{ localeLabel(loc) }}
          </el-tag>
        </el-space>
        <span v-else class="placeholder">仅主名称</span>
      </template>

      <!-- 操作列 -->
      <template #col-actions="{ row }">
        <el-button text type="warning" :icon="Edit" @click="openEditAsset(row)">编辑</el-button>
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
    </ProTable>

    <!-- ZIP 导入包弹窗 -->
    <PackageImportDialog
      v-model="importDialogVisible"
      entity="素材"
      structure-tip="导入包结构：assets.xlsx（素材数据表 + i18n 表）与 images/（图片目录），Excel 中的图片列填写包内相对路径，如 images/asset_1_file.png。导出得到什么结构，导入时就提交什么结构。"
      :on-preview="previewImportPackage"
      :on-import="submitImportPackage"
      :download-template="downloadImportTemplate"
      template-file-name="素材导入示例包.zip"
      show-auto-create-tags
      @imported="onPackageImported"
    />

    <!-- 导出配置弹窗 -->
    <ExportDialog
      v-model="exportDialogVisible"
      :fields="exportFieldOptions"
      storage-key="assets.list.export"
      @confirm="onExportConfirm"
    />

    <!-- 批量编辑弹窗 -->
    <el-dialog
      v-model="batchEditVisible"
      title="批量编辑素材"
      width="900px"
      :close-on-click-modal="false"
      :close-on-press-escape="!batchEditing"
      :show-close="!batchEditing"
    >
      <el-form label-width="100px">
        <el-form-item label="生效范围">
          <span>已选择 {{ batchEditRows.length }} 个素材</span>
        </el-form-item>

        <el-form-item label="编辑字段">
          <el-select v-model="batchEditField" style="width: 100%">
            <el-option
              v-for="item in batchEditFieldOptions"
              :key="item.value"
              :label="item.label"
              :value="item.value"
            />
          </el-select>
        </el-form-item>

        <el-form-item v-if="batchEditField === 'tagIds'" label="统一标签">
          <el-select
            v-model="batchEditTagIds"
            multiple
            filterable
            collapse-tags
            collapse-tags-tooltip
            :max-collapse-tags="4"
            placeholder="选择标签"
            style="width: 100%"
            :loading="tagLoading"
          >
            <el-option v-for="t in tagList" :key="t.id" :label="t.name" :value="t.id" />
          </el-select>
        </el-form-item>

        <el-form-item v-else-if="batchEditField === 'name'" label="统一名称">
          <el-input
            v-model="batchEditName"
            placeholder="请输入统一名称"
            maxlength="100"
            show-word-limit
          />
        </el-form-item>

        <el-form-item v-else label="统一扩展信息">
          <Json-editor
            v-model="batchEditMetadata"
            :rows="6"
            placeholder="可选，任意 JSON 结构"
            :allow-import="true"
            :allow-export="true"
          />
        </el-form-item>

        <el-alert
          :title="`提交后将覆盖选中素材的「${batchEditFieldLabel}」，不可撤销。`"
          type="warning"
          :closable="false"
          show-icon
        />
      </el-form>

      <template #footer>
        <el-button :disabled="batchEditing" @click="batchEditVisible = false">取消</el-button>
        <el-button type="primary" :loading="batchEditing" @click="onSubmitBatchEdit">
          提交
        </el-button>
      </template>
    </el-dialog>

    <!-- 批量关联标签弹窗 -->
    <el-dialog
      v-model="batchTagVisible"
      title="批量关联标签"
      width="640px"
      :close-on-click-modal="false"
      :close-on-press-escape="!batchTagging"
      :show-close="!batchTagging"
    >
      <el-form label-width="90px">
        <el-form-item label="生效范围">
          <span>已选择 {{ batchTagRows.length }} 个素材</span>
        </el-form-item>

        <el-form-item label="操作方式">
          <el-radio-group v-model="batchTagMode">
            <el-radio v-for="item in batchTagModeOptions" :key="item.value" :value="item.value">
              {{ item.label }}
            </el-radio>
          </el-radio-group>
          <div class="batch-tag-tip">{{ batchTagModeDetail?.description }}</div>
        </el-form-item>

        <el-form-item label="选择标签">
          <el-select
            v-model="batchTagIds"
            multiple
            filterable
            collapse-tags
            collapse-tags-tooltip
            :max-collapse-tags="4"
            placeholder="选择标签"
            style="width: 100%"
            :loading="tagLoading"
          >
            <el-option v-for="t in tagList" :key="t.id" :label="t.name" :value="t.id" />
          </el-select>
        </el-form-item>

        <el-alert
          :title="`预计影响 ${batchTagAffectedCount} / ${batchTagRows.length} 个素材：${batchTagModeDetail?.label ?? ''}`"
          type="info"
          :closable="false"
          show-icon
        />
      </el-form>

      <template #footer>
        <el-button :disabled="batchTagging" @click="batchTagVisible = false">取消</el-button>
        <el-button type="primary" :loading="batchTagging" @click="onSubmitBatchTag">
          提交
        </el-button>
      </template>
    </el-dialog>

    <!-- 素材表单弹窗 -->
    <FormDialog
      ref="assetDialogRef"
      title="素材"
      :fields="assetFields"
      :submit-handler="onSubmitAsset"
      width="900px"
    >
      <template #field-fileURL="{ model }">
        <UploadButton v-model="model.fileURL" :size="120" />
      </template>

      <template #field-thumbnail="{ model }">
        <UploadButton v-model="model.thumbnail" :size="100" :show-tip="false" />
      </template>

      <template #field-tagIds="{ model }">
        <el-select
          v-model="model.tagIds"
          multiple
          filterable
          collapse-tags
          collapse-tags-tooltip
          :max-collapse-tags="4"
          placeholder="选择标签"
          style="width: 100%"
          :loading="tagLoading"
        >
          <el-option v-for="t in tagList" :key="t.id" :label="t.name" :value="t.id" />
        </el-select>
      </template>

      <template #field-metadata="{ model }">
        <Json-editor v-model="model.metadata" :rows="4" placeholder="可选，任意 JSON 结构" />
      </template>

      <template #field-i18n="{ model }">
        <I18nNameFields
          :zh="model.name"
          :en="i18nEn"
          zh-placeholder="中文素材名称（与名称同步）"
          en-placeholder="英文素材名称（可选）"
          :maxlength="100"
          @update:zh="model.name = $event"
          @update:en="onI18nEnInput"
        />
      </template>
    </FormDialog>
  </div>
</template>

<style lang="less" scoped>
.assets-page {
  display: flex;
  flex-direction: column;
  gap: @spacing-md;
  // 撑满内容区：表格占满剩余高度，超出部分在表格内部滚动
  flex: 1 1 auto;
  min-height: 0;

  .thumb {
    width: 44px;
    height: 44px;
    border-radius: @border-radius-base;
    display: block;
  }

  .placeholder {
    color: var(--color-text-placeholder);
    font-size: @font-size-sm;
  }
}

.batch-tag-tip {
  margin-top: @spacing-xs;
  color: var(--color-text-secondary);
  font-size: @font-size-sm;
}
</style>
