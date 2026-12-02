<script setup lang="ts">
import { computed } from 'vue';
import { getDictItem, type DictTagType } from '@/constants/dict';

interface Props {
  type: string;
  value: string | number | null | undefined;
  /** 覆盖字典项自带的 tagType */
  tagType?: DictTagType;
  size?: 'large' | 'default' | 'small';
  effect?: 'dark' | 'light' | 'plain';
  /** 找不到字典项时的文案 */
  fallback?: string;
}

const props = withDefaults(defineProps<Props>(), {
  size: 'default',
  effect: 'light',
  fallback: '-',
});

const item = computed(() => getDictItem(props.type, props.value));

const label = computed(() => {
  if (item.value) return item.value.label;
  if (props.value === null || props.value === undefined || props.value === '') {
    return props.fallback;
  }
  return String(props.value);
});

const resolvedType = computed<DictTagType>(() => props.tagType ?? item.value?.tagType ?? 'info');
</script>

<template>
  <el-tag :type="resolvedType" :size="size" :effect="effect">{{ label }}</el-tag>
</template>
