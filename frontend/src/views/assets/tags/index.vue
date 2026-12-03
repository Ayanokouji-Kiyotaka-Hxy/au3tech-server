<script setup lang="ts">
import { assetsApi } from '@/api';
import {
  BatchActionBar,
  ExportDialog,
  PackageImportDialog,
  ProTable,
  FormDialog,
  I18nNameFields,
  type FormField,
  type ProTableColumn,
  type SearchField,
} from '@/components';
import type { AssetTag, AssetTagPayload, PackageExportParams } from '@/types';
import { checkBatchLimit, runBatch, showBatchResult, type BatchFailure } from '@/utils/batch';
import { confirmDeleteWithReferences } from '@/utils/delete-reference';
import { formatTime, localeLabel } from '@/utils/tools';
import { downloadBlob } from '@/utils/file';
import type { ExportConfig } from '@/utils/export';
import {
  CopyDocument,
  Delete,
  Download,
  Edit,
  MoreFilled,
  Plus,
  Setting,
  Upload,
} from '@element-plus/icons-vue';
import { ElMessage, ElMessageBox } from 'element-plus';
import { ref, useTemplateRef } from 'vue';
import { useRouter } from 'vue-router';

const router = useRouter();

const proTableRef = useTemplateRef('proTableRef');
const dialogRef = useTemplateRef('dialogRef');

// ! ----- ProTable -----
const columns: ProTableColumn<AssetTag>[] = [
  { type: 'index', label: '#', width: 40, align: 'center' },
  { prop: 'id', label: 'ID', width: 100, align: 'center' },
  { prop: 'name', label: '标签名', minWidth: 200, showOverflowTooltip: true },
  {
    prop: 'assetCount',
    label: '素材个数',
    width: 100,
    align: 'center',
    formatter: (r) => r.assetCount ?? 0,
  },
  { prop: 'locale', label: '国际化', width: 160, slot: 'locale' },
  { prop: 'createdAt', label: '创建时间', width: 150, formatter: (r) => formatTime(r.createdAt) },
  { prop: 'updatedAt', label: '更新时间', width: 150, formatter: (r) => formatTime(r.updatedAt) },
  { label: '操作', width: 200, fixed: 'right', align: 'center', slot: 'actions' },
];

const exportFieldOptions = [
  { value: 'name', label: '标签名' },
  { value: 'assetCount', label: '素材个数' },
  { value: 'locale', label: '国际化' },
  { value: 'createdAt', label: '创建时间' },
  { value: 'updatedAt', label: '更新时间' },
];

const searchFields: SearchField[] = [
  { prop: 'keyword', label: '关键词', type: 'input', placeholder: '标签名', width: 150 },
  {
    prop: 'locale',
    label: '语言',
    type: 'select',
    dictType: 'locale',
    defaultValue: 'zh',
    width: 150,
  },
];

const requestTags = async (params: { keyword?: string; page: number; size: number }) => {
  // 关键词过滤交由后端处理（含标签名、i18n 名与命中素材的标签）
  const all = await assetsApi.listTags({ ...params, withCount: true });
  const start = (params.page - 1) * params.size;
  return {
    data: all.slice(start, start + params.size),
    total: all.length,
    page: params.page,
    size: params.size,
  };
};

// ! ----- 导入导出（ZIP 包）-----
//#region
const exporting = ref(false);
const exportDialogVisible = ref(false);
const exportInitialScope = ref('current');
const importDialogVisible = ref(false);

