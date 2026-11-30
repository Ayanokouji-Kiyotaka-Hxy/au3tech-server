<script setup lang="ts">
import {
  BatchActionBar,
  DictTag,
  ProTable,
  UploadButton,
  type FormField,
  type ProTableColumn,
  type SearchField,
} from '@/components';
import type { AssetTag, DesignAsset, DesignAssetPayload } from '@/types';
import * as assetsApi from '@/api/assets';
import { computed, onMounted, ref, useTemplateRef } from 'vue';
import { Delete, Edit, Plus, PriceTag, Setting } from '@element-plus/icons-vue';
import FormDialog from '@/components/FormDialog/FormDialog.vue';
import { ElMessage, ElMessageBox } from 'element-plus';
import { formatSize, formatTime, localeLabel } from '@/utils/tools';
import { useRouter } from 'vue-router';
import JsonEditor from '@/components/JsonEditor/JsonEditor.vue';

const router = useRouter();

// ! ----- 标签数据 -----
const tagList = ref<AssetTag[]>([]);
const tagLoading = ref(false);

const loadTags = async () => {
  tagLoading.value = true;
  try {
    tagList.value = await assetsApi.listTags();
  } catch {
    tagList.value = [];
  } finally {
    tagLoading.value = false;
  }
};

const tagOptions = computed(() => tagList.value.map((t) => ({ label: t.name, value: t.id })));

// ! ----- ProTable 配置 -----
//#region
const proTableRef = useTemplateRef('proTableRef');
const columns: ProTableColumn<DesignAsset>[] = [
  { type: 'index', label: '#', width: 60, align: 'center' },
  { prop: 'thumbnail', label: '缩略图', width: 90, align: 'center', slot: 'thumbnail' },
  { prop: 'name', label: '名称', minWidth: 180, showOverflowTooltip: true },
  { prop: 'type', label: '类型', width: 100, slot: 'type' },
  { prop: 'size', label: '大小', width: 100, formatter: (r) => formatSize(r.size) },
  { prop: 'tagIds', label: '标签', minWidth: 200, slot: 'tags' },
  { prop: 'locale', label: '国际化', width: 160, slot: 'locale' },
  { prop: 'createdAt', label: '创建时间', width: 180, formatter: (r) => formatTime(r.createdAt) },
  { label: '操作', width: 300, fixed: 'right', align: 'center', slot: 'actions' },
];

const searchFields = computed<SearchField[]>(() => [
  { prop: 'keyword', label: '关键词', type: 'input' },
  { prop: 'type', label: '类型', type: 'select', dictType: 'assetType' },
  {
    prop: 'tagIds',
    label: '标签',
    type: 'select',
    multiple: true,
    options: tagOptions.value,
    defaultValue: [],
  },
  { prop: 'locale', label: '语言', type: 'select', dictType: 'locale', defaultValue: 'zh' },
]);

const goTagsPage = () => {
  router.push({ name: 'AssetTags' });
};
//#endregion

// ! ----- 素材新增编辑 -----
//#region
const assetDialogRef = useTemplateRef('assetDialogRef');

const assetFields = computed<FormField[]>(() => [
  {
    prop: 'name',
    label: '名称',
    rules: [
      { required: true, message: '请输入素材名称', trigger: 'blur' },
      { max: 100, message: '不超过 100 个字符', trigger: 'blur' },
    ],
    span: 24,
  },
  {
    prop: 'fileURL',
    label: '素材文件',
    type: 'slot',
    slot: 'field-fileURL',
    rules: [{ required: true, message: '请上传素材文件', trigger: 'change' }],
    span: 12,
  },
  {
    prop: 'thumbnail',
    label: '缩略图',
    type: 'slot',
    slot: 'field-thumbnail',
    span: 12,
  },
  {
    prop: 'tagIds',
    label: '标签',
    type: 'slot',
    slot: 'field-tagIds',
    defaultValue: [],
  },
  {
    prop: 'metadata',
    label: '扩展信息',
    type: 'slot',
    slot: 'field-metadata',
    defaultValue: null,
  },
]);

