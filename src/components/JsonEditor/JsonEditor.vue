<script setup lang="ts">
import { computed, ref, useTemplateRef, watch } from 'vue';
import { ElMessage, ElMessageBox } from 'element-plus';
import {
  ArrowDown,
  CopyDocument,
  Download,
  FullScreen,
  MagicStick,
  Sort,
  Upload,
  WarningFilled,
} from '@element-plus/icons-vue';
import { findConverterByExtension, getAllConverters, getConverter } from './converters';
import { downloadText, readFileAsText } from '@/utils/file';

interface Props {
  modelValue?: unknown;
  placeholder?: string;
  rows?: number;
  readonly?: boolean;
  /** 打开弹窗时是否必定非空 */
  required?: boolean;
  /** 是否显示工具栏 */
  showToolbar?: boolean;
  /** 是否允许导入 */
  allowImport?: boolean;
  /** 是否允许导出 */
  allowExport?: boolean;
  /** 导出默认文件名（不含扩展名） */
  exportFilename?: string;
  /** 默认缩进 */
  defaultIndent?: number;
  /** 导入大小上限（字节） */
  maxImportSize?: number;
}

const props = withDefaults(defineProps<Props>(), {
  placeholder: '请输入 JSON',
  rows: 6,
  readonly: false,
  required: false,
  showToolbar: true,
  allowImport: true,
  allowExport: true,
  exportFilename: 'config',
  defaultIndent: 2,
  maxImportSize: 1024 * 1024,
});

const emit = defineEmits<{
  'update:modelValue': [v: unknown];
  invalid: [error: string];
}>();

const text = ref('');
const error = ref('');
/** 内部更新标记：避免 emit 后父组件回写触发 text 二次赋值 */
let internalUpdating = false;

const indent = ref(props.defaultIndent);
const isFullscreen = ref(false);
const fileInputRef = useTemplateRef('fileInputRef');

// ! ----- 计算 -----

const charCount = computed(() => text.value.length);
const charCountText = computed(() => charCount.value.toLocaleString('en-US'));
const exportableConverters = computed(() => getAllConverters().filter((c) => c.canStringify));
const importAccept = computed(() => {
  const exts = getAllConverters()
    .filter((c) => c.canParse)
    .flatMap((c) => c.extensions.map((e) => `.${e}`));
  return exts.length ? [...exts, '.txt'].join(',') : '';
});

// ! ----- 回显 -----

const formatJson = (v: unknown): string => {
  if (v === null || v === undefined || v === '') return '';
  if (typeof v === 'string') {
    try {
      return stringifyCompact(JSON.parse(v));
    } catch {
      return v;
    }
  }
  try {
    return stringifyCompact(v);
  } catch {
    return String(v);
  }
};

/** 简单数组单行显示的最大长度（含缩进），超过则回退为换行 */
const INLINE_MAX = 80;

const isPrimitive = (x: unknown): boolean => {
  const t = typeof x;
  return x === null || t === 'string' || t === 'number' || t === 'boolean';
};

const stringifyCompact = (
  value: unknown,
  indentPrefix = '',
  step = ' '.repeat(indent.value),
): string => {
  if (value === null || value === undefined) return 'null';

  const t = typeof value;
  if (t === 'number' || t === 'boolean') return String(value);
  if (t === 'string') return JSON.stringify(value);

  if (Array.isArray(value)) {
    if (value.length === 0) return '[]';

    // 简单数组
    if (value.every(isPrimitive)) {
      const inline =
        '[' + value.map((x) => stringifyCompact(x, indentPrefix, step)).join(', ') + ']';
      if (inline.length + indentPrefix.length <= INLINE_MAX) return inline;
    }

    const inner = indentPrefix + step;
    const items = value.map((x) => inner + stringifyCompact(x, inner, step));
    return '[\n' + items.join(',\n') + '\n' + indentPrefix + ']';
  }

  if (t === 'object') {
    const entries = Object.entries(value as Record<string, unknown>);
    if (entries.length === 0) return '{}';
    const inner = indentPrefix + step;
    const lines = entries.map(
      ([k, v]) => inner + JSON.stringify(k) + ': ' + stringifyCompact(v, inner, step),
    );
    return '{\n' + lines.join(',\n') + '\n' + indentPrefix + '}';
  }

  return JSON.stringify(value) ?? 'null'; // symbol/function 兜底
};

