<script setup lang="ts">
import { computed, ref, watch } from 'vue';
import type { UploadFile } from 'element-plus';
import type { ImportTemplateField } from '@/components/ImportTemplateDialog';
import {
  exportImportErrors,
  mapCsvRows,
  parseCsvFile,
  type CsvImportPayload,
  type CsvParseResult,
  type ImportValidationResult,
  type MappedImportRow,
} from '@/utils/import';

interface Props {
  modelValue: boolean;
  title: string;
  fields: ImportTemplateField[];
  requiredFields?: string[];
  validate?: (rows: MappedImportRow[]) => ImportValidationResult;
  loading?: boolean;
  submitNotice?: string;
}

const props = defineProps<Props>();

const emit = defineEmits<{
  'update:modelValue': [value: boolean];
  parsed: [payload: CsvImportPayload];
  validated: [result: ImportValidationResult];
  submit: [rows: MappedImportRow[], source: CsvParseResult];
}>();

const visible = computed({
  get: () => props.modelValue,
  set: (value) => emit('update:modelValue', value),
});

const result = ref<CsvParseResult | null>(null);
const rows = ref<MappedImportRow[]>([]);
const missing = ref<string[]>([]);
const error = ref('');
const validation = ref<ImportValidationResult | null>(null);
const parsing = ref(false);
const errorPage = ref(1);
let parseVersion = 0;

const reset = () => {
  parseVersion++;
  result.value = null;
  rows.value = [];
  missing.value = [];
  validation.value = null;
  error.value = '';
  parsing.value = false;
  errorPage.value = 1;
};

watch(visible, (open) => {
  if (!open) reset();
});

watch(
  () => props.validate,
  (validate) => {
    if (!result.value || !validate) return;
    validation.value = validate(rows.value);
    errorPage.value = 1;
    emit('validated', validation.value);
  },
);

const summary = computed(() => {
  if (validation.value) {
    return `校验完成：有效 ${validation.value.valid.length} 行，无效 ${validation.value.invalid.length} 行`;
  }
  return result.value ? `已解析 ${rows.value.length} 行数据，展示前 5 行预览。` : '';
});
const missingRequired = computed(() =>
  missing.value.filter((field) => props.requiredFields?.includes(field)),
);

const previewRows = computed(() => {
  if (validation.value) {
    const issueMap = new Map(
      validation.value.invalid.map((item) => [
        item.row.rowNumber,
        item.issues.map((issue) => `${issue.field}：${issue.message}`).join('；'),
      ]),
    );
    const source = [
      ...validation.value.valid.map((row) => ({ row, status: '有效', issue: '' })),
      ...validation.value.invalid.map((item) => ({
        row: item.row,
        status: '无效',
        issue: issueMap.get(item.row.rowNumber) ?? '',
      })),
    ]
      .sort((a, b) => a.row.rowNumber - b.row.rowNumber)
      .slice(0, 5);

    return source.map(({ row, status, issue }) => {
      const record: Record<string, string> = {
        行号: String(row.rowNumber),
        状态: status,
        问题: issue,
      };
      const original = result.value?.rows.find((item) => item.rowNumber === row.rowNumber);
      result.value?.headers.forEach((header) => {
        record[header] = original?.values[header] ?? '';
      });
      return record;
    });
  }

  return (result.value?.rows ?? []).slice(0, 5).map((row) => {
    const record: Record<string, string> = { 行号: String(row.rowNumber) };
    result.value?.headers.forEach((header) => {
      record[header] = row.values[header] ?? '';
    });
    return record;
  });
});

const errorRows = computed(() =>
  (validation.value?.invalid ?? []).map(({ row, issues }) => ({
    rowNumber: row.rowNumber,
    issues,
    fields: issues.map((issue) => issue.field).join('；'),
    reasons: issues.map((issue) => `${issue.field}：${issue.message}`).join('；'),
  })),
);

