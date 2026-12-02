<script setup lang="ts">
import { computed, nextTick, ref, shallowRef, toRaw, useTemplateRef, watch } from 'vue';
import { ElMessage, ElMessageBox } from 'element-plus';
import {
  CaretRight,
  Close,
  Delete,
  Expand,
  Fold,
  Plus,
  RefreshLeft,
  RefreshRight,
  Search,
} from '@element-plus/icons-vue';
import {
  KIND_LABEL,
  TYPE_OPTIONS,
  collectContainerIds,
  convertValue,
  flattenTree,
  formatPath,
  getAtPath,
  isContainer,
  makeUniqueKey,
  pathId,
  removeAtPath,
  renameKeyAtPath,
  setAtPath,
  type JsonKind,
  type JsonTreeRow,
} from './json-tree';

interface Props {
  modelValue: unknown;
  readonly?: boolean;
}

const props = withDefaults(defineProps<Props>(), { readonly: false });

const emit = defineEmits<{ 'update:modelValue': [value: unknown] }>();

const ROOT_ID = '';
/** 单次最多渲染的行数，避免超大 JSON 卡顿 */
const MAX_ROWS = 800;
const HISTORY_LIMIT = 50;

const treeRef = useTemplateRef<HTMLElement>('treeRef');
const expanded = shallowRef(new Set<string>([ROOT_ID]));
const query = ref('');
const editingKeyId = ref<string | null>(null);
const renameDraft = ref('');
const undoStack = shallowRef<unknown[]>([]);
const redoStack = shallowRef<unknown[]>([]);

const canUndo = computed(() => undoStack.value.length > 0);
const canRedo = computed(() => redoStack.value.length > 0);

/** 渲染始终基于原始对象，避免父级响应式代理带来的深度依赖开销 */
const root = computed(() => toRaw(props.modelValue));

const result = computed(() =>
  flattenTree(root.value, expanded.value, { query: query.value, limit: MAX_ROWS }),
);
const rows = computed(() => result.value.rows);
const hint = computed(() =>
  query.value.trim() ? `匹配 ${result.value.matched} 项` : `${rows.value.length} 行`,
);

// 自身 emit 的值会由父组件回传，据此区分外部重置
let lastEmit: unknown;

const emitRoot = (value: unknown) => {
  lastEmit = value;
  emit('update:modelValue', value);
};

watch(
  () => props.modelValue,
  (value) => {
    // 父组件可能以响应式代理回传，用原始对象比较避免误判为外部重置
    if (toRaw(value) === lastEmit) {
      lastEmit = undefined;
      return;
    }
    undoStack.value = [];
    redoStack.value = [];
    editingKeyId.value = null;
  },
);

// ! ----- 编辑 -----

const commit = (next: unknown) => {
  undoStack.value = [...undoStack.value.slice(-(HISTORY_LIMIT - 1)), root.value];
  redoStack.value = [];
  emitRoot(next);
};

const updateAt = (row: JsonTreeRow, value: unknown) => {
  commit(setAtPath(root.value, row.segments, value));
};

const undo = () => {
  if (!canUndo.value) return;
  const previous = undoStack.value[undoStack.value.length - 1];
  redoStack.value = [...redoStack.value, root.value];
  undoStack.value = undoStack.value.slice(0, -1);
  emitRoot(previous);
};

const redo = () => {
  if (!canRedo.value) return;
  const next = redoStack.value[redoStack.value.length - 1];
  undoStack.value = [...undoStack.value, root.value];
  redoStack.value = redoStack.value.slice(0, -1);
  emitRoot(next);
};

const toggle = (id: string) => {
  const next = new Set(expanded.value);
  if (next.has(id)) next.delete(id);
  else next.add(id);
  expanded.value = next;
};

const expand = (id: string) => {
  if (expanded.value.has(id)) return;
  expanded.value = new Set(expanded.value).add(id);
};

const expandAll = () => {
  const ids = collectContainerIds(root.value);
  ids.add(ROOT_ID);
  expanded.value = ids;
};

const collapseAll = () => {
  expanded.value = new Set([ROOT_ID]);
};

