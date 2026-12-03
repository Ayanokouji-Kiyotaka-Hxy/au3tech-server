<script setup lang="ts">
import { ref, useTemplateRef } from 'vue';
import { ElMessage, ElMessageBox } from 'element-plus';
import { Delete, Download, Edit, MoreFilled, Plus, Upload } from '@element-plus/icons-vue';
import {
  BatchActionBar,
  ExportDialog,
  FormDialog,
  JsonEditor,
  PackageImportDialog,
  ProTable,
  type ProTableColumn,
  type SearchField,
} from '@/components';
import type { FormField } from '@/components/FormDialog/types';
import * as configsApi from '@/api/configs';
import { checkBatchLimit, runBatch, showBatchResult, type BatchFailure } from '@/utils/batch';
import type { MachineConfig, MachineConfigPayload, PackageExportParams } from '@/types';
import { formatTime } from '@/utils/tools';
import { downloadBlob } from '@/utils/file';
import type { ExportConfig } from '@/utils/export';

// ! ----- ProTable -----
const proTableRef = useTemplateRef('proTableRef');
const dialogRef = useTemplateRef('dialogRef');

const columns: ProTableColumn<MachineConfig>[] = [
  { type: 'index', label: '#', width: 40, align: 'center' },
  { prop: 'machineId', label: '机器 ID', width: 150, slot: 'machineId' },
  { prop: 'machineName', label: '设备名称', minWidth: 160, showOverflowTooltip: true },
  { prop: 'createdAt', label: '创建时间', width: 150, formatter: (r) => formatTime(r.createdAt) },
  { prop: 'updatedAt', label: '更新时间', width: 150, formatter: (r) => formatTime(r.updatedAt) },
  { label: '操作', width: 200, fixed: 'right', align: 'center', slot: 'actions' },
];

const searchFields: SearchField[] = [
  {
    prop: 'keyword',
    label: '关键词',
    type: 'input',
    placeholder: '机器 ID / 机型名称',
    width: 300,
  },
];

/**
 * 后端暂未提供分页与搜索接口（GET /api/configs 返回全量），
 * 这里一次取回全量后在前端完成关键词过滤与分页，返回结构与 ProTable 约定一致。
 */
const requestConfigs = async (params: { keyword?: string; page: number; size: number }) => {
  const all = await configsApi.listConfigs();
  const keyword = (params.keyword ?? '').trim().toLowerCase();
  const filtered = keyword
    ? all.filter((row) =>
        [row.machineId, row.machineName].some((value) =>
          (value ?? '').toLowerCase().includes(keyword),
        ),
      )
    : all;
  const start = (params.page - 1) * params.size;
  return {
    data: filtered.slice(start, start + params.size),
    total: filtered.length,
    page: params.page,
    size: params.size,
  };
};

const exportFieldOptions = [
  { value: 'machineId', label: '机型ID' },
  { value: 'machineName', label: '机型名称' },
  { value: 'configData', label: '配置数据' },
  { value: 'createdAt', label: '创建时间' },
  { value: 'updatedAt', label: '更新时间' },
];

// ! ----- 导入导出（ZIP 包）-----
//#region
const exporting = ref(false);
const exportDialogVisible = ref(false);
const exportInitialScope = ref('current');
const importDialogVisible = ref(false);

/** 导出包命名 */
const exportFileName = (scope: string) => {
  const scopeLabel = { current: '当前页', all: '全部', selected: '选中' }[scope] ?? '导出';
  return `机型配置_${scopeLabel}_${new Date().toISOString().slice(0, 10)}.zip`;
};

/**
 * 组装导出参数：范围决定是传当前页分页、选中行机型 ID 还是全部配置。
 */
const buildExportParams = (scope: string, fields: string[]): PackageExportParams => {
  const query = (proTableRef.value?.getQuery?.() ?? {}) as Record<string, unknown>;
  const params: PackageExportParams = {
    scope: scope === 'current' || scope === 'selected' ? scope : 'all',
    fields,
  };

  if (params.scope === 'current') {
    params.page = Number(query.page) || 1;
    params.size = Number(query.size) || 20;
  } else if (params.scope === 'selected') {
    const rows = proTableRef.value?.getSelection() ?? [];
    if (rows.length === 0) {
      ElMessage.warning('请先选择要导出的机型配置');
      return { ...params, scope: 'all' };
    }
    params.machineIds = rows.map((row) => row.machineId);
  }

  return params;
};

