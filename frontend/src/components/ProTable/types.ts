import type { PageResult } from '@/types';

/** 列定义 */
export interface ProTableColumn<T = Record<string, unknown>> {
  /** 列唯一标识（列设置持久化使用），缺省时取 prop / type / label */
  key?: string;
  /** 字段名(slot,formatter 可省略) */
  prop?: string;
  /** 列标题 */
  label?: string;
  /** 特殊列类型 */
  type?: 'index' | 'selection' | 'expand';
  /** 列宽 */
  width?: number | string;
  /** 最小列宽 */
  minWidth?: number | string;
  /** 固定列 */
  fixed?: boolean | 'left' | 'right';
  /** 对齐 */
  align?: 'left' | 'center' | 'right';
  /** 排序：true 本地排序，'custom' 服务端排序*/
  sortable?: boolean | 'custom';
  /** 自定义渲染插槽名; 模板中用 <template #col-{slot}> 渲染 */
  slot?: string;
  /** 纯文本格式化; 与slot互斥，slot优先级更高 */
  formatter?: (row: T) => string | number;
  /** 溢出省略 */
  showOverflowTooltip?: boolean;
  /** 是否显示，默认true */
  visible?: boolean;
}

/** 搜索下拉选项 */
export interface SearchOption {
  label?: string;
  value?: string | number;
  children?: SearchOption[];
}

/** 搜索表单字段 */
export interface SearchField {
  /** 字段名 */
  prop: string;
  /** 标签 */
  label: string;
  /** 控件类型，默认input */
  type?: 'input' | 'select' | 'cascader' | 'number' | 'date' | 'daterange';
  /** 占位提示 */
  placeholder?: string;
  /** select / cascader 选项 */
  options?: SearchOption[];
  /** 字典类型；存在时优先于 options */
  dictType?: string;
  /** select 是否多选（值将变为数组） */
  multiple?: boolean;
  /** 默认值 */
  defaultValue?: unknown;
  /** 控件宽度 */
  width?: number | string;
  /** 是否可清空，默认true */
  clearable?: boolean;
}

/** 请求函数签名：入参为合并后的搜索参数+分页 */
export type ProTableRequest<T, Q> = (
  params: Q & { page: number; size: number },
) => Promise<PageResult<T>>;
