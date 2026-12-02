<script setup lang="ts">
import { computed, ref, shallowRef, toRaw, useTemplateRef, watch } from 'vue';
import { ElMessage, ElMessageBox } from 'element-plus';
import {
  ArrowDown,
  CopyDocument,
  Document,
  Download,
  FullScreen,
  Grid,
  MagicStick,
  Sort,
  Upload,
  WarningFilled,
} from '@element-plus/icons-vue';
import { findConverterByExtension, getAllConverters, getConverter } from './converters';
import VisualJsonEditor from './VisualJsonEditor.vue';
import { downloadText, readFileAsText } from '@/utils/file';

type EditorMode = 'text' | 'visual';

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

const mode = ref<EditorMode>('text');
const text = ref('');
const error = ref('');
const indent = ref(props.defaultIndent);
const isFullscreen = ref(false);
const fileInputRef = useTemplateRef('fileInputRef');

/** 可视化根值，编辑时整体替换，无需深层响应式 */
const visualValue = shallowRef<unknown>(null);
const visualHasValue = ref(false);
/** 可视化模式下是否发生过编辑（切回文本时需回写） */
const visualDirty = ref(false);

// ! ----- 计算 -----

const charCountText = computed(() => text.value.length.toLocaleString('en-US'));
const exportableConverters = computed(() => getAllConverters().filter((c) => c.canStringify));
const importAccept = computed(() => {
  const exts = getAllConverters()
    .filter((c) => c.canParse)
    .flatMap((c) => c.extensions.map((e) => `.${e}`));
  return exts.length ? [...exts, '.txt'].join(',') : '';
});

// ! ----- 文本 <-> 值 -----

const pretty = (value: unknown): string => JSON.stringify(value, null, indent.value) ?? 'null';

const toText = (value: unknown): string => {
  if (value === null || value === undefined || value === '') return '';
  if (typeof value === 'string') {
    try {
      return pretty(JSON.parse(value));
    } catch {
      return value;
    }
  }
  try {
    return pretty(value);
  } catch {
    return String(value);
  }
};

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

/** 当前模式下的值 */
const currentValue = (): { ok: true; value: unknown } | { ok: false; error: string } => {
  if (mode.value === 'visual') {
    if (!visualHasValue.value) return { ok: false, error: '内容为空' };
    return { ok: true, value: visualValue.value };
  }
  return parseText();
};

// ! ----- 回显 -----

// 自身 emit 的值会由父组件回传，据此区分外部修改
let lastEmit: unknown;

const emitValue = (value: unknown) => {
  lastEmit = value;
  emit('update:modelValue', value);
};

watch(
  () => props.modelValue,
  (value) => {
    if (toRaw(value) === lastEmit) {
      lastEmit = undefined;
      return;
    }
    text.value = toText(value);
    error.value = '';
    if (mode.value === 'visual') {
      const raw = toRaw(value) ?? null;
      visualValue.value = raw;
      visualHasValue.value = raw !== null;
      visualDirty.value = false;
    }
  },
  { immediate: true },
);

// ! ----- 模式切换 -----

const enterVisual = (): boolean => {
  const result = parseText();
  if (!result.ok) {
    error.value = result.error;
    ElMessage.error(`JSON 格式错误，无法进入可视化编辑：${result.error}`);
    return false;
  }
  visualValue.value = result.value;
  visualHasValue.value = result.value !== null || !!text.value.trim();
  visualDirty.value = false;
  error.value = '';
  return true;
};

const backToText = () => {
  if (visualDirty.value) {
    text.value = visualHasValue.value ? pretty(visualValue.value) : '';
    visualDirty.value = false;
  }
};

const switchMode = (next: EditorMode) => {
  if (next === mode.value) return;
  if (next === 'visual' && !enterVisual()) return;
  if (next === 'text') backToText();
  mode.value = next;
};

const onVisualUpdate = (value: unknown) => {
  visualValue.value = value;
  visualHasValue.value = true;
  visualDirty.value = true;
  emitValue(value);
};

const createRoot = (kind: 'object' | 'array' | 'null') => {
  if (props.readonly) return;
  const value = kind === 'object' ? {} : kind === 'array' ? [] : null;
  visualValue.value = value;
  visualHasValue.value = true;
  visualDirty.value = true;
  emitValue(value);
};

