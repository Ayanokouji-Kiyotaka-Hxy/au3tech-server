<script setup lang="ts">
import { computed, ref, watch } from 'vue';
import { ElMessage, ElMessageBox } from 'element-plus';
import { Delete, Download, Plus, Upload } from '@element-plus/icons-vue';
import { CsvImportDialog } from '@/components/CsvImportDialog';
import { DictSelect } from '@/components/DictSelect';
import { getDict, getDictLabel } from '@/constants/dict';
import { exportCsv, type ExportColumn } from '@/utils/export';
import type { CsvImportPayload, MappedImportRow } from '@/utils/import';
import {
  i18nExportRows,
  previewI18nImport,
  type I18nCsvRow,
  type I18nImportMode,
} from '@/utils/i18nCsv';
import type { I18nField, I18nMap } from './types';

interface Props {
  modelValue: I18nMap;
  fields: I18nField[];
  /** 是否允许添加语言，默认 true */
  addable?: boolean;
  /** 是否允许删除语言，默认 true */
  deleteable?: boolean;
}

const props = withDefaults(defineProps<Props>(), {
  addable: true,
  deleteable: true,
});

const emit = defineEmits<{
  'update:modelValue': [v: I18nMap];
}>();

/** 内部 v-model */
const innerMap = computed<I18nMap>({
  get: () => props.modelValue || {},
  set: (v) => emit('update:modelValue', v),
});

const locales = computed(() => Object.keys(innerMap.value));
const newLocale = ref<string | number | null>(null);
const importVisible = ref(false);
const importMode = ref<I18nImportMode>('append');
const decodeEscapes = ref(false);
const importRows = ref<MappedImportRow[]>([]);
const csvFields = [
  { key: 'key', title: 'key', description: '翻译字段名', example: 'name' },
  { key: 'locale', title: 'locale', description: '语言代码', example: 'en' },
  { key: 'value', title: 'value', description: '翻译内容', example: 'Example' },
];
const csvColumns: ExportColumn<I18nCsvRow>[] = [
  { title: 'key', key: 'key' },
  { title: 'locale', key: 'locale' },
  { title: 'value', key: 'value' },
];
const requiredCsvFields = csvFields.map((field) => field.title);
const allowedLocales = computed(() => getDict('locale').map((item) => String(item.value)));
const importPreview = computed(() =>
  previewI18nImport(
    importRows.value,
    props.fields,
    innerMap.value,
    importMode.value,
    allowedLocales.value,
    decodeEscapes.value,
  ),
);
const validateImport = computed(() => {
  const mode = importMode.value;
  const current = innerMap.value;
  const fields = props.fields;
  const available = allowedLocales.value;
  const decode = decodeEscapes.value;
  return (rows: MappedImportRow[]) =>
    previewI18nImport(rows, fields, current, mode, available, decode).validation;
});

watch(importVisible, (open) => {
  if (!open) {
    importRows.value = [];
    importMode.value = 'append';
    decodeEscapes.value = false;
  }
});

function exportTranslations() {
  const rows = i18nExportRows(innerMap.value, props.fields);
  if (!rows.length) {
    ElMessage.warning('暂无翻译可导出');
    return;
  }
  exportCsv('多语言翻译', rows, csvColumns);
  ElMessage.info('导入本系统导出的文件时，请勾选解码公式防护前缀');
}

function onImportParsed(payload: CsvImportPayload) {
  importRows.value = payload.rows;
}

function importTranslations(rows: MappedImportRow[]) {
  const preview = previewI18nImport(
    rows,
    props.fields,
    innerMap.value,
    importMode.value,
    allowedLocales.value,
    decodeEscapes.value,
  );
  if (preview.validation.invalid.length || !preview.validation.valid.length) {
    ElMessage.warning('导入数据未通过校验');
    return;
  }
  if (preview.coverage.every((item) => item.action === '跳过')) {
    ElMessage.warning('追加模式下已有语言均被跳过，没有可导入的翻译');
    return;
  }
  innerMap.value = preview.result;
  importVisible.value = false;
  ElMessage.success('翻译已导入编辑区，请点击保存翻译');
}

// const availableOptions = computed(() => {
//   const used = new Set(locales.value);
//   return getDict('locale').filter((d) => !used.has(String(d.value)));
// });

/** 新增语言：初始化所有字段为空字符串 */
function addLocale() {
  const loc = newLocale.value;
  if (loc === null || loc === undefined || loc === '') {
    ElMessage.warning('请选择要添加的语言');
    return;
  }
  const locStr = String(loc);
  if (locales.value.includes(locStr)) {
    ElMessage.warning('该语言已存在');
    return;
  }
  const initial: Record<string, unknown> = {};
  for (const f of props.fields) initial[f.prop] = '';
  innerMap.value = { ...innerMap.value, [locStr]: initial };
  newLocale.value = null;
}

function removeLocale(loc: string) {
  ElMessageBox.confirm(`确认删除「${getDictLabel('locale', loc, loc)}」的翻译？`, '删除确认', {
    confirmButtonText: '删除',
    cancelButtonText: '取消',
    type: 'warning',
  })
    .then(() => {
      const next = { ...innerMap.value };
      delete next[loc];
      innerMap.value = next;
    })
    .catch(() => {});
}

function updateField(loc: string, prop: string, val: unknown) {
  const next = { ...innerMap.value };
  next[loc] = { ...next[loc], [prop]: val };
  innerMap.value = next;
}

/**
 * 校验：所有语言的必填字段非空
 * @returns 通过返回 true，否则弹提示并返回 false
 */
