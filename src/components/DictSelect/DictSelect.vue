<script setup lang="ts">
import { getDict } from '@/constants/dict';
import { computed } from 'vue';

interface Props {
  modelValue?: string | number | Array<string | number> | null;
  /** 字典类型 */
  type: string;
  placeholder?: string;
  clearable?: boolean;
  disabled?: boolean;
  multiple?: boolean;
  filterable?: boolean;
}

const props = withDefaults(defineProps<Props>(), {
  modelValue: undefined,
  placeholder: '请选择',
  clearable: true,
  disabled: false,
  multiple: false,
  filterable: false,
});

const emit = defineEmits<{
  'update:modelValue': [v: string | number | Array<string | number> | null];
  change: [v: string | number | Array<string | number> | null];
}>();

const options = computed(() => getDict(props.type));

const innerValue = computed({
  get: () => props.modelValue ?? (props.multiple ? [] : undefined),
  set: (v) => emit('update:modelValue', v as string | number | Array<string | number> | null),
});

const onChange = (v: string | number | Array<string | number> | null) => {
  emit('change', v);
};
</script>

<template>
  <el-select
    v-model="innerValue"
    :placeholder="placeholder"
    :clearable="clearable"
    :disabled="disabled"
    :multiple="multiple"
    :filterable="filterable"
    style="width: 100%"
    @change="onChange"
  >
    <el-option
      v-for="opt in options"
      :key="String(opt.value)"
      :label="opt.label"
      :value="opt.value"
      :disabled="opt.disabled"
    ></el-option>
  </el-select>
</template>
