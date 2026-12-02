import Papa from 'papaparse';
import type { FormatConverter } from '../types';

export const csvConverter: FormatConverter = {
  id: 'csv',
  name: 'CSV',
  extensions: ['csv'],
  mimeType: 'text/csv',
  canParse: true,
  canStringify: true,
  parse(text) {
    const result = Papa.parse<Record<string, string>>(text, {
      header: true,
      skipEmptyLines: true,
      dynamicTyping: false,
    });
    if (result.errors.length > 0) throw new Error(result.errors[0]?.message);
    return result.data;
  },
  stringify(value) {
    if (!Array.isArray(value)) throw new Error('CSV 导出要求 JSON 为对象数据');
    return Papa.unparse(value as Record<string, unknown>[]);
  },
};
