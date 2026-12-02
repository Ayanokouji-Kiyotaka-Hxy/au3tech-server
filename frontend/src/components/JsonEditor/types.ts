/** 格式转换器接口 */
export interface FormatConverter {
  /** 唯一 id：'json' / 'yaml' / 'xml' / 'csv' / 自定义 */
  id: string;
  /** 展示名：'JSON' / 'YAML' ... */
  name: string;
  /** 关联扩展名，不含点：['yaml', 'yml'] */
  extensions: string[];
  /** MIME 类型，用于 Blob */
  mimeType: string;
  /** 是否支持导入 */
  canParse: boolean;
  /** 是否支持导出 */
  canStringify: boolean;
  /** 文本 → JS 值；失败应 throw */
  parse: (text: string) => unknown;
  /** JS 值 → 文本；失败应 throw */
  stringify: (value: unknown, options?: { indent?: number }) => string;
}