function validate(): boolean {
  for (const loc of locales.value) {
    const val = innerMap.value[loc] || {};
    for (const f of props.fields) {
      if (f.required && !String(val[f.prop] ?? '').trim()) {
        ElMessage.warning(`语言「${getDictLabel('locale', loc, loc)}」的「${f.label}」不能为空`);
        return false;
      }
    }
  }
  return true;
}

defineExpose({ validate });
</script>

<template>
  <div class="i18n-card-list">
    <div v-if="addable" class="i18n-card-list__header">
      <span class="i18n-card-list__title">多语言翻译（{{ locales.length }}）</span>
      <div class="i18n-card-list__add">
        <el-button :icon="Download" @click="exportTranslations">导出翻译</el-button>
        <el-button :icon="Upload" @click="importVisible = true">导入翻译</el-button>
        <DictSelect
          v-model="newLocale"
          type="locale"
          placeholder="选择语言"
          style="width: 140px"
          :filterable="true"
        />
        <el-button type="primary" :icon="Plus" @click="addLocale">添加语言</el-button>
      </div>
    </div>

    <el-empty
      v-if="locales.length === 0"
      description="尚未配置任何语言，选择语言后点击「添加语言」"
      :image-size="80"
    />

    <div v-else class="i18n-card-list__body">
      <div v-for="loc in locales" :key="loc" class="i18n-card">
        <div class="i18n-card__header">
          <el-tag type="primary" effect="dark">
            {{ getDictLabel('locale', loc, loc) }}
          </el-tag>
          <span class="i18n-card__code">{{ loc }}</span>
          <el-button
            v-if="deleteable"
            text
            type="danger"
            size="small"
            :icon="Delete"
            class="i18n-card__delete"
            @click="removeLocale(loc)"
          >
            删除
          </el-button>
        </div>

        <el-form label-width="90px" label-position="left">
          <el-form-item v-for="f in fields" :key="f.prop" :label="f.label" :required="f.required">
            <el-input
              v-if="!f.type || f.type === 'input'"
              :model-value="(innerMap[loc]?.[f.prop] as string) ?? ''"
              :placeholder="f.placeholder || `请输入${f.label}`"
              :maxlength="f.maxlength"
              :show-word-limit="!!f.maxlength"
              @update:model-value="(v: string) => updateField(loc, f.prop, v)"
            />
            <el-input
              v-else-if="f.type === 'textarea'"
              :model-value="(innerMap[loc]?.[f.prop] as string) ?? ''"
              type="textarea"
              :rows="f.rows ?? 3"
              :placeholder="f.placeholder || `请输入${f.label}`"
              :maxlength="f.maxlength"
              :show-word-limit="!!f.maxlength"
              @update:model-value="(v: string) => updateField(loc, f.prop, v)"
            />
          </el-form-item>
        </el-form>
      </div>

      <CsvImportDialog
        v-model="importVisible"
        title="导入多语言翻译"
        :fields="csvFields"
        :required-fields="requiredCsvFields"
        :validate="validateImport"
        submit-notice="导入仅更新当前编辑区，不会立即保存；请确认后点击保存翻译。"
        @parsed="onImportParsed"
        @submit="importTranslations"
      >
        <template #options>
          <div class="i18n-card-list__import-options">
            <div>CSV 表头：key、locale、value。支持的 key：{{ fields.map((field) => field.prop).join('、') }}</div>
            <el-radio-group v-model="importMode">
              <el-radio value="append">追加：跳过已有语言</el-radio>
              <el-radio value="overwrite">覆盖：更新文件指定字段</el-radio>
            </el-radio-group>
            <div>
              <el-checkbox v-model="decodeEscapes">
                解码本系统导出文件的公式防护前缀（普通 CSV 请勿勾选）
              </el-checkbox>
            </div>
          </div>
        </template>
        <template #preview>
          <div class="i18n-card-list__coverage">
            <strong>语言覆盖度预览（已填写字段 / 总字段）</strong>
            <el-table :data="importPreview.coverage" border size="small" max-height="200">
              <el-table-column prop="locale" label="语言代码" />
              <el-table-column label="导入前">
                <template #default="{ row }">{{ row.before }} / {{ row.total }}</template>
              </el-table-column>
              <el-table-column label="导入后">
                <template #default="{ row }">{{ row.after }} / {{ row.total }}</template>
              </el-table-column>
              <el-table-column prop="action" label="处理方式" />
            </el-table>
          </div>
        </template>
      </CsvImportDialog>
    </div>
  </div>
</template>

<style scoped lang="less">
.i18n-card-list {
  display: flex;
  flex-direction: column;
  gap: @spacing-md;
}

.i18n-card-list__header {
  display: flex;
  align-items: center;
  justify-content: space-between;
}

.i18n-card-list__title {
  font-weight: 500;
  color: var(--color-text-primary);
}

.i18n-card-list__add {
  display: flex;
  gap: @spacing-sm;
  flex-wrap: wrap;
}

.i18n-card-list__import-options,
.i18n-card-list__coverage {
  margin-bottom: @spacing-md;
}

.i18n-card-list__coverage strong {
  display: block;
  margin-bottom: @spacing-sm;
}

.i18n-card-list__body {
  display: flex;
  flex-direction: column;
  gap: @spacing-md;
}

.i18n-card {
  padding: @spacing-md;
  border: 1px solid var(--color-border-light);
  border-radius: @border-radius-base;
  background: var(--color-bg-page);
  transition:
    background-color 0.3s,
    border-color 0.3s;
}

.i18n-card__header {
  display: flex;
  align-items: center;
  gap: @spacing-sm;
  margin-bottom: @spacing-md;
}

.i18n-card__code {
  font-family: 'Fira Code', Consolas, monospace;
  font-size: @font-size-xs;
  color: var(--color-text-secondary);
}

.i18n-card__delete {
  margin-left: auto;
}
</style>
