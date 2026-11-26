<script setup lang="ts">
import { computed, useTemplateRef } from 'vue';
import { useRoute, useRouter } from 'vue-router';
import { ElMessage } from 'element-plus';
import { Refresh } from '@element-plus/icons-vue';
import { I18nCardList } from '@/components';
import type { I18nField } from '@/components/I18nCardList/types';
import * as materialsApi from '@/api/materials';
import { useI18nConfig } from '@/composables/useI18nConfig';
import type { CategoryI18n, MaterialCategory, MaterialCategoryPayload } from '@/types';
import { useAuthStore } from '@/stores';

const route = useRoute();
const router = useRouter();

const authStore = useAuthStore();

const categoryId = computed(() => Number(route.params.id));
const cardListRef = useTemplateRef('cardListRef');

const i18nFields: I18nField[] = [
  { prop: 'name', label: '名称', type: 'input', required: true, maxlength: 100 },
];

const {
  loading,
  saving,
  data: category,
  i18nMap,
  load,
  save,
} = useI18nConfig<MaterialCategory>({
  resourceId: categoryId,
  loader: materialsApi.getCategory,
  extractI18n: (data) => {
    const map = data.i18n || {};
    const normalized: Record<string, Record<string, unknown>> = {};
    for (const [loc, item] of Object.entries(map)) {
      normalized[loc] = { name: item.name || '' };
    }
    return normalized;
  },
  buildPayload: (data, i18n) => {
    const normalized: Record<string, CategoryI18n> = {};
    for (const [loc, val] of Object.entries(i18n)) {
      normalized[loc] = { name: String(val.name ?? '').trim() };
    }
    const payload: MaterialCategoryPayload = {
      parentId: data.parentId,
      name: data.name,
      sortOrder: data.sortOrder,
      source: authStore.user?.role ?? 'user',
      vendorKey: data.vendorKey,
      i18n: normalized,
    };
    return payload;
  },
  saver: (id, payload) => materialsApi.updateCategory(id, payload as MaterialCategoryPayload),
});

async function onSave() {
  if (!cardListRef.value?.validate()) return;
  const ok = await save();
  if (ok) {
    ElMessage.success('翻译已保存');
    await load();
  }
}

function goBack() {
  router.push({ name: 'MaterialCategories' });
}

function formatTime(t: string): string {
  if (!t) return '—';
  const d = new Date(t);
  if (Number.isNaN(d.getTime())) return t;
  const pad = (n: number) => String(n).padStart(2, '0');
  return `${d.getFullYear()}-${pad(d.getMonth() + 1)}-${pad(d.getDate())} ${pad(d.getHours())}:${pad(d.getMinutes())}`;
}
</script>

<template>
  <div v-loading="loading" class="i18n-page">
    <el-page-header @back="goBack">
      <template #content>
        <span class="page-title">分类国际化{{ category ? `：${category.name}` : '' }}</span>
      </template>
      <template #extra>
        <el-button :icon="Refresh" :loading="loading" @click="load">重新加载</el-button>
      </template>
    </el-page-header>

    <template v-if="category">
      <el-card class="info-card">
        <template #header>
          <div class="card-header"><span>分类主信息</span></div>
        </template>
        <el-descriptions :column="3" border size="small">
          <el-descriptions-item label="分类 ID">{{ category.id }}</el-descriptions-item>
          <el-descriptions-item label="名称">{{ category.name }}</el-descriptions-item>
          <el-descriptions-item label="slug">{{ category.slug }}</el-descriptions-item>
          <el-descriptions-item label="父分类">
            {{ category.parentId ?? '根分类' }}
          </el-descriptions-item>
          <el-descriptions-item label="排序">{{ category.sortOrder }}</el-descriptions-item>
          <el-descriptions-item label="来源">{{ category.source || '—' }}</el-descriptions-item>
          <el-descriptions-item label="vendorKey">
            {{ category.vendorKey || '—' }}
          </el-descriptions-item>
          <el-descriptions-item label="创建时间">{{
            formatTime(category.createdAt)
          }}</el-descriptions-item>
          <el-descriptions-item label="更新时间">{{
            formatTime(category.updatedAt)
          }}</el-descriptions-item>
        </el-descriptions>
      </el-card>

      <el-card class="i18n-card">
        <I18nCardList ref="cardListRef" v-model="i18nMap" :fields="i18nFields" />
        <div class="i18n-footer">
          <el-button :disabled="saving" @click="goBack">返回列表</el-button>
          <el-button type="primary" :loading="saving" @click="onSave">保存翻译</el-button>
        </div>
      </el-card>
    </template>

    <el-empty v-else-if="!loading" description="分类不存在或已被删除" :image-size="100">
      <el-button type="primary" @click="goBack">返回列表</el-button>
    </el-empty>
  </div>
</template>

<style scoped lang="less">
.i18n-page {
  display: flex;
  flex-direction: column;
  gap: @spacing-md;
  padding: @spacing-md;
  min-height: 400px;
}
.page-title {
  font-size: @font-size-lg;
  font-weight: 500;
  color: var(--color-text-primary);
}
.card-header {
  display: flex;
  align-items: center;
  justify-content: space-between;
}
.i18n-footer {
  display: flex;
  justify-content: flex-end;
  gap: @spacing-sm;
  margin-top: @spacing-md;
}
</style>
