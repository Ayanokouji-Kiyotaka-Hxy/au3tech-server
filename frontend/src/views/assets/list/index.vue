<script setup lang="ts">
import {
  BatchActionBar,
  CsvImportDialog,
  DictTag,
  ExportDialog,
  I18nNameFields,
  ImportTemplateDialog,
  ProTable,
  UploadButton,
  type FormField,
  type ImportTemplateField,
  type ProTableColumn,
  type SearchField,
} from '@/components';
import type { AssetTag, DesignAsset, DesignAssetPayload, PageResult } from '@/types';
import * as assetsApi from '@/api/assets';
import {
  checkBatchLimit,
  runBatch,
  runBatchSequential,
  showBatchResult,
  type BatchFailure,
} from '@/utils/batch';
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
} from '@element-plus/icons-vue';
import FormDialog from '@/components/FormDialog/FormDialog.vue';
import { ElMessage, ElMessageBox } from 'element-plus';
import { formatSize, formatTime, localeLabel } from '@/utils/tools';
import { exportCsv, type ExportColumn, type ExportConfig } from '@/utils/export';
import {
  exportImportErrors,
  type CsvParseResult,
  type ImportRowError,
  type ImportValidationResult,
  type InvalidImportRow,
  type MappedImportRow,
} from '@/utils/import';
import { getDictLabel } from '@/constants/dict';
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

// ! ----- 导出 -----
//#region
const currentRows = ref<DesignAsset[]>([]);
const exporting = ref(false);
const exportDialogVisible = ref(false);

// ProTable 的 loaded 事件携带当前页数据；导出直接使用该快照，避免重复请求。
const handleLoaded = (result: PageResult<DesignAsset>) => {
  currentRows.value = result.data;
};

const exportColumns: ExportColumn<DesignAsset>[] = [
  { title: '名称', key: 'name' },
  { title: '类型', key: 'type', value: (row) => getDictLabel('assetType', row.type, row.type) },
  { title: '大小', key: 'size', value: (row) => formatSize(row.size) },
  {
    title: '标签',
    key: 'tagIds',
    value: (row) =>
      row.tagIds
        ?.map((id) => tagList.value.find((tag) => tag.id === id)?.name ?? `#${id}`)
        .join(' / ') ?? '',
  },
  { title: '语言', key: 'locale', value: (row) => row.locale?.map(localeLabel).join(' / ') ?? '' },
  { title: '创建时间', key: 'createdAt', value: (row) => formatTime(row.createdAt) },
];

const exportFieldOptions = exportColumns.map((column) => ({
  value: String(column.key),
  label: column.title,
}));

const templateDialogVisible = ref(false);
const importDialogVisible = ref(false);
const importing = ref(false);
const importFailures = ref<{ source: CsvParseResult; errors: ImportRowError[] } | null>(null);

interface AssetImportRow extends MappedImportRow {
  payload: DesignAssetPayload;
}

const HTTP_URL = /^https?:\/\//i;

const validateAssetRows = (rows: MappedImportRow[]): ImportValidationResult<AssetImportRow> => {
  const valid: AssetImportRow[] = [];
  const invalid: InvalidImportRow<AssetImportRow>[] = [];
  const seenNames = new Set<string>();

  rows.forEach((row) => {
    const issues: InvalidImportRow['issues'] = [];
    const name = row.values.name?.trim() ?? '';
    const fileURL = row.values.fileURL?.trim() ?? '';
    const thumbnail = row.values.thumbnail?.trim() ?? '';
    const tagsText = row.values.tags?.trim() ?? '';
    const metadataText = row.values.metadata?.trim() ?? '';

    if (!name) issues.push({ field: '名称', message: '不能为空' });
    else if (name.length > 100) issues.push({ field: '名称', message: '不超过 100 个字符' });
    else if (seenNames.has(name)) issues.push({ field: '名称', message: '文件内重复' });
    else seenNames.add(name);

    // CSV 只能携带文本；本地路径没有文件本体，必须拒绝并提示用户改用上传流程。
    if (!fileURL) issues.push({ field: '素材文件URL', message: '不能为空' });
    else if (!HTTP_URL.test(fileURL)) {
      issues.push({ field: '素材文件URL', message: '必须是 http:// 或 https:// 网络地址' });
    }
    if (thumbnail && !HTTP_URL.test(thumbnail)) {
      issues.push({ field: '缩略图URL', message: '必须是 http:// 或 https:// 网络地址' });
    }

    const tagIds: number[] = [];
    tagsText
      .split(/[,，]/)
      .map((value) => value.trim())
      .filter(Boolean)
      .forEach((tagName) => {
        const tag = tagList.value.find((item) => item.name === tagName);
        if (tag) tagIds.push(tag.id);
        else issues.push({ field: '标签', message: `标签「${tagName}」不存在` });
      });

    let metadata: Record<string, unknown> | null = null;
    if (metadataText) {
      try {
        const parsed = JSON.parse(metadataText) as unknown;
        if (!parsed || typeof parsed !== 'object' || Array.isArray(parsed)) {
          issues.push({ field: '扩展信息', message: '必须是 JSON 对象' });
        } else {
          metadata = parsed as Record<string, unknown>;
        }
      } catch {
        issues.push({ field: '扩展信息', message: '不是合法 JSON' });
      }
    }

    const item: AssetImportRow = {
      ...row,
      payload: {
        name,
        fileURL,
        tagIds,
        thumbnail: thumbnail || null,
        metadata,
      },
    };

    if (issues.length > 0) invalid.push({ row: item, issues });
    else valid.push(item);
  });

  return { valid, invalid };
};