/** 选中行导出的机型 ID */
const selectedMachineIds = (params: PackageExportParams): string[] =>
  Array.isArray(params.machineIds) ? (params.machineIds as string[]) : [];

const onExportConfirm = async (config: ExportConfig) => {
  if (exporting.value) return;

  if (config.fields.length === 0) {
    ElMessage.warning('请至少选择一个导出字段');
    return;
  }

  const params = buildExportParams(config.scope, config.fields);
  if (params.scope === 'selected' && selectedMachineIds(params).length === 0) return;

  exporting.value = true;
  try {
    const blob = await configsApi.exportConfigPackage(params);
    downloadBlob(exportFileName(config.scope), blob);
    ElMessage.success('导出完成');
  } catch (error) {
    ElMessage.error((error as Error)?.message || '导出失败');
  } finally {
    exporting.value = false;
  }
};

/** 下载导入示例包（由导入弹窗触发，组件内负责保存与提示） */
const downloadImportTemplate = () => configsApi.downloadConfigImportTemplate();

/** 导入预览（不写库） */
const previewImportPackage = (file: File) => configsApi.previewConfigPackage(file);

/** 导入提交（整批事务） */
const submitImportPackage = (file: File) => configsApi.importConfigPackage(file);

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

// ! ----- 批量删除 -----
//#region
const batchDeleting = ref(false);
const batchDeleteFailures = ref<BatchFailure<MachineConfig>[]>([]);

