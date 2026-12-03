<script setup lang="ts">
import { materialsApi } from '@/api';
import { checkBatchLimit, runBatch, showBatchResult, type BatchFailure } from '@/utils/batch';
import {
  BatchActionBar,
  ListExport,
  ProTable,
  FormDialog,
  I18nNameFields,
  UploadButton,
  type ProTableColumn,
  type SearchField,
  type FormField,
  OverflowTooltip,
} from '@/components';
import type { MaterialFeature, MaterialFeaturePayload } from '@/types';
import { confirmDeleteWithReferences, sumReferences } from '@/utils/delete-reference';
import { formatTime, localeLabel } from '@/utils/tools';
import type { ExportColumn } from '@/utils/export';
import {
  CopyDocument,
  Delete,
  Download,
  Edit,
  MoreFilled,
  Plus,
  Setting,
} from '@element-plus/icons-vue';
import { ElMessage, ElMessageBox } from 'element-plus';
import { ref, useTemplateRef } from 'vue';
import { useRouter } from 'vue-router';

const router = useRouter();

// ! ----- ProTable配置 -----
//#region
const proTableRef = useTemplateRef('proTableRef');
const listExportRef = useTemplateRef('listExportRef');

const columns: ProTableColumn<MaterialFeature>[] = [
  { type: 'index', label: '#', width: 40, align: 'center' },
  { prop: 'iconUrl', label: '图标', width: 80, align: 'center', slot: 'icon' },
  { prop: 'content', label: '内容', minWidth: 200, showOverflowTooltip: true, sortable: 'custom' },
  {
    prop: 'materialCount',
    label: '引用数',
    width: 100,
    align: 'center',
    formatter: (r) => r.materialCount ?? 0,
  },
  { prop: 'description', label: '描述', minWidth: 200, slot: 'description' },
  {
    prop: 'detailUrl',
    label: '详情链接',
    width: 200,
    showOverflowTooltip: true,
    slot: 'detailUrl',
  },
  { prop: 'locale', label: '国际化', width: 160, slot: 'locale' },
  {
    prop: 'createdAt',
    label: '创建时间',
    width: 150,
    formatter: (r) => formatTime(r.createdAt),
    sortable: 'custom',
  },
  {
    prop: 'updatedAt',
    label: '更新时间',
    width: 150,
    formatter: (r) => formatTime(r.updatedAt),
    sortable: 'custom',
  },
  { label: '操作', width: 200, fixed: 'right', align: 'center', slot: 'actions' },
];

const exportColumns: ExportColumn<MaterialFeature>[] = [
  { key: 'iconUrl', title: '图标' },
  { key: 'content', title: '内容' },
  { key: 'materialCount', title: '引用数', value: (row) => row.materialCount ?? 0 },
  { key: 'description', title: '描述', value: (row) => row.description || '-' },
  {
    key: 'locale',
    title: '国际化',
    value: (row) => (row.locale?.length ? row.locale.map(localeLabel).join(' / ') : '仅主名称'),
  },
  { key: 'detailUrl', title: '详情链接' },
  { key: 'createdAt', title: '创建时间', value: (row) => formatTime(row.createdAt) },
  { key: 'updatedAt', title: '更新时间', value: (row) => formatTime(row.updatedAt) },
];

const searchFields: SearchField[] = [
  { prop: 'keyword', label: '关键词', type: 'input', placeholder: '材料特性', width: 150 },
  {
    prop: 'locale',
    label: '语言',
    type: 'select',
    dictType: 'locale',
    defaultValue: 'zh',
    width: 150,
  },
];
//#endregion

// ! ----- 表单 -----
//#region
const dialogRef = useTemplateRef('dialogRef');

/** 新增时的英文内容（多语言翻译）；仅新增模式生效 */
const i18nEn = ref('');

const onI18nEnInput = (value: string) => {
  i18nEn.value = value;
};

const fields: FormField[] = [
  {
    prop: 'content',
    label: '内容',
    rules: [
      { required: true, message: '请输入特性内容', trigger: 'blur' },
      { max: 100, message: '不超过 100 个字符', trigger: 'blur' },
    ],
  },
  {
    prop: 'iconUrl',
    label: '图标',
    type: 'slot',
    slot: 'field-iconUrl',
  },
  {
    prop: 'detailUrl',
    label: '详情链接',
    placeholder: '可选，填 URL 或站内路径',
    maxlength: 500,
  },
  {
    prop: 'sortOrder',
    label: '排序值',
    type: 'number',
    min: 0,
    defaultValue: 0,
    placeholder: '数值越小越靠前',
  },
  {
    // 仅新增时填写：中文与「内容」绑定，英文作为多语言翻译
    prop: 'i18nEn',
    label: '多语言内容',
    type: 'slot',
    slot: 'field-i18n',
    span: 24,
    hidden: (mode) => mode !== 'create',
  },
];
//#endregion

// ! ----- 提交处理 -----
//#region
const openCreate = () => {
  i18nEn.value = '';
  dialogRef.value?.open('create');
};

