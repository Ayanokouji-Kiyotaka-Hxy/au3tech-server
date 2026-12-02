/** 标签列表项 */
export interface TagListItem {
  /** 唯一标识 */
  key: string | number;
  /** 展示文本 */
  label: string;
  /** 标签类型 */
  type?: 'primary' | 'success' | 'info' | 'warning' | 'danger';
}