const onSubmitAsset = async (
  data: DesignAssetPayload,
  ctx: { mode: 'create' | 'edit'; original?: DesignAsset },
) => {
  const payload: DesignAssetPayload = {
    name: data.name,
    fileURL: data.fileURL,
    tagIds: data.tagIds || [],
    thumbnail: data.thumbnail || null,
  };

  if (ctx.mode === 'create') await assetsApi.createAsset(payload);
  else if (ctx.original) await assetsApi.updateAsset(ctx.original.id, payload);

  await proTableRef.value?.refresh();
  await loadTags();
};

const openCreateAsset = () => {
  assetDialogRef.value?.open('create');
};

const openEditAsset = (row: DesignAsset) => {
  assetDialogRef.value?.open('edit', row);
};

const onDeleteAsset = async (row: DesignAsset) => {
  try {
    await ElMessageBox.confirm(`确认删除素材 [${row.name}] ?`, '删除确认', {
      confirmButtonText: '删除',
      cancelButtonText: '取消',
      type: 'warning',
    });
  } catch {
    return;
  }

  await assetsApi.deleteAsset(row.id);
  ElMessage.success('删除成功');
  await proTableRef.value?.refresh();
};
//#endregion

// ! ----- 批量删除 -----
//#region
const BATCH_DELETE_MAX = 200;
const BATCH_DELETE_CONCURRENCY = 5;
const batchDeleting = ref(false);

const resolveDeleteError = (reason: unknown) => {
  const response = (reason as { response?: { data?: { error?: string } } })?.response;
  if (response?.data?.error) return response.data.error;
  if (reason instanceof Error && reason.message) return reason.message;
  return '删除失败';
};

const onBatchDelete = async (selected: DesignAsset[]) => {
  if (selected.length === 0 || batchDeleting.value) return;

  if (selected.length > BATCH_DELETE_MAX) {
    ElMessage.warning(`单次最多批量删除 ${BATCH_DELETE_MAX} 个素材，请缩小选择范围后重试`);
    return;
  }

  try {
    await ElMessageBox.confirm(
      `确认删除选中的 ${selected.length} 个素材？此操作不可撤销。`,
      '批量删除确认',
      {
        confirmButtonText: '删除',
        cancelButtonText: '取消',
        type: 'warning',
      },
    );
  } catch {
    return;
  }

  batchDeleting.value = true;
  try {
    const succeeded: string[] = [];
    const failed: string[] = [];

    for (let i = 0; i < selected.length; i += BATCH_DELETE_CONCURRENCY) {
      const chunk = selected.slice(i, i + BATCH_DELETE_CONCURRENCY);
      const results = await Promise.allSettled(
        chunk.map((row) => assetsApi.deleteAsset(row.id, { slient: true })),
      );

      results.forEach((result, index) => {
        const row = chunk[index]!;
        const label = row.name || `#${row.id}`;
        if (result.status === 'fulfilled') succeeded.push(label);
        else failed.push(`${label}（${resolveDeleteError(result.reason)}）`);
      });
    }

    proTableRef.value?.clearSelection();
    await proTableRef.value?.refresh();

    if (failed.length === 0) {
      ElMessage.success(`已删除 ${succeeded.length} 个素材`);
      return;
    }

    const detail = failed.slice(0, 5).join('；');
    const more = failed.length > 5 ? '；……' : '';
    await ElMessageBox.alert(
      `成功删除 ${succeeded.length} 个，失败 ${failed.length} 个。失败项：${detail}${more}`,
      '批量删除结果',
      {
        confirmButtonText: '知道了',
        type: 'warning',
      },
    );
  } finally {
    batchDeleting.value = false;
  }
};
//#endregion

const goI18n = (row: DesignAsset) => {
  router.push({ name: 'AssetI18n', params: { id: row.id } });
};

onMounted(() => {
  loadTags();
});
</script>

