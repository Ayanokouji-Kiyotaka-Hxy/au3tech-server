<script setup lang="ts">
import { assetsApi } from '@/api';
import {
  ProTable,
  FormDialog,
  type FormField,
  type ProTableColumn,
  type SearchField,
} from '@/components';
import type { AssetTag, AssetTagPayload } from '@/types';
import { Delete, Edit, Plus } from '@element-plus/icons-vue';
import { ElMessage, ElMessageBox } from 'element-plus';
import { useTemplateRef } from 'vue';

const proTableRef = useTemplateRef('proTableRef');
const dialogRef = useTemplateRef('dialogRef');

// ! ----- ProTable -----
const columns: ProTableColumn<AssetTag>[] = [
  { type: 'index', label: '#', width: 60, align: 'center' },
  { prop: 'id', label: 'ID', width: 100, align: 'center' },
  { prop: 'name', label: '标签名', minWidth: 200, showOverflowTooltip: true },
  { label: '操作', width: 200, fixed: 'right', align: 'center', slot: 'actions' },
];

const searchFields: SearchField[] = [
  { prop: 'keyword', label: '关键词', type: 'input', placeholder: '标签名' },
];

const requestTags = async (params: { keyword?: string; page: number; size: number }) => {
  const all = await assetsApi.listTags();
  const kw = (params.keyword || '').trim().toLocaleLowerCase();
  const filtered = kw ? all.filter((t) => t.name.toLowerCase().includes(kw)) : all;
  const start = (params.page - 1) * params.size;
  return {
    data: filtered.slice(start, start + params.size),
    total: filtered.length,
    page: params.page,
    size: params.size,
  };
};

// ! ----- 新建 / 编辑 -----
const fields: FormField[] = [
  {
    prop: 'name',
    label: '标签名',
    rules: [
      { required: true, message: '请输入标签名', trigger: 'blur' },
      { max: 20, message: '不超过 20 个字符', trigger: 'blur' },
    ],
  },
];

const onSubmit = async (
  data: AssetTagPayload,
  ctx: { mode: 'create' | 'edit'; original?: AssetTag },
) => {
  const name = (data.name || '').trim();
  if (ctx.mode === 'create') {
    await assetsApi.createTag({ name });
  } else if (ctx.original) {
    await assetsApi.updateTag(ctx.original.id, { name });
  }
  await proTableRef.value?.refresh();
};

const openCreate = () => {
  dialogRef.value?.open('create');
};

const openEdit = (row: AssetTag) => {
  dialogRef.value?.open('edit', row);
};

// ! ----- 删除 -----
const onDelete = async (row: AssetTag) => {
  try {
    await ElMessageBox.confirm(
      `确认删除标签「${row.name}」？引用该标签的素材将失去此标签关联。`,
      '删除确认',
      { confirmButtonText: '删除', cancelButtonText: '取消', type: 'warning' },
    );
  } catch {
    return;
  }
  await assetsApi.deleteTag(row.id);
  ElMessage.success('删除成功');
  await proTableRef.value?.refresh();
};
</script>

<template>
  <div class="asset-tags-page">
    <pro-table
      ref="proTableRef"
      :columns="columns"
      :request="requestTags"
      :search-fields="searchFields"
    >
      <template #toolbar>
        <el-button type="primary" :icon="Plus" @click="openCreate">新建标签</el-button>
      </template>

      <template #col-actions="{ row }">
        <el-button text type="primary" :icon="Edit" @click="openEdit(row)">编辑</el-button>
        <el-button text type="danger" :icon="Delete" @click="onDelete(row)">删除</el-button>
      </template>
    </pro-table>

    <form-dialog
      ref="dialogRef"
      title="标签"
      :fields="fields"
      :submit-handler="onSubmit"
      width="420px"
    />
  </div>
</template>

<style lang="less" scoped>
.asset-tags-page {
  display: flex;
  flex-direction: column;
}
</style>
