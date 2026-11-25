<script setup lang="ts">
import { computed, useTemplateRef } from 'vue';
import { useRoute, useRouter } from 'vue-router';
import { ElMessage } from 'element-plus';
import { Refresh } from '@element-plus/icons-vue';
import { I18nCardList } from '@/components';
import type { I18nField } from '@/components/I18nCardList/types';
import * as materialsApi from '@/api/materials';
import { useI18nConfig } from '@/composables/useI18nConfig';
import type { Material, MaterialI18n, MaterialPayload, MaterialSchemePayload } from '@/types';

const route = useRoute();
const router = useRouter();

const materialId = computed(() => Number(route.params.id));
const cardListRef = useTemplateRef('cardListRef');

const i18nFields: I18nField[] = [
  { prop: 'name', label: '名称', type: 'input', required: true, maxlength: 100 },
];

/** 方案转 payload：保留全部方案，避免 PUT 全量覆盖时误删 */
function schemesToPayload(schemes?: Material['schemes']): MaterialSchemePayload[] {
  if (!schemes || schemes.length === 0) return [];
  return schemes.map((s) => ({
    schemeName: s.schemeName,
    machineId: s.machineId,
    modeId: s.modeId,
    processType: s.processType,
    laserType: s.laserType,
    isDefault: s.isDefault,
    paramsList: s.paramsList,
  }));
}

const {
  loading,
  saving,
  data: material,
  i18nMap,
  load,
  save,
} = useI18nConfig<Material>({
  resourceId: materialId,
  loader: materialsApi.getMaterial,
  extractI18n: (data) => {
    const map = data.i18n || {};
    const normalized: Record<string, Record<string, unknown>> = {};
    for (const [loc, item] of Object.entries(map)) {
      normalized[loc] = { name: item.name || '' };
    }
    return normalized;
  },
  buildPayload: (data, i18n) => {
    const normalized: Record<string, MaterialI18n> = {};
    for (const [loc, val] of Object.entries(i18n)) {
      normalized[loc] = { name: String(val.name ?? '').trim() };
    }
    const payload: MaterialPayload = {
      categoryId: data.categoryId,
      source: data.source,
      name: data.name,
      brand: data.brand,
      coverImageRef: data.coverImageRef,
      thicknessMm: data.thicknessMm,
      characteristics: data.characteristics,
      featureIds: data.featureIds,
      schemes: schemesToPayload(data.schemes),
      i18n: normalized,
    };
    return payload;
  },
  saver: (id, payload) => materialsApi.updateMaterial(id, payload as MaterialPayload),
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
  router.push({ name: 'Materials' });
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
        <span class="page-title">材料国际化{{ material ? `：${material.name}` : '' }}</span>
      </template>
      <template #extra>
        <el-button :icon="Refresh" :loading="loading" @click="load">重新加载</el-button>
      </template>
    </el-page-header>

    <template v-if="material">
      <el-card class="info-card">
        <template #header>
          <div class="card-header"><span>材料主信息</span></div>
        </template>
        <el-descriptions :column="3" border size="small">
          <el-descriptions-item label="材料 ID">{{ material.id }}</el-descriptions-item>
          <el-descriptions-item label="名称">{{ material.name }}</el-descriptions-item>
          <el-descriptions-item label="品牌">{{ material.brand || '—' }}</el-descriptions-item>
          <el-descriptions-item label="分类 ID">{{ material.categoryId }}</el-descriptions-item>
          <el-descriptions-item label="厚度">
            {{ material.thicknessMm != null ? `${material.thicknessMm} mm` : '—' }}
          </el-descriptions-item>
          <el-descriptions-item label="来源">{{ material.source || '—' }}</el-descriptions-item>
          <el-descriptions-item label="创建时间">{{
            formatTime(material.createdAt)
          }}</el-descriptions-item>
          <el-descriptions-item label="更新时间">{{
            formatTime(material.updatedAt)
          }}</el-descriptions-item>
          <el-descriptions-item label="方案数">{{ material.schemeCount }}</el-descriptions-item>
          <el-descriptions-item label="封面" :span="3">
            <el-image
              v-if="material.coverImageRef"
              :src="material.coverImageRef"
              fit="contain"
              class="cover-preview"
              :preview-src-list="[material.coverImageRef]"
              preview-teleported
            />
            <span v-else class="placeholder">—</span>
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

    <el-empty v-else-if="!loading" description="材料不存在或已被删除" :image-size="100">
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
.cover-preview {
  width: 60px;
  height: 60px;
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
</style>
