/** 可视化 JSON 树的纯函数：类型判断、路径、不可变更新与展平。 */

export type JsonKind = 'object' | 'array' | 'string' | 'number' | 'boolean' | 'null';

export type JsonSegment = string | number;

export interface JsonTreeRow {
  /** 由路径生成的稳定标识，用于保持展开状态 */
  id: string;
  segments: JsonSegment[];
  /** 展示用键名，数组元素为下标字符串 */
  key: string;
  depth: number;
  kind: JsonKind;
  value: unknown;
  /** 容器子项数量 */
  size: number;
  isIndex: boolean;
  /** 搜索命中的行 */
  matched: boolean;
}

export interface FlattenOptions {
  /** 搜索关键字；非空时忽略展开状态，仅返回命中行及其祖先 */
  query?: string;
  /** 单次渲染的最大行数 */
  limit?: number;
}

export interface FlattenResult {
  rows: JsonTreeRow[];
  matched: number;
  truncated: boolean;
}

/** 首次遍历的最大节点数，防止病态数据阻塞界面 */
const SCAN_LIMIT = 20000;

export const KIND_LABEL: Record<JsonKind, string> = {
  object: '对象',
  array: '数组',
  string: '文本',
  number: '数字',
  boolean: '布尔',
  null: 'null',
};

export const TYPE_OPTIONS: ReadonlyArray<{ value: JsonKind; label: string }> = [
  { value: 'string', label: KIND_LABEL.string },
  { value: 'number', label: KIND_LABEL.number },
  { value: 'boolean', label: KIND_LABEL.boolean },
  { value: 'object', label: KIND_LABEL.object },
  { value: 'array', label: KIND_LABEL.array },
  { value: 'null', label: KIND_LABEL.null },
];

export const kindOf = (value: unknown): JsonKind => {
  if (value === null || value === undefined) return 'null';
  if (Array.isArray(value)) return 'array';
  const type = typeof value;
  if (type === 'object') return 'object';
  if (type === 'number' || type === 'boolean') return type;
  // 字符串及异常类型（函数、Symbol）统一按文本处理
  return 'string';
};

export const isContainer = (kind: JsonKind): boolean => kind === 'object' || kind === 'array';

export const sizeOf = (value: unknown): number => {
  if (Array.isArray(value)) return value.length;
  if (value && typeof value === 'object') return Object.keys(value).length;
  return 0;
};

const segmentId = (segment: JsonSegment): string =>
  typeof segment === 'number' ? `#${segment}` : `k${encodeURIComponent(segment)}`;

export const pathId = (segments: JsonSegment[]): string => {
  let id = '';
  for (const segment of segments) id += `/${segmentId(segment)}`;
  return id;
};

/** 展示用 JSONPath，例如 `$.list[0].name` */
export const formatPath = (segments: JsonSegment[]): string => {
  let path = '$';
  for (const segment of segments) {
    if (typeof segment === 'number') path += `[${segment}]`;
    else if (/^[A-Za-z_$][\w$]*$/.test(segment)) path += `.${segment}`;
    else path += `[${JSON.stringify(segment)}]`;
  }
  return path;
};

export const getAtPath = (root: unknown, segments: JsonSegment[]): unknown => {
  let node = root;
  for (const segment of segments) {
    if (node === null || typeof node !== 'object') return undefined;
    node = (node as Record<JsonSegment, unknown>)[segment];
  }
  return node;
};

/** 沿路径克隆，返回新的根值；未经过的分支保持原引用 */
export const setAtPath = (root: unknown, segments: JsonSegment[], value: unknown): unknown => {
  if (!segments.length) return value;
  const [head, ...rest] = segments;

  if (Array.isArray(root)) {
    const next = root.slice();
    const index = head as number;
    next[index] = rest.length ? setAtPath(next[index], rest, value) : value;
    return next;
  }

  if (root && typeof root === 'object') {
    const source = root as Record<string, unknown>;
    const key = String(head);
    const next = { ...source };
    next[key] = rest.length ? setAtPath(source[key], rest, value) : value;
    return next;
  }

  return root;
};

export const removeAtPath = (root: unknown, segments: JsonSegment[]): unknown => {
  if (!segments.length) return null;
  const [head, ...rest] = segments;

  if (Array.isArray(root)) {
    const next = root.slice();
    const index = head as number;
    if (rest.length) next[index] = removeAtPath(next[index], rest);
    else next.splice(index, 1);
    return next;
  }

  if (root && typeof root === 'object') {
    const source = root as Record<string, unknown>;
    const key = String(head);
    const next = { ...source };
    if (rest.length) next[key] = removeAtPath(source[key], rest);
    else delete next[key];
    return next;
  }

  return root;
};

/** 重命名对象的键，保持原有顺序 */
export const renameKeyAtPath = (
  root: unknown,
  segments: JsonSegment[],
  nextKey: string,
): unknown => {
  if (!segments.length) return root;
  const parentSegments = segments.slice(0, -1);
  const oldKey = String(segments[segments.length - 1]);
  const parent = getAtPath(root, parentSegments);
  if (!parent || typeof parent !== 'object' || Array.isArray(parent)) return root;

  const rebuilt: Record<string, unknown> = {};
  for (const [key, value] of Object.entries(parent as Record<string, unknown>)) {
    rebuilt[key === oldKey ? nextKey : key] = value;
  }
  return setAtPath(root, parentSegments, rebuilt);
};