const executeAssetImport = async (items: AssetImportRow[], source: CsvParseResult) => {
  const result = await runBatchSequential(
    items,
    async (row) => {
      await assetsApi.createAsset(row.payload, { slient: true });
    },
    (row) => `第 ${row.rowNumber} 行（${row.payload.name}）`,
  );
  importFailures.value = result.failed.length
    ? {
        source,
        errors: result.failed.map((failure) => {
          if (!failure.item) throw new Error('导入失败项缺少原始行');
          return {
            rowNumber: failure.item.rowNumber,
            issues: [{ field: '提交', message: failure.reason }],
          };
        }),
      }
    : null;
  importDialogVisible.value = false;
  if (result.succeeded.length > 0) await proTableRef.value?.refresh();
  await showBatchResult(
    '导入',
    result,
    '条素材',
    result.failed.length > 0
      ? () =>
          executeAssetImport(
            result.failed.flatMap((failure) => (failure.item ? [failure.item] : [])),
            source,
          )
      : undefined,
  );
};

const onImportSubmit = async (rows: MappedImportRow[], source: CsvParseResult) => {
  if (importing.value) return;
  const checked = validateAssetRows(rows);
  if (checked.invalid.length > 0 || checked.valid.length === 0) {
    ElMessage.warning('导入数据未通过校验，请重新选择文件并检查');
    return;
  }
  if (!checkBatchLimit('导入', checked.valid.length, '条素材')) return;

  importing.value = true;
  importFailures.value = null;
  try {
    await executeAssetImport(checked.valid, source);
  } catch (error) {
    console.error('素材导入发生异常', error);
    ElMessage.error('导入发生异常，部分素材可能已创建，请核对后再重试');
  } finally {
    importing.value = false;
  }
};

const downloadImportFailures = () => {
  if (!importFailures.value) return;
  exportImportErrors('导入提交错误清单', importFailures.value.source, importFailures.value.errors);
};

const assetImportTemplateFields: ImportTemplateField[] = [
  {
    key: 'name',
    title: '名称',
    description: '素材名称，必填，不超过 100 个字符',
    example: '示例素材',
    aliases: ['name'],
  },
  {
    key: 'fileURL',
    title: '素材文件URL',
    description: '仅支持 HTTP(S) 可访问 URL；本地路径不会被上传',
    example: 'https://example.com/material.png',
    aliases: ['fileURL', 'fileUrl', 'url'],
  },
  {
    key: 'thumbnail',
    title: '缩略图URL',
    description: '可选，留空时由后端按原图生成；同样仅支持 HTTP(S) URL',
    example: 'https://example.com/thumb.webp',
    aliases: ['thumbnail'],
  },
  {
    key: 'tags',
    title: '标签',
    description: '标签名称，多个用英文逗号分隔，标签需已存在',
    example: '背景,纹理',
    aliases: ['tags', 'tagIds', '标签名称'],
  },
  {
    key: 'metadata',
    title: '扩展信息',
    description: '可选，填写 JSON 字符串',
    example: '{"color":"red"}',
    aliases: ['metadata'],
  },
];

const exportDate = () => new Date().toISOString().slice(0, 10);

const resolveExportRows = async (scope: string) => {
  if (scope === 'current') return currentRows.value;
  if (scope === 'selected') {
    const rows = proTableRef.value?.getSelection() ?? [];
    if (rows.length === 0) ElMessage.warning('请先选择要导出的素材');
    return rows;
  }
  // 全部筛选结果按每页 100 条拉取后合并；上限 200 条与批量操作保持一致。
  return (await proTableRef.value?.getAllData()) ?? [];
};

const onExportConfirm = async (config: ExportConfig) => {
  if (exporting.value) return;

  // 导出列顺序完全按弹窗返回值还原，确保用户配置被尊重。
  const columns = config.fields
    .map((value) => exportColumns.find((column) => String(column.key) === value))
    .filter((column): column is ExportColumn<DesignAsset> => Boolean(column));
  if (columns.length === 0) {
    ElMessage.warning('请至少选择一个导出字段');
    return;
  }

  exporting.value = true;
  try {
    const rows = await resolveExportRows(config.scope);
    if (rows.length === 0) return;
    if (config.scope === 'selected' && !checkBatchLimit('导出', rows.length, '素材')) return;

    const scopeLabel =
      { current: '当前页', all: '全部筛选结果', selected: '选中行' }[config.scope] ?? '导出';
    exportCsv(`素材_${scopeLabel}_${exportDate()}`, rows, columns);
    ElMessage.success(`已导出 ${rows.length} 条素材`);
  } catch {
    ElMessage.error('导出失败，请稍后重试');
  } finally {
    exporting.value = false;
  }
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
      @loaded="handleLoaded"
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
        <el-button text :loading="importing" @click="importDialogVisible = true">导入</el-button>
        <el-button v-if="importFailures" text :icon="Download" @click="downloadImportFailures">
          下载导入失败清单
        </el-button>
        <el-button text @click="templateDialogVisible = true">导入模板</el-button>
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

    <!-- CSV 导入解析弹窗 -->
    <CsvImportDialog
      v-model="importDialogVisible"
      title="导入素材"
      :fields="assetImportTemplateFields"
      :validate="validateAssetRows"
      :loading="importing"
      submit-notice="全部校验通过后逐条创建，单次最多 200 行，不支持整批回滚；网络超时或中断时，重试前请先核对素材是否已创建。"
      @submit="onImportSubmit"
    />

    <!-- 导入模板弹窗 -->
    <ImportTemplateDialog
      v-model="templateDialogVisible"
      title="素材导入模板"
      filename="素材导入模板"
      :fields="assetImportTemplateFields"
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
