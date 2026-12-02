<script setup lang="ts">
import { materialsApi } from '@/api';
import { I18nCardList, type I18nField } from '@/components';
import { useI18nConfig } from '@/composables/useI18nConfig';
import type { FeatureI18n, MaterialFeature, MaterialFeaturePayload } from '@/types';
import { Refresh } from '@element-plus/icons-vue';
import { ElMessage } from 'element-plus';
import { computed, useTemplateRef } from 'vue';
import { useRoute, useRouter } from 'vue-router';

const route = useRoute();
const router = useRouter();

const featureId = computed(() => Number(route.params.id));
const cardListRef = useTemplateRef('cardListRef');

/** 每个语言要编辑的字段 */
const i18nFields: I18nField[] = [
  { prop: 'content', label: '内容', type: 'input', required: true, maxlength: 100 },
  { prop: 'description', label: '描述', type: 'textarea', rows: 3, maxlength: 500 },
];

const {
  loading,
  saving,
  data: feature,
  i18nMap,
  load,
  save,
} = useI18nConfig<MaterialFeature>({
  resourceId: featureId,
  loader: materialsApi.getFeature,
  extractI18n: (data) => {
    const map = data.i18n || {};
    const normalized: Record<string, Record<string, unknown>> = {};
    for (const [locale, item] of Object.entries(map)) {
      normalized[locale] = {
        content: item.content || '',
        description: item.description || '',
      };
    }
    return normalized;
  },
  buildPayload: (data, i18n) => {
    const normalized: Record<string, FeatureI18n> = {};
    for (const [locale, val] of Object.entries(i18n)) {
      normalized[locale] = {
        content: String(val.content ?? '').trim(),
        description: String(val.description ?? '').trim() || null,
      };
    }
    const payload: MaterialFeaturePayload = {
      content: data.content,
      iconUrl: data.iconUrl,
      detailUrl: data.detailUrl,
      sortOrder: data.sortOrder,
      i18n: normalized,
    };
    return payload;
  },
  saver: (id, payload) => materialsApi.updateFeature(id, payload as MaterialFeaturePayload),
});

// ! ----- 保存 -----
//#region
const onSave = async () => {
  if (!cardListRef.value?.validate()) return;
  const ok = await save();
  if (ok) {
    ElMessage.success('翻译已保存');
    await load();
  }
};
//#endregion

// ! ----- 导航 -----
//#region
const goBack = () => {
  router.push({ name: 'MaterialFeatures' });
};
//#endregion
</script>

<template>
  <div v-loading="loading" class="i18n-page">
    <el-page-header @back="goBack">
      <template #content>
        <span class="page-title"> 特性国际化{{ feature ? `:${feature.content}` : '' }} </span>
      </template>
      <template #extra>
        <el-button :icon="Refresh" :loading="loading" @click="load">重新加载</el-button>
      </template>
    </el-page-header>

    <template v-if="feature">
      <!-- 基础信息 -->
      <el-card class="info-card">
        <template #header>
          <div class="card-header"><span>特性主信息</span></div>
        </template>
        <el-descriptions :column="3" border size="small">
          <el-descriptions-item label="特性 ID">{{ feature.id }}</el-descriptions-item>
          <el-descriptions-item label="主内容" :span="2">
            {{ feature.content }}
          </el-descriptions-item>
          <el-descriptions-item label="图标" :span="1">
            <el-image
              v-if="feature.iconUrl"
              :src="feature.iconUrl"
              fit="contain"
              class="icon-preview"
            />
            <span v-else class="placeholder">—</span>
          </el-descriptions-item>
          <el-descriptions-item label="排序">{{ feature.sortOrder }}</el-descriptions-item>
          <el-descriptions-item label="详情链接">
            <el-link
              v-if="feature.detailUrl"
              :href="feature.detailUrl"
              target="_blank"
              type="primary"
              :underline="false"
            >
              {{ feature.detailUrl }}
            </el-link>
            <span v-else class="placeholder">—</span>
          </el-descriptions-item>
        </el-descriptions>
      </el-card>

      <!-- 翻译配置 -->
      <el-card class="i18n-card">
        <i18n-card-list ref="cardListRef" v-model="i18nMap" :fields="i18nFields" />
        <div class="i18n-footer">
          <el-button :disabled="saving" @click="goBack">返回列表</el-button>
          <el-button type="primary" :loading="saving" @click="onSave">保存翻译</el-button>
        </div>
      </el-card>
    </template>

    <el-empty v-else-if="!loading" description="特性不存在或已被删除" :image-size="100">
      <el-button type="primary" @click="goBack">返回列表</el-button>
    </el-empty>
  </div>
</template>

<style lang="less" scoped>
.i18n-page {
  display: flex;
  flex-direction: column;
  gap: @spacing-md;
  padding: @spacing-md;
  min-height: 400px;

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

  .icon-preview {
    width: 40px;
    height: 40px;
    display: inline-block;
    border-radius: @border-radius-small;
    background: var(--color-bg-page);
  }

  .placeholder {
    color: var(--color-text-placeholder);
    font-size: @font-size-sm;
  }

  .i18n-footer {
    display: flex;
    justify-content: flex-end;
    gap: @spacing-sm;
    margin-top: @spacing-md;
  }
}
</style>
