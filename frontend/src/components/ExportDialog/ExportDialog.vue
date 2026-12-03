<script setup lang="ts">
import { computed, ref, watch } from 'vue';
import { ElMessage } from 'element-plus';
import { ArrowDown, ArrowUp } from '@element-plus/icons-vue';
import type { ExportConfig, ExportFieldOption } from '@/utils/export';

interface Props {
  modelValue: boolean;
  fields: ExportFieldOption[];
  storageKey: string;
  scopes?: { value: string; label: string }[];
  initialScope?: string;
}

const props = withDefaults(defineProps<Props>(), {
  scopes: () => [
    { value: 'current', label: '当前页' },
    { value: 'all', label: '全部筛选结果' },
    { value: 'selected', label: '选中行' },
  ],
});

const emit = defineEmits<{
  'update:modelValue': [value: boolean];
  confirm: [config: ExportConfig];
}>();

const visible = computed({
  get: () => props.modelValue,
  set: (value) => emit('update:modelValue', value),
});

const scope = ref(props.scopes[0]?.value ?? 'current');
/** 已勾选的字段（值为导出列顺序） */
const fieldOrder = ref<string[]>([]);

const fieldMap = computed(() => new Map(props.fields.map((field) => [field.value, field.label])));

/** 字段是否勾选 */
const isChecked = (value: string) => fieldOrder.value.includes(value);

const loadConfig = () => {
  try {
    const raw = localStorage.getItem(`export:${props.storageKey}`);
    if (!raw) return;
    const saved = JSON.parse(raw) as Partial<ExportConfig> & { excluded?: string[] };
    if (saved.scope && props.scopes.some((item) => item.value === saved.scope)) {
      scope.value = saved.scope;
    }
    if (Array.isArray(saved.fields)) {
      const valid = saved.fields.filter((value) => fieldMap.value.has(value));
      // 明确取消勾选的字段保持取消；本次新增的字段默认勾上并追加到末尾
      const excluded = (saved.excluded ?? []).filter((value) => fieldMap.value.has(value));
      const added = props.fields
        .map((field) => field.value)
        .filter((value) => !valid.includes(value) && !excluded.includes(value));
      fieldOrder.value = [...valid, ...added];
    }
  } catch {
    // 本地配置损坏时忽略，使用默认配置。
  }
};

const saveConfig = () => {
  localStorage.setItem(
    `export:${props.storageKey}`,
    JSON.stringify({
      scope: scope.value,
      fields: fieldOrder.value,
      // 记录取消勾选的字段，避免下次加载时被当成"新增字段"重新勾上
      excluded: props.fields
        .map((field) => field.value)
        .filter((value) => !fieldOrder.value.includes(value)),
    }),
  );
};

watch(
  () => props.fields,
  () => {
    if (fieldOrder.value.length === 0) fieldOrder.value = props.fields.map((field) => field.value);
  },
  { immediate: true },
);

watch(
  () => props.modelValue,
  (open) => {
    if (open) {
      loadConfig();
      if (props.initialScope && props.scopes.some((item) => item.value === props.initialScope)) {
        scope.value = props.initialScope;
      }
    }
  },
);

/** 勾选/取消勾选字段 */
const toggleField = (value: string, checked: boolean) => {
  if (checked) {
    if (!fieldOrder.value.includes(value)) {
      fieldOrder.value = [...fieldOrder.value, value];
    }
    return;
  }
  fieldOrder.value = fieldOrder.value.filter((item) => item !== value);
};

/** 全选（默认导出全部字段） */
const checkAll = () => {
  fieldOrder.value = props.fields.map((field) => field.value);
};

/** 全不选 */
const uncheckAll = () => {
  fieldOrder.value = [];
};

/** 调整勾选字段的导出列序 */
const moveField = (value: string, delta: number) => {
  const index = fieldOrder.value.indexOf(value);
  if (index < 0) return;
  const target = index + delta;
  if (target < 0 || target >= fieldOrder.value.length) return;
  const next = [...fieldOrder.value];
  [next[index], next[target]] = [next[target]!, next[index]!];
  fieldOrder.value = next;
};

/** 是否为勾选字段中的第一个/最后一个 */
const isFirstChecked = (value: string) => fieldOrder.value.indexOf(value) === 0;
const isLastChecked = (value: string) =>
  fieldOrder.value.indexOf(value) === fieldOrder.value.length - 1;

const handleConfirm = () => {
  if (fieldOrder.value.length === 0) {
    ElMessage.warning('请至少选择一个导出字段');
    return;
  }
  saveConfig();
  emit('confirm', { scope: scope.value, fields: [...fieldOrder.value] });
  visible.value = false;
};
</script>

<template>
  <el-dialog v-model="visible" title="导出配置" width="620px" :close-on-click-modal="false">
    <el-form label-width="80px">
      <el-form-item label="导出范围">
        <el-radio-group v-model="scope">
          <el-radio v-for="item in scopes" :key="item.value" :value="item.value">
            {{ item.label }}
          </el-radio>
        </el-radio-group>
      </el-form-item>

      <el-form-item label="导出字段">
        <div class="export-dialog__fields">
          <div class="export-dialog__toolbar">
            <el-button text type="primary" @click="checkAll">全选</el-button>
            <el-button text @click="uncheckAll">全不选</el-button>
            <span class="export-dialog__count">
              已选 {{ fieldOrder.length }} / {{ fields.length }} 列
            </span>
          </div>

          <div class="export-dialog__panel">
            <div v-for="field in fields" :key="field.value" class="export-dialog__field">
              <el-checkbox
                :model-value="isChecked(field.value)"
                @change="(checked: boolean) => toggleField(field.value, checked)"
              />
              <span class="export-dialog__label" :class="{ 'is-unchecked': !isChecked(field.value) }">
                {{ field.label }}
              </span>
              <div class="export-dialog__actions">
                <el-button
                  text
                  :disabled="!isChecked(field.value) || isFirstChecked(field.value)"
                  :icon="ArrowUp"
                  @click="moveField(field.value, -1)"
                />
                <el-button
                  text
                  :disabled="!isChecked(field.value) || isLastChecked(field.value)"
                  :icon="ArrowDown"
                  @click="moveField(field.value, 1)"
                />
              </div>
            </div>
          </div>
        </div>
      </el-form-item>
    </el-form>

    <template #footer>
      <el-button @click="visible = false">取消</el-button>
      <el-button type="primary" @click="handleConfirm">导出</el-button>
    </template>
  </el-dialog>
</template>

<style scoped lang="less">
.export-dialog {
  &__fields {
    width: 100%;
  }

  &__toolbar {
    display: flex;
    align-items: center;
    gap: @spacing-sm;
    margin-bottom: @spacing-sm;
  }

  &__count {
    color: var(--color-text-placeholder);
    font-size: @font-size-sm;
  }

  &__panel {
    max-height: 320px;
    padding: @spacing-sm;
    overflow-y: auto;
    background: var(--color-bg-page);
    border-radius: @border-radius-small;
  }

  &__field {
    display: flex;
    align-items: center;
    gap: @spacing-sm;
    padding: @spacing-xs 0;
    border-bottom: 1px solid var(--color-border-light);

    &:last-child {
      border-bottom: none;
    }
  }

  &__label {
    flex: 1;
    font-size: @font-size-sm;

    &.is-unchecked {
      color: var(--color-text-placeholder);
    }
  }

  &__actions {
    display: flex;
    align-items: center;
  }
}
</style>
