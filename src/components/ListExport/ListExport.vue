<script setup lang="ts" generic="T extends object">
import { ref } from 'vue';
import { Download } from '@element-plus/icons-vue';
import { ElMessage } from 'element-plus';
import { ExportDialog } from '@/components/ExportDialog';
import { checkBatchLimit } from '@/utils/batch';
import { exportCsv, type ExportColumn, type ExportConfig } from '@/utils/export';

interface Props {
  entity: string;
  storageKey: string;
  columns: ExportColumn<T>[];
  getCurrentRows: () => T[];
  getSelectedRows: () => T[];
  currentLabel?: string;
  disabled?: boolean;
}

const props = withDefaults(defineProps<Props>(), {
  currentLabel: '当前页',
});

const visible = ref(false);
const initialScope = ref('current');
const scopes = [
  { value: 'current', label: props.currentLabel },
  { value: 'selected', label: '选中行' },
];
const fields = props.columns.map((column) => ({
  value: String(column.key),
  label: column.title,
}));

const open = (scope: 'current' | 'selected') => {
  initialScope.value = scope;
  visible.value = true;
};

const openSelected = () => open('selected');
defineExpose({ openSelected });

const onConfirm = (config: ExportConfig) => {
  try {
    if (config.scope !== 'current' && config.scope !== 'selected') {
      throw new Error('不支持的导出范围');
    }
    const rows = config.scope === 'current' ? props.getCurrentRows() : props.getSelectedRows();
    if (rows.length === 0) {
      ElMessage.warning(config.scope === 'current' ? '当前列表没有可导出的数据' : '请先选择要导出的数据');
      return;
    }
    if (config.scope === 'selected' && !checkBatchLimit('导出', rows.length, `条${props.entity}`)) {
      return;
    }
    const columns = config.fields
      .map((field) => props.columns.find((column) => String(column.key) === field))
      .filter((column): column is ExportColumn<T> => Boolean(column));
    if (columns.length === 0) throw new Error('请至少选择一个有效的导出字段');
    const label = config.scope === 'current' ? props.currentLabel : '选中行';
    const date = new Date().toISOString().slice(0, 10);
    exportCsv(`${props.entity}_${label}_${date}`, rows, columns);
    ElMessage.success(`已导出 ${rows.length} 条${props.entity}`);
  } catch (error) {
    console.error('导出失败', error);
    ElMessage.error(error instanceof Error ? error.message : '导出失败，请稍后重试');
  }
};
</script>

<template>
  <el-button text :icon="Download" :disabled="disabled" @click="open('current')">导出</el-button>
  <ExportDialog
    v-model="visible"
    :fields="fields"
    :storage-key="storageKey"
    :scopes="scopes"
    :initial-scope="initialScope"
    @confirm="onConfirm"
  />
</template>
