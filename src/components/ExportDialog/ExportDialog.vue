<script setup lang="ts">
import { computed, ref, watch } from 'vue';
import { ElMessage } from 'element-plus';
import { ArrowDown, ArrowUp, Close } from '@element-plus/icons-vue';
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
const fieldOrder = ref<string[]>([]);

const fieldMap = computed(() => new Map(props.fields.map((field) => [field.value, field.label])));
const fieldLabel = (value: string) => fieldMap.value.get(value) ?? value;
const availableFields = computed(() =>
  props.fields.filter((field) => !fieldOrder.value.includes(field.value)),
);

const loadConfig = () => {
  try {
    const raw = localStorage.getItem(`export:${props.storageKey}`);
    if (!raw) return;
    const saved = JSON.parse(raw) as Partial<ExportConfig>;
    if (saved.scope && props.scopes.some((item) => item.value === saved.scope)) {
      scope.value = saved.scope;
    }
    if (Array.isArray(saved.fields)) {
      fieldOrder.value = saved.fields.filter((value) => fieldMap.value.has(value));
    }
  } catch {
    // 本地配置损坏时忽略，使用默认配置。
  }
};

const saveConfig = () => {
  localStorage.setItem(
    `export:${props.storageKey}`,
    JSON.stringify({ scope: scope.value, fields: fieldOrder.value }),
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

const addField = (value: string) => {
  fieldOrder.value = [...fieldOrder.value, value];
};

const removeField = (index: number) => {
  fieldOrder.value = fieldOrder.value.filter((_, i) => i !== index);
};

const moveField = (index: number, delta: number) => {
  const target = index + delta;
  if (target < 0 || target >= fieldOrder.value.length) return;
  const next = [...fieldOrder.value];
  [next[index], next[target]] = [next[target]!, next[index]!];
  fieldOrder.value = next;
};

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
          <div class="export-dialog__panel">
            <div class="export-dialog__title">可选字段</div>
            <el-button
              v-for="field in availableFields"
              :key="field.value"
              text
              type="primary"
              @click="addField(field.value)"
            >
              + {{ field.label }}
            </el-button>
            <span v-if="availableFields.length === 0" class="export-dialog__empty">已全部添加</span>
          </div>

          <div class="export-dialog__panel">
            <div class="export-dialog__title">导出字段（按顺序）</div>
            <div v-for="(value, index) in fieldOrder" :key="value" class="export-dialog__field">
              <span>{{ fieldLabel(value) }}</span>
              <div class="export-dialog__actions">
                <el-button
                  text
                  :disabled="index === 0"
                  :icon="ArrowUp"
                  @click="moveField(index, -1)"
                />
                <el-button
                  text
                  :disabled="index === fieldOrder.length - 1"
                  :icon="ArrowDown"
                  @click="moveField(index, 1)"
                />
                <el-button text :icon="Close" @click="removeField(index)" />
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
    display: grid;
    grid-template-columns: 1fr 1fr;
    gap: @spacing-md;
    width: 100%;
  }

  &__panel {
    min-height: 220px;
    padding: @spacing-sm;
    background: var(--color-bg-page);
    border-radius: @border-radius-small;
  }

  &__title {
    margin-bottom: @spacing-sm;
    color: var(--color-text-secondary);
    font-size: @font-size-sm;
  }

  &__field {
    display: flex;
    align-items: center;
    justify-content: space-between;
    padding: @spacing-xs 0;
    border-bottom: 1px solid var(--color-border-light);
  }

  &__actions {
    display: flex;
    align-items: center;
  }

  &__empty {
    color: var(--color-text-placeholder);
    font-size: @font-size-sm;
  }
}
</style>
