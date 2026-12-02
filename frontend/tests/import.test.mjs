import assert from 'node:assert/strict';
import { after, before, test } from 'node:test';
import Papa from 'papaparse';
import { createServer } from 'vite';

let server;
let parseCsvText;
let exportImportErrors;
let mapCsvRows;
let buildCsv;
let i18nExportRows;
let previewI18nImport;

before(async () => {
  server = await createServer({
    configFile: false,
    server: { middlewareMode: true },
    appType: 'custom',
    optimizeDeps: { noDiscovery: true, include: [] },
  });
  ({ parseCsvText, exportImportErrors, mapCsvRows } = await server.ssrLoadModule('/src/utils/import.ts'));
  ({ buildCsv } = await server.ssrLoadModule('/src/utils/export.ts'));
  ({ i18nExportRows, previewI18nImport } = await server.ssrLoadModule('/src/utils/i18nCsv.ts'));
});

after(async () => {
  await server?.close();
});

test('preserves physical line numbers across empty and multiline CSV rows', () => {
  const parsed = parseCsvText(
    '\uFEFF\r\n名称,素材文件URL\r\n\r\nFirst,https://example.com/a\r\n"Multi\r\nline",https://example.com/b\r\nLast,https://example.com/c',
  );
  assert.deepEqual(parsed.rows.map((row) => row.rowNumber), [4, 5, 7]);
  assert.equal(parsed.rows[1].values['名称'], 'Multi\r\nline');
});

test('exports every error with original data, safe cells, and non-conflicting headers', async () => {
  const source = parseCsvText('名称,素材文件URL,原行号\n=Formula,invalid,original\nOther,bad,second');
  const errors = [
    { rowNumber: 2, issues: [{ field: '素材文件URL', message: '地址无效' }] },
    {
      rowNumber: 3,
      issues: [
        { field: '名称', message: '重复' },
        { field: '素材文件URL', message: '地址无效' },
      ],
    },
  ];
  const originalDocument = globalThis.document;
  const originalCreate = URL.createObjectURL;
  const originalRevoke = URL.revokeObjectURL;
  let blob;
  let filename;
  try {
    URL.createObjectURL = (value) => {
      blob = value;
      return 'blob:test';
    };
    URL.revokeObjectURL = () => {};
    globalThis.document = {
      body: { appendChild() {}, removeChild() {} },
      createElement: () => ({
        style: {},
        click() {
          filename = this.download;
        },
      }),
    };
    exportImportErrors('错误清单', source, errors);
    const text = await blob.text();
    assert.equal(filename, '错误清单.csv');
    assert.deepEqual([...new Uint8Array(await blob.arrayBuffer()).slice(0, 3)], [0xef, 0xbb, 0xbf]);
    const csv = Papa.parse(text.replace(/^\uFEFF/, ''), { header: true });
    assert.equal(csv.data.length, 2);
    assert.equal(csv.data[0]['原行号_'], '2');
    assert.equal(csv.data[0]['原行号'], 'original');
    assert.equal(csv.data[0]['名称'], "'=Formula");
    assert.equal(csv.data[1]['错误字段'], '名称；素材文件URL');
    assert.equal(csv.data[1]['错误原因'], '名称：重复；素材文件URL：地址无效');
    assert.equal(parseCsvText(text).rows.length, 2);
    assert.throws(() => exportImportErrors('错误清单', source, [{ rowNumber: 99, issues: [] }]));
  } finally {
    globalThis.document = originalDocument;
    URL.createObjectURL = originalCreate;
    URL.revokeObjectURL = originalRevoke;
  }
});

test('rejects duplicate CSV headers instead of losing original column data', () => {
  assert.throws(() => parseCsvText('名称,名称\nfirst,second'), /重复列/);
});

test('previews append and overwrite per language without mutating existing translations', () => {
  const fields = [
    { prop: 'content', label: '内容', required: true, maxlength: 100 },
    { prop: 'description', label: '描述', maxlength: 500 },
  ];
  const current = { en: { content: 'Old', description: 'Existing' }, fr: { content: 'Bonjour' } };
  const rows = [
    { rowNumber: 2, values: { key: 'content', locale: 'en', value: 'New' } },
    { rowNumber: 3, values: { key: 'content', locale: 'ja', value: '日本語' } },
  ];
  const append = previewI18nImport(rows, fields, current, 'append', ['en', 'fr', 'ja']);
  assert.equal(append.validation.invalid.length, 0);
  assert.equal(append.result.en.content, 'Old');
  assert.equal(append.result.ja.content, '日本語');
  assert.deepEqual(append.coverage.map(({ locale, before, after, action }) => ({ locale, before, after, action })), [
    { locale: 'en', before: 2, after: 2, action: '跳过' },
    { locale: 'ja', before: 0, after: 1, action: '新增' },
  ]);
  const overwrite = previewI18nImport(rows, fields, current, 'overwrite', ['en', 'fr', 'ja']);
  assert.equal(overwrite.result.en.content, 'New');
  assert.equal(overwrite.result.en.description, 'Existing');
  assert.equal(overwrite.result.fr.content, 'Bonjour');
  assert.equal(current.en.content, 'Old');
});

test('rejects duplicate pairs, invalid fields or locales, and incomplete new languages', () => {
  const fields = [
    { prop: 'content', label: '内容', required: true, maxlength: 3 },
    { prop: 'description', label: '描述' },
  ];
  const rows = [
    { rowNumber: 2, values: { key: 'description', locale: 'ja', value: 'note' } },
    { rowNumber: 3, values: { key: 'content', locale: 'xx', value: 'long' } },
    { rowNumber: 4, values: { key: 'unknown', locale: 'en', value: 'x' } },
    { rowNumber: 5, values: { key: 'content', locale: 'en', value: 'one' } },
    { rowNumber: 6, values: { key: 'content', locale: 'en', value: 'two' } },
  ];
  const preview = previewI18nImport(rows, fields, {}, 'overwrite', ['en', 'ja']);
  assert.equal(preview.validation.invalid.length, 5);
  assert.match(preview.validation.invalid[0].issues[0].message, /缺少必填字段/);
  assert.ok(preview.validation.invalid[1].issues.some((issue) => issue.field === 'locale'));
  assert.ok(preview.validation.invalid[1].issues.some((issue) => issue.field === 'value'));
  assert.ok(preview.validation.invalid[2].issues.some((issue) => issue.field === 'key'));
  assert.ok(preview.validation.invalid.slice(3).every((item) => item.issues.some((issue) => issue.field === 'key + locale')));
});

test('round-trips formula-like and apostrophe-prefixed translations safely through CSV', () => {
  const fields = [{ prop: 'name', label: '名称', required: true }];
  const current = {
    en: { name: '=Formula' },
    ja: { name: "'=Literal" },
    fr: { name: "''quoted" },
  };
  const columns = ['key', 'locale', 'value'].map((key) => ({ title: key, key }));
  const csv = buildCsv(i18nExportRows(current, fields), columns);
  assert.match(csv, /'=Formula/);
  const csvFields = columns.map(({ key }) => ({ key, title: key }));
  const mapped = mapCsvRows(parseCsvText(csv), csvFields);
  const raw = previewI18nImport(mapped.rows, fields, {}, 'overwrite', ['en', 'ja', 'fr']);
  assert.equal(raw.result.en.name, "'=Formula");
  const preview = previewI18nImport(mapped.rows, fields, {}, 'overwrite', ['en', 'ja', 'fr'], true);
  assert.equal(preview.validation.invalid.length, 0);
  assert.deepEqual(preview.result, current);
});
