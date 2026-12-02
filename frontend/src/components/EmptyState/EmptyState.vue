<script setup lang="ts">
import { computed, type Component } from 'vue';
import { Box, Lock, Search, WarningFilled } from '@element-plus/icons-vue';
import type { EmptyStateType } from './types';

interface Props {
  /** 空态类型 */
  type?: EmptyStateType;
  /** 主标题，默认取类型预设 */
  title?: string;
  /** 描述文案，默认取类型预设 */
  description?: string;
  /** 图标尺寸 */
  imageSize?: number;
}

const props = withDefaults(defineProps<Props>(), {
  type: 'empty',
  title: undefined,
  description: undefined,
  imageSize: 72,
});

const presets: Record<EmptyStateType, { icon: Component; title: string; description: string }> = {
  empty: { icon: Box, title: '暂无数据', description: '当前列表还没有内容' },
  'no-permission': {
    icon: Lock,
    title: '无权限访问',
    description: '当前账号没有查看该列表的权限，请联系管理员',
  },
  'no-result': {
    icon: Search,
    title: '没有符合条件的结果',
    description: '试试调整或清空筛选条件后重试',
  },
  error: {
    icon: WarningFilled,
    title: '加载失败',
    description: '请检查网络或稍后重试',
  },
};

const preset = computed(() => presets[props.type] ?? presets.empty);
</script>

<template>
  <div class="empty-state">
    <el-icon class="empty-state__icon" :size="imageSize">
      <component :is="preset.icon" />
    </el-icon>
    <p class="empty-state__title">{{ title ?? preset.title }}</p>
    <p class="empty-state__description">{{ description ?? preset.description }}</p>
    <div v-if="$slots.actions" class="empty-state__actions">
      <slot name="actions" />
    </div>
  </div>
</template>

<style scoped lang="less">
.empty-state {
  display: flex;
  flex-direction: column;
  align-items: center;
  justify-content: center;
  gap: @spacing-xs;
  padding: @spacing-xl @spacing-md;

  &__icon {
    color: var(--color-text-placeholder);
    margin-bottom: @spacing-xs;
  }

  &__title {
    margin: 0;
    color: var(--color-text-primary);
    font-size: @font-size-base;
    font-weight: 500;
  }

  &__description {
    margin: 0;
    color: var(--color-text-placeholder);
    font-size: @font-size-sm;
  }

  &__actions {
    display: flex;
    flex-wrap: wrap;
    gap: @spacing-sm;
    margin-top: @spacing-sm;
  }
}
</style>