const openEdit = (row: MaterialFeature) => {
  i18nEn.value = '';
  dialogRef.value?.open('edit', row);
};

/** 复制新增：保留可复用字段，内容追加“-副本” */
const openCopyFeature = (row: MaterialFeature) => {
  i18nEn.value = '';
  dialogRef.value?.open('create', {
    content: `${row.content}-副本`,
    iconUrl: row.iconUrl,
    detailUrl: row.detailUrl,
    sortOrder: row.sortOrder,
  });
};

const onRowAction = (command: string, row: MaterialFeature) => {
  if (command === 'copy') openCopyFeature(row);
  else if (command === 'i18n') goI18n(row);
  else if (command === 'delete') void onDelete(row);
};

const onSubmit = async (
  data: MaterialFeaturePayload,
  ctx: { mode: 'create' | 'edit'; original?: MaterialFeature },
) => {
  const content = (data.content || '').trim();
  const enContent = i18nEn.value.trim();

  const payload: MaterialFeaturePayload = {
    content,
    iconUrl: data.iconUrl || null,
    detailUrl: data.detailUrl || null,
    sortOrder: Number(data.sortOrder) || 0,
  };

  if (ctx.mode === 'create') {
    // 中文与主内容绑定，英文作为多语言翻译；编辑时不在此覆盖多语言（由「国际化」页维护）
    payload.i18n = {
      zh: { content, description: null },
      ...(enContent ? { en: { content: enContent, description: null } } : {}),
    };
    await materialsApi.createFeature(payload);
  } else if (ctx.original) {
    await materialsApi.updateFeature(ctx.original.id, payload);
  }

  await proTableRef.value?.refresh();
};

const goI18n = (row: MaterialFeature) => {
  router.push({ name: 'MaterialFeatureI18n', params: { id: row.id } });
};
//#endregion

// ! ----- 删除 -----
//#region
const onDelete = async (row: MaterialFeature) => {
  // 删除前预检：展示被引用的材料数量与位置
  const confirmed = await confirmDeleteWithReferences(
    () => materialsApi.getFeatureReferences(row.id),
    {
      entity: '特性',
      name: row.content,
      refLabel: '材料',
      impact: '删除后关联将被解除',
    },
  );
  if (!confirmed) return;

  proTableRef.value?.setRowLoading(row.id, true);
  try {
    await materialsApi.deleteFeature(row.id);
    ElMessage.success('删除成功');
  } finally {
    proTableRef.value?.setRowLoading(row.id, false);
  }
  await proTableRef.value?.reload();
};
//#endregion

// ! ----- 批量删除 -----
//#region
const batchDeleting = ref(false);
const batchDeleteFailures = ref<BatchFailure<MaterialFeature>[]>([]);

const executeBatchDelete = async (items: MaterialFeature[]) => {
  const result = await runBatch(
    items,
    (row) => materialsApi.deleteFeature(row.id, { slient: true }),
    (row) => row.content || `#${row.id}`,
  );

  batchDeleteFailures.value = result.failed;
  proTableRef.value?.clearSelection();
  await proTableRef.value?.reload();
  await showBatchResult(
    '删除',
    result,
    '特性',
    result.failed.length > 0 ? retryBatchDelete : undefined,
  );
};

const retryBatchDelete = async () => {
  const items = batchDeleteFailures.value.flatMap((failure) =>
    failure.item ? [failure.item] : [],
  );
  if (items.length === 0) return;
  await executeBatchDelete(items);
};

