<script setup lang="ts">
import { onBeforeUnmount, onMounted, ref, useTemplateRef } from 'vue';

interface Props {
  /** tooltip 内容（通常就是完整文本） */
  content: string;
  placement?: 'top' | 'bottom' | 'left' | 'right';
  /** hover 后延迟多久显示，默认 200ms，避免快速划过时闪 */
  showAfter?: number;
  /** 最多显示几行，默认 2 */
  lines?: number;
}

const props = withDefaults(defineProps<Props>(), {
  placement: 'top',
  showAfter: 200,
  lines: 2,
});

const triggerRef = useTemplateRef<HTMLElement>('triggerRef');
const overflow = ref(false);

/** 多行 line-clamp 下：scrollHeight 是内容完整高度，clientHeight 是可见高度 */
const checkOverflow = () => {
  const el = triggerRef.value;
  if (!el) return;
  overflow.value = el.scrollHeight > el.clientHeight + 1;
};

let observer: ResizeObserver | null = null;

onMounted(() => {
  checkOverflow();
  // 表格列宽变化 / 窗口 resize / 父容器尺寸变化时重新判断
  if (triggerRef.value) {
    observer = new ResizeObserver(checkOverflow);
    observer.observe(triggerRef.value);
  }
});

onBeforeUnmount(() => observer?.disconnect());
</script>

<template>
  <el-tooltip
    :content="props.content"
    :placement="props.placement"
    :show-after="props.showAfter"
    :disabled="!overflow"
    popper-class="overflow-tooltip-popper"
  >
    <span
      ref="triggerRef"
      class="overflow-tooltip-trigger"
      :style="{ '--overflow-lines': props.lines }"
      @mouseenter="checkOverflow"
    >
      <slot />
    </span>
  </el-tooltip>
</template>

<style scoped>
.overflow-tooltip-trigger {
  display: -webkit-box;
  -webkit-box-orient: vertical;
  -webkit-line-clamp: var(--overflow-lines, 2);
  line-clamp: var(--overflow-lines, 2);
  overflow: hidden;
  word-break: break-word;
  /* flex/grid 子项需要，否则宽度不收缩 */
  min-width: 0;
}
</style>

<style>
/* tooltip 弹层：长文本自动换行，不撑爆 */
.overflow-tooltip-popper {
  max-width: 400px;
  white-space: pre-wrap;
  word-break: break-word;
}
</style>
