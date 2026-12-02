import type { FormatConverter } from '../types';
import { csvConverter } from './csv';
import { jsonConverter } from './json';
import { xmlConverter } from './xml';
import { yamlConverter } from './yaml';

const registry = new Map<string, FormatConverter>();

/** 注册/覆盖转换器 */
export const registerConverter = (c: FormatConverter): void => {
  registry.set(c.id, c);
};

/** 按 id 获取 */
export const getConverter = (id: string): FormatConverter | undefined => {
  return registry.get(id);
};

/** 全部已注册 */
export const getAllConverters = (): FormatConverter[] => {
  return [...registry.values()];
};

/** 按扩展名查找 */
export const findConverterByExtension = (input: string): FormatConverter | undefined => {
  const ext = input.toLowerCase().replace(/^.*\./, '').replace(/^\./, '');
  return getAllConverters().find((c) => c.extensions.includes(ext));
};

// 默认注册内置
registerConverter(jsonConverter);
registerConverter(yamlConverter);
registerConverter(xmlConverter);
registerConverter(csvConverter);
