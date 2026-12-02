<script setup lang="ts">
import { computed, useTemplateRef } from 'vue';
import { useRoute, useRouter } from 'vue-router';
import { ElMessage } from 'element-plus';
import { Refresh } from '@element-plus/icons-vue';
import { I18nCardList } from '@/components';
import type { I18nField } from '@/components/I18nCardList/types';
import * as assetsApi from '@/api/assets';
import { useI18nConfig } from '@/composables/useI18nConfig';
import type { AssetTag, AssetTagPayload, AssetTagI18n } from '@/types';
import { formatTime } from '@/utils/tools';

const route = useRoute();
const router = useRouter();

const tagId = computed(() => Number(route.params.id));
const cardListRef = useTemplateRef('cardListRef');

const i18nFields: I18nField[] = [
  { prop: 'name', label: '标签名', type: 'input', required: true, maxlength: 20 },
];

const {
  loading,
  saving,
  data: tag,
  i18nMap,
  load,
  save,
} = useI18nConfig<AssetTag>({
  resourceId: tagId,
  loader: assetsApi.getTag,
  extractI18n: (data) => {
    const map = data.i18n || {};
    const normalized: Record<string, Record<string, unknown>> = {};
    for (const [loc, item] of Object.entries(map)) {
      normalized[loc] = { name: item.name || '' };
    }
    return normalized;
  },
  buildPayload: (data, i18n) => {
    const normalized: Record<string, AssetTagI18n> = {};
    for (const [loc, val] of Object.entries(i18n)) {
      normalized[loc] = { name: String(val.name ?? '').trim() };
    }
    const payload: AssetTagPayload = {
      name: data.name,
      i18n: normalized,
    };
    return payload;
  },
  saver: (id, payload) => assetsApi.updateTag(id, payload as AssetTagPayload),
});

const onSave = async () => {
  if (!cardListRef.value?.validate()) return;
  const ok = await save();
  if (ok) {
    ElMessage.success('翻译已保存');
    await load();
  }
};

const goBack = () => {
  router.push({ name: 'AssetTags' });
};
</script>

<template>
  <div v-loading="loading" class="i18n-page">
    <el-page-header @back="goBack">
      <template #content>
        <span class="page-title">标签国际化{{ tag ? `：${tag.name}` : '' }}</span>
      </template>
      <template #extra>
        <el-button :icon="Refresh" :loading="loading" @click="load">重新加载</el-button>
      </template>
    </el-page-header>

    <template v-if="tag">
      <el-card class="info-card">
        <template #header>
          <div class="card-header"><span>标签主信息</span></div>
        </template>
        <el-descriptions :column="3" border size="small">
          <el-descriptions-item label="标签 ID">{{ tag.id }}</el-descriptions-item>
          <el-descriptions-item label="名称">{{ tag.name }}</el-descriptions-item>
          <el-descriptions-item label="创建时间">
            {{ formatTime(tag.createdAt) }}
          </el-descriptions-item>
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

    <el-empty v-else-if="!loading" description="标签不存在或已被删除" :image-size="100">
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
}
</style>
