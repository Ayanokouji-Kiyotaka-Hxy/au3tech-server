<script setup lang="ts">
import { ref, watch } from 'vue';
import { ElMessage } from 'element-plus';
import { MagicStick } from '@element-plus/icons-vue';

interface Props {
  modelValue?: unknown;
  placeholder?: string;
  rows?: number;
  readonly?: boolean;
  /** 打开弹窗时是否必定非空 */
  required?: boolean;
}

const props = withDefaults(defineProps<Props>(), {
  placeholder: '请输入 JSON',
  rows: 6,
  readonly: false,
  required: false,
});

const emit = defineEmits<{
  'update:modelValue': [v: unknown];
  invalid: [error: string];
}>();

const text = ref('');
const error = ref('');
/** 内部更新标记：避免 emit 后父组件回写触发 text 二次赋值 */
let internalUpdating = false;

function formatJson(v: unknown): string {
  if (v === null || v === undefined || v === '') return '';
  if (typeof v === 'string') {
    try {
      return JSON.stringify(JSON.parse(v), null, 2);
    } catch {
      return v;
    }
  }
  try {
    return JSON.stringify(v, null, 2);
  } catch {
    return String(v);
  }
}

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

function emitValue(v: unknown) {
  internalUpdating = true;
  emit('update:modelValue', v);
}

function parseText(): { ok: true; value: unknown } | { ok: false; error: string } {
  if (!text.value.trim()) {
    if (props.required) return { ok: false, error: '不能为空' };
    return { ok: true, value: null };
  }
  try {
    return { ok: true, value: JSON.parse(text.value) };
  } catch (e) {
    return { ok: false, error: (e as Error).message };
  }
}

function validate(): boolean {
  const r = parseText();
  if (!r.ok) {
    error.value = r.error;
    return false;
  }
  error.value = '';
  return true;
}

function commit() {
  const r = parseText();
  if (!r.ok) {
    error.value = r.error;
    emit('invalid', r.error);
    return;
  }
  error.value = '';
  emitValue(r.value);
}

function format() {
  const r = parseText();
  if (!r.ok) {
    error.value = r.error;
    ElMessage.error(`JSON 格式错误：${r.error}`);
    return;
  }
  if (r.value === null) return;
  text.value = JSON.stringify(r.value, null, 2);
  error.value = '';
  emitValue(r.value);
}

defineExpose({ validate, format, commit });
</script>

<template>
  <div class="json-editor">
    <div v-if="!readonly" class="json-editor__toolbar">
      <el-button size="small" text type="primary" :icon="MagicStick" @click="format">
        格式化
      </el-button>
    </div>
    <el-input
      v-model="text"
      type="textarea"
      :rows="rows"
      :placeholder="placeholder"
      :readonly="readonly"
      spellcheck="false"
      class="json-editor__input"
      @blur="commit"
      @input="error = ''"
    />
    <div v-if="error" class="json-editor__error">{{ error }}</div>
  </div>
</template>

<style scoped lang="less">
.json-editor {
  width: 100%;
}
.json-editor__toolbar {
  display: flex;
  justify-content: flex-end;
  margin-bottom: @spacing-xs;
}
.json-editor__input {
  :deep(.el-textarea__inner) {
    font-family: 'Fira Code', Consolas, 'Courier New', monospace;
    font-size: @font-size-sm;
    line-height: 1.6;
  }
}
.json-editor__error {
  margin-top: @spacing-xs;
  color: var(--color-danger);
  font-size: @font-size-xs;
}
</style>
