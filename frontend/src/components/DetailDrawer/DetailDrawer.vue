<script setup lang="ts">
import { computed } from 'vue';

interface Props {
  modelValue: boolean;
  /** 抽屉标题 */
  title?: string;
  /** 抽屉宽度，支持 px / %，超出范围可拖拽调整 */
  size?: string | number;
  /** 是否允许拖拽调整宽度 */
  resizable?: boolean;
  /** 关闭时是否销毁内容（重新打开时重新加载数据） */
  destroyOnClose?: boolean;
}

const props = withDefaults(defineProps<Props>(), {
  title: '',
  size: '760px',
  resizable: true,
  destroyOnClose: true,
});

const emit = defineEmits<{
  'update:modelValue': [value: boolean];
  close: [];
}>();

const visible = computed({
  get: () => props.modelValue,
  set: (value) => emit('update:modelValue', value),
});

/** 拖拽调整宽度的范围 */
const resizableOptions = { minSize: '480px', maxSize: '92%' };
</script>

<template>
  <el-drawer
    v-model="visible"
    :title="title"
    :size="size"
    direction="ltr"
    :resizable="resizable ? resizableOptions : false"
    :destroy-on-close="destroyOnClose"
    class="detail-drawer"
    @close="emit('close')"
  >
    <template v-if="$slots.header" #header>
      <slot name="header" />
    </template>

    <div class="detail-drawer__body">
      <slot />
    </div>

    <template v-if="$slots.footer" #footer>
      <slot name="footer" />
    </template>
  </el-drawer>
</template>

<style scoped lang="less">
.detail-drawer {
  &__body {
    display: flex;
    flex-direction: column;
    gap: @spacing-md;
    min-height: 0;
  }
}
</style>
