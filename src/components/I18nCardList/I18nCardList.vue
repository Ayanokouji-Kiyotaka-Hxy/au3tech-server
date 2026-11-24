<script setup lang="ts">
import { computed, ref } from 'vue';
import { ElMessage, ElMessageBox } from 'element-plus';
import { Delete, Plus } from '@element-plus/icons-vue';
import { DictSelect } from '@/components/DictSelect';
import { getDictLabel } from '@/constants/dict';
import type { I18nField, I18nMap } from './types';

interface Props {
  modelValue: I18nMap;
  fields: I18nField[];
  /** 是否允许添加语言，默认 true */
  addable?: boolean;
  /** 是否允许删除语言，默认 true */
  deleteable?: boolean;
}

const props = withDefaults(defineProps<Props>(), {
  addable: true,
  deleteable: true,
});

const emit = defineEmits<{
  'update:modelValue': [v: I18nMap];
}>();

/** 内部 v-model */
const innerMap = computed<I18nMap>({
  get: () => props.modelValue || {},
  set: (v) => emit('update:modelValue', v),
});

const locales = computed(() => Object.keys(innerMap.value));
const newLocale = ref<string | number | null>(null);

// const availableOptions = computed(() => {
//   const used = new Set(locales.value);
//   return getDict('locale').filter((d) => !used.has(String(d.value)));
// });

/** 新增语言：初始化所有字段为空字符串 */
function addLocale() {
  const loc = newLocale.value;
  if (loc === null || loc === undefined || loc === '') {
    ElMessage.warning('请选择要添加的语言');
    return;
  }
  const locStr = String(loc);
  if (locales.value.includes(locStr)) {
    ElMessage.warning('该语言已存在');
    return;
  }
  const initial: Record<string, unknown> = {};
  for (const f of props.fields) initial[f.prop] = '';
  innerMap.value = { ...innerMap.value, [locStr]: initial };
  newLocale.value = null;
}

function removeLocale(loc: string) {
  ElMessageBox.confirm(`确认删除「${getDictLabel('locale', loc, loc)}」的翻译？`, '删除确认', {
    confirmButtonText: '删除',
    cancelButtonText: '取消',
    type: 'warning',
  })
    .then(() => {
      const next = { ...innerMap.value };
      delete next[loc];
      innerMap.value = next;
    })
    .catch(() => {});
}

function updateField(loc: string, prop: string, val: unknown) {
  const next = { ...innerMap.value };
  next[loc] = { ...next[loc], [prop]: val };
  innerMap.value = next;
}

/**
 * 校验：所有语言的必填字段非空
 * @returns 通过返回 true，否则弹提示并返回 false
 */
function validate(): boolean {
  for (const loc of locales.value) {
    const val = innerMap.value[loc] || {};
    for (const f of props.fields) {
      if (f.required && !String(val[f.prop] ?? '').trim()) {
        ElMessage.warning(`语言「${getDictLabel('locale', loc, loc)}」的「${f.label}」不能为空`);
        return false;
      }
    }
  }
  return true;
}

defineExpose({ validate });
</script>

<template>
  <div class="i18n-card-list">
    <div v-if="addable" class="i18n-card-list__header">
      <span class="i18n-card-list__title">多语言翻译（{{ locales.length }}）</span>
      <div class="i18n-card-list__add">
        <DictSelect
          v-model="newLocale"
          type="locale"
          placeholder="选择语言"
          style="width: 140px"
          :filterable="true"
        />
        <el-button type="primary" :icon="Plus" @click="addLocale">添加语言</el-button>
      </div>
    </div>

    <el-empty
      v-if="locales.length === 0"
      description="尚未配置任何语言，选择语言后点击「添加语言」"
      :image-size="80"
    />

    <div v-else class="i18n-card-list__body">
      <div v-for="loc in locales" :key="loc" class="i18n-card">
        <div class="i18n-card__header">
          <el-tag type="primary" effect="dark">
            {{ getDictLabel('locale', loc, loc) }}
          </el-tag>
          <span class="i18n-card__code">{{ loc }}</span>
          <el-button
            v-if="deleteable"
            text
            type="danger"
            size="small"
            :icon="Delete"
            class="i18n-card__delete"
            @click="removeLocale(loc)"
          >
            删除
          </el-button>
        </div>

        <el-form label-width="90px" label-position="left">
          <el-form-item v-for="f in fields" :key="f.prop" :label="f.label" :required="f.required">
            <el-input
              v-if="!f.type || f.type === 'input'"
              :model-value="(innerMap[loc]?.[f.prop] as string) ?? ''"
              :placeholder="f.placeholder || `请输入${f.label}`"
              :maxlength="f.maxlength"
              :show-word-limit="!!f.maxlength"
              @update:model-value="(v: string) => updateField(loc, f.prop, v)"
            />
            <el-input
              v-else-if="f.type === 'textarea'"
              :model-value="(innerMap[loc]?.[f.prop] as string) ?? ''"
              type="textarea"
              :rows="f.rows ?? 3"
              :placeholder="f.placeholder || `请输入${f.label}`"
              :maxlength="f.maxlength"
              :show-word-limit="!!f.maxlength"
              @update:model-value="(v: string) => updateField(loc, f.prop, v)"
            />
          </el-form-item>
        </el-form>
      </div>
    </div>
  </div>
</template>

<style scoped lang="less">
.i18n-card-list {
  display: flex;
  flex-direction: column;
  gap: @spacing-md;
}

.i18n-card-list__header {
  display: flex;
  align-items: center;
  justify-content: space-between;
}

.i18n-card-list__title {
  font-weight: 500;
  color: var(--color-text-primary);
}

.i18n-card-list__add {
  display: flex;
  gap: @spacing-sm;
}

.i18n-card-list__body {
  display: flex;
  flex-direction: column;
  gap: @spacing-md;
}

.i18n-card {
  padding: @spacing-md;
  border: 1px solid var(--color-border-light);
  border-radius: @border-radius-base;
  background: var(--color-bg-page);
  transition:
    background-color 0.3s,
    border-color 0.3s;
}

.i18n-card__header {
  display: flex;
  align-items: center;
  gap: @spacing-sm;
  margin-bottom: @spacing-md;
}

.i18n-card__code {
  font-family: 'Fira Code', Consolas, monospace;
  font-size: @font-size-xs;
  color: var(--color-text-secondary);
}

.i18n-card__delete {
  margin-left: auto;
}
</style>