// ! ----- 值编辑 -----

const commitString = (row: JsonTreeRow, event: Event) => {
  const value = (event.target as HTMLInputElement | HTMLTextAreaElement).value;
  if (value !== row.value) updateAt(row, value);
};

const commitNumber = (row: JsonTreeRow, event: Event) => {
  const input = event.target as HTMLInputElement;
  const raw = input.value.trim();
  const parsed = Number(raw);
  if (!raw || !Number.isFinite(parsed)) {
    ElMessage.warning('请输入有效数字');
    input.value = String(row.value);
    return;
  }
  if (parsed !== row.value) updateAt(row, parsed);
};

const commitBoolean = (row: JsonTreeRow, event: Event) => {
  updateAt(row, (event.target as HTMLInputElement).checked);
};

const revertInput = (event: Event, value: unknown) => {
  const input = event.target as HTMLInputElement | HTMLTextAreaElement;
  input.value = value === null || value === undefined ? '' : String(value);
  input.blur();
};

const hasNewline = (value: unknown): boolean => typeof value === 'string' && value.includes('\n');
const textareaRows = (value: unknown): number => Math.min(6, String(value).split('\n').length);

// ! ----- 类型转换 -----

/** 同一时刻只允许一个转换确认框，避免消息框实例互相干扰 */
let confirming = false;

const onKindChange = async (row: JsonTreeRow, event: Event) => {
  const select = event.target as HTMLSelectElement;
  const nextKind = select.value as JsonKind;
  if (nextKind === row.kind) return;

  if (confirming) {
    select.value = row.kind;
    return;
  }

  if (isContainer(row.kind) && row.size > 0 && !isContainer(nextKind)) {
    confirming = true;
    let confirmed = false;
    try {
      confirmed = await confirmDiscard(row, nextKind);
    } finally {
      confirming = false;
    }
    if (!confirmed) {
      select.value = row.kind;
      return;
    }
  }

  updateAt(row, convertValue(row.value, nextKind));
};

const confirmDiscard = async (row: JsonTreeRow, nextKind: JsonKind): Promise<boolean> => {
  try {
    await ElMessageBox.confirm(
      `转换为「${KIND_LABEL[nextKind]}」会丢弃「${row.depth === 0 ? '根节点' : row.key}」下的 ${row.size} 项内容。`,
      '转换类型',
      { type: 'warning', confirmButtonText: '转换', cancelButtonText: '取消' },
    );
    return true;
  } catch {
    return false;
  }
};

// ! ----- 键名重命名 -----

const focusRenameInput = async () => {
  await nextTick();
  const input = treeRef.value?.querySelector<HTMLInputElement>('[data-rename-input]');
  input?.focus();
  input?.select();
};

const startRename = (row: JsonTreeRow) => {
  if (props.readonly || row.isIndex || row.depth === 0) return;
  editingKeyId.value = row.id;
  renameDraft.value = row.key;
  void focusRenameInput();
};

const cancelRename = () => {
  editingKeyId.value = null;
};

const commitRename = (row: JsonTreeRow) => {
  if (editingKeyId.value !== row.id) return;
  editingKeyId.value = null;

  const nextKey = renameDraft.value.trim();
  if (!nextKey || nextKey === row.key) return;

  const parent = getAtPath(root.value, row.segments.slice(0, -1));
  if (
    parent &&
    typeof parent === 'object' &&
    Object.prototype.hasOwnProperty.call(parent, nextKey)
  ) {
    ElMessage.warning(`键名「${nextKey}」已存在`);
    return;
  }

  commit(renameKeyAtPath(root.value, row.segments, nextKey));
};

// ! ----- 增删 -----

const focusValueInput = async (id: string) => {
  await nextTick();
  const row = treeRef.value?.querySelector<HTMLElement>(`[data-row="${id}"]`);
  const input =
    row?.querySelector<HTMLElement>('.vje__value input, .vje__value textarea') ??
    row?.querySelector<HTMLElement>('input, textarea');
  input?.focus();
};

