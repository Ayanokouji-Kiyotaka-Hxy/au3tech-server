import type { FormInstance, FormItemRule } from 'element-plus';
import type { ShallowRef } from 'vue';

/** select/radio/checkbox 选项 */
export interface FormFieldOption {
  label: string;
  value: string | number | boolean;
  disabled?: boolean;
}

export type FormFieldType =
  | 'input'
  | 'textarea'
  | 'select'
  | 'number'
  | 'switch'
  | 'date'
  | 'datetime'
  | 'radio'
  | 'checkbox'
  | 'slot';

/** 表单字段 */
export interface FormField {
  /** 字段名，与表单 model 的 key 一致 */
  prop: string;
  /** 标签 */
  label: string;
  /** 控件类型，默认 input */
  type?: FormFieldType;
  /** 占位提示 */
  placeholder?: string;
  /** select/radio/checkbox 选项 */
  options?: FormFieldOption[];
  /** 字典类型；type='select' 时存在则优先使用字典 */
  dictType?: string;
  /** 校验规则 */
  rules?: FormItemRule[];
  /** 栅格宽度 1-24，默认 24（整行） */
  span?: number;
  /** 隐藏该字段（不渲染、不校验）；传函数时按弹窗模式判断 */
  hidden?: boolean | ((mode: FormDialogMode) => boolean);
  /** 新增模式的默认值；编辑模式优先用 initialData */
  defaultValue?: unknown;
  /** type='slot' 时的插槽名，默认 `field-${prop}` */
  slot?: string;

  // ? ---- 控件特有 ----
  /** textarea 行数，默认 4 */
  rows?: number;
  /** number 最小值/最大值/步长/精度 */
  min?: number;
  max?: number;
  step?: number;
  precision?: number;
  /** input/textarea/select 可清空，默认 true */
  clearable?: boolean;
  /** input/textarea 最大长度 */
  maxlength?: number;
}

export type FormDialogMode = 'create' | 'edit';

/** 提交上下文 */
export interface FormDialogSubmitContext<T> {
  mode: FormDialogMode;
  /** 编辑时的原始行（深拷贝前）；新增为 undefined */
  original?: T;
}

/** 提交处理函数：返回 Promise，reject 时保持弹窗打开 */
export type FormDialogSubmitHandler<T> = (
  data: T,
  ctx: FormDialogSubmitContext<T>,
) => Promise<unknown>;

export interface FormDialogExpose {
  open: (mode: 'create' | 'edit', row?: Record<string, unknown>) => void;
  close: () => void;
  submit: () => Promise<void>;
  reset: () => void;
  formRef: Readonly<ShallowRef<FormInstance | null>>;
}
