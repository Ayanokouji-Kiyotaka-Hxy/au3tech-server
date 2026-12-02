<script setup lang="ts">
import { assetsApi } from '@/api';
import { DictTag, I18nCardList, type I18nField } from '@/components';
import { useI18nConfig } from '@/composables/useI18nConfig';
import type { AssetI18n, DesignAsset, DesignAssetPayload } from '@/types';
import { formatSize, formatTime } from '@/utils/tools';
import { Refresh } from '@element-plus/icons-vue';
import { ElMessage } from 'element-plus';
import { computed, useTemplateRef } from 'vue';
import { useRoute, useRouter } from 'vue-router';

const route = useRoute();
const router = useRouter();

const assetId = computed(() => Number(route.params.id));
const cardListRef = useTemplateRef('cardListRef');

const i18nFields: I18nField[] = [
  { prop: 'name', label: '名称', type: 'input', required: true, maxlength: 100 },
];

const {
  loading,
  saving,
  data: asset,
  i18nMap,
  load,
  save,
} = useI18nConfig<DesignAsset>({
  resourceId: assetId,
  loader: assetsApi.getAsset,
  extractI18n: (data) => {
    const map = data.i18n || {};
    const normalized: Record<string, Record<string, unknown>> = {};

    for (const [loc, item] of Object.entries(map)) normalized[loc] = { name: item.name || '' };

    return normalized;
  },
  buildPayload: (data, i18n) => {
    const normalized: Record<string, AssetI18n> = {};
    for (const [loc, val] of Object.entries(i18n))
      normalized[loc] = { name: String(val.name || '').trim() };

    const payload: DesignAssetPayload = {
      name: data.name,
      fileURL: data.fileURL,
      tagIds: data.tagIds,
      thumbnail: data.thumbnail,
      metadata: data.metadata,
      i18n: normalized,
    };

    return payload;
  },
  saver: (id, payload) => assetsApi.updateAsset(id, payload as DesignAssetPayload),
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
  router.push({ name: 'Assets' });
};
</script>

<template>
  <div v-loading="loading" class="i18n-page">
    <el-page-header @back="goBack">
      <template #content>
        <span class="page-title">素材国际化{{ asset ? `：${asset.name}` : '' }}</span>
      </template>
      <template #extra>
        <el-button :icon="Refresh" :loading="loading" @click="load">重新加载</el-button>
      </template>
    </el-page-header>

    <template v-if="asset">
      <el-card class="info-card">
        <template #header>
          <div class="card-header"><span>素材主信息</span></div>
        </template>
        <el-descriptions :column="3" border size="small">
          <el-descriptions-item label="素材 ID">{{ asset.id }}</el-descriptions-item>
          <el-descriptions-item label="名称">{{ asset.name }}</el-descriptions-item>
          <el-descriptions-item label="类型">
            <dict-tag type="assetType" :value="asset.type" />
          </el-descriptions-item>
          <el-descriptions-item label="缩略图">
            <el-image
              v-if="asset.thumbnail"
              :src="asset.thumbnail"
              fit="cover"
              class="thumb-preview"
              :preview-src-list="[asset.thumbnail]"
              preview-teleported
            />
            <span v-else class="placeholder">—</span>
          </el-descriptions-item>
          <el-descriptions-item label="大小">
            {{ formatSize(asset.size) }}
          </el-descriptions-item>
          <el-descriptions-item label="创建时间">
            {{ formatTime(asset.createdAt) }}
          </el-descriptions-item>
          <el-descriptions-item label="文件地址" :span="3">
            <el-link
              v-if="asset.fileURL"
              :href="asset.fileURL"
              target="_blank"
              type="primary"
              :underline="false"
            >
              {{ asset.fileURL }}
            </el-link>
            <span v-else class="placeholder">—</span>
          </el-descriptions-item>
        </el-descriptions>
      </el-card>

      <el-card class="i18n-card">
        <i18n-card-list ref="cardListRef" v-model="i18nMap" :fields="i18nFields" />
        <div class="i18n-footer">
          <el-button :disabled="saving" @click="goBack">返回列表</el-button>
          <el-button type="primary" :loading="saving" @click="onSave">保存翻译</el-button>
        </div>
      </el-card>
    </template>

    <el-empty v-else-if="!loading" description="素材不存在或已被删除" :image-size="100">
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
  .thumb-preview {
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
