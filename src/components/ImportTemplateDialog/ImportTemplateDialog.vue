<script setup lang="ts">
import { computed } from 'vue';
import { Download } from '@element-plus/icons-vue';
import { exportCsv, type ExportColumn } from '@/utils/export';
import type { ImportTemplateField } from './types';

interface Props {
  modelValue: boolean;
  title: string;
  filename: string;
  fields: ImportTemplateField[];
}

const props = defineProps<Props>();

const emit = defineEmits<{
  'update:modelValue': [value: boolean];
}>();

const visible = computed({
  get: () => props.modelValue,
  set: (value) => emit('update:modelValue', value),
});

const columns = computed<ExportColumn<Record<string, unknown>>[]>(() =>
  props.fields.map((field) => ({ title: field.title, value: () => field.example })),
);

const onDownload = () => {
  exportCsv(props.filename, [{}], columns.value);
  visible.value = false;
};
</script>

<template>
  <el-dialog v-model="visible" :title="title" width="680px" :close-on-click-modal="false">
    <el-table :data="fields" border size="small">
      <el-table-column prop="title" label="表头" width="140" />
      <el-table-column prop="description" label="说明" />
      <el-table-column prop="example" label="示例" width="220" show-overflow-tooltip />
    </el-table>

    <template #footer>
      <el-button @click="visible = false">取消</el-button>
      <el-button type="primary" :icon="Download" @click="onDownload">下载模板</el-button>
    </template>
  </el-dialog>
</template>