watch(
  () => props.modelValue,
  (v) => {
    if (internalUpdating) {
      internalUpdating = false;
      return;
    }
    text.value = formatJson(v);
    error.value = '';
  },
  { immediate: true },
);

const emitValue = (v: unknown) => {
  internalUpdating = true;
  emit('update:modelValue', v);
};

// ! ----- 解析 / 提交 -----

const parseText = (): { ok: true; value: unknown } | { ok: false; error: string } => {
  if (!text.value.trim()) {
    if (props.required) return { ok: false, error: '不能为空' };
    return { ok: true, value: null };
  }

  try {
    return { ok: true, value: JSON.parse(text.value) };
  } catch (e) {
    return { ok: false, error: (e as Error).message };
  }
};

const validate = (): boolean => {
  const r = parseText();
  if (!r.ok) {
    error.value = r.error;
    return false;
  }
  error.value = '';
  return true;
};

const commit = () => {
  const r = parseText();
  if (!r.ok) {
    error.value = r.error;
    emit('invalid', r.error);
    return;
  }
  error.value = '';
  emitValue(r.value);
};

// ! ----- 工具: 格式化、排序、复制 -----

const format = () => {
  const r = parseText();
  if (!r.ok) {
    error.value = r.error;
    ElMessage.error(`JSON 格式错误：${r.error}`);
    return;
  }
  if (r.value === null) return;
  text.value = stringifyCompact(r.value);
  error.value = '';
  emitValue(r.value);
};

const sortKeysDeep = (v: unknown): unknown => {
  if (Array.isArray(v)) return v.map(sortKeysDeep);
  if (v && typeof v === 'object') {
    const sorted: Record<string, unknown> = {};
    for (const k of Object.keys(v as object).sort())
      sorted[k] = sortKeysDeep((v as Record<string, string>)[k]);

    return sorted;
  }
  return v;
};

const sortKeys = () => {
  const r = parseText();
  if (!r.ok) {
    error.value = r.error;
    ElMessage.error(`JSON 格式错误：${r.error}`);
    return;
  }
  if (r.value === null) return;
  const sorted = sortKeysDeep(r.value);
  text.value = JSON.stringify(sorted, null, indent.value);
  emitValue(sorted);
  ElMessage.success('已按键名字母序排列');
};

const copy = async () => {
  const content = text.value;
  if (!content) {
    ElMessage.warning('内容为空');
    return;
  }
  try {
    if (navigator.clipboard?.writeText) {
      await navigator.clipboard.writeText(content);
    } else {
      const ta = document.createElement('textarea');
      ta.value = content;
      ta.style.position = 'fixed';
      ta.style.opacity = '0';
      document.body.appendChild(ta);
      ta.select();
      document.execCommand('copy');
      document.body.removeChild(ta);
    }
    ElMessage.success('已复制到剪贴板');
  } catch {
    ElMessage.error('复制失败');
  }
};

// ! ----- 导入 -----

const triggerImport = () => {
  fileInputRef.value?.click();
};

const detectConverter = (filename: string, raw: string) => {
  const byExt = findConverterByExtension(filename);
  if (byExt && byExt.canParse) return byExt;
  const t = raw.trim();
  if (!t) return getConverter('json');
  if (t.startsWith('{') || t.startsWith('[')) return getConverter('json');
  if (t.startsWith('<?xml') || t.startsWith('<')) return getConverter('xml');
  if (/^[^\s:]+:/m.test(t)) return getConverter('yaml');
  if (t.includes(',')) return getConverter('csv');
  return getConverter('json');
};

const onFileSelected = async (e: Event) => {
  const input = e.target as HTMLInputElement;
  const file = input.files?.[0];
  input.value = '';
  if (!file) return;
  if (file.size > props.maxImportSize) {
    ElMessage.error(`文件过大，最大 ${(props.maxImportSize / 1024).toFixed(0)} KB`);
    return;
  }
  let raw: string;
  try {
    raw = await readFileAsText(file);
  } catch (err) {
    ElMessage.error(`读取文件失败：${(err as Error).message}`);
    return;
  }
  const converter = detectConverter(file.name, raw);
  if (!converter) {
    ElMessage.error('无法识别文件格式');
    return;
  }
  let parsed: unknown;
  try {
    parsed = converter.parse(raw);
  } catch (err) {
    ElMessage.error(`${converter.name} 解析失败：${(err as Error).message}`);
    return;
  }
  const lossWarning =
    converter.id !== 'json'
      ? `\n\n注意：从 ${converter.name} 转换到 JSON 存在信息损失（注释、格式、类型推断等可能丢失）。`
      : '';
  if (text.value.trim()) {
    try {
      await ElMessageBox.confirm(
        `将以 ${converter.name} 格式导入文件「${file.name}」，覆盖当前内容。${lossWarning}`,
        '确认导入',
        { confirmButtonText: '导入', cancelButtonText: '取消', type: 'warning' },
      );
    } catch {
      return;
    }
  }
  text.value = JSON.stringify(parsed, null, indent.value);
  error.value = '';
  emitValue(parsed);
  ElMessage.success(`已从 ${converter.name} 导入`);
};

