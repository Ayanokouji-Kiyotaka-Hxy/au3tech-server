import type { I18nField, I18nMap } from '@/components/I18nCardList/types';
import type { ImportRowIssue, ImportValidationResult, MappedImportRow } from './import';

export type I18nImportMode = 'overwrite' | 'append';

export interface I18nCsvRow {
  key: string;
  locale: string;
  value: string;
}

export interface I18nCoverage {
  locale: string;
  before: number;
  after: number;
  total: number;
  action: '新增' | '覆盖' | '跳过';
}

const decodeValue = (value: string) =>
  /^'[=+\-@\t\r']/.test(value) ? value.slice(1) : value;

export const i18nExportRows = (map: I18nMap, fields: I18nField[]): I18nCsvRow[] =>
  Object.entries(map).flatMap(([locale, values]) =>
    fields.map((field) => {
      const value = String(values[field.prop] ?? '');
      return {
        key: field.prop,
        locale,
        value: value.startsWith("'") ? `'${value}` : value,
      };
    }),
  );

export const previewI18nImport = (
  rows: MappedImportRow[],
  fields: I18nField[],
  current: I18nMap,
  mode: I18nImportMode,
  allowedLocales: string[],
  decodeEscapes = false,
): {
  validation: ImportValidationResult;
  result: I18nMap;
  coverage: I18nCoverage[];
} => {
  const fieldMap = new Map(fields.map((field) => [field.prop, field]));
  const pairCounts = new Map<string, number>();
  const rowIssues = new Map<number, ImportRowIssue[]>();
  const result: I18nMap = { ...current };
  const localeRows = new Map<string, MappedImportRow[]>();
  const hasLocale = (locale: string) => Object.prototype.hasOwnProperty.call(current, locale);

  for (const row of rows) {
    const key = row.values.key ?? '';
    const locale = row.values.locale ?? '';
    const pair = JSON.stringify([key, locale]);
    pairCounts.set(pair, (pairCounts.get(pair) ?? 0) + 1);
  }

  for (const row of rows) {
    const key = row.values.key ?? '';
    const locale = row.values.locale ?? '';
    const rawValue = row.values.value ?? '';
    const value = decodeEscapes ? decodeValue(rawValue) : rawValue;
    const field = fieldMap.get(key);
    const issues: ImportRowIssue[] = [];
    if (!field) issues.push({ field: 'key', message: '不是当前记录支持的字段' });
    if (!locale || (!allowedLocales.includes(locale) && !hasLocale(locale))) {
      issues.push({ field: 'locale', message: '不是支持的语言代码' });
    }
    if (pairCounts.get(JSON.stringify([key, locale]))! > 1) {
      issues.push({ field: 'key + locale', message: '文件内重复' });
    }
    if (field?.required && !value.trim()) issues.push({ field: 'value', message: '必填字段不能为空' });
    if (field?.maxlength && value.length > field.maxlength) {
      issues.push({ field: 'value', message: `不超过 ${field.maxlength} 个字符` });
    }
    rowIssues.set(row.rowNumber, issues);
    if (issues.length) continue;

    const group = localeRows.get(locale) ?? [];
    group.push(row);
    localeRows.set(locale, group);
    if (mode === 'append' && hasLocale(locale)) continue;
    result[locale] = { ...result[locale], [key]: value };
  }

  for (const [locale, group] of localeRows) {
    if (mode === 'append' && hasLocale(locale)) continue;
    for (const field of fields) {
      if (field.required && !String(result[locale]?.[field.prop] ?? '').trim()) {
        for (const row of group) {
          rowIssues.get(row.rowNumber)!.push({
            field: field.prop,
            message: `语言 ${locale} 缺少必填字段「${field.label}」`,
          });
        }
      }
    }
  }

  const validation: ImportValidationResult = { valid: [], invalid: [] };
  for (const row of rows) {
    const issues = rowIssues.get(row.rowNumber)!;
    if (issues.length) validation.invalid.push({ row, issues });
    else validation.valid.push(row);
  }

  const count = (values: I18nMap[string] | undefined) =>
    fields.filter((field) => String(values?.[field.prop] ?? '').trim() !== '').length;
  const coverage = [...localeRows.keys()].map((locale): I18nCoverage => ({
    locale,
    before: count(current[locale]),
    after: count(result[locale]),
    total: fields.length,
    action: hasLocale(locale) ? (mode === 'append' ? '跳过' : '覆盖') : '新增',
  }));
  return { validation, result, coverage };
};
