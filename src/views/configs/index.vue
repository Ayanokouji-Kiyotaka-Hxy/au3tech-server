<script setup lang="ts">
import { computed, onMounted, ref, useTemplateRef, watch } from 'vue';
import { ElMessage, ElMessageBox, type TableInstance } from 'element-plus';
import { Delete, Download, Edit, MoreFilled, Plus, Refresh } from '@element-plus/icons-vue';
import {
  BatchActionBar,
  EmptyState,
  FilterChips,
  FormDialog,
  JsonEditor,
  ListExport,
} from '@/components';
import type { FormField } from '@/components/FormDialog/types';
import * as configsApi from '@/api/configs';
import { checkBatchLimit, runBatch, showBatchResult, type BatchFailure } from '@/utils/batch';
import type { MachineConfig, MachineConfigPayload } from '@/types';
import { formatTime } from '@/utils/tools';
import type { ExportColumn } from '@/utils/export';
import { useUrlQueryState } from '@/composables/useUrlQueryState';

// ! ----- 列表 -----
const loading = ref(false);
const rows = ref<MachineConfig[]>([]);
const { state: urlState } = useUrlQueryState(['keyword']);

watch(
  () => urlState.keyword,
  () => clearSelection(),
);
const listExportRef = useTemplateRef('listExportRef');
const exportColumns: ExportColumn<MachineConfig>[] = [
  { key: 'machineId', title: '机器 ID' },
  { key: 'machineName', title: '设备名称' },
  { key: 'createdAt', title: '创建时间', value: (row) => formatTime(row.createdAt) },
  { key: 'updatedAt', title: '更新时间', value: (row) => formatTime(row.updatedAt) },
];

const loadConfigs = async () => {
  loading.value = true;
  try {
    rows.value = await configsApi.listConfigs();
  } catch {
    rows.value = [];
  } finally {
    loading.value = false;
  }
};

const visibleRows = computed(() => {
  const keyword = urlState.keyword.trim().toLowerCase();
  if (!keyword) return rows.value;
  return rows.value.filter((row) =>
    [row.machineId, row.machineName].some((value) => (value ?? '').toLowerCase().includes(keyword)),
  );
});

const filterChips = computed(() =>
  urlState.keyword ? [{ prop: 'keyword', label: '关键词', text: urlState.keyword }] : [],
);

const clearKeyword = () => {
  urlState.keyword = '';
};

// ! ----- 多选与批量删除 -----
//#region
const tableRef = useTemplateRef<TableInstance>('tableRef');
const selectedRows = ref<MachineConfig[]>([]);
const batchDeleting = ref(false);
const batchDeleteFailures = ref<BatchFailure<MachineConfig>[]>([]);

const handleSelectionChange = (rows: MachineConfig[]) => {
  selectedRows.value = rows;
};

const getCurrentForExport = () => {
  if (loading.value) throw new Error('列表正在加载，请稍后导出');
  return visibleRows.value;
};

const getSelectedForExport = () => {
  if (loading.value) throw new Error('列表正在加载，请稍后导出');
  const keys = new Set(selectedRows.value.map((row) => row.machineId));
  return visibleRows.value.filter((row) => keys.has(row.machineId));
};

const clearSelection = () => {
  selectedRows.value = [];
  tableRef.value?.clearSelection?.();
};

const executeBatchDelete = async (items: MachineConfig[]) => {
  const result = await runBatch(
    items,
    (row) => configsApi.deleteConfig(row.machineId, { slient: true }),
    (row) => row.machineName || row.machineId,
  );

  batchDeleteFailures.value = result.failed;
  clearSelection();
  await loadConfigs();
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

const onBatchDelete = async () => {
  if (selectedRows.value.length === 0 || batchDeleting.value) return;
  if (!checkBatchLimit('删除', selectedRows.value.length, '机器配置')) return;

  try {
    await ElMessageBox.confirm(
      `确认删除选中的 ${selectedRows.value.length} 台机器配置？该操作不可恢复。`,
      '批量删除确认',
      { confirmButtonText: '删除', cancelButtonText: '取消', type: 'warning' },
    );
  } catch {
    return;
  }

  batchDeleting.value = true;
  try {
    await executeBatchDelete(selectedRows.value);
  } finally {
    batchDeleting.value = false;
  }
};
//#endregion

// ! ----- 表单 -----
const dialogRef = useTemplateRef('dialogRef');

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
  await loadConfigs();
};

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
  await configsApi.deleteConfig(row.machineId);
  ElMessage.success('删除成功');
  await loadConfigs();
};