// ! ----- 导出 -----

const onExport = (formatId: string) => {
  const converter = getConverter(formatId);
  if (!converter || !converter.canStringify) {
    ElMessage.error('该格式不支持导出');
    return;
  }
  const r = parseText();
  if (!r.ok) {
    error.value = r.error;
    ElMessage.error(`当前内容不是合法 JSON，无法导出：${r.error}`);
    return;
  }
  if (r.value === null) {
    ElMessage.warning('内容为空，无法导出');
    return;
  }
  let output: string;
  try {
    output = converter.stringify(r.value, { indent: indent.value });
  } catch (err) {
    ElMessage.error(`导出失败：${(err as Error).message}`);
    return;
  }
  const ext = converter.extensions[0];
  const filename = `${props.exportFilename}.${ext}`;
  downloadText(filename, output, converter.mimeType);
  ElMessage.success(`已导出 ${filename}`);
};

const toggleFullscreen = () => {
  isFullscreen.value = !isFullscreen.value;
};

defineExpose({ validate, format, commit });
</script>

<template>
  <div class="json-editor" :class="{ 'is-fullscreen': isFullscreen }">
    <div class="json-editor__shell" :class="{ 'is-invalid': !!error }">
      <div v-if="showToolbar" class="json-editor__toolbar">
        <div class="json-editor__group json-editor__group--actions">
          <el-button size="small" text :icon="MagicStick" @click="format">格式化</el-button>
          <el-button size="small" text :icon="Sort" @click="sortKeys">排序</el-button>
          <el-button size="small" text :icon="CopyDocument" @click="copy">复制</el-button>

          <template v-if="allowImport || allowExport">
            <span class="json-editor__divider" />
            <el-button v-if="allowImport" size="small" text :icon="Upload" @click="triggerImport">
              导入
            </el-button>
            <el-dropdown v-if="allowExport" trigger="click" @command="onExport">
              <el-button size="small" text :icon="Download">
                导出<el-icon class="el-icon--right"><ArrowDown /></el-icon>
              </el-button>
              <template #dropdown>
                <el-dropdown-menu>
                  <el-dropdown-item v-for="c in exportableConverters" :key="c.id" :command="c.id">
                    导出为 {{ c.name }}
                  </el-dropdown-item>
                </el-dropdown-menu>
              </template>
            </el-dropdown>
          </template>
        </div>

        <div class="json-editor__group json-editor__group--meta">
          <span class="json-editor__stat">{{ charCountText }} 字符</span>
          <el-tooltip content="缩进" placement="top" :show-after="400">
            <el-select v-model="indent" size="small" class="json-editor__indent">
              <el-option label="2 空格" :value="2" />
              <el-option label="4 空格" :value="4" />
            </el-select>
          </el-tooltip>
          <el-tooltip
            :content="isFullscreen ? '退出全屏' : '全屏编辑'"
            placement="top"
            :show-after="400"
          >
            <el-button
              size="small"
              text
              :icon="FullScreen"
              aria-label="全屏编辑"
              @click="toggleFullscreen"
            />
          </el-tooltip>
        </div>
      </div>

      <el-input
        v-model="text"
        type="textarea"
        :rows="isFullscreen ? 40 : rows"
        :placeholder="placeholder"
        :readonly="readonly"
        spellcheck="false"
        class="json-editor__input"
        @blur="commit"
        @input="error = ''"
      />
    </div>

    <div v-if="error" class="json-editor__error">
      <el-icon><WarningFilled /></el-icon>
      <span>{{ error }}</span>
    </div>

    <input ref="fileInputRef" type="file" hidden :accept="importAccept" @change="onFileSelected" />
  </div>
</template>