/** 导出包命名 */
const exportFileName = (scope: string) => {
  const scopeLabel = { current: '当前页', all: '全部', selected: '选中' }[scope] ?? '导出';
  return `标签_${scopeLabel}_${new Date().toISOString().slice(0, 10)}.zip`;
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

  if (params.scope === 'current') {
    params.page = Number(query.page) || 1;
    params.size = Number(query.size) || 20;
  } else if (params.scope === 'selected') {
    const rows = proTableRef.value?.getSelection() ?? [];
    if (rows.length === 0) {
      ElMessage.warning('请先选择要导出的标签');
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
    const blob = await assetsApi.exportTagPackage(params);
    downloadBlob(exportFileName(config.scope), blob);
    ElMessage.success('导出完成');
  } catch (error) {
    ElMessage.error((error as Error)?.message || '导出失败');
  } finally {
    exporting.value = false;
  }
};

/** 下载导入示例包（由导入弹窗触发，组件内负责保存与提示） */
const downloadImportTemplate = () => assetsApi.downloadTagImportTemplate();

/** 导入预览（不写库） */
const previewImportPackage = (file: File) => assetsApi.previewTagPackage(file);

/** 导入提交（整批事务） */
const submitImportPackage = (file: File) => assetsApi.importTagPackage(file);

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

// ! ----- 新建 / 编辑 -----
/** 新增时的英文名称（多语言翻译）；仅新增模式生效 */
const i18nEn = ref('');

const onI18nEnInput = (value: string) => {
  i18nEn.value = value;
};

const fields: FormField[] = [
  {
    prop: 'name',
    label: '标签名',
    rules: [
      { required: true, message: '请输入标签名', trigger: 'blur' },
      { max: 20, message: '不超过 20 个字符', trigger: 'blur' },
    ],
  },
  {
    // 仅新增时填写：中文与「标签名」绑定，英文作为多语言翻译
    prop: 'i18nEn',
    label: '多语言名称',
    type: 'slot',
    slot: 'field-i18n',
    span: 24,
    hidden: (mode) => mode !== 'create',
  },
];

const onSubmit = async (
  data: AssetTagPayload,
  ctx: { mode: 'create' | 'edit'; original?: AssetTag },
) => {
  const name = (data.name || '').trim();
  const enName = i18nEn.value.trim();

  if (ctx.mode === 'create') {
    // 中文与主名称绑定，英文作为多语言翻译；编辑时不在此覆盖多语言（由「国际化」页维护）
    await assetsApi.createTag({
      name,
      i18n: {
        zh: { name },
        ...(enName ? { en: { name: enName } } : {}),
      },
    });
  } else if (ctx.original) {
    await assetsApi.updateTag(ctx.original.id, { name });
  }

  await proTableRef.value?.refresh();
};

const openCreate = () => {
  i18nEn.value = '';
  dialogRef.value?.open('create');
};

const openEdit = (row: AssetTag) => {
  i18nEn.value = '';
  dialogRef.value?.open('edit', row);
};

/** 复制新增：保留可复用字段，标签名追加“-副本” */
const openCopyTag = (row: AssetTag) => {
  i18nEn.value = '';
  dialogRef.value?.open('create', { name: `${row.name}-副本` });
};

const onRowAction = (command: string, row: AssetTag) => {
  if (command === 'copy') openCopyTag(row);
  else if (command === 'i18n') goI18n(row);
  else if (command === 'delete') void onDelete(row);
};

// ! ----- 删除 -----
const onDelete = async (row: AssetTag) => {
  // 删除前预检：展示被引用的素材数量与位置
  const confirmed = await confirmDeleteWithReferences(() => assetsApi.getTagReferences(row.id), {
    entity: '标签',
    name: row.name,
    refLabel: '素材',
    impact: '删除后关联将被解除',
  });
  if (!confirmed) return;

  proTableRef.value?.setRowLoading(row.id, true);
  try {
    await assetsApi.deleteTag(row.id);
    ElMessage.success('删除成功');
  } finally {
    proTableRef.value?.setRowLoading(row.id, false);
  }
  await proTableRef.value?.refresh();
};

// ! ----- 批量删除 -----
//#region
const batchDeleting = ref(false);
const batchDeleteFailures = ref<BatchFailure<AssetTag>[]>([]);

const executeBatchDelete = async (items: AssetTag[]) => {
  const result = await runBatch(
    items,
    (row) => assetsApi.deleteTag(row.id, { slient: true }),
    (row) => row.name || `#${row.id}`,
  );

  batchDeleteFailures.value = result.failed;
  proTableRef.value?.clearSelection();
  await proTableRef.value?.refresh();
  await showBatchResult(
    '删除',
    result,
    '标签',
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

const onBatchDelete = async (selected: AssetTag[]) => {
  if (selected.length === 0 || batchDeleting.value) return;
  if (!checkBatchLimit('删除', selected.length, '标签')) return;

  // 批量预检：标签行已带素材个数，直接汇总引用关联总数（无需额外请求）
  const refTotal = selected.reduce((sum, row) => sum + (row.assetCount ?? 0), 0);
  const impact =
    refTotal > 0 ? `删除后将解除 ${refTotal} 条标签与素材的引用关联。` : '删除后不影响现有素材。';

  try {
    await ElMessageBox.confirm(
      `确认删除选中的 ${selected.length} 个标签？${impact}`,
      '批量删除确认',
      { confirmButtonText: '删除', cancelButtonText: '取消', type: 'warning' },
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

const goI18n = (row: AssetTag) => {
  router.push({ name: 'AssetTagI18n', params: { id: row.id } });
};
</script>

<template>
  <div class="asset-tags-page">
    <pro-table
      ref="proTableRef"
      :columns="columns"
      :request="requestTags"
      :search-fields="searchFields"
      :selectable="true"
      :cross-page-selection="true"
      :sync-url="true"
      show-filter-chips
    >
      <!-- 空态操作 -->
      <template #empty-actions="{ type }">
        <el-button v-if="type === 'empty'" type="primary" :icon="Plus" @click="openCreate">
          新建标签
        </el-button>
      </template>

      <template #toolbar>
        <el-button type="primary" :icon="Plus" @click="openCreate">新建标签</el-button>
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

      <template #col-locale="{ row }">
        <el-space v-if="row.locale && row.locale.length > 0" :size="4">
          <el-tag v-for="loc in row.locale" :key="loc" size="small" effect="plain" type="primary">
            {{ localeLabel(loc) }}
          </el-tag>
        </el-space>
        <span v-else class="placeholder">仅主名称</span>
      </template>

      <template #col-actions="{ row }">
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
      entity="标签"
      structure-tip="导入包结构：tags.xlsx（标签数据表 + i18n 多语言表），标签名为必填项，系统中已存在的标签会校验失败。"
      :on-preview="previewImportPackage"
      :on-import="submitImportPackage"
      :download-template="downloadImportTemplate"
      template-file-name="标签导入示例包.zip"
      @imported="onPackageImported"
    />

    <!-- 导出配置弹窗 -->
    <ExportDialog
      v-model="exportDialogVisible"
      :fields="exportFieldOptions"
      storage-key="assets.tags.package.export"
      :initial-scope="exportInitialScope"
      @confirm="onExportConfirm"
    />

    <form-dialog
      ref="dialogRef"
      title="标签"
      :fields="fields"
      :submit-handler="onSubmit"
      width="900px"
    >
      <template #field-i18n="{ model }">
        <I18nNameFields
          :zh="model.name"
          :en="i18nEn"
          zh-placeholder="中文标签名（与标签名同步）"
          en-placeholder="英文标签名（可选）"
          :maxlength="20"
          @update:zh="model.name = $event"
          @update:en="onI18nEnInput"
        />
      </template>
    </form-dialog>
  </div>
</template>

<style lang="less" scoped>
.asset-tags-page {
  display: flex;
  flex-direction: column;
  // 撑满内容区：表格占满剩余高度，超出部分在表格内部滚动
  flex: 1 1 auto;
  min-height: 0;

  .placeholder {
    color: var(--color-text-placeholder);
    font-size: @font-size-sm;
  }
}
</style>
