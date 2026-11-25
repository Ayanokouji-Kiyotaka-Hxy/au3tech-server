<script setup lang="ts">
import { onMounted, ref, useTemplateRef } from 'vue';
import { ElMessage, ElMessageBox } from 'element-plus';
import { Delete, Edit, Plus, Refresh } from '@element-plus/icons-vue';
import { FormDialog, JsonEditor } from '@/components';
import type { FormField } from '@/components/FormDialog/types';
import * as configsApi from '@/api/configs';
import type { MachineConfig, MachineConfigPayload } from '@/types';
import { formatTime } from '@/utils/tools';

// ! ----- 列表 -----
const loading = ref(false);
const rows = ref<MachineConfig[]>([]);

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
          <span>机器配置管理（{{ rows.length }} 台）</span>
          <div class="header-actions">
            <el-button :icon="Refresh" :loading="loading" @click="loadConfigs">刷新</el-button>
            <el-button type="primary" :icon="Plus" @click="openCreate">新增配置</el-button>
          </div>
        </div>
      </template>

      <el-table
        v-loading="loading"
        :data="rows"
        row-key="machineId"
        stripe
        empty-text="暂无机器配置，点击「新增配置」开始"
      >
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
        <el-table-column label="创建时间" width="170">
          <template #default="{ row }">{{ formatTime(row.createdAt) }}</template>
        </el-table-column>
        <el-table-column label="更新时间" width="170">
          <template #default="{ row }">{{ formatTime(row.updatedAt) }}</template>
        </el-table-column>
        <el-table-column label="操作" width="200" fixed="right" align="center">
          <template #default="{ row }">
            <el-button text type="primary" :icon="Edit" @click="openEdit(row)">编辑</el-button>
            <el-button text type="danger" :icon="Delete" @click="onDelete(row)">删除</el-button>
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
      width="760px"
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