<style scoped lang="less">
.json-editor {
  display: flex;
  flex-direction: column;
  width: 100%;
  min-width: 0;
  // 作为 flex 子项（如表单插槽）时也能撑满可用宽度
  flex: 1 1 auto;

  &.is-fullscreen {
    position: fixed;
    inset: 0;
    z-index: 2000;
    padding: @spacing-md;
    background: var(--color-bg-page);

    .json-editor__shell {
      flex: 1;
      min-height: 0;
    }

    .json-editor__input {
      flex: 1;
      min-height: 0;
      display: flex;
      flex-direction: column;

      :deep(.el-textarea__inner) {
        flex: 1;
        height: 100%;
        resize: none;
      }
    }
  }

  .json-editor__shell {
    display: flex;
    flex-direction: column;
    min-width: 0;
    overflow: hidden;
    background: var(--color-bg-elevated);
    border: 1px solid var(--color-border);
    border-radius: @border-radius-base;
    transition:
      border-color 0.2s,
      box-shadow 0.2s;

    &:hover {
      border-color: var(--color-border-dark);
    }

    &:focus-within {
      border-color: var(--color-primary);
      box-shadow: 0 0 0 3px color-mix(in srgb, var(--color-primary) 14%, transparent);
    }

    &.is-invalid {
      border-color: var(--color-danger);

      &:focus-within {
        box-shadow: 0 0 0 3px color-mix(in srgb, var(--color-danger) 14%, transparent);
      }
    }
  }

  .json-editor__toolbar {
    display: flex;
    align-items: center;
    justify-content: space-between;
    flex-wrap: nowrap;
    gap: @spacing-md;
    padding: 4px @spacing-sm;
    min-height: 34px;
    overflow-x: auto;
    background: var(--color-bg-hover);
    border-bottom: 1px solid var(--color-border-light);

    :deep(.el-button) {
      height: 26px;
      margin-left: 0;
      padding: 0 8px;
      font-size: @font-size-sm;
      color: var(--color-text-regular);
      border-radius: @border-radius-small;
      transition:
        color 0.18s,
        background-color 0.18s;

      &:hover,
      &:focus-visible {
        color: var(--color-primary);
        background: var(--color-bg-container);
      }
    }

    // 导出按钮位于 el-dropdown 内，需与其它按钮同高、同基线
    :deep(.el-dropdown) {
      display: inline-flex;
      align-items: center;
      height: 26px;
    }
  }

  .json-editor__group {
    display: flex;
    align-items: center;
    gap: 2px;
    flex: none;
  }

  .json-editor__group--actions {
    min-width: 0;
  }

  .json-editor__group--meta {
    gap: @spacing-sm;
    padding-left: @spacing-sm;
    border-left: 1px solid var(--color-border);
  }

  .json-editor__divider {
    flex: none;
    width: 1px;
    height: 16px;
    margin: 0 2px;
    background: var(--color-border);
  }

  .json-editor__stat {
    display: inline-flex;
    align-items: center;
    height: 26px;
    padding: 0 8px;
    background: var(--color-bg-container);
    border: 1px solid var(--color-border);
    border-radius: 999px;
    color: var(--color-text-secondary);
    font-size: @font-size-xs;
    font-variant-numeric: tabular-nums;
    white-space: nowrap;
    user-select: none;
  }

  .json-editor__indent {
    width: 84px;
    height: 26px;
    flex: none;

    :deep(.el-select__wrapper) {
      min-height: 26px;
      height: 26px;
      padding: 0 8px;
      background: transparent;
      box-shadow: none;
      font-size: @font-size-xs;
      transition: background-color 0.18s;

      &:hover {
        background: var(--color-bg-container);
        box-shadow: none;
      }

      &.is-focused {
        box-shadow: none;
      }
    }
  }

  .json-editor__input {
    flex: 1;
    min-width: 0;

    :deep(.el-textarea__inner) {
      padding: 10px 12px;
      background: transparent;
      border: none;
      border-radius: 0;
      box-shadow: none;
      font-family: 'Fira Code', Consolas, 'Courier New', monospace;
      font-size: @font-size-sm;
      line-height: 1.7;
      resize: vertical;

      &:hover,
      &:focus {
        border: none;
        box-shadow: none;
      }
    }
  }

  .json-editor__error {
    display: flex;
    align-items: flex-start;
    gap: 4px;
    margin-top: 6px;
    padding-left: 2px;
    color: var(--color-danger);
    font-size: @font-size-xs;
    line-height: 1.5;

    .el-icon {
      flex: none;
      margin-top: 2px;
    }
  }
}
</style>