<template>
  <div class="assets-page">
    <ProTable
      ref="proTableRef"
      :columns="columns"
      :request="assetsApi.listAssets"
      :search-fields="searchFields"
      :selectable="true"
    >
      <!-- 工具栏 -->
      <template #toolbar>
        <el-button type="primary" :icon="Plus" @click="openCreateAsset">新建素材</el-button>
        <el-button :icon="PriceTag" @click="goTagsPage">标签管理</el-button>
      </template>

      <!-- 批量操作栏 -->
      <template #selection-bar="{ count, selected, clear }">
        <BatchActionBar :count="count" :loading="batchDeleting" @clear="clear">
          <el-button
            text
            type="danger"
            :icon="Delete"
            :loading="batchDeleting"
            @click="onBatchDelete(selected)"
          >
            批量删除
          </el-button>
        </BatchActionBar>
      </template>

      <!-- 缩略图列 -->
      <template #col-thumbnail="{ row }">
        <el-image
          v-if="row.thumbnail"
          :src="row.thumbnail"
          :preview-src-list="[row.thumbnail]"
          fit="cover"
          class="thumb"
          preview-teleported
          hide-on-click-modal
        />
        <span v-else class="placeholder">-</span>
      </template>

      <!-- 类型列 -->
      <template #col-type="{ row }">
        <DictTag type="assetType" :value="row.type" />
      </template>

      <!-- 标签列 -->
      <template #col-tags="{ row }">
        <el-space v-if="row.tagIds && row.tagIds.length > 0" :size="4" wrap>
          <el-tag v-for="tid in row.tagIds" :key="tid" size="small" effect="plain" type="info">
            {{ tagList.find((t) => t.id === tid)?.name ?? `#${tid}` }}
          </el-tag>
        </el-space>
        <span v-else class="placeholder">-</span>
      </template>

      <template #col-locale="{ row }">
        <el-space v-if="row.locale && row.locale.length > 0" :size="4" wrap>
          <el-tag v-for="loc in row.locale" :key="loc" size="small" effect="plain" type="primary">
            {{ localeLabel(loc) }}
          </el-tag>
        </el-space>
        <span v-else class="placeholder">仅主名称</span>
      </template>

      <!-- 操作列 -->
      <template #col-actions="{ row }">
        <el-button text type="primary" :icon="Edit" @click="openEditAsset(row)">编辑</el-button>
        <el-button text type="warning" :icon="Setting" @click="goI18n(row)">国际化</el-button>
        <el-button text type="danger" :icon="Delete" @click="onDeleteAsset(row)">删除</el-button>
      </template>
    </ProTable>

    <!-- 素材表单弹窗 -->
    <FormDialog
      ref="assetDialogRef"
      title="素材"
      :fields="assetFields"
      :submit-handler="onSubmitAsset"
      width="900px"
    >
      <template #field-fileURL="{ model }">
        <UploadButton v-model="model.fileURL" :size="120" />
      </template>

      <template #field-thumbnail="{ model }">
        <UploadButton v-model="model.thumbnail" :size="100" :show-tip="false" />
      </template>

      <template #field-tagIds="{ model }">
        <el-select
          v-model="model.tagIds"
          multiple
          filterable
          collapse-tags
          collapse-tags-tooltip
          :max-collapse-tags="4"
          placeholder="选择标签"
          style="width: 100%"
          :loading="tagLoading"
        >
          <el-option v-for="t in tagList" :key="t.id" :label="t.name" :value="t.id" />
        </el-select>
      </template>

      <template #field-metadata="{ model }">
        <Json-editor v-model="model.metadata" :rows="4" placeholder="可选，任意 JSON 结构" />
      </template>
    </FormDialog>
  </div>
</template>

<style lang="less" scoped>
.assets-page {
  display: flex;
  flex-direction: column;
  gap: @spacing-md;

  .thumb {
    width: 44px;
    height: 44px;
    border-radius: @border-radius-base;
    display: block;
  }

  .placeholder {
    color: var(--color-text-placeholder);
    font-size: @font-size-sm;
  }
}
</style>
