<script setup lang="ts">
import { computed } from 'vue';
import type { TagListItem } from './types';

interface Props {
  /** 标签列表 */
  items: TagListItem[];
  /** 最多直接展示的标签数，其余折叠为 +N */
  max?: number;
  /** 标签尺寸 */
  size?: 'large' | 'default' | 'small';
  /** 标签风格 */
  effect?: 'dark' | 'light' | 'plain';
  /** 空数据文案 */
  emptyText?: string;
}

const props = withDefaults(defineProps<Props>(), {
  items: () => [],
  max: 2,
  size: 'small',
  effect: 'plain',
  emptyText: '-',
});

const visibleItems = computed(() => props.items.slice(0, props.max));
const restCount = computed(() => props.items.length - props.max);
</script>

<template>
  <span v-if="items.length === 0" class="placeholder">{{ emptyText }}</span>
  <el-tooltip
    v-else
    placement="top"
    :show-after="200"
    :disabled="items.length <= max"
    popper-class="tag-list-tooltip"
  >
    <template #content>
      <div class="tag-list__panel">
        <el-tag
          v-for="item in items"
          :key="item.key"
          size="default"
          effect="dark"
          :type="item.type"
        >
          {{ item.label }}
        </el-tag>
      </div>
    </template>
    <el-space :size="4" class="tag-list">
      <el-tag
        v-for="item in visibleItems"
        :key="item.key"
        :size="size"
        :effect="effect"
        :type="item.type"
      >
        {{ item.label }}
      </el-tag>
      <el-tag v-if="restCount > 0" :size="size" :effect="effect" type="info" class="tag-list__more">
        +{{ restCount }}
      </el-tag>
    </el-space>
  </el-tooltip>
</template>

<style scoped lang="less">
.tag-list {
  flex-wrap: nowrap;

  &__more {
    cursor: default;
  }
}

.placeholder {
  color: var(--color-text-placeholder);
}
</style>