const toggleFullscreen = () => {
  isFullscreen.value = !isFullscreen.value;
};

// ! ----- 校验 / 提交 -----

const validate = (): boolean => {
  if (mode.value === 'visual') {
    if (!visualHasValue.value && props.required) {
      error.value = '不能为空';
      return false;
    }
    error.value = '';
    return true;
  }

  const result = parseText();
  if (!result.ok) {
    error.value = result.error;
    return false;
  }
  error.value = '';
  return true;
};

const commit = () => {
  if (mode.value === 'visual') {
    error.value = '';
    emitValue(visualValue.value);
    return;
  }

  const result = parseText();
  if (!result.ok) {
    error.value = result.error;
    emit('invalid', result.error);
    return;
  }
  error.value = '';
  emitValue(result.value);
};

// ! ----- 格式化 / 排序 / 复制 -----

const format = () => {
  const result = currentValue();
  if (!result.ok) {
    error.value = result.error;
    ElMessage.error(`JSON 格式错误：${result.error}`);
    return;
  }
  if (result.value === null) return;

  if (mode.value === 'visual') {
    text.value = pretty(result.value);
    visualDirty.value = false;
  } else {
    text.value = pretty(result.value);
    emitValue(result.value);
  }
  error.value = '';
};

const sortKeysDeep = (value: unknown): unknown => {
  if (Array.isArray(value)) return value.map(sortKeysDeep);
  if (value && typeof value === 'object') {
    const sorted: Record<string, unknown> = {};
    for (const key of Object.keys(value).sort()) {
      sorted[key] = sortKeysDeep((value as Record<string, unknown>)[key]);
    }
    return sorted;
  }
  return value;
};

const sortKeys = () => {
  const result = currentValue();
  if (!result.ok) {
    error.value = result.error;
    ElMessage.error(`JSON 格式错误：${result.error}`);
    return;
  }
  if (result.value === null) return;

  const sorted = sortKeysDeep(result.value);
  if (mode.value === 'visual') {
    visualValue.value = sorted;
    visualHasValue.value = true;
    visualDirty.value = false;
  }
  text.value = pretty(sorted);
  error.value = '';
  emitValue(sorted);
  ElMessage.success('已按键名字母序排列');
};