const downloadErrors = () => {
  if (!result.value || errorRows.value.length === 0) return;
  exportImportErrors('导入校验错误清单', result.value, errorRows.value);
};

const submit = () => {
  if (result.value) emit('submit', rows.value, result.value);
};

const handleChange = async (file: UploadFile) => {
  reset();
  const version = parseVersion;
  parsing.value = true;
  try {
    if (!file.raw) throw new Error('无法读取所选文件');
    const parsed = await parseCsvFile(file.raw);
    if (version !== parseVersion) return;
    const mapped = mapCsvRows(parsed, props.fields);

    result.value = parsed;
    rows.value = mapped.rows;
    missing.value = mapped.missing;

    emit('parsed', { result: parsed, rows: mapped.rows, missing: mapped.missing });

    if (props.validate) {
      const checked = props.validate(mapped.rows);
      validation.value = checked;
      emit('validated', checked);
    }
  } catch (err) {
    if (version !== parseVersion) return;
    reset();
    error.value = err instanceof Error ? err.message : '文件解析失败';
  } finally {
    if (version === parseVersion) parsing.value = false;
  }
};
</script>

<template>
  <el-dialog
    v-model="visible"
    :title="title"
    width="760px"
    :close-on-click-modal="false"
    :close-on-press-escape="!loading"
    :show-close="!loading"
  >
    <slot name="options" />
    <el-upload
      drag
      accept=".csv"
      :auto-upload="false"
      :show-file-list="false"
      :on-change="handleChange"
      :disabled="loading"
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
      v-else-if="missingRequired.length > 0"
      class="csv-import__alert"
      :title="`缺少必需表头：${missingRequired.join('、')}`"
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

    <div v-if="result" class="csv-import__summary">{{ summary }}</div>
    <slot v-if="result" name="preview" />
    <el-alert
      v-if="validation && submitNotice"
      class="csv-import__alert"
      :title="submitNotice"
      type="warning"
      :closable="false"
      show-icon
    />

    <el-table v-if="result" :data="previewRows" border size="small" class="csv-import__table">
      <el-table-column prop="行号" label="行号" width="70" />
      <el-table-column v-if="validation" prop="状态" label="状态" width="80" />
      <el-table-column v-for="header in result.headers" :key="header" :prop="header" :label="header" />
      <el-table-column v-if="validation" prop="问题" label="问题" min-width="200" show-overflow-tooltip />
    </el-table>

    <div v-if="errorRows.length" class="csv-import__errors">
      <div class="csv-import__errors-header">
        <strong>错误行定位（{{ errorRows.length }} 行）</strong>
        <el-button text type="primary" :disabled="loading" @click="downloadErrors">
          下载错误清单
        </el-button>
      </div>
      <el-table :data="errorRows.slice((errorPage - 1) * 10, errorPage * 10)" border size="small">
        <el-table-column prop="rowNumber" label="原行号" width="80" />
        <el-table-column prop="fields" label="错误字段" min-width="120" />
        <el-table-column prop="reasons" label="错误原因" min-width="250" />
      </el-table>
      <el-pagination
        v-if="errorRows.length > 10"
        v-model:current-page="errorPage"
        :page-size="10"
        :total="errorRows.length"
        layout="prev, pager, next"
        class="csv-import__pagination"
      />
    </div>

    <template #footer>
      <el-button :disabled="loading" @click="visible = false">关闭</el-button>
      <el-button
        v-if="validate"
        type="primary"
        :loading="loading"
        :disabled="parsing || missingRequired.length > 0 || !validation || validation.valid.length === 0 || validation.invalid.length > 0"
        @click="submit"
      >
        导入
      </el-button>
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

  &__errors {
    margin-top: @spacing-md;
  }

  &__errors-header {
    display: flex;
    align-items: center;
    justify-content: space-between;
  }

  &__pagination {
    margin-top: @spacing-sm;
  }
}
</style>