onMounted(loadConfigs);
</script>

<template>
  <div class="configs-page">
    <el-card>
      <template #header>
        <div class="header">
          <span>机器配置管理（{{ visibleRows.length }} / {{ rows.length }} 台）</span>
          <div class="header-actions">
            <el-input
              v-model="urlState.keyword"
              placeholder="搜索机型 ID / 名称"
              clearable
              style="width: 200px"
            />
            <ListExport
              ref="listExportRef"
              entity="机器配置"
              storage-key="configs.list.export"
              current-label="当前列表"
              :columns="exportColumns"
              :get-current-rows="getCurrentForExport"
              :get-selected-rows="getSelectedForExport"
              :disabled="loading || batchDeleting"
            />
            <el-button :icon="Refresh" :loading="loading" @click="loadConfigs">刷新</el-button>
            <el-button type="primary" :icon="Plus" @click="openCreate">新增配置</el-button>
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
          type="primary"
          :icon="Download"
          :disabled="loading || batchDeleting"
          @click="listExportRef?.openSelected()"
        >
          导出选中
        </el-button>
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
        :data="visibleRows"
        row-key="machineId"
        :max-height="'max(280px, calc(100vh - 300px))'"
        stripe
        @selection-change="handleSelectionChange"
      >
        <template #empty>
          <EmptyState :type="urlState.keyword ? 'no-result' : 'empty'">
            <template #actions>
              <el-button v-if="urlState.keyword" @click="clearKeyword">重置关键词</el-button>
              <el-button v-else type="primary" :icon="Plus" @click="openCreate">
                新增配置
              </el-button>
            </template>
          </EmptyState>
        </template>

        <el-table-column type="selection" width="48" fixed="left" />
        <el-table-column prop="machineId" label="机器 ID" width="150">
          <template #default="{ row }">
            <span class="machine-id">{{ row.machineId }}</span>
          </template>
        </el-table-column>
        <el-table-column
          prop="machineName"
          label="设备名称"
          min-width="160"
          show-overflow-tooltip
        />
        <el-table-column label="创建时间" width="150">
          <template #default="{ row }">{{ formatTime(row.createdAt) }}</template>
        </el-table-column>
        <el-table-column label="更新时间" width="150">
          <template #default="{ row }">{{ formatTime(row.updatedAt) }}</template>
        </el-table-column>
        <el-table-column label="操作" width="200" fixed="right" align="center">
          <template #default="{ row }">
            <el-button text type="warning" :icon="Edit" @click="openEdit(row)">编辑</el-button>
            <el-dropdown trigger="click" @command="onRowAction($event, row)">
              <el-button text type="info" :icon="MoreFilled">更多</el-button>
              <template #dropdown>
                <el-dropdown-menu>
                  <el-dropdown-item command="delete" divided :icon="Delete">删除</el-dropdown-item>
                </el-dropdown-menu>
              </template>
            </el-dropdown>
          </template>
        </el-table-column>
      </el-table>
    </el-card>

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
  .header {
    display: flex;
    align-items: center;
    justify-content: space-between;
  }
  .header-actions {
    display: flex;
    gap: @spacing-sm;
  }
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
  .configured {
    color: var(--color-text-primary);
    font-size: @font-size-sm;
  }
  .placeholder {
    color: var(--color-text-placeholder);
    font-size: @font-size-sm;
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
