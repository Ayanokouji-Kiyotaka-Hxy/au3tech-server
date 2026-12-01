<script setup lang="ts">
import { Close } from '@element-plus/icons-vue';
import type { FilterChipItem } from './types';

interface Props {
  /** 已生效的筛选条件 */
  items: FilterChipItem[];
}

withDefaults(defineProps<Props>(), {
  items: () => [],
});

const emit = defineEmits<{
  /** 移除单个条件 */
  remove: [prop: string];
  /** 清空全部条件 */
  clear: [];
}>();
</script>

<template>
  <div v-if="items.length > 0" class="filter-chips">
    <span class="filter-chips__label">筛选条件</span>
    <el-tag
      v-for="item in items"
      :key="item.prop"
      closable
      class="filter-chips__item"
      @close="emit('remove', item.prop)"
    >
      {{ item.label }}：{{ item.text }}
    </el-tag>
    <el-button text type="primary" size="small" :icon="Close" @click="emit('clear')">
      清空全部
    </el-button>
  </div>
</template>

<style scoped lang="less">
.filter-chips {
  display: flex;
  align-items: center;
  flex-wrap: wrap;
  gap: @spacing-sm;
  margin-bottom: @spacing-sm;
  padding: @spacing-sm @spacing-md;
  background: var(--color-bg-page);
  border-radius: @border-radius-small;

  &__label {
    color: var(--color-text-placeholder);
    font-size: @font-size-sm;
  }

  &__item {
    max-width: 320px;
  }
}
</style>
