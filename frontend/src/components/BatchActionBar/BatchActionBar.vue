<script setup lang="ts">
import { Close } from '@element-plus/icons-vue';

interface Props {
  count: number;
  total?: number;
  loading?: boolean;
}

withDefaults(defineProps<Props>(), {
  total: undefined,
  loading: false,
});

const emit = defineEmits<{
  clear: [];
}>();
</script>

<template>
  <div class="batch-action-bar">
    <div class="batch-action-bar__info">
      <span>已选择 <strong>{{ count }}</strong> 项</span>
      <span v-if="total !== undefined" class="batch-action-bar__total">/ 共 {{ total }} 项</span>
    </div>

    <div class="batch-action-bar__actions">
      <slot />
      <el-button text type="primary" :icon="Close" :disabled="loading" @click="emit('clear')">
        清空选择
      </el-button>
    </div>
  </div>
</template>

<style scoped lang="less">
.batch-action-bar {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: @spacing-md;
  padding: @spacing-sm @spacing-md;
  margin-bottom: @spacing-sm;
  background: var(--color-primary-light);
  border: 1px solid var(--color-border-light);
  border-radius: @border-radius-small;

  &__info {
    color: var(--color-text-regular);
    font-size: @font-size-sm;

    strong {
      color: var(--color-primary);
      font-size: @font-size-base;
    }
  }

  &__total {
    margin-left: @spacing-xs;
    color: var(--color-text-placeholder);
  }

  &__actions {
    display: flex;
    align-items: center;
    flex-wrap: wrap;
    gap: @spacing-sm;
  }
}
</style>
