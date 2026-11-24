/** 语言卡片内的单个字段定义 */
export interface I18nField {
  /** 字段名，对应 i18n value 的 key */
  prop: string;
  /** 字段标签 */
  label: string;
  /** 控件类型，默认 input */
  type?: 'input' | 'textarea';
  /** textarea 行数，默认 3 */
  rows?: number;
  /** 是否必填 */
  required?: boolean;
  /** 最大字符数，设置后显示字数统计 */
  maxlength?: number;
  /** 占位提示 */
  placeholder?: string;
}

/** 单个语言的值对象 */
export type I18nValue = Record<string, unknown>;

/**
 * 国际化 map：locale → 值对象
 * 例：{ zh: { content: '切割', description: '...' }, en: { ... } }
 */
export type I18nMap = Record<string, I18nValue>;