const addChild = async (row: JsonTreeRow) => {
  if (props.readonly) return;
  expand(row.id);

  if (row.kind === 'array') {
    const next = [...(row.value as unknown[]), ''];
    const id = pathId([...row.segments, next.length - 1]);
    commit(setAtPath(root.value, row.segments, next));
    await focusValueInput(id);
    return;
  }

  if (row.kind !== 'object') return;
  const key = makeUniqueKey(row.value as Record<string, unknown>);
  const id = pathId([...row.segments, key]);
  commit(setAtPath(root.value, [...row.segments, key], ''));
  editingKeyId.value = id;
  renameDraft.value = key;
  void focusRenameInput();
};

const removeRow = (row: JsonTreeRow) => {
  if (props.readonly || row.depth === 0) return;
  commit(removeAtPath(root.value, row.segments));
};

// ! ----- 快捷键 -----

const onKeydown = (event: KeyboardEvent) => {
  if (props.readonly || !(event.ctrlKey || event.metaKey)) return;
  const target = event.target as HTMLElement | null;
  if (target?.closest('input, textarea, select')) return;

  const key = event.key.toLowerCase();
  if (key === 'z' && !event.shiftKey) {
    event.preventDefault();
    undo();
  } else if (key === 'y' || (key === 'z' && event.shiftKey)) {
    event.preventDefault();
    redo();
  }
};
</script>

