<script setup lang="ts">
import { materialsApi } from '@/api';
import { getDictLabel } from '@/constants/dict';
import type { FeatureI18n, MaterialFeature, MaterialFeaturePayload } from '@/types';
import { Delete, Plus, Refresh } from '@element-plus/icons-vue';
import { ElMessage, ElMessageBox } from 'element-plus';
import { computed, ref, watch } from 'vue';
import { useRoute, useRouter } from 'vue-router';
import { DictSelect } from '@/components';

interface I18nRow {
  locale: string;
  content: string;
  description: string;
}

const route = useRoute();
const router = useRouter();

const featureId = computed(() => Number(route.params.id));

const loading = ref(false);
const saving = ref(false);
const feature = ref<MaterialFeature | null>(null);

/** 编辑中的语言行 */
const rows = ref<I18nRow[]>([]);

// ! ----- 加载 -----
//#region
const loadFeature = async () => {
  if (!featureId.value || Number.isNaN(featureId.value)) {
    feature.value = null;
    return;
  }

  loading.value = true;
  try {
    const data = await materialsApi.getFeature(featureId.value);
    feature.value = data;
    // 从 i18n map 还原编辑行
    const map = data.i18n || {};
    rows.value = Object.entries(map).map(([locale, item]) => ({
      locale,
      content: item.content || '',
      description: item.description || '',
    }));
  } catch {
    feature.value = null;
    rows.value = [];
  } finally {
    loading.value = false;
  }
};

watch(
  featureId,
  () => {
    if (featureId.value) loadFeature();
  },
  { immediate: true },
);
//#endregion

// ! ----- 添加语言 -----
//#region
const newLocale = ref<string | number | null>(null);

const addLocale = () => {
  const loc = newLocale.value;
  if (loc === null || loc === undefined || loc === '') {
    ElMessage.warning('请选择要添加的语言');
    return;
  }
  const locStr = String(loc);
  if (rows.value.some((r) => r.locale === locStr)) {
    ElMessage.warning('该语言已存在');
    return;
  }
  rows.value.push({ locale: locStr, content: '', description: '' });
  newLocale.value = null;
};

const removeLocale = (index: number) => {
  const row = rows.value[index]!;
  ElMessageBox.confirm(
    `确认删除「${getDictLabel('locale', row.locale, row.locale)}」的翻译？`,
    '删除确认',
    { confirmButtonText: '删除', cancelButtonText: '取消', type: 'warning' },
  )
    .then(() => {
      rows.value.splice(index, 1);
    })
    .catch(() => {});
};
//#endregion

// ! ----- 保存 -----
//#region
const onSave = async () => {
  if (!feature.value) return;

  // 校验：每行 content 必填
  for (const r of rows.value) {
    if (!r.content.trim()) {
      ElMessage.warning(`语言 ${getDictLabel('locale', r.locale, r.locale)} 的内容不能为空`);
      return;
    }
  }

  // 组装 i18n map
  const i18n: Record<string, FeatureI18n> = {};
  for (const r of rows.value) {
    i18n[r.locale] = {
      content: r.content.trim(),
      description: r.description.trim() || null,
    };
  }

  // 全量 payload：保留主字段，替换 i18n
  const payload: MaterialFeaturePayload = {
    content: feature.value.content,
    iconUrl: feature.value.iconUrl,
    detailUrl: feature.value.detailUrl,
    sortOrder: feature.value.sortOrder,
    i18n,
  };

  saving.value = true;
  try {
    await materialsApi.updateFeature(feature.value.id, payload);
    ElMessage.success('翻译已保存');
    await loadFeature();
  } finally {
    saving.value = false;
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
        <el-button :icon="Refresh" :loading="loading" @click="loadFeature">重新加载</el-button>
      </template>
    </el-page-header>

    <template v-if="feature">
      <!-- 基础信息 -->
      <el-card class="info-card">
        <template #header>
          <div class="card-header">
            <span>特性主信息</span>
          </div>
        </template>
        <el-descriptions :column="3" border size="small">
          <el-descriptions-item label="特性 ID">{{ feature.id }}</el-descriptions-item>
          <el-descriptions-item label="主内容" :span="2">{{
            feature.content
          }}</el-descriptions-item>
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
          <el-descriptions-item label="详情链接" :span="1">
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
        <template #header>
          <div class="card-header">
            <span>多语言翻译（{{ rows.length }}）</span>
            <div class="header-actions">
              <dict-select
                v-model="newLocale"
                type="locale"
                placeholder="选择语言"
                style="width: 140px"
              />
              <el-button type="primary" :icon="Plus" @click="addLocale">添加语言</el-button>
            </div>
          </div>
        </template>

        <el-empty
          v-if="rows.length === 0"
          description="尚未配置任何语言，选择语言后点击「添加语言」"
          :image-size="80"
        />

        <div v-else class="i18n-rows">
          <div v-for="(row, i) in rows" :key="row.locale" class="i18n-row">
            <div class="i18n-row__header">
              <el-tag type="primary" effect="dark">
                {{ getDictLabel('locale', row.locale, row.locale) }}
              </el-tag>
              <span class="i18n-row__code">{{ row.locale }}</span>
              <el-button
                text
                type="danger"
                size="small"
                :icon="Delete"
                class="i18n-row__delete"
                @click="removeLocale(i)"
              >
                删除
              </el-button>
            </div>
            <el-form label-width="80px" label-position="left">
              <el-form-item label="内容" required>
                <el-input
                  v-model="row.content"
                  placeholder="该语言的特性内容"
                  maxlength="100"
                  show-word-limit
                />
              </el-form-item>
              <el-form-item label="描述">
                <el-input
                  v-model="row.description"
                  type="textarea"
                  :rows="3"
                  placeholder="该语言的特性描述（可选）"
                  maxlength="500"
                  show-word-limit
                />
              </el-form-item>
            </el-form>
          </div>
        </div>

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

  .header-actions {
    display: flex;
    gap: @spacing-sm;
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

  .i18n-rows {
    display: flex;
    flex-direction: column;
    gap: @spacing-md;
  }

  .i18n-row {
    padding: @spacing-md;
    border: 1px solid var(--color-border-light);
    border-radius: @border-radius-base;
    background: var(--color-bg-page);
    transition:
      background-color 0.3s,
      border-color 0.3s;

    &__header {
      display: flex;
      align-items: center;
      gap: @spacing-sm;
      margin-bottom: @spacing-md;
    }

    &__code {
      font-family: 'Fira Code', Consolas, monospace;
      font-size: @font-size-xs;
      color: var(--color-text-secondary);
    }

    &__delete {
      margin-left: auto;
    }
  }

  .i18n-footer {
    display: flex;
    justify-content: flex-end;
    gap: @spacing-sm;
    margin-top: @spacing-md;
  }
}
</style>
