import Papa from 'papaparse';
import { readFileAsText } from './file';

export interface CsvRow {
  rowNumber: number;
  values: Record<string, string>;
}

export interface CsvParseResult {
  headers: string[];
  rows: CsvRow[];
}

export interface MappedImportRow extends CsvRow {
  values: Record<string, string>;
}

export interface CsvImportPayload {
  result: CsvParseResult;
  rows: MappedImportRow[];
  missing: string[];
}

export interface ImportRowIssue {
  field: string;
  message: string;
}

export interface InvalidImportRow<T = MappedImportRow> {
  row: T;
  issues: ImportRowIssue[];
}

export interface ImportValidationResult<T = MappedImportRow> {
  valid: T[];
  invalid: InvalidImportRow<T>[];
}

const normalizeHeader = (value: string) => value.replace(/^\uFEFF/, '').trim();

export const parseCsvText = (text: string): CsvParseResult => {
  const parsed = Papa.parse<string[]>(text, {
    skipEmptyLines: 'greedy',
  });

  if (parsed.errors.length > 0) {
    throw new Error(parsed.errors[0]!.message);
  }

  const matrix = parsed.data.filter((row) => row.some((cell) => String(cell ?? '').trim() !== ''));
  if (matrix.length === 0) throw new Error('CSV 文件为空');
  if (matrix.length === 1) throw new Error('CSV 文件缺少数据行');

  const headers = matrix[0]!.map(normalizeHeader);
  const rows = matrix.slice(1).map((cells, index) => {
    const values: Record<string, string> = {};
    headers.forEach((header, columnIndex) => {
      values[header] = String(cells[columnIndex] ?? '').trim();
    });
    return { rowNumber: index + 2, values };
  });

  return { headers, rows };
};

export const parseCsvFile = async (file: File, maxSize = 2 * 1024 * 1024) => {
  if (!file.name.toLowerCase().endsWith('.csv')) throw new Error('仅支持 .csv 文件');
  if (file.size > maxSize) throw new Error('文件不能超过 2MB');

  const text = await readFileAsText(file);
  return parseCsvText(text);
};

export const mapCsvRows = <T extends { key: string; title: string; aliases?: string[] }>(
  result: CsvParseResult,
  fields: T[],
) => {
  const headerMap = new Map<string, string>();
  fields.forEach((field) => {
    const names = [field.key, field.title, ...(field.aliases ?? [])].map(normalizeHeader);
    const matched = result.headers.find((header) => names.includes(header));
    if (matched) headerMap.set(matched, field.key);
  });

  const rows: MappedImportRow[] = result.rows.map((row) => {
    const values: Record<string, string> = {};
    headerMap.forEach((key, header) => {
      values[key] = row.values[header] ?? '';
    });
    return { rowNumber: row.rowNumber, values };
  });

  const mappedKeys = new Set(headerMap.values());
  const missing = fields.filter((field) => !mappedKeys.has(field.key)).map((field) => field.title);

  return { rows, missing, headerMap };
};
