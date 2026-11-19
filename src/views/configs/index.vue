<script setup lang="ts">
import { onMounted, ref, useTemplateRef } from 'vue';
import { ElMessage, ElMessageBox } from 'element-plus';
import { Delete, Edit, Plus, Refresh } from '@element-plus/icons-vue';
import { FormDialog, JsonEditor } from '@/components';
import type { FormField } from '@/components/FormDialog/types';
import * as configsApi from '@/api/configs';
import type { MachineConfig, MachineConfigPayload } from '@/types';

interface ConfigRow extends MachineConfig {
  machineId: string;
}

// ============================================================
// 列表
// ============================================================
const loading = ref(false);
const rows = ref<ConfigRow[]>([]);

async function loadConfigs() {
  loading.value = true;
  try {
    const map = await configsApi.listConfigs();
    rows.value = Object.entries(map || {}).map(([machineId, cfg]) => ({
      machineId,
      axisParams: cfg.axisParams ?? null,
      cameraCalibration: cfg.cameraCalibration ?? null,
      heightCalibration: cfg.heightCalibration ?? null,
      scannerCalibration: cfg.scannerCalibration ?? null,
    }));
  } catch {
    rows.value = [];
  } finally {
    loading.value = false;
  }
}

// ============================================================
// 表单
// ============================================================
const dialogRef = useTemplateRef('dialogRef');

const fields: FormField[] = [
  {
    prop: 'machineId',
    label: '机器 ID',
    type: 'slot',
    slot: 'field-machineId',
    rules: [
      { required: true, message: '请输入机器 ID', trigger: 'blur' },
      { max: 64, message: '不超过 64 个字符', trigger: 'blur' },
    ],
  },
  { prop: 'axisParams', label: '轴参数', type: 'slot', slot: 'field-axisParams' },
  { prop: 'cameraCalibration', label: '相机标定', type: 'slot', slot: 'field-cameraCalibration' },
  { prop: 'heightCalibration', label: '高度标定', type: 'slot', slot: 'field-heightCalibration' },
  {
    prop: 'scannerCalibration',
    label: '扫描仪标定',
    type: 'slot',
    slot: 'field-scannerCalibration',
  },
];

async function onSubmit(
  data: MachineConfigPayload & { machineId: string },
  // _ctx: { mode: 'create' | 'edit'; original?: ConfigRow },
) {
  const machineId = (data.machineId || '').trim();
  const payload: MachineConfigPayload = {
    axisParams: data.axisParams ?? null,
    cameraCalibration: data.cameraCalibration ?? null,
    heightCalibration: data.heightCalibration ?? null,
    scannerCalibration: data.scannerCalibration ?? null,
  };
  // create / edit 都走 PUT upsert
  await configsApi.saveConfig(machineId, payload);
  await loadConfigs();
}

function openCreate() {
  dialogRef.value?.open('create');
}

function openEdit(row: ConfigRow) {
  dialogRef.value?.open('edit', row);
}

async function onDelete(row: ConfigRow) {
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
}

// ============================================================
// 工具
// ============================================================
function isEmptyBlock(v: unknown): boolean {
  if (v === null || v === undefined || v === '') return true;
  if (Array.isArray(v)) return v.length === 0;
  if (typeof v === 'object') return Object.keys(v as object).length === 0;
  return false;
}

function summarizeBlock(v: unknown): string {
  if (isEmptyBlock(v)) return '—';
  if (Array.isArray(v)) return `${v.length} 项`;
  if (typeof v === 'object') return `${Object.keys(v as object).length} 个字段`;
  return String(v);
}

/** 展示 4 个 JSON 块是否已配置，返回已配置数量 */
function configuredCount(row: ConfigRow): number {
  return [
    row.axisParams,
    row.cameraCalibration,
    row.heightCalibration,
    row.scannerCalibration,
  ].filter((v) => !isEmptyBlock(v)).length;
}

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
        <el-table-column label="轴校准参数" min-width="120">
          <template #default="{ row }">
            <span :class="isEmptyBlock(row.axisParams) ? 'placeholder' : 'configured'">
              {{ summarizeBlock(row.axisParams) }}
            </span>
          </template>
        </el-table-column>
        <el-table-column label="相机校准参数" min-width="120">
          <template #default="{ row }">
            <span :class="isEmptyBlock(row.cameraCalibration) ? 'placeholder' : 'configured'">
              {{ summarizeBlock(row.cameraCalibration) }}
            </span>
          </template>
        </el-table-column>
        <el-table-column label="测高校准参数" min-width="120">
          <template #default="{ row }">
            <span :class="isEmptyBlock(row.heightCalibration) ? 'placeholder' : 'configured'">
              {{ summarizeBlock(row.heightCalibration) }}
            </span>
          </template>
        </el-table-column>
        <el-table-column label="振镜校准参数" min-width="130">
          <template #default="{ row }">
            <span :class="isEmptyBlock(row.scannerCalibration) ? 'placeholder' : 'configured'">
              {{ summarizeBlock(row.scannerCalibration) }}
            </span>
          </template>
        </el-table-column>
        <el-table-column label="已配置" width="100" align="center">
          <template #default="{ row }">
            <el-tag
              :type="
                configuredCount(row) === 4
                  ? 'success'
                  : configuredCount(row) === 0
                    ? 'info'
                    : 'warning'
              "
              effect="plain"
              size="small"
            >
              {{ configuredCount(row) }}/4
            </el-tag>
          </template>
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
        <div v-if="mode === 'edit'" class="field-tip">机器 ID 不可修改，如需变更请删除后新建</div>
      </template>

      <template #field-axisParams="{ model }">
        <JsonEditor
          v-model="model.axisParams"
          :rows="5"
          placeholder='例如 {"x":{"speed":1200},"y":{"speed":1200}}'
        />
      </template>

      <template #field-cameraCalibration="{ model }">
        <JsonEditor
          v-model="model.cameraCalibration"
          :rows="5"
          placeholder='例如 {"fx":1200.5,"fy":1200.5,"cx":640,"cy":360}'
        />
      </template>

      <template #field-heightCalibration="{ model }">
        <JsonEditor
          v-model="model.heightCalibration"
          :rows="5"
          placeholder='例如 {"points":[{"z":1.2,"h":0.3}]}'
        />
      </template>

      <template #field-scannerCalibration="{ model }">
        <JsonEditor
          v-model="model.scannerCalibration"
          :rows="5"
          placeholder='例如 {"offsetX":0,"offsetY":0,"scale":1}'
        />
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
    color: var(--color-text-placeholder);
  }
}
</style>
