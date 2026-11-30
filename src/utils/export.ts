import Papa from 'papaparse';
import { downloadText } from './file';

export interface ExportColumn<T> {
  title: string;
  key?: keyof T | string;
  value?: (row: T) => unknown;
}

export interface ExportFieldOption {
  value: string;
  label: string;
}

export interface ExportConfig {
  scope: string;
  fields: string[];
}

const FORMULA_PREFIX = /^[=+\-@\t\r]/;

const toCell = (value: unknown) => {
  if (value === null || value === undefined) return '';
  if (typeof value === 'string' && FORMULA_PREFIX.test(value)) return `'${value}`;
  return value;
};

export const buildCsv = <T,>(rows: T[], columns: ExportColumn<T>[]) => {
  const data = rows.map((row) => {
    const record: Record<string, unknown> = {};
    columns.forEach((column) => {
      const raw = column.value
        ? column.value(row)
        : (row as Record<string, unknown>)[String(column.key)];
      record[column.title] = toCell(raw);
    });
    return record;
  });

  return Papa.unparse(data, {
    header: true,
    columns: columns.map((column) => column.title),
  });
};

export const exportCsv = <T,>(
  filename: string,
  rows: T[],
  columns: ExportColumn<T>[],
) => {
  const name = filename.endsWith('.csv') ? filename : `${filename}.csv`;
  downloadText(name, `\uFEFF${buildCsv(rows, columns)}`, 'text/csv');
};
