<script setup lang="ts">
import {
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
import { Delete, Edit, Plus, PriceTag } from '@element-plus/icons-vue';
import FormDialog from '@/components/FormDialog/FormDialog.vue';
import { ElMessage, ElMessageBox } from 'element-plus';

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
  {
    prop: 'thumbnail',
    label: '缩略图',
    width: 90,
    align: 'center',
    slot: 'thumbnail',
  },
  { prop: 'name', label: '名称', minWidth: 180, showOverflowTooltip: true },
  { prop: 'type', label: '类型', width: 100, slot: 'type' },
  {
    prop: 'size',
    label: '大小',
    width: 100,
    formatter: (r) => (r.size > 0 ? formatSize(r.size) : '—'),
  },
  {
    prop: 'tagIds',
    label: '标签',
    minWidth: 200,
    slot: 'tags',
  },
  { prop: 'created_at', label: '创建时间', width: 180, formatter: (r) => formatTime(r.createdAt) },
  { label: '操作', width: 150, fixed: 'right', align: 'center', slot: 'actions' },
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
]);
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
    span: 12,
  },
  {
    prop: 'type',
    label: '类型',
    type: 'select',
    dictType: 'assetType',
    defaultValue: 'image',
    span: 12,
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
    prop: 'size',
    label: '大小(字节)',
    type: 'number',
    min: 0,
    placeholder: '可选',
    span: 12,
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
    type: data.type || 'image',
    size: data.size,
    thumbnail: data.thumbnail || '',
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

// ! 标签管理弹窗
//#region
const tagDialogVisible = ref(false);
const newTag = ref({ name: '', saving: false });
const tagEditing = ref<{ id: number | null; name: string; saving: boolean }>({
  id: null,
  name: '',
  saving: false,
});

const openTagDialog = () => {
  tagDialogVisible.value = true;
  tagEditing.value.id = null;
  newTag.value.name = '';
  loadTags();
};

const createTag = async () => {
  const name = newTag.value.name.trim();
  if (!name) return ElMessage.warning('请输入标签名');
  if (name.length > 20) return ElMessage.warning('标签名长度不能超过 20 个字符');
  newTag.value.saving = true;
  try {
    await assetsApi.createTag({ name });
    ElMessage.success('创建成功');
    newTag.value.name = '';
    await loadTags();
    await proTableRef.value?.refresh();
  } finally {
    newTag.value.saving = false;
  }
};

const startEditTag = (tag: AssetTag) => {
  tagEditing.value.id = tag.id;
  tagEditing.value.name = tag.name;
};

const cancelEditTag = () => {
  tagEditing.value.id = null;
  tagEditing.value.name = '';
};

const saveEditTag = async () => {
  if (tagEditing.value.id === null) return;
  const name = tagEditing.value.name.trim();
  if (!name) return ElMessage.warning('请输入标签名');
  tagEditing.value.saving = true;

  try {
    await assetsApi.updateTag(tagEditing.value.id, { name });
    ElMessage.success('更新成功');
    tagEditing.value.id = null;
    await loadTags();
    await proTableRef.value?.refresh();
  } finally {
    tagEditing.value.saving = false;
  }
};

const onDeleteTag = async (tag: AssetTag) => {
  try {
    await ElMessageBox.confirm(`确定删除标签 [${tag.name}] ?`, '删除确认', {
      confirmButtonText: '删除',
      cancelButtonText: '取消',
      type: 'warning',
    });
  } catch {
    return;
  }

  await assetsApi.deleteTag(tag.id);
  ElMessage.success('删除成功');
  await loadTags();
  await proTableRef.value?.refresh();
};

//#endregion

// ! ----- 工具 -----
//#region
const formatSize = (bytes: number): string => {
  if (bytes < 1024) return `${bytes} B`;
  if (bytes < 1024 * 1024) return `${(bytes / 1024).toFixed(1)} KB`;
  return `${(bytes / 1024 / 1024).toFixed(2)} MB`;
};

const formatTime = (t: string): string => {
  if (!t) return '-';
  const d = new Date(t);
  if (Number.isNaN(d.getTime())) return t;
  const pad = (n: number) => String(n).padStart(2, '0');
  return `${d.getFullYear()}-${pad(d.getMonth() + 1)}-${pad(d.getDate())} ${pad(d.getHours())}:${pad(d.getMinutes())}`;
};
//#endregion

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
    >
      <!-- 工具栏 -->
      <template #toolbar>
        <el-button type="primary" :icon="Plus" @click="openCreateAsset">新建素材</el-button>
        <el-button :icon="PriceTag" @click="openTagDialog">标签管理</el-button>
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

      <!-- 操作列 -->
      <template #col-actions="{ row }">
        <el-button text type="primary" :icon="Edit" @click="openEditAsset(row)">编辑</el-button>
        <el-button text type="danger" :icon="Delete" @click="onDeleteAsset(row)">删除</el-button>
      </template>
    </ProTable>

    <!-- 素材表单弹窗 -->
    <FormDialog
      ref="assetDialogRef"
      title="素材"
      :fields="assetFields"
      :submit-handler="onSubmitAsset"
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
    </FormDialog>

    <!-- 标签管理弹窗 -->
    <el-dialog
      v-model="tagDialogVisible"
      title="标签管理"
      width="560px"
      :close-on-click-modal="false"
    >
      <div class="tag-create">
        <el-input
          v-model="newTag.name"
          placeholder="输入新标签名后回车添加"
          maxlength="20"
          show-word-limit
          @keyup.enter="createTag"
        />
        <el-button type="primary" :icon="Plus" :loading="newTag.saving" @click="createTag">
          添加
        </el-button>
      </div>

      <el-table
        v-loading="tagLoading"
        :data="tagList"
        max-height="360"
        stripe
        empty-text="暂无标签"
      >
        <el-table-column prop="id" label="ID" width="70" align="center" />
        <el-table-column>
          <template #default="{ row }: { row: AssetTag }">
            <el-input
              v-if="tagEditing.id === row.id"
              v-model="tagEditing.name"
              size="small"
              maxlength="20"
              @keyup.enter="saveEditTag"
              @keyup.esc="cancelEditTag"
            />
            <span v-else>{{ row.name }}</span>
          </template>
        </el-table-column>
        <el-table-column label="操作" width="160" align="center">
          <template #default="{ row }: { row: AssetTag }">
            <template v-if="tagEditing.id === row.id">
              <el-button
                text
                type="primary"
                size="small"
                :loading="tagEditing.saving"
                @click="saveEditTag"
              >
                保存
              </el-button>
              <el-button text size="small" @click="cancelEditTag">取消</el-button>
            </template>
            <template v-else>
              <el-button text type="primary" size="small" @click="startEditTag(row)">
                编辑
              </el-button>
              <el-button text type="danger" size="small" @click="onDeleteTag(row)">删除</el-button>
            </template>
          </template>
        </el-table-column>
      </el-table>

      <template #footer>
        <el-button @click="tagDialogVisible = false">关闭</el-button>
      </template>
    </el-dialog>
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

  .tag-create {
    display: flex;
    gap: @spacing-sm;
    margin-bottom: @spacing-md;
  }
}
</style>
