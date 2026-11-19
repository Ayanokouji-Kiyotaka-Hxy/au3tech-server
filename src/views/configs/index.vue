<script setup lang="ts">
import { onMounted, ref, useTemplateRef } from 'vue';
import { ElMessage, ElMessageBox } from 'element-plus';
import { Delete, Edit, Plus, Refresh } from '@element-plus/icons-vue';
import { FormDialog, JsonEditor } from '@/components';
import type { FormField } from '@/components/FormDialog/types';
import * as configsApi from '@/api/configs';
import type { MachineConfig, MachineConfigBlock, MachineConfigPayload } from '@/types';

interface ConfigRow extends MachineConfig {
  machineId: string;
}

interface ConfigFormModel {
  machineId: string;
  /** 大 JSON：包含四个块，提交时拆分 */
  configJson: Record<string, unknown> | null;
}

/** 后端约定的四个配置块 key，顺序固定，用于组装/拆分/空检查 */
const CONFIG_KEYS = [
  'axisParams',
  'cameraCalibration',
  'heightCalibration',
  'scannerCalibration',
] as const;

type ConfigKey = (typeof CONFIG_KEYS)[number];

const KEY_LABELS: Record<ConfigKey, string> = {
  axisParams: '轴校准参数',
  cameraCalibration: '相机校准参数',
  heightCalibration: '测高校准参数',
  scannerCalibration: '振镜校准参数',
};

// ! ----- 列表 -----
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

// ! ----- 表单 -----
const dialogRef = useTemplateRef('dialogRef');
const configJsonRef = useTemplateRef('configJsonRef');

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
  {
    prop: 'configJson',
    label: '配置 JSON',
    type: 'slot',
    slot: 'field-configJson',
  },
];

/** 新建时的空模板 */
const buildEmptyConfigJson = (): Record<string, unknown> => {
  return {
    axisParams: null,
    cameraCalibration: null,
    heightCalibration: null,
    scannerCalibration: null,
  };
};

const rowToConfigJson = (row: ConfigRow): Record<string, unknown> => {
  const json: Record<string, unknown> = {};
  for (const k of CONFIG_KEYS) json[k] = row[k] ?? null;
  return json;
};

const openCreate = () => {
  dialogRef.value?.open('create', {
    machineId: '',
    configJson: buildEmptyConfigJson(),
  } as unknown as ConfigFormModel);
};

const openEdit = (row: ConfigRow) => {
  dialogRef.value?.open('edit', {
    machineId: row.machineId,
    configJson: rowToConfigJson(row),
  } as unknown as ConfigFormModel);
};

const beforeSubmit = async (model: ConfigFormModel): Promise<boolean> => {
  // JsonEditor 当前 textarea 内容是否合法 JSON
  const editorOK = configJsonRef.value?.validate() ?? true;
  if (!editorOK) {
    ElMessage.warning('配置 JSON 格式有误，请修正后再保存');
    return false;
  }

  // 2) 四个块全空 → 二次确认（避免误清空）
  const json = (model.configJson || {}) as Record<string, unknown>;
  const hasAny = CONFIG_KEYS.some((k) => !isEmptyBlock(json[k]));
  if (!hasAny) {
    try {
      await ElMessageBox.confirm(
        '当前 JSON 中四个配置块均为空，保存后将清空该机器的全部配置。是否继续？',
        '确认清空配置',
        { confirmButtonText: '继续保存', cancelButtonText: '返回修改', type: 'warning' },
      );
      return true;
    } catch {
      return false;
    }
  }
  return true;
};

async function onSubmit(
  data: ConfigFormModel,
  // _ctx: { mode: 'create' | 'edit'; original?: ConfigRow },
) {
  const machineId = (data.machineId || '').trim();
  const json = (data.configJson || {}) as Record<string, unknown>;

  // 未知字段软提示（不阻断，丢弃即可）
  const unknownKeys = Object.keys(json).filter(
    (k) => !(CONFIG_KEYS as readonly string[]).includes(k),
  );

  if (unknownKeys.length > 0)
    ElMessage.warning(`以下字段不属于四个配置块，将被忽略：${unknownKeys.join('、')}`);

  const payload: MachineConfigPayload = {
    axisParams: toBlock(json.axisParams),
    cameraCalibration: toBlock(json.cameraCalibration),
    heightCalibration: toBlock(json.heightCalibration),
    scannerCalibration: toBlock(json.scannerCalibration),
  };
  // create / edit 都走 PUT upsert
  await configsApi.saveConfig(machineId, payload);
  await loadConfigs();
}

const toBlock = (v: unknown): MachineConfigBlock => {
  if (v === undefined || v === null || v === '') return null;
  return v as MachineConfigBlock;
};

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

const jsonPlaceholder = `请按以下四个字段组织 JSON（可只填需要配置的块）：
{
  "axisParams": { ... },
  "cameraCalibration": { ... },
  "heightCalibration": { ... },
  "scannerCalibration": { ... }
}`;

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
        <!-- 参数 -->
        <el-table-column v-for="k in CONFIG_KEYS" :key="k" :label="KEY_LABELS[k]" min-width="120">
          <template #default="{ row }">
            <span :class="isEmptyBlock(row[k]) ? 'placeholder' : 'configured'">
              {{ summarizeBlock(row[k]) }}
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
      :before-submit="beforeSubmit"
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

      <template #field-configJson="{ model }">
        <div class="config-json-wrapper">
          <JsonEditor
            ref="configJsonRef"
            v-model="model.configJson"
            :rows="14"
            :placeholder="jsonPlaceholder"
          />
          <div class="field-tip">
            四个配置块分别为：轴参数 / 相机标定 / 高度标定 / 扫描仪标定。可只填需要的块，
            未填的块保存后将清空。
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