<template>
  <div ref="treeRef" class="vje" tabindex="-1" @keydown="onKeydown">
    <div class="vje__toolbar">
      <label class="vje__search">
        <el-icon><Search /></el-icon>
        <input
          v-model="query"
          type="text"
          placeholder="搜索键名或值"
          aria-label="搜索键名或值"
          spellcheck="false"
          @keydown.esc.prevent="query = ''"
        />
        <button v-if="query" type="button" class="vje__clear" title="清除搜索" @click="query = ''">
          <el-icon><Close /></el-icon>
        </button>
      </label>

      <span class="vje__hint">{{ hint }}</span>

      <div class="vje__tools">
        <button type="button" class="vje__tool" title="展开全部" @click="expandAll">
          <el-icon><Expand /></el-icon>
        </button>
        <button type="button" class="vje__tool" title="收起全部" @click="collapseAll">
          <el-icon><Fold /></el-icon>
        </button>
        <template v-if="!readonly">
          <span class="vje__sep" />
          <button
            type="button"
            class="vje__tool"
            title="撤销 (Ctrl+Z)"
            :disabled="!canUndo"
            @click="undo"
          >
            <el-icon><RefreshLeft /></el-icon>
          </button>
          <button
            type="button"
            class="vje__tool"
            title="重做 (Ctrl+Shift+Z)"
            :disabled="!canRedo"
            @click="redo"
          >
            <el-icon><RefreshRight /></el-icon>
          </button>
        </template>
      </div>
    </div>

    <div class="vje__body">
      <div v-if="!rows.length" class="vje__blank">未找到匹配项</div>

      <div v-else class="vje__rows">
        <div
          v-for="row in rows"
          :key="row.id"
          class="vje__row"
          :class="[`is-${row.kind}`, { 'is-root': row.depth === 0, 'is-matched': row.matched }]"
          :data-row="row.id"
          :style="{ paddingLeft: `${8 + row.depth * 18}px`, '--depth': row.depth }"
          :title="formatPath(row.segments)"
        >
          <button
            v-if="isContainer(row.kind)"
            type="button"
            class="vje__caret"
            :class="{ 'is-open': expanded.has(row.id) }"
            :aria-expanded="expanded.has(row.id)"
            :title="expanded.has(row.id) ? '收起' : '展开'"
            @click="toggle(row.id)"
          >
            <el-icon><CaretRight /></el-icon>
          </button>
          <span v-else class="vje__leaf" />

          <div class="vje__key">
            <span v-if="row.depth === 0" class="vje__root">JSON</span>
            <input
              v-else-if="editingKeyId === row.id"
              v-model="renameDraft"
              data-rename-input
              class="vje__key-input"
              maxlength="120"
              spellcheck="false"
              @keydown.enter.prevent="commitRename(row)"
              @keydown.esc.prevent="cancelRename"
              @blur="commitRename(row)"
            />
            <span v-else-if="row.isIndex" class="vje__key-index">[{{ row.key }}]</span>
            <button
              v-else
              type="button"
              class="vje__key-btn"
              :class="{ 'is-static': readonly }"
              :title="readonly ? row.key : `${row.key}（点击重命名）`"
              @click="startRename(row)"
            >
              {{ row.key }}
            </button>
          </div>

          <select
            v-if="!readonly"
            class="vje__type"
            :value="row.kind"
            title="转换类型"
            @change="onKindChange(row, $event)"
          >
            <option v-for="opt in TYPE_OPTIONS" :key="opt.value" :value="opt.value">
              {{ opt.label }}
            </option>
          </select>
          <span v-else class="vje__type is-static">{{ KIND_LABEL[row.kind] }}</span>

          <div class="vje__value">
            <button
              v-if="isContainer(row.kind)"
              type="button"
              class="vje__summary"
              @click="toggle(row.id)"
            >
              {{ row.size }} 项
            </button>

            <template v-else-if="row.kind === 'string'">
              <textarea
                v-if="hasNewline(row.value)"
                class="vje__input vje__textarea"
                :readonly="readonly"
                :rows="textareaRows(row.value)"
                :value="String(row.value)"
                spellcheck="false"
                @change="commitString(row, $event)"
                @keydown.esc.prevent="revertInput($event, row.value)"
              />
              <input
                v-else
                class="vje__input"
                type="text"
                :readonly="readonly"
                :value="String(row.value)"
                spellcheck="false"
                @change="commitString(row, $event)"
                @keydown.enter.prevent="($event.target as HTMLInputElement).blur()"
                @keydown.esc.prevent="revertInput($event, row.value)"
              />
            </template>

            <input
              v-else-if="row.kind === 'number'"
              class="vje__input"
              type="text"
              inputmode="decimal"
              :readonly="readonly"
              :value="String(row.value)"
              @change="commitNumber(row, $event)"
              @keydown.enter.prevent="($event.target as HTMLInputElement).blur()"
              @keydown.esc.prevent="revertInput($event, row.value)"
            />

            <input
              v-else-if="row.kind === 'boolean'"
              class="vje__switch"
              type="checkbox"
              :checked="row.value === true"
              :disabled="readonly"
              :aria-label="`${row.key} 的布尔值`"
              @change="commitBoolean(row, $event)"
            />

            <span v-else class="vje__null">null</span>
          </div>

          <div v-if="!readonly" class="vje__actions">
            <button
              v-if="isContainer(row.kind)"
              type="button"
              class="vje__act"
              title="添加子项"
              @click="addChild(row)"
            >
              <el-icon><Plus /></el-icon>
            </button>
            <button
              v-if="row.depth > 0"
              type="button"
              class="vje__act vje__act--danger"
              title="删除（可撤销）"
              @click="removeRow(row)"
            >
              <el-icon><Delete /></el-icon>
            </button>
          </div>
        </div>
      </div>

      <div v-if="result.truncated" class="vje__more">
        内容较多，仅渲染前 {{ MAX_ROWS }} 行，请使用搜索缩小范围
      </div>
    </div>
  </div>
</template>

