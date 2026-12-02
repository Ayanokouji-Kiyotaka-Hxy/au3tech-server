<script setup lang="ts">
import { computed, ref, watch } from 'vue';
import { ElMessage } from 'element-plus';
import { Bottom, Close, Rank, Top } from '@element-plus/icons-vue';
import type {
  ColumnFixed,
  ColumnMeta,
  ColumnSettingResult,
  TableDensity,
} from '@/components/ProTable/column-config';

interface Props {
  modelValue: boolean;
  /** 当前生效的列（含隐藏列，按显示顺序） */
  columns: ColumnMeta[];
  /** 列定义默认值，用于"恢复默认" */
  defaults: ColumnMeta[];
  /** 当前密度 */
  density: TableDensity;
}

const props = withDefaults(defineProps<Props>(), {
  columns: () => [],
  defaults: () => [],
  density: 'default',
});

const emit = defineEmits<{
  'update:modelValue': [value: boolean];
  confirm: [result: ColumnSettingResult];
}>();

const visible = computed({
  get: () => props.modelValue,
  set: (value) => emit('update:modelValue', value),
});

const densityOptions: { value: TableDensity; label: string }[] = [
  { value: 'small', label: '紧凑' },
  { value: 'default', label: '默认' },
  { value: 'large', label: '宽松' },
];

const fixedOptions: { value: ColumnFixed; label: string }[] = [
  { value: 'none', label: '不冻结' },
  { value: 'left', label: '左冻结' },
  { value: 'right', label: '右冻结' },
];

const items = ref<ColumnMeta[]>([]);
const density = ref<TableDensity>('default');
const dragIndex = ref<number | null>(null);

const syncFromProps = () => {
  items.value = props.columns.map((col) => ({ ...col }));
  density.value = props.density;
};

watch(
  () => props.modelValue,
  (open) => {
    if (open) syncFromProps();
  },
  { immediate: true },
);

const move = (from: number, to: number) => {
  if (to < 0 || to >= items.value.length) return;
  const next = [...items.value];
  const [moved] = next.splice(from, 1);
  if (!moved) return;
  next.splice(to, 0, moved);
  items.value = next;
};

const onDragStart = (index: number, event: DragEvent) => {
  dragIndex.value = index;
  event.dataTransfer?.setData('text/plain', String(index));
  if (event.dataTransfer) event.dataTransfer.effectAllowed = 'move';
};

const onDragOver = (event: DragEvent) => {
  event.preventDefault();
  if (event.dataTransfer) event.dataTransfer.dropEffect = 'move';
};

const onDrop = (index: number, event: DragEvent) => {
  event.preventDefault();
  const raw = event.dataTransfer?.getData('text/plain');
  const from = dragIndex.value ?? (raw ? Number(raw) : NaN);
  dragIndex.value = null;
  if (!Number.isInteger(from) || from === index) return;
  move(from, index);
};

const onDragEnd = () => {
  dragIndex.value = null;
};

const handleReset = () => {
  items.value = props.defaults.map((col) => ({ ...col }));
  density.value = 'default';
};

const handleConfirm = () => {
  if (!items.value.some((item) => item.visible)) {
    ElMessage.warning('至少保留一列可见');
    return;
  }

  const hidden: string[] = [];
  const widths: Record<string, number> = {};
  const fixed: Record<string, ColumnFixed> = {};

  items.value.forEach((item) => {
    if (!item.visible) hidden.push(item.key);
    const def = props.defaults.find((col) => col.key === item.key);
    // 只记录与定义不同的项，定义调整后不会被旧数据覆盖
    if (item.width && item.width !== def?.width) widths[item.key] = item.width;
    const target = item.fixed;
    if (target !== (def?.fixed ?? 'none')) fixed[item.key] = target;
  });

  emit('confirm', {
    hidden,
    order: items.value.map((item) => item.key),
    widths,
    fixed,
    density: density.value,
  });
  visible.value = false;
};
</script>

