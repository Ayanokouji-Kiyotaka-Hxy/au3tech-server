<script setup lang="ts">
import { ref, useTemplateRef } from 'vue';
import { ElMessage, ElMessageBox } from 'element-plus';
import { Delete, Download, Edit, MoreFilled, Plus } from '@element-plus/icons-vue';
import {
  BatchActionBar,
  FormDialog,
  JsonEditor,
  ListExport,
  ProTable,
  type ProTableColumn,
  type SearchField,
} from '@/components';
import type { FormField } from '@/components/FormDialog/types';
import * as configsApi from '@/api/configs';
import { checkBatchLimit, runBatch, showBatchResult, type BatchFailure } from '@/utils/batch';
import type { MachineConfig, MachineConfigPayload } from '@/types';
import { formatTime } from '@/utils/tools';
import type { ExportColumn } from '@/utils/export';

// ! ----- ProTable -----
const proTableRef = useTemplateRef('proTableRef');
const listExportRef = useTemplateRef('listExportRef');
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

const exportColumns: ExportColumn<MachineConfig>[] = [
  { key: 'machineId', title: '机器 ID' },
  { key: 'machineName', title: '设备名称' },
  { key: 'createdAt', title: '创建时间', value: (row) => formatTime(row.createdAt) },
  { key: 'updatedAt', title: '更新时间', value: (row) => formatTime(row.updatedAt) },
];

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
        <ListExport
          ref="listExportRef"
          entity="机器配置"
          storage-key="configs.list.export"
          :columns="exportColumns"
          :get-current-rows="() => proTableRef?.getCurrentRows() ?? []"
          :get-selected-rows="() => proTableRef?.getSelectionInListOrder() ?? []"
          :disabled="batchDeleting"
        />
      </template>

      <!-- 批量操作栏 -->
      <template #selection-bar="{ count, selected, clear, selectAllLoading }">
        <BatchActionBar :count="count" :loading="batchDeleting" @clear="clear">
          <el-button
            text
            type="primary"
            :icon="Download"
            :disabled="batchDeleting || selectAllLoading"
            @click="listExportRef?.openSelected()"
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
