/** 筛选条件 chip 项 */
export interface FilterChipItem {
  /** 字段名 */
  prop: string;
  /** 条件名称，如“关键词” */
  label: string;
  /** 展示文本，如“手机” */
  text: string;
}
