<script setup lang="ts">
import { computed, ref } from 'vue';
import type { UploadRawFile } from 'element-plus';
import type { ImportTemplateField } from '@/components/ImportTemplateDialog';
import {
  mapCsvRows,
  parseCsvFile,
  type CsvImportPayload,
  type CsvParseResult,
  type MappedImportRow,
} from '@/utils/import';

interface Props {
  modelValue: boolean;
  title: string;
  fields: ImportTemplateField[];
}

const props = defineProps<Props>();

const emit = defineEmits<{
  'update:modelValue': [value: boolean];
  parsed: [payload: CsvImportPayload];
}>();

const visible = computed({
  get: () => props.modelValue,
  set: (value) => emit('update:modelValue', value),
});

const result = ref<CsvParseResult | null>(null);
const rows = ref<MappedImportRow[]>([]);
const missing = ref<string[]>([]);
const error = ref('');

const previewRows = computed(() =>
  rows.value.slice(0, 5).map((row) => {
    const record: Record<string, string> = { 行号: String(row.rowNumber) };
    result.value?.headers.forEach((header) => {
      record[header] = row.values[header] ?? '';
    });
    return record;
  }),
);

const handleChange = async (file: UploadRawFile) => {
  error.value = '';
  try {
    const parsed = await parseCsvFile(file);
    const mapped = mapCsvRows(parsed, props.fields);

    result.value = parsed;
    rows.value = mapped.rows;
    missing.value = mapped.missing;

    emit('parsed', { result: parsed, rows: mapped.rows, missing: mapped.missing });
  } catch (err) {
    result.value = null;
    rows.value = [];
    missing.value = [];
    error.value = err instanceof Error ? err.message : '文件解析失败';
  }
};
</script>

<template>
  <el-dialog v-model="visible" :title="title" width="760px" :close-on-click-modal="false">
    <el-upload
      drag
      accept=".csv"
      :auto-upload="false"
      :show-file-list="false"
      :on-change="handleChange"
    >
      <div class="csv-import__drop">
        <strong>点击或拖拽 CSV 文件到此处</strong>
        <span>仅支持 .csv，最大 2MB；请使用模板中的表头</span>
      </div>
    </el-upload>

    <el-alert
      v-if="error"
      class="csv-import__alert"
      :title="error"
      type="error"
      :closable="false"
      show-icon
    />
    <el-alert
      v-else-if="missing.length > 0"
      class="csv-import__alert"
      :title="`未识别到表头：${missing.join('、')}`"
      type="warning"
      :closable="false"
      show-icon
    />

    <div v-if="result" class="csv-import__summary">
      已解析 {{ rows.length }} 行数据，展示前 5 行预览。
    </div>

    <el-table v-if="result" :data="previewRows" border size="small" class="csv-import__table">
      <el-table-column prop="行号" label="行号" width="70" />
      <el-table-column v-for="header in result.headers" :key="header" :prop="header" :label="header" />
    </el-table>

    <template #footer>
      <el-button @click="visible = false">关闭</el-button>
    </template>
  </el-dialog>
</template>

<style scoped lang="less">
.csv-import {
  &__drop {
    display: flex;
    flex-direction: column;
    align-items: center;
    gap: @spacing-xs;
    padding: @spacing-lg 0;

    strong {
      color: var(--color-text-primary);
    }

    span {
      color: var(--color-text-placeholder);
      font-size: @font-size-sm;
    }
  }

  &__alert {
    margin-top: @spacing-md;
  }

  &__summary {
    margin-top: @spacing-md;
    margin-bottom: @spacing-sm;
    color: var(--color-text-secondary);
    font-size: @font-size-sm;
  }

  &__table {
    max-height: 320px;
    overflow: auto;
  }
}
</style>