<template>
  <el-dialog
    v-model="visible"
    title="列设置"
    width="640px"
    :close-on-click-modal="false"
    @open="syncFromProps"
  >
    <div class="column-settings">
      <div class="column-settings__density">
        <span class="column-settings__density-label">行高密度</span>
        <el-radio-group v-model="density" size="small">
          <el-radio-button v-for="item in densityOptions" :key="item.value" :value="item.value">
            {{ item.label }}
          </el-radio-button>
        </el-radio-group>
      </div>

      <div class="column-settings__hint">
        拖动左侧手柄可调整列顺序；设置固定宽度后该列不再自适应伸展。
      </div>

      <div class="column-settings__list">
        <div
          v-for="(item, index) in items"
          :key="item.key"
          class="column-settings__row"
          :class="{ 'is-dragging': dragIndex === index }"
          draggable="true"
          @dragstart="onDragStart(index, $event)"
          @dragover="onDragOver"
          @drop="onDrop(index, $event)"
          @dragend="onDragEnd"
        >
          <span class="column-settings__handle" title="拖动排序">
            <el-icon><Rank /></el-icon>
          </span>

          <el-checkbox v-model="item.visible" class="column-settings__visible">
            {{ item.label }}
          </el-checkbox>

          <el-input-number
            v-model="item.width"
            size="small"
            :min="60"
            :max="1000"
            :step="10"
            controls-position="right"
            placeholder="自适应"
            class="column-settings__width"
          />

          <el-select v-model="item.fixed" size="small" class="column-settings__fixed">
            <el-option
              v-for="option in fixedOptions"
              :key="option.value"
              :label="option.label"
              :value="option.value"
            />
          </el-select>

          <div class="column-settings__actions">
            <el-button
              text
              size="small"
              :icon="Top"
              :disabled="index === 0"
              @click="move(index, index - 1)"
            />
            <el-button
              text
              size="small"
              :icon="Bottom"
              :disabled="index === items.length - 1"
              @click="move(index, index + 1)"
            />
            <el-button
              text
              size="small"
              :icon="Close"
              :disabled="items.filter((col) => col.visible).length <= 1 && item.visible"
              @click="item.visible = false"
            />
          </div>
        </div>
      </div>
    </div>

    <template #footer>
      <el-button text type="primary" @click="handleReset">恢复默认</el-button>
      <el-button @click="visible = false">取消</el-button>
      <el-button type="primary" @click="handleConfirm">确定</el-button>
    </template>
  </el-dialog>
</template>

<style scoped lang="less">
.column-settings {
  &__density {
    display: flex;
    align-items: center;
    gap: @spacing-md;
    margin-bottom: @spacing-sm;
  }

  &__density-label {
    color: var(--color-text-regular);
    font-size: @font-size-sm;
  }

  &__hint {
    margin-bottom: @spacing-sm;
    color: var(--color-text-placeholder);
    font-size: @font-size-sm;
  }

  &__list {
    max-height: 420px;
    overflow-y: auto;
    border: 1px solid var(--color-border-light);
    border-radius: @border-radius-small;
  }

  &__row {
    display: flex;
    align-items: center;
    gap: @spacing-sm;
    padding: @spacing-xs @spacing-sm;
    border-bottom: 1px solid var(--color-border-lighter);

    &:last-child {
      border-bottom: none;
    }

    &.is-dragging {
      opacity: 0.5;
      background: var(--color-bg-hover);
    }
  }

  &__handle {
    display: inline-flex;
    color: var(--color-text-placeholder);
    cursor: grab;
  }

  &__visible {
    flex: 1;
    min-width: 0;
    overflow: hidden;
  }

  &__width {
    width: 116px;
    flex: none;
  }

  &__fixed {
    width: 104px;
    flex: none;
  }

  &__actions {
    display: flex;
    flex: none;
    gap: @spacing-xs;
  }
}
</style>