const copy = async () => {
  const content =
    mode.value === 'visual' ? (visualHasValue.value ? pretty(visualValue.value) : '') : text.value;

  if (!content) {
    ElMessage.warning('内容为空');
    return;
  }

  try {
    if (navigator.clipboard?.writeText) {
      await navigator.clipboard.writeText(content);
    } else {
      const textarea = document.createElement('textarea');
      textarea.value = content;
      textarea.style.position = 'fixed';
      textarea.style.opacity = '0';
      document.body.appendChild(textarea);
      textarea.select();
      document.execCommand('copy');
      document.body.removeChild(textarea);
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
  const content = raw.trim();
  if (!content) return getConverter('json');
  if (content.startsWith('{') || content.startsWith('[')) return getConverter('json');
  if (content.startsWith('<?xml') || content.startsWith('<')) return getConverter('xml');
  if (/^[^\s:]+:/m.test(content)) return getConverter('yaml');
  if (content.includes(',')) return getConverter('csv');
  return getConverter('json');
};

const onFileSelected = async (event: Event) => {
  const input = event.target as HTMLInputElement;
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
  } catch (e) {
    ElMessage.error(`读取文件失败：${(e as Error).message}`);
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
  } catch (e) {
    ElMessage.error(`${converter.name} 解析失败：${(e as Error).message}`);
    return;
  }

  const lossWarning =
    converter.id !== 'json'
      ? `\n\n注意：从 ${converter.name} 转换到 JSON 存在信息损失（注释、格式、类型推断等可能丢失）。`
      : '';

  if (text.value.trim() || visualHasValue.value) {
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

  text.value = pretty(parsed);
  error.value = '';
  visualValue.value = parsed;
  visualHasValue.value = parsed !== null || !!text.value.trim();
  visualDirty.value = false;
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

  const result = currentValue();
  if (!result.ok) {
    error.value = result.error;
    ElMessage.error(`当前内容不是合法 JSON，无法导出：${result.error}`);
    return;
  }
  if (result.value === null) {
    ElMessage.warning('内容为空，无法导出');
    return;
  }

  let output: string;
  try {
    output = converter.stringify(result.value, { indent: indent.value });
  } catch (e) {
    ElMessage.error(`导出失败：${(e as Error).message}`);
    return;
  }

  const filename = `${props.exportFilename}.${converter.extensions[0]}`;
  downloadText(filename, output, converter.mimeType);
  ElMessage.success(`已导出 ${filename}`);
};

defineExpose({ validate, format, commit });
</script>

<template>
  <div
    class="json-editor"
    :class="{ 'is-fullscreen': isFullscreen }"
    @keydown.esc="isFullscreen = false"
  >
    <div class="json-editor__shell" :class="{ 'is-invalid': !!error }">
      <div v-if="showToolbar" class="json-editor__toolbar">
        <div class="json-editor__group">
          <div class="json-editor__modes" role="tablist" aria-label="编辑模式">
            <button
              type="button"
              role="tab"
              :aria-selected="mode === 'text'"
              :class="{ 'is-active': mode === 'text' }"
              @click="switchMode('text')"
            >
              <el-icon><Document /></el-icon>文本
            </button>
            <button
              type="button"
              role="tab"
              :aria-selected="mode === 'visual'"
              :class="{ 'is-active': mode === 'visual' }"
              @click="switchMode('visual')"
            >
              <el-icon><Grid /></el-icon>可视化
            </button>
          </div>

          <span class="json-editor__divider" />

          <template v-if="mode === 'text'">
            <button
              v-if="!readonly"
              type="button"
              class="json-editor__btn"
              title="格式化 JSON"
              @click="format"
            >
              <el-icon><MagicStick /></el-icon><span>格式化</span>
            </button>
            <button
              v-if="!readonly"
              type="button"
              class="json-editor__btn"
              title="按键名字母序排列"
              @click="sortKeys"
            >
              <el-icon><Sort /></el-icon><span>排序</span>
            </button>
            <button type="button" class="json-editor__btn" title="复制全部内容" @click="copy">
              <el-icon><CopyDocument /></el-icon><span>复制</span>
            </button>

            <template v-if="(allowImport && !readonly) || allowExport">
              <span class="json-editor__divider" />
              <button
                v-if="allowImport && !readonly"
                type="button"
                class="json-editor__btn"
                title="从文件导入"
                @click="triggerImport"
              >
                <el-icon><Upload /></el-icon><span>导入</span>
              </button>
              <el-dropdown v-if="allowExport" trigger="click" @command="onExport">
                <button type="button" class="json-editor__btn" title="导出为其它格式">
                  <el-icon><Download /></el-icon><span>导出</span>
                  <el-icon class="json-editor__arrow"><ArrowDown /></el-icon>
                </button>
                <template #dropdown>
                  <el-dropdown-menu>
                    <el-dropdown-item v-for="c in exportableConverters" :key="c.id" :command="c.id">
                      导出为 {{ c.name }}
                    </el-dropdown-item>
                  </el-dropdown-menu>
                </template>
              </el-dropdown>
            </template>
          </template>

          <span v-else class="json-editor__tip">逐行编辑 · 支持搜索、撤销与类型转换</span>
        </div>

        <div class="json-editor__group json-editor__group--meta">
          <span v-if="mode === 'text'" class="json-editor__stat"> {{ charCountText }} 字符 </span>
          <el-select v-model="indent" size="small" class="json-editor__indent" title="缩进">
            <el-option label="2 空格" :value="2" />
            <el-option label="4 空格" :value="4" />
          </el-select>
          <button
            type="button"
            class="json-editor__btn json-editor__btn--icon"
            :title="isFullscreen ? '退出全屏 (Esc)' : '全屏编辑'"
            @click="toggleFullscreen"
          >
            <el-icon><FullScreen /></el-icon>
          </button>
        </div>
      </div>

      <div v-if="mode === 'visual'" class="json-editor__visual">
        <VisualJsonEditor
          v-if="visualHasValue"
          :model-value="visualValue"
          :readonly="readonly"
          @update:model-value="onVisualUpdate"
        />

        <div v-else class="json-editor__empty">
          <el-icon class="json-editor__empty-icon"><Grid /></el-icon>
          <p class="json-editor__empty-title">
            {{ readonly ? '当前内容为空' : '选择一个根节点类型开始构建' }}
          </p>
          <div v-if="!readonly" class="json-editor__empty-actions">
            <button type="button" class="json-editor__empty-btn" @click="createRoot('object')">
              <code>{ }</code><span>对象</span>
            </button>
            <button type="button" class="json-editor__empty-btn" @click="createRoot('array')">
              <code>[ ]</code><span>数组</span>
            </button>
            <button type="button" class="json-editor__empty-btn" @click="createRoot('null')">
              <code>null</code><span>空值</span>
            </button>
          </div>
        </div>
      </div>

      <el-input
        v-else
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
  flex: 1 1 auto;
  flex-direction: column;
  width: 100%;
  min-width: 0;

  &.is-fullscreen {
    position: fixed;
    inset: 0;
    z-index: 2000;
    box-sizing: border-box;
    padding: @spacing-md;
    background: var(--color-bg-page);

    .json-editor__shell {
      flex: 1;
      min-height: 0;
      box-shadow: var(--shadow-lg);
    }

    .json-editor__visual {
      flex: 1;
      min-height: 0;
      max-height: none;
    }

    .json-editor__empty {
      flex: 1;
      min-height: 0;
    }

    .json-editor__input {
      display: flex;
      flex: 1;
      flex-direction: column;
      min-height: 0;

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
    box-shadow: var(--shadow-sm);
    transition:
      border-color 0.2s,
      box-shadow 0.2s;

    &:hover {
      border-color: var(--color-border-dark);
    }

    &:focus-within {
      border-color: var(--color-primary);
      box-shadow: 0 0 0 3px color-mix(in srgb, var(--color-primary) 12%, transparent);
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
    flex: none;
    align-items: center;
    justify-content: space-between;
    gap: @spacing-md;
    min-height: 38px;
    padding: 4px @spacing-sm;
    overflow-x: auto;
    overscroll-behavior-x: contain;
    scrollbar-width: thin;
    background: linear-gradient(180deg, var(--color-bg-hover), var(--color-bg-container));
    border-bottom: 1px solid var(--color-border-light);
  }

  .json-editor__group {
    display: flex;
    flex: none;
    align-items: center;
    gap: 2px;
  }

  .json-editor__group--meta {
    gap: @spacing-xs;
    padding-left: @spacing-sm;
    border-left: 1px solid var(--color-border);
  }

  .json-editor__modes {
    display: inline-flex;
    flex: none;
    gap: 2px;
    padding: 2px;
    background: var(--color-bg-container);
    border: 1px solid var(--color-border);
    border-radius: @border-radius-small;

    button {
      display: inline-flex;
      align-items: center;
      gap: 4px;
      height: 22px;
      padding: 0 9px;
      color: var(--color-text-secondary);
      background: transparent;
      border: 0;
      border-radius: 3px;
      font-size: @font-size-xs;
      white-space: nowrap;
      cursor: pointer;
      transition:
        color 0.15s,
        background-color 0.15s,
        box-shadow 0.15s;

      .el-icon {
        font-size: 13px;
      }

      &:hover {
        color: var(--color-text-primary);
      }

      &:focus-visible {
        outline: 2px solid var(--color-primary);
        outline-offset: 1px;
      }

      &.is-active {
        color: var(--color-primary);
        font-weight: 500;
        background: var(--color-bg-elevated);
        box-shadow: var(--shadow-sm);
      }
    }
  }

  .json-editor__btn {
    display: inline-flex;
    flex: none;
    align-items: center;
    gap: 4px;
    height: 26px;
    padding: 0 8px;
    color: var(--color-text-regular);
    background: transparent;
    border: 0;
    border-radius: @border-radius-small;
    font-size: @font-size-sm;
    line-height: 1;
    white-space: nowrap;
    cursor: pointer;
    transition:
      color 0.15s,
      background-color 0.15s;

    .el-icon {
      font-size: 14px;
    }

    &:hover {
      color: var(--color-primary);
      background: var(--color-bg-hover);
    }

    &:focus-visible {
      outline: 2px solid var(--color-primary);
      outline-offset: 1px;
    }

    &--icon {
      width: 28px;
      padding: 0;
      justify-content: center;
    }
  }

  .json-editor__btn .json-editor__arrow {
    margin-left: -2px;
    font-size: 12px;
    opacity: 0.7;
  }

  .json-editor__divider {
    flex: none;
    width: 1px;
    height: 16px;
    margin: 0 4px;
    background: var(--color-border);
  }

  .json-editor__tip {
    flex: none;
    padding-left: @spacing-sm;
    color: var(--color-text-secondary);
    font-size: @font-size-xs;
    white-space: nowrap;
  }

  .json-editor__stat {
    display: inline-flex;
    flex: none;
    align-items: center;
    height: 24px;
    padding: 0 8px;
    color: var(--color-text-secondary);
    background: var(--color-bg-elevated);
    border: 1px solid var(--color-border);
    border-radius: 999px;
    font-size: @font-size-xs;
    font-variant-numeric: tabular-nums;
    white-space: nowrap;
    user-select: none;
  }

  .json-editor__indent {
    flex: none;
    width: 84px;
    height: 26px;

    :deep(.el-select__wrapper) {
      min-height: 26px;
      height: 26px;
      padding: 0 8px;
      background: transparent;
      box-shadow: none;
      font-size: @font-size-xs;
      transition: background-color 0.18s;

      &:hover {
        background: var(--color-bg-hover);
      }

      &.is-focused {
        box-shadow: none;
      }
    }
  }

  .json-editor__visual {
    display: flex;
    flex: 1;
    flex-direction: column;
    min-width: 0;
    min-height: 240px;
    max-height: 65vh;
    background: var(--color-bg-elevated);
  }

  .json-editor__empty {
    display: flex;
    flex: 1;
    flex-direction: column;
    align-items: center;
    justify-content: center;
    gap: @spacing-sm;
    min-height: 200px;
    padding: @spacing-lg;
    color: var(--color-text-secondary);
    text-align: center;
  }

  .json-editor__empty-icon {
    color: var(--color-border-dark);
    font-size: 30px;
  }

  .json-editor__empty-title {
    margin: 0;
    font-size: @font-size-sm;
  }

  .json-editor__empty-actions {
    display: flex;
    flex-wrap: wrap;
    justify-content: center;
    gap: @spacing-sm;
    margin-top: @spacing-xs;
  }

  .json-editor__empty-btn {
    display: inline-flex;
    align-items: center;
    gap: 6px;
    height: 30px;
    padding: 0 12px;
    color: var(--color-text-regular);
    background: var(--color-bg-container);
    border: 1px solid var(--color-border);
    border-radius: @border-radius-small;
    font-size: @font-size-xs;
    cursor: pointer;
    transition:
      color 0.15s,
      border-color 0.15s,
      background-color 0.15s,
      box-shadow 0.15s;

    code {
      color: var(--color-primary);
      font-family: 'Fira Code', Consolas, 'Courier New', monospace;
      font-size: @font-size-xs;
    }

    &:hover {
      color: var(--color-primary);
      background: var(--color-bg-elevated);
      border-color: var(--color-primary);
      box-shadow: var(--shadow-sm);
    }

    &:focus-visible {
      outline: 2px solid var(--color-primary);
      outline-offset: 1px;
    }
  }

  .json-editor__input {
    flex: 1;
    min-width: 0;

    :deep(.el-textarea__inner) {
      padding: 10px 12px;
      color: var(--color-text-primary);
      background: transparent;
      border: none;
      border-radius: 0;
      box-shadow: none;
      font-family: 'Fira Code', Consolas, 'Courier New', monospace;
      font-size: @font-size-sm;
      line-height: 1.7;
      tab-size: 2;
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

  @media (max-width: 640px) {
    .json-editor__toolbar {
      align-items: flex-start;
      gap: @spacing-sm;
      padding: @spacing-xs;
    }

    .json-editor__tip {
      display: none;
    }

    .json-editor__btn span {
      display: none;
    }

    .json-editor__group--meta {
      padding-left: @spacing-xs;
    }

    .json-editor__indent {
      width: 72px;
    }

    .json-editor__visual {
      min-height: 200px;
      max-height: 70vh;
    }
  }
}
</style>