const executeBatchDelete = async (items: MachineConfig[]) => {
  const result = await runBatch(
    items,
    (row) => configsApi.deleteConfig(row.machineId, { slient: true }),
    (row) => row.machineName || row.machineId,
  );

  batchDeleteFailures.value = result.failed;
  proTableRef.value?.clearSelection();
  await proTableRef.value?.refresh();
  await showBatchResult(
    '删除',
    result,
    '配置',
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

const onBatchDelete = async (selected: MachineConfig[]) => {
  if (selected.length === 0 || batchDeleting.value) return;
  if (!checkBatchLimit('删除', selected.length, '机器配置')) return;

  try {
    await ElMessageBox.confirm(
      `确认删除选中的 ${selected.length} 台机器配置？该操作不可恢复。`,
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

// ! ----- 表单 -----
const fields: FormField[] = [
  {
    prop: 'machineId',
    label: '机型 ID',
    type: 'slot',
    slot: 'field-machineId',
    rules: [
      { required: true, message: '请输入机型 ID', trigger: 'blur' },
      { max: 64, message: '不超过 64 个字符', trigger: 'blur' },
    ],
  },
  {
    prop: 'machineName',
    label: '机型名称',
    rules: [
      { required: true, message: '请输入机型名称', trigger: 'blur' },
      { max: 100, message: '不超过 100 个字符', trigger: 'blur' },
    ],
  },
  {
    prop: 'configData',
    label: '配置 JSON',
    type: 'slot',
    slot: 'field-configJson',
  },
];

const openCreate = () => {
  dialogRef.value?.open('create');
};

const openEdit = (row: MachineConfig) => {
  dialogRef.value?.open('edit', row);
};

const onRowAction = (command: string, row: MachineConfig) => {
  if (command === 'delete') void onDelete(row);
};

const onSubmit = async (
  data: MachineConfigPayload,
  ctx: { mode: 'create' | 'edit'; original?: MachineConfig },
) => {
  const payload: MachineConfigPayload = {
    machineId: (data.machineId || '').trim(),
    machineName: (data.machineName || '').trim(),
    configData: data.configData,
  };
  // create / edit 都走 PUT upsert
  if (ctx.mode === 'create') await configsApi.createConfig(data);
  else if (ctx.original) await configsApi.updateConfig(ctx.original.machineId, payload);
  await proTableRef.value?.refresh();
};

// ! ----- 删除 -----
const onDelete = async (row: MachineConfig) => {
  try {
    await ElMessageBox.confirm(
      `确认删除机器「${row.machineId}」的配置？该操作不可恢复。`,
      '删除确认',
      { confirmButtonText: '删除', cancelButtonText: '取消', type: 'warning' },
    );
  } catch {
    return;
  }
  proTableRef.value?.setRowLoading(row.machineId, true);
  try {
    await configsApi.deleteConfig(row.machineId);
    ElMessage.success('删除成功');
  } finally {
    proTableRef.value?.setRowLoading(row.machineId, false);
  }
  await proTableRef.value?.refresh();
};
</script>

<template>
  <div class="configs-page">
    <pro-table
      ref="proTableRef"
      :columns="columns"
      :request="requestConfigs"
      :search-fields="searchFields"
      :selectable="true"
      :cross-page-selection="false"
      row-key="machineId"
      :sync-url="true"
      show-filter-chips
    >
      <!-- 空态操作 -->
      <template #empty-actions="{ type }">
        <el-button v-if="type === 'empty'" type="primary" :icon="Plus" @click="openCreate">
          新增配置
        </el-button>
      </template>

      <!-- 工具栏 -->
      <template #toolbar>
        <el-button type="primary" :icon="Plus" @click="openCreate">新增配置</el-button>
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

      <!-- 机器 ID 列 -->
      <template #col-machineId="{ row }">
        <span class="machine-id">{{ row.machineId }}</span>
      </template>

      <!-- 操作列 -->
      <template #col-actions="{ row }">
        <el-button text type="warning" :icon="Edit" @click="openEdit(row)">编辑</el-button>
        <el-dropdown trigger="click" @command="onRowAction($event, row)">
          <el-button text type="info" :icon="MoreFilled">更多</el-button>
          <template #dropdown>
            <el-dropdown-menu>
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
      entity="机型配置"
      structure-tip="导入包结构：configs.xlsx（机型配置数据表）。机型 ID 与机型名称为必填项，机型 ID 在系统中已存在会校验失败，配置数据需为合法的 JSON 对象文本。"
      :on-preview="previewImportPackage"
      :on-import="submitImportPackage"
      :download-template="downloadImportTemplate"
      template-file-name="机型配置导入示例包.zip"
      @imported="onPackageImported"
    />

    <!-- 导出配置弹窗 -->
    <ExportDialog
      v-model="exportDialogVisible"
      :fields="exportFieldOptions"
      storage-key="configs.list.package.export"
      :initial-scope="exportInitialScope"
      @confirm="onExportConfirm"
    />

    <!-- 配置编辑弹窗 -->
    <FormDialog
      ref="dialogRef"
      title="机器配置"
      :fields="fields"
      :submit-handler="onSubmit"
      width="900px"
    >
      <template #field-machineId="{ model, mode }">
        <el-input
          v-model="model.machineId"
          :disabled="mode === 'edit'"
          placeholder="例如 machine-001"
          maxlength="64"
        />
        <div v-if="mode === 'edit'" class="field-tip">机型 ID 不可修改，如需变更请删除后新建</div>
      </template>

      <template #field-configJson="{ model }">
        <div class="config-json-wrapper">
          <JsonEditor
            v-model="model.configData"
            :rows="14"
            :export-filename="`${model.machineId}-${model.machineName}配置`"
          />
          <div class="field-tip">
            配置为任意 JSON 结构，可留空（保存为 null），字段含义由业务侧约定。
          </div>
        </div>
      </template>
    </FormDialog>
  </div>
</template>

<style scoped lang="less">
.configs-page {
  // 撑满内容区：表格占满剩余高度，超出部分在表格内部滚动
  display: flex;
  flex-direction: column;
  flex: 1 1 auto;
  min-height: 0;

  .machine-id {
    font-family: 'Fira Code', Consolas, monospace;
    font-size: @font-size-sm;
    font-weight: 500;
    color: var(--color-text-primary);
  }
  // 表单插槽内容是 flex 子项，需显式撑满，否则宽控件会按内容收缩
  .config-json-wrapper {
    width: 100%;
    min-width: 0;
  }
  .field-tip {
    width: 100%;
    margin-top: @spacing-xs;
    font-size: @font-size-xs;
    line-height: 1.5;
    color: var(--color-text-placeholder);
  }
}
</style>
