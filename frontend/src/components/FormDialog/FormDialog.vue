<script setup lang="ts" generic="T extends Record<string, any> = any">
import { computed, nextTick, provide, ref, useTemplateRef, watch } from 'vue';
import type { FormDialogMode, FormDialogSubmitHandler, FormField } from './types';
import { ElMessage, type FormInstance, type FormRules } from 'element-plus';
import { dictOptions } from '@/constants/dict';
import { FormDialogUploadContextKey } from './context';

interface Props {
  /** 受控显示，可选；不传也可通过 ref.open() 打开 */
  modelValue?: boolean;
  /** 业务名，用于标题「新建{title}」「编辑{title}」 */
  title: string;
  /** 字段 schema */
  fields: FormField[];
  /** 提交前自定义校验；返回 false 则中断提交 */
  beforeSubmit?: (model: T) => boolean | Promise<boolean>;
  /** 提交处理 */
  submitHandler: FormDialogSubmitHandler<T>;
  /** 新增模式预填值（如固定 categoryId） */
  initialData?: Partial<T>;
  /** 弹窗宽度 */
  width?: string | number;
  /** label 宽度 */
  labelWidth?: string;
  /** 新建按钮文案 */
  createText?: string;
  /** 保存按钮文案 */
  editText?: string;
  /** 取消按钮文案 */
  cancelText?: string;
  /** 成功提示；传 false 关闭 */
  successMessage?: string | false;
}

const props = withDefaults(defineProps<Props>(), {
  modelValue: false,
  width: '600px',
  labelWidth: '100px',
  createText: '新建',
  editText: '保存',
  cancelText: '取消',
  successMessage: '保存成功',
  beforeSubmit: undefined,
});

const emit = defineEmits<{
  'update:modelValue': [v: boolean];
  success: [result: unknown];
  closed: [];
}>();

defineSlots<{
  [key: `field-${string}`]: (props: {
    model: Partial<T>;
    field: FormField;
    mode: FormDialogMode;
  }) => unknown;
  /** 自定义命名插槽兜底，避免未声明插槽触发类型报错 */
  [key: string]: unknown;
}>();

// ! ----- 状态 -----
//#region
const formRef = useTemplateRef<FormInstance>('formRef');
const visible = ref<boolean>(props.modelValue);
const mode = ref<FormDialogMode>('create');
const submitting = ref(false);
const original = ref<T | undefined>(undefined);
const model = ref<Record<string, unknown>>({});

const uploadFlushers = new Set<() => Promise<void>>();
provide(FormDialogUploadContextKey, {
  registerFlusher(fn) {
    uploadFlushers.add(fn);
  },
  unregisterFlusher(fn) {
    uploadFlushers.delete(fn);
  },
});

watch(
  () => props.modelValue,
  (v) => {
    visible.value = v;
  },
);
watch(visible, (v) => emit('update:modelValue', v));
//#endregion

// ! ----- 计算 -----
//#region
const visibleFields = computed(() =>
  props.fields.filter((f) =>
    typeof f.hidden === 'function' ? !f.hidden(mode.value) : !f.hidden,
  ),
);

const rules = computed<FormRules>(() => {
  const r: FormRules = {};
  for (const f of visibleFields.value) if (f.rules && f.rules.length > 0) r[f.prop] = f.rules;
  return r;
});

const dialogTitle = computed(() =>
  mode.value === 'create' ? `新建${props.title}` : `编辑${props.title}`,
);
//#endregion

// ! ----- 工具 -----
//#region
const getDefaultValue = (field: FormField): unknown => {
  if (field.defaultValue !== undefined) return field.defaultValue;
  switch (field.type) {
    case 'number':
      return undefined;
    case 'switch':
      return false;
    case 'checkbox':
      return [];
    default:
      return '';
  }
};

const clone = <V,>(val: V | undefined): V | undefined => {
  if (val === undefined || val === null) return val;
  try {
    return structuredClone(val);
  } catch {
    return JSON.parse(JSON.stringify(val)) as V;
  }
};

const resolveSelectOptions = (field: FormField) => {
  return field.dictType ? dictOptions(field.dictType) : field.options || [];
};
//#endregion

// ! ----- 打开/关闭 -----
//#region
const open = (m: FormDialogMode, data?: T | Partial<T>) => {
  mode.value = m;
  original.value = m === 'edit' ? clone(data as T) : undefined;

  const initial: Record<string, unknown> = {};
  for (const f of props.fields) {
    if (data && f.prop in data) {
      initial[f.prop] = (data as Record<string, unknown>)[f.prop];
    } else if (m === 'create' && props.initialData && f.prop in props.initialData) {
      initial[f.prop] = (props.initialData as Record<string, unknown>)[f.prop];
    } else {
      initial[f.prop] = getDefaultValue(f);
    }
  }

  model.value = initial;
  visible.value = true;

  nextTick(() => formRef.value?.clearValidate());
};

const close = () => {
  visible.value = false;
};

const reset = () => {
  formRef.value?.resetFields();
};
//#endregion

// ! ----- 提交 -----
//#region
const flushUploads = async () => {
  const flushers = [...uploadFlushers];
  if (flushers.length === 0) return;
  // 任一失败则中断提交；错误由 request.ts 统一弹窗
  await Promise.all(flushers.map((fn) => fn()));
};