export const convertValue = (value: unknown, kind: JsonKind): unknown => {
  const current = kindOf(value);
  if (current === kind) return value;

  switch (kind) {
    case 'string':
      if (current === 'null') return '';
      if (isContainer(current)) {
        try {
          return JSON.stringify(value);
        } catch {
          return '';
        }
      }
      return String(value);
    case 'number': {
      const parsed = Number(value);
      return Number.isFinite(parsed) ? parsed : 0;
    }
    case 'boolean':
      return Boolean(value);
    case 'object':
      return {};
    case 'array':
      return [];
    default:
      return null;
  }
};

/** 生成对象内不重复的键名：新字段、新字段2 … */
export const makeUniqueKey = (target: Record<string, unknown>, base = '新字段'): string => {
  if (!(base in target)) return base;
  for (let i = 2; i < 100000; i += 1) {
    const key = `${base}${i}`;
    if (!(key in target)) return key;
  }
  return `${base}${Date.now()}`;
};

interface Frame {
  value: unknown;
  segments: JsonSegment[];
  key: string;
  depth: number;
  isIndex: boolean;
}

const pushChildren = (
  stack: Frame[],
  value: unknown,
  segments: JsonSegment[],
  depth: number,
): void => {
  if (Array.isArray(value)) {
    for (let i = value.length - 1; i >= 0; i -= 1) {
      stack.push({
        value: value[i],
        segments: [...segments, i],
        key: String(i),
        depth,
        isIndex: true,
      });
    }
    return;
  }
  if (value && typeof value === 'object') {
    const source = value as Record<string, unknown>;
    const keys = Object.keys(source);
    for (let i = keys.length - 1; i >= 0; i -= 1) {
      const key = keys[i] as string;
      stack.push({ value: source[key], segments: [...segments, key], key, depth, isIndex: false });
    }
  }
};

const toRow = (frame: Frame): JsonTreeRow => ({
  id: pathId(frame.segments),
  segments: frame.segments,
  key: frame.key,
  depth: frame.depth,
  kind: kindOf(frame.value),
  value: frame.value,
  size: sizeOf(frame.value),
  isIndex: frame.isIndex,
  matched: false,
});

const rootRow = (root: unknown): JsonTreeRow => ({
  id: '',
  segments: [],
  key: '$',
  depth: 0,
  kind: kindOf(root),
  value: root,
  size: sizeOf(root),
  isIndex: false,
  matched: false,
});

/** 仅展开的分支参与遍历 */
const visibleRows = (
  root: unknown,
  expanded: ReadonlySet<string>,
  limit: number,
): FlattenResult => {
  const rows: JsonTreeRow[] = [rootRow(root)];
  const stack: Frame[] = [];
  if (isContainer(kindOf(root)) && expanded.has('')) pushChildren(stack, root, [], 1);

  while (stack.length) {
    if (rows.length >= limit) return { rows, matched: 0, truncated: true };

    const row = toRow(stack.pop() as Frame);
    rows.push(row);
    if (isContainer(row.kind) && expanded.has(row.id)) {
      pushChildren(stack, row.value, row.segments, row.depth + 1);
    }
  }

  return { rows, matched: 0, truncated: false };
};

const isMatch = (row: JsonTreeRow, query: string): boolean => {
  if (row.depth > 0 && row.key.toLowerCase().includes(query)) return true;
  if (isContainer(row.kind)) return false;

  const text = typeof row.value === 'string' ? row.value : String(row.value);
  return text.length <= 4000 && text.toLowerCase().includes(query);
};

/** 搜索时遍历全部节点，保留命中项及其祖先路径 */
const searchRows = (root: unknown, query: string, limit: number): FlattenResult => {
  const all: JsonTreeRow[] = [];
  const stack: Frame[] = [{ value: root, segments: [], key: '$', depth: 0, isIndex: false }];

  while (stack.length && all.length < SCAN_LIMIT) {
    const row = toRow(stack.pop() as Frame);
    all.push(row);
    if (isContainer(row.kind)) pushChildren(stack, row.value, row.segments, row.depth + 1);
  }

  const keep = new Set<string>();
  let matched = 0;

  for (const row of all) {
    if (!isMatch(row, query)) continue;
    matched += 1;
    row.matched = true;
    keep.add(row.id);
    for (let i = 0; i < row.segments.length; i += 1) {
      keep.add(pathId(row.segments.slice(0, i)));
    }
  }

  const rows: JsonTreeRow[] = [];
  for (const row of all) {
    if (!keep.has(row.id)) continue;
    rows.push(row);
    if (rows.length >= limit) break;
  }

  const shown = rows.reduce((total, row) => total + (row.matched ? 1 : 0), 0);
  return { rows, matched, truncated: matched > shown || all.length >= SCAN_LIMIT };
};

/**
 * 展平为可渲染的行列表：
 * - 普通状态只遍历已展开的分支
 * - 搜索状态忽略展开状态，仅保留命中项和祖先
 */
export const flattenTree = (
  root: unknown,
  expanded: ReadonlySet<string>,
  options: FlattenOptions = {},
): FlattenResult => {
  const query = (options.query ?? '').trim().toLowerCase();
  const limit = options.limit ?? 800;
  return query ? searchRows(root, query, limit) : visibleRows(root, expanded, limit);
};

/** 收集所有容器路径，用于一键展开 */
export const collectContainerIds = (root: unknown, limit = SCAN_LIMIT): Set<string> => {
  const ids = new Set<string>();
  const stack: Frame[] = [{ value: root, segments: [], key: '$', depth: 0, isIndex: false }];
  let scanned = 0;

  while (stack.length && scanned < limit) {
    const frame = stack.pop() as Frame;
    scanned += 1;
    if (!isContainer(kindOf(frame.value))) continue;
    ids.add(pathId(frame.segments));
    pushChildren(stack, frame.value, frame.segments, frame.depth + 1);
  }

  return ids;
};
