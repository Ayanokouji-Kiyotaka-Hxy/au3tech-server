import Papa from 'papaparse';
import { exportCsv, type ExportColumn } from './export';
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

export interface ImportRowError {
  rowNumber: number;
  issues: ImportRowIssue[];
}

const normalizeHeader = (value: string) => value.replace(/^\uFEFF/, '').trim();

export const parseCsvText = (text: string): CsvParseResult => {
  const input = text.replace(/^\uFEFF/, '');
  const detected = Papa.parse<string[]>(input, { skipEmptyLines: 'greedy', preview: 1 });
  const delimiterError = detected.errors.find((issue) => issue.code === 'UndetectableDelimiter');
  if (delimiterError) throw new Error(delimiterError.message);
  const matrix: { rowNumber: number; cells: string[] }[] = [];
  let line = 1;
  let cursor = 0;
  let parseError = '';
  Papa.parse<string[]>(input, {
    delimiter: detected.meta.delimiter,
    step: (parsed) => {
      if (parsed.errors.length > 0 && !parseError) parseError = parsed.errors[0]!.message;
      if (parsed.data.some((cell) => String(cell ?? '').trim() !== '')) {
        matrix.push({ rowNumber: line, cells: parsed.data });
      }
      const consumed = input.slice(cursor, parsed.meta.cursor);
      line += (consumed.match(/\r\n|\r|\n/g) ?? []).length;
      cursor = parsed.meta.cursor;
    },
  });

  if (parseError) throw new Error(parseError);
  if (matrix.length === 0) throw new Error('CSV 文件为空');
  if (matrix.length === 1) throw new Error('CSV 文件缺少数据行');

  const headers = matrix[0]!.cells.map(normalizeHeader);
  if (new Set(headers).size !== headers.length) throw new Error('CSV 表头包含重复列');
  const rows = matrix.slice(1).map(({ cells, rowNumber }) => {
    const values: Record<string, string> = {};
    headers.forEach((header, columnIndex) => {
      values[header] = String(cells[columnIndex] ?? '').trim();
    });
    return { rowNumber, values };
  });

  return { headers, rows };
};

export const exportImportErrors = (
  filename: string,
  source: CsvParseResult,
  errors: ImportRowError[],
) => {
  const usedHeaders = new Set(source.headers);
  const uniqueTitle = (title: string) => {
    let result = title;
    while (usedHeaders.has(result)) result += '_';
    usedHeaders.add(result);
    return result;
  };
  const originalRows = new Map(source.rows.map((row) => [row.rowNumber, row]));
  const columns: ExportColumn<ImportRowError>[] = [
    { title: uniqueTitle('原行号'), value: (item) => item.rowNumber },
    {
      title: uniqueTitle('错误字段'),
      value: (item) => item.issues.map((issue) => issue.field).join('；'),
    },
    {
      title: uniqueTitle('错误原因'),
      value: (item) => item.issues.map((issue) => `${issue.field}：${issue.message}`).join('；'),
    },
  ];
  columns.push(
    ...source.headers.map((header): ExportColumn<ImportRowError> => ({
      title: header,
      value: (item) => {
        const row = originalRows.get(item.rowNumber);
        if (!row) throw new Error(`找不到原始数据第 ${item.rowNumber} 行`);
        return row.values[header];
      },
    })),
  );
  exportCsv(filename, errors, columns);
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