const onBatchDelete = async (selected: MaterialFeature[]) => {
  if (selected.length === 0 || batchDeleting.value) return;
  if (!checkBatchLimit('删除', selected.length, '特性')) return;

  // 批量预检：汇总这些特性涉及的引用关联总数
  const refTotal = await sumReferences(
    selected.map((row) => () => materialsApi.getFeatureReferences(row.id, { slient: true })),
  );
  const impact =
    refTotal > 0 ? `删除后将解除 ${refTotal} 条特性与材料的引用关联。` : '删除后不影响现有材料。';

  try {
    await ElMessageBox.confirm(
      `确认删除选中的 ${selected.length} 个特性？${impact}此操作不可撤销。`,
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
    await executeBatchDelete(selected);
  } finally {
    batchDeleting.value = false;
  }
};
//#endregion
</script>

<template>
  <div class="features-page">
    <pro-table
      ref="proTableRef"
      :columns="columns"
      :request="materialsApi.listFeatures"
      :search-fields="searchFields"
      :initial-query="{ withCount: true }"
      :selectable="true"
      :cross-page-selection="true"
      :sync-url="true"
      show-filter-chips
    >
      <!-- 空态操作 -->
      <template #empty-actions="{ type }">
        <el-button v-if="type === 'empty'" type="primary" :icon="Plus" @click="openCreate">
          新建特性
        </el-button>
      </template>

      <template #toolbar>
        <el-button type="primary" :icon="Plus" @click="openCreate">新建特性</el-button>
      </template>

      <template #toolbar-extra>
        <ListExport
          ref="listExportRef"
          entity="特性"
          storage-key="materials.features.export"
          :columns="exportColumns"
          :get-current-rows="() => proTableRef?.getCurrentRows() ?? []"
          :get-selected-rows="() => proTableRef?.getSelectionInListOrder() ?? []"
          :disabled="batchDeleting"
        />
      </template>

      <!-- 批量操作栏 -->
      <template #selection-bar="{ count, selected, clear, selectAllLoading }">
        <BatchActionBar :count="count" :loading="batchDeleting" @clear="clear">
          <el-button
            text
            type="primary"
            :icon="Download"
            :disabled="batchDeleting || selectAllLoading"
            @click="listExportRef?.openSelected()"
          >
            导出选中
          </el-button>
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

      <!-- 图标列 -->
      <template #col-icon="{ row }">
        <el-image
          v-if="row.iconUrl"
          :src="row.iconUrl"
          :preview-src="[row.iconUrl]"
          fit="contain"
          class="icon-img"
          preview-teleported
          hide-on-click-modal
        />
        <span v-else class="placeholder">-</span>
      </template>

      <!-- 描述列 -->
      <template #col-description="{ row }">
        <overflow-tooltip v-if="row.description" :content="row.description">
          {{ row.description }}
        </overflow-tooltip>
        <span v-else class="placeholder">-</span>
      </template>

      <!-- 国际化列 -->
      <template #col-locale="{ row }">
        <el-space v-if="row.locale && row.locale.length > 0" :size="4">
          <el-tag v-for="loc in row.locale" :key="loc" size="small" effect="plain" type="primary">
            {{ localeLabel(loc) }}
          </el-tag>
        </el-space>
        <span v-else class="placeholder">仅主内容</span>
      </template>

      <!-- 详情链接列 -->
      <template #col-detailUrl="{ row }">
        <el-link
          v-if="row.detailUrl"
          :href="row.detailUrl"
          target="_blank"
          type="primary"
          :underline="false"
        >
          {{ row.detailUrl }}
        </el-link>
        <span v-else class="placeholder">-</span>
      </template>

      <!-- 操作列 -->
      <template #col-actions="{ row }">
        <el-button text type="warning" :icon="Edit" @click="openEdit(row)">编辑</el-button>
        <el-dropdown trigger="click" @command="onRowAction($event, row)">
          <el-button text type="info" :icon="MoreFilled">更多</el-button>
          <template #dropdown>
            <el-dropdown-menu>
              <el-dropdown-item command="copy" :icon="CopyDocument">复制</el-dropdown-item>
              <el-dropdown-item command="i18n" :icon="Setting">国际化</el-dropdown-item>
              <el-dropdown-item
                command="delete"
                divided
                :icon="Delete"
                class="dropdown-item--danger"
              >
                删除
              </el-dropdown-item>
            </el-dropdown-menu>
          </template>
        </el-dropdown>
      </template>
    </pro-table>

    <form-dialog
      ref="dialogRef"
      title="特性"
      :fields="fields"
      :submit-handler="onSubmit"
      width="900px"
    >
      <template #field-iconUrl="{ model }">
        <upload-button v-model="model.iconUrl" :size="120" />
        <div class="field-tip">可选，建议 100×100 透明背景</div>
      </template>

      <template #field-i18n="{ model }">
        <I18nNameFields
          :zh="model.content"
          :en="i18nEn"
          zh-placeholder="中文特性内容（与内容同步）"
          en-placeholder="英文特性内容（可选）"
          :maxlength="100"
          @update:zh="model.content = $event"
          @update:en="onI18nEnInput"
        />
      </template>
    </form-dialog>
  </div>
</template>

<style lang="less" scoped>
.features-page {
  // 撑满内容区：表格占满剩余高度，超出部分在表格内部滚动
  display: flex;
  flex-direction: column;
  flex: 1 1 auto;
  min-height: 0;

  .icon-img {
    width: 44px;
    height: 44px;
    border-radius: @border-radius-base;
    display: block;
  }

  .desc {
    color: var(--color-text-regular);
    font-size: @font-size-sm;
    white-space: pre-wrap;
    word-break: break-word;

    display: -webkit-box; /* 必须是 -webkit-box */
    -webkit-box-orient: vertical;
    -webkit-line-clamp: 2; /* 最多 2 行 */
    line-clamp: 2; /* 标准属性，兼容未来 */
    overflow: hidden; /* 必须 */
    word-break: break-word; /* 长英文/URL 也能换行 */
    line-height: 1.5; /* 行高要有明确值，便于算高度 */
  }

  .placeholder {
    color: var(--color-text-placeholder);
    font-size: @font-size-sm;
  }

  .field-tip {
    width: 100%;
    margin-top: @spacing-xs;
    font-size: @font-size-xs;
    color: var(--color-text-placeholder);
  }
}
</style>
