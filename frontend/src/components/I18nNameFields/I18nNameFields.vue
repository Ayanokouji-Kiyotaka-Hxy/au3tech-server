<script setup lang="ts">
import { computed } from 'vue';

interface Props {
  /** 中文名称：与实体的主名称字段绑定（同一份数据） */
  zh?: string;
  /** 英文名称 */
  en?: string;
  /** 中文输入框占位提示 */
  zhPlaceholder?: string;
  /** 英文输入框占位提示 */
  enPlaceholder?: string;
  /** 最大字符数 */
  maxlength?: number;
  /** 禁用 */
  disabled?: boolean;
}

const props = withDefaults(defineProps<Props>(), {
  zh: '',
  en: '',
  zhPlaceholder: '中文名称（与主名称同步）',
  enPlaceholder: '英文名称（可选）',
  maxlength: 100,
  disabled: false,
});

const emit = defineEmits<{
  'update:zh': [v: string];
  'update:en': [v: string];
}>();

const zhValue = computed({
  get: () => props.zh ?? '',
  set: (v: string) => emit('update:zh', v),
});

const enValue = computed({
  get: () => props.en ?? '',
  set: (v: string) => emit('update:en', v),
});
</script>

<template>
  <div class="i18n-name-fields">
    <el-input
      v-model="zhValue"
      :placeholder="zhPlaceholder"
      :maxlength="maxlength"
      :disabled="disabled"
      clearable
    >
      <template #prepend>中文</template>
    </el-input>
    <el-input
      v-model="enValue"
      :placeholder="enPlaceholder"
      :maxlength="maxlength"
      :disabled="disabled"
      clearable
    >
      <template #prepend>英文</template>
    </el-input>
  </div>
</template>

<style scoped lang="less">
.i18n-name-fields {
  display: flex;
  gap: @spacing-sm;
  width: 100%;

  :deep(.el-input) {
    flex: 1;
  }
}
</style>