<style scoped lang="less">
.vje {
  display: flex;
  flex: 1;
  flex-direction: column;
  min-width: 0;
  min-height: 0;
  color: var(--color-text-primary);
  font-size: @font-size-sm;
  outline: none;

  &__toolbar {
    display: flex;
    flex: none;
    align-items: center;
    gap: @spacing-sm;
    padding: 6px @spacing-sm;
    background: var(--color-bg-container);
    border-bottom: 1px solid var(--color-border-light);
  }

  &__search {
    display: inline-flex;
    flex: 0 1 220px;
    align-items: center;
    gap: 6px;
    height: 26px;
    min-width: 120px;
    padding: 0 8px;
    color: var(--color-text-secondary);
    background: var(--color-bg-elevated);
    border: 1px solid var(--color-border);
    border-radius: @border-radius-small;
    transition:
      border-color 0.15s,
      box-shadow 0.15s;

    &:focus-within {
      border-color: var(--color-primary);
      box-shadow: 0 0 0 2px color-mix(in srgb, var(--color-primary) 14%, transparent);
    }

    .el-icon {
      flex: none;
      font-size: 13px;
    }

    input {
      flex: 1;
      min-width: 0;
      padding: 0;
      color: var(--color-text-primary);
      background: transparent;
      border: 0;
      outline: 0;
      font-size: @font-size-xs;

      &::placeholder {
        color: var(--color-text-placeholder);
      }
    }
  }

  &__clear {
    display: inline-flex;
    flex: none;
    align-items: center;
    justify-content: center;
    width: 16px;
    height: 16px;
    padding: 0;
    color: var(--color-text-secondary);
    background: transparent;
    border: 0;
    border-radius: 50%;
    cursor: pointer;

    &:hover {
      color: var(--color-text-primary);
      background: var(--color-bg-hover);
    }
  }

  &__hint {
    flex: none;
    color: var(--color-text-secondary);
    font-size: @font-size-xs;
    font-variant-numeric: tabular-nums;
    white-space: nowrap;
  }

  &__tools {
    display: inline-flex;
    align-items: center;
    gap: 2px;
    margin-left: auto;
  }

  &__tool {
    display: inline-flex;
    align-items: center;
    justify-content: center;
    width: 26px;
    height: 26px;
    padding: 0;
    color: var(--color-text-secondary);
    background: transparent;
    border: 0;
    border-radius: @border-radius-small;
    cursor: pointer;
    transition:
      color 0.15s,
      background-color 0.15s;

    &:hover:not(:disabled) {
      color: var(--color-primary);
      background: var(--color-bg-hover);
    }

    &:disabled {
      color: var(--color-text-disabled);
      cursor: not-allowed;
    }

    &:focus-visible {
      outline: 2px solid var(--color-primary);
      outline-offset: 1px;
    }
  }

  &__sep {
    flex: none;
    width: 1px;
    height: 14px;
    margin: 0 2px;
    background: var(--color-border);
  }

  &__body {
    flex: 1;
    min-height: 0;
    overflow: auto;
    overscroll-behavior: contain;
    padding: 2px 0 @spacing-sm;
  }

  &__row {
    display: flex;
    align-items: center;
    gap: 6px;
    min-height: 34px;
    padding: 2px 8px 2px 0;
    position: relative;
    transition: background-color 0.12s;

    // 仅在缩进范围内绘制层级参考线，避免整屏网格感
    &::before {
      content: '';
      position: absolute;
      top: 0;
      bottom: 0;
      left: 8px;
      width: calc(var(--depth, 0) * 18px);
      background-image: linear-gradient(90deg, var(--color-border-light) 1px, transparent 1px);
      background-size: 18px 100%;
      pointer-events: none;
    }

    &:hover {
      background: color-mix(in srgb, var(--color-primary) 5%, transparent);
    }

    &:focus-within {
      background: color-mix(in srgb, var(--color-primary) 8%, transparent);
    }

    &.is-root {
      min-height: 38px;
      background: var(--color-bg-container);
      border-bottom: 1px solid var(--color-border-light);

      &:hover {
        background: var(--color-bg-hover);
      }
    }

    &.is-matched {
      background: color-mix(in srgb, var(--color-warning) 14%, transparent);
    }

    &.is-string .vje__type {
      color: color-mix(in srgb, #16a34a 72%, var(--color-text-primary));
    }

    &.is-number .vje__type {
      color: color-mix(in srgb, #2563eb 72%, var(--color-text-primary));
    }

    &.is-boolean .vje__type {
      color: color-mix(in srgb, #d97706 72%, var(--color-text-primary));
    }

    &.is-object .vje__type {
      color: color-mix(in srgb, #7c3aed 72%, var(--color-text-primary));
    }

    &.is-array .vje__type {
      color: color-mix(in srgb, #0d9488 72%, var(--color-text-primary));
    }
  }

  &__caret {
    display: inline-flex;
    flex: none;
    align-items: center;
    justify-content: center;
    width: 18px;
    height: 18px;
    padding: 0;
    color: var(--color-text-secondary);
    background: transparent;
    border: 0;
    border-radius: 3px;
    cursor: pointer;

    .el-icon {
      font-size: 12px;
      transition: transform 0.15s;
    }

    &:hover {
      color: var(--color-primary);
      background: var(--color-bg-hover);
    }

    &:focus-visible {
      outline: 2px solid var(--color-primary);
      outline-offset: 1px;
    }

    &.is-open .el-icon {
      transform: rotate(90deg);
    }
  }

  &__leaf {
    flex: none;
    position: relative;
    width: 18px;
    height: 18px;

    &::after {
      content: '';
      position: absolute;
      top: 8px;
      left: 8px;
      width: 3px;
      height: 3px;
      background: var(--color-border-dark);
      border-radius: 50%;
    }
  }

  &__key {
    display: flex;
    flex: 0 1 auto;
    align-items: center;
    min-width: 0;
    max-width: 38%;
  }

  &__root {
    padding: 1px 6px;
    color: var(--color-primary);
    font-family: 'Fira Code', Consolas, 'Courier New', monospace;
    font-size: @font-size-xs;
    font-weight: 600;
    background: var(--color-primary-light);
    border-radius: @border-radius-small;
  }

  &__key-btn {
    overflow: hidden;
    padding: 1px 4px;
    margin-left: -4px;
    color: var(--color-text-primary);
    background: transparent;
    border: 0;
    border-radius: 3px;
    font-family: 'Fira Code', Consolas, 'Courier New', monospace;
    font-size: @font-size-sm;
    text-overflow: ellipsis;
    white-space: nowrap;
    cursor: text;

    &:hover {
      background: var(--color-bg-hover);
    }

    &.is-static {
      cursor: default;

      &:hover {
        background: transparent;
      }
    }
  }

  &__key-index {
    padding-left: 2px;
    color: var(--color-text-secondary);
    font-family: 'Fira Code', Consolas, 'Courier New', monospace;
    font-size: @font-size-xs;
    font-variant-numeric: tabular-nums;
  }

  &__key-input {
    width: 140px;
    max-width: 100%;
    height: 24px;
    padding: 0 6px;
    color: var(--color-text-primary);
    background: var(--color-bg-elevated);
    border: 1px solid var(--color-primary);
    border-radius: @border-radius-small;
    outline: none;
    font-family: 'Fira Code', Consolas, 'Courier New', monospace;
    font-size: @font-size-sm;
    box-shadow: 0 0 0 2px color-mix(in srgb, var(--color-primary) 16%, transparent);
  }

  &__type {
    flex: none;
    width: 62px;
    // height: 22px;
    padding: 0 12px 0 4px;
    appearance: none;
    color: var(--color-text-secondary);
    background-color: var(--color-bg-hover);
    background-image: url("data:image/svg+xml;charset=utf-8,%3Csvg xmlns='http://www.w3.org/2000/svg' width='8' height='8' viewBox='0 0 8 8'%3E%3Cpath d='M1 2.5 4 5.5 7 2.5' fill='none' stroke='%238c8c8c' stroke-width='1.2' stroke-linecap='round' stroke-linejoin='round'/%3E%3C/svg%3E");
    background-repeat: no-repeat;
    background-position: right 4px center;
    border: 1px solid transparent;
    border-radius: 999px;
    font-size: @font-size-xs;
    text-align: center;
    cursor: pointer;
    transition:
      color 0.15s,
      border-color 0.15s,
      background-color 0.15s;

    &:hover {
      border-color: var(--color-border);
      background-color: var(--color-bg-elevated);
    }

    &:focus-visible {
      outline: 2px solid var(--color-primary);
      outline-offset: 1px;
    }

    &.is-static {
      display: inline-flex;
      align-items: center;
      justify-content: center;
      background-image: none;
      cursor: default;
    }
  }

  &__value {
    display: flex;
    flex: 1 1 auto;
    align-items: center;
    min-width: 60px;
  }

  &__input {
    width: 100%;
    min-width: 0;
    height: 24px;
    padding: 0 8px;
    color: var(--color-text-primary);
    background: transparent;
    border: 1px solid transparent;
    border-radius: @border-radius-small;
    outline: none;
    font-family: 'Fira Code', Consolas, 'Courier New', monospace;
    font-size: @font-size-xs;
    transition:
      border-color 0.15s,
      background-color 0.15s,
      box-shadow 0.15s;

    &:hover:not([readonly]) {
      background: var(--color-bg-elevated);
      border-color: var(--color-border);
    }

    &:focus {
      background: var(--color-bg-elevated);
      border-color: var(--color-primary);
      box-shadow: 0 0 0 2px color-mix(in srgb, var(--color-primary) 14%, transparent);
    }

    &[readonly] {
      color: var(--color-text-regular);
      cursor: default;
    }
  }

  &__textarea {
    height: auto;
    min-height: 24px;
    padding: 4px 8px;
    line-height: 1.6;
    resize: vertical;
  }

  &__summary {
    padding: 2px 8px;
    color: var(--color-text-secondary);
    background: transparent;
    border: 0;
    border-radius: @border-radius-small;
    font-size: @font-size-xs;
    font-variant-numeric: tabular-nums;
    cursor: pointer;

    &:hover {
      color: var(--color-text-regular);
      background: var(--color-bg-hover);
    }
  }

  &__null {
    padding-left: 8px;
    color: var(--color-text-secondary);
    font-family: 'Fira Code', Consolas, 'Courier New', monospace;
    font-size: @font-size-xs;
    font-style: italic;
  }

  &__switch {
    position: relative;
    flex: none;
    appearance: none;
    width: 32px;
    height: 18px;
    margin: 0 0 0 4px;
    background: var(--color-border-dark);
    border: 0;
    border-radius: 999px;
    cursor: pointer;
    transition: background-color 0.18s;

    &::after {
      content: '';
      position: absolute;
      top: 2px;
      left: 2px;
      width: 14px;
      height: 14px;
      background: #fff;
      border-radius: 50%;
      box-shadow: var(--shadow-sm);
      transition: transform 0.18s;
    }

    &:checked {
      background: var(--color-primary);

      &::after {
        transform: translateX(14px);
      }
    }

    &:disabled {
      cursor: not-allowed;
      opacity: 0.6;
    }

    &:focus-visible {
      outline: 2px solid var(--color-primary);
      outline-offset: 2px;
    }
  }

  &__actions {
    display: inline-flex;
    flex: none;
    align-items: center;
    justify-content: flex-end;
    gap: 2px;
    width: 54px;
    opacity: 0;
    transition: opacity 0.15s;
  }

  &__row:hover &__actions,
  &__row:focus-within &__actions {
    opacity: 1;
  }

  &__act {
    display: inline-flex;
    align-items: center;
    justify-content: center;
    width: 22px;
    height: 22px;
    padding: 0;
    color: var(--color-text-secondary);
    background: transparent;
    border: 0;
    border-radius: @border-radius-small;
    cursor: pointer;
    transition:
      color 0.15s,
      background-color 0.15s;

    .el-icon {
      font-size: 13px;
    }

    &:hover {
      color: var(--color-primary);
      background: var(--color-bg-hover);
    }

    &:focus-visible {
      outline: 2px solid var(--color-primary);
      outline-offset: 1px;
    }

    &--danger:hover {
      color: var(--color-danger);
    }
  }

  &__blank,
  &__more {
    padding: @spacing-lg @spacing-sm;
    color: var(--color-text-secondary);
    font-size: @font-size-xs;
    text-align: center;
  }

  &__more {
    padding: @spacing-sm;
    border-top: 1px dashed var(--color-border-light);
  }

  @media (hover: none) {
    &__actions {
      opacity: 1;
    }
  }

  @media (max-width: 640px) {
    &__hint {
      display: none;
    }

    &__search {
      flex: 1 1 auto;
    }

    &__toolbar {
      gap: 6px;
      padding: 6px;
    }

    &__key {
      max-width: 45%;
    }

    &__type {
      width: 52px;
    }

    &__value {
      min-width: 48px;
    }

    &__actions {
      width: 48px;
    }
  }
}
</style>