const submit = async () => {
  if (!formRef.value) return;
  const valid = await formRef.value.validate().catch(() => false);
  if (!valid) return;

  // 自定义提交前校验（如复杂字段内容检查），不通过则中断
  if (props.beforeSubmit) {
    const ok = await props.beforeSubmit(model.value as T);
    if (!ok) return;
  }

  submitting.value = true;

  try {
    await flushUploads();

    const result = await props.submitHandler(model.value as T, {
      mode: mode.value,
      original: original.value,
    });
    if (props.successMessage !== false) ElMessage.success(props.successMessage);
    emit('success', result);
    visible.value = false;
  } catch {
    // 错误提示由 request.ts 统一负责；此处保持弹窗打开、保留用户输入
  } finally {
    submitting.value = false;
  }
};

const handleClosed = () => {
  emit('closed');
  model.value = {};
  original.value = undefined;
};
//#endregion

defineExpose({ open, close, submit, reset, formRef });
</script>

<template>
  <el-dialog
    v-model="visible"
    :title="dialogTitle"
    :width="width"
    :close-on-click-modal="false"
    :close-on-press-escape="!submitting"
    :show-close="!submitting"
    class="form-dialog"
    @closed="handleClosed"
  >
    <el-form
      ref="formRef"
      :model="model"
      :rules="rules"
      :label-width="labelWidth"
      label-position="right"
    >
      <el-row :gutter="16">
        <el-col v-for="field in visibleFields" :key="field.prop" :span="field.span ?? 24">
          <el-form-item :label="field.label" :prop="field.prop">
            <!-- input -->
            <el-input
              v-if="!field.type || field.type === 'input'"
              v-model="model[field.prop] as string"
              :placeholder="field.placeholder || `请输入${field.label}`"
              :clearable="field.clearable !== false"
              :maxlength="field.maxlength"
            />

            <!-- textarea -->
            <el-input
              v-else-if="field.type === 'textarea'"
              v-model="model[field.prop] as string"
              type="textarea"
              :rows="field.rows ?? 4"
              :placeholder="field.placeholder || `请输入${field.label}`"
              :maxlength="field.maxlength"
              show-word-limit
            />

            <!-- select -->
            <el-select
              v-else-if="field.type === 'select'"
              v-model="model[field.prop]"
              :placeholder="field.placeholder || `请选择${field.label}`"
              :clearable="field.clearable !== false"
              style="width: 100%"
            >
              <el-option
                v-for="opt in resolveSelectOptions(field)"
                :key="String(opt.value)"
                :label="opt.label"
                :value="opt.value"
                :disabled="opt.disabled"
              />
            </el-select>

            <!-- number -->
            <el-input-number
              v-else-if="field.type === 'number'"
              v-model="model[field.prop] as number"
              :min="field.min"
              :max="field.max"
              :step="field.step"
              :precision="field.precision"
              :placeholder="field.placeholder"
              style="width: 100%"
              controls-position="right"
            />

            <!-- switch -->
            <el-switch v-else-if="field.type === 'switch'" v-model="model[field.prop] as boolean" />

            <!-- date -->
            <el-date-picker
              v-else-if="field.type === 'date'"
              v-model="model[field.prop]"
              type="date"
              :placeholder="field.placeholder || '选择日期'"
              value-format="YYYY-MM-DD"
              style="width: 100%"
            />

            <!-- datetime -->
            <el-date-picker
              v-else-if="field.type === 'datetime'"
              v-model="model[field.prop]"
              type="datetime"
              :placeholder="field.placeholder || '选择时间'"
              value-format="YYYY-MM-DD HH:mm:ss"
              style="width: 100%"
            />

            <!-- radio -->
            <el-radio-group v-else-if="field.type === 'radio'" v-model="model[field.prop]">
              <el-radio
                v-for="opt in field.options || []"
                :key="String(opt.value)"
                :value="opt.value"
                :disabled="opt.disabled"
              >
                {{ opt.label }}
              </el-radio>
            </el-radio-group>

            <!-- checkbox -->
            <el-checkbox-group
              v-else-if="field.type === 'checkbox'"
              v-model="model[field.prop] as unknown[]"
            >
              <el-checkbox
                v-for="opt in field.options || []"
                :key="String(opt.value)"
                :value="opt.value"
                :disabled="opt.disabled"
              >
                {{ opt.label }}
              </el-checkbox>
            </el-checkbox-group>

            <!-- slot -->
            <slot
              v-else-if="field.type === 'slot'"
              :name="field.slot || `field-${field.prop}`"
              :model="model"
              :field="field"
              :mode="mode"
            />
          </el-form-item>
        </el-col>
      </el-row>
    </el-form>

    <template #footer>
      <el-button :disabled="submitting" @click="close">{{ cancelText }}</el-button>
      <el-button type="primary" :loading="submitting" @click="submit">
        {{ mode === 'create' ? createText : editText }}
      </el-button>
    </template>
  </el-dialog>
</template>

<style scoped lang="less">
.form-dialog {
  :deep(.el-dialog__body) {
    padding-top: @spacing-md;
  }
}
</style>
