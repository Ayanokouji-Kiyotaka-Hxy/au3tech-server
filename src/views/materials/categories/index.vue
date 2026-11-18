<script setup lang="ts">
import type { MaterialCategory, MaterialCategoryPayload } from '@/types';
import { Delete, Edit, FolderAdd, Plus, Refresh } from '@element-plus/icons-vue';
import { computed, nextTick, onMounted, ref, useTemplateRef } from 'vue';
import * as materialsApi from '@/api/materials';
import { FormDialog, type FormField } from '@/components';
import { ElMessage, ElMessageBox } from 'element-plus';

// ! ----- 数据 -----
//#region
const treeData = ref<MaterialCategory[]>([]);
const loading = ref(false);

const loadTree = async () => {
  loading.value = true;
  try {
    treeData.value = await materialsApi.getCategoryTree();
  } catch {
    treeData.value = [];
  } finally {
    loading.value = false;
  }
};
//#endregion

// ! ----- FormDialog -----
//#region
const dialogRef = useTemplateRef('dialogRef');
const formInitial = ref<Partial<MaterialCategoryPayload>>({});
const currentEditId = ref<number | null>(null);

const setI18n = (model: Partial<MaterialCategory>, locale: string, value: string) => {
  if (!model.i18n) model.i18n = {};
  if (value) model.i18n[locale] = value;
  else delete model.i18n[locale];
};

const fields: FormField[] = [
  { prop: 'parentId', label: '父分类', type: 'slot', slot: 'field-parentId' },
  {
    prop: 'name',
    label: '分类名称',
    span: 12,
    rules: [
      { required: true, message: '请输入分类名称', trigger: 'blur' },
      { max: 50, message: '不超过 50 个字符', trigger: 'blur' },
    ],
  },
  {
    prop: 'slug',
    label: '英文标识',
    span: 12,
    placeholder: '仅字母、数字、短横线',
    rules: [
      { required: true, message: '请输入 slug', trigger: 'blur' },
      { pattern: /^[a-z0-9-]+$/i, message: '仅允许字母、数字、短横线', trigger: 'blur' },
    ],
  },
  {
    prop: 'sortOrder',
    label: '排序值',
    type: 'number',
    span: 12,
    min: 0,
    defaultValue: 0,
    placeholder: '数值越小越靠前',
  },
  { prop: 'i18n', label: '多语言', type: 'slot', slot: 'field-i18n', defaultValue: {} },
];

/** 父级选项：编辑时排除自身（其子节点随父消失，等价于排除自身及后代） */
const filterTreeExcludeId = (nodes: MaterialCategory[], excludeId: number): MaterialCategory[] => {
  return nodes
    .filter((n) => n.id !== excludeId)
    .map((n) => ({
      ...n,
      children: n.children ? filterTreeExcludeId(n.children, excludeId) : undefined,
    }));
};

const parentOptions = computed(() => {
  if (currentEditId.value === null) return treeData.value;
  return filterTreeExcludeId(treeData.value, currentEditId.value);
});
//#endregion

// ! ----- 对话框 -----
//#region
const openCreateRoot = () => {
  currentEditId.value = null;
  formInitial.value = {};
  void nextTick(() => dialogRef.value?.open('create'));
};

const openCreateChild = (parentId: number) => {
  currentEditId.value = parentId;
  formInitial.value = { parentId };
  void nextTick(() => dialogRef.value?.open('create'));
};

const openEdit = (row: MaterialCategory) => {
  currentEditId.value = row.id;
  void nextTick(() => dialogRef.value?.open('edit', row));
};
//#endregion

// ! ----- 提交 -----
//#region
const onSubmit = async (
  data: MaterialCategoryPayload,
  ctx: { mode: 'create' | 'edit'; original?: MaterialCategory },
) => {
  const payload: MaterialCategoryPayload = {
    parentId: data.parentId ?? null,
    slug: data.slug,
    name: data.name,
    sortOrder: data.sortOrder ?? 0,
    i18n: data.i18n && Object.keys(data.i18n).length > 0 ? data.i18n : undefined,
  };

  if (ctx.mode === 'create') await materialsApi.createCategory(payload);
  else if (ctx.original) await materialsApi.updateCategory(ctx.original.id, payload);

  await loadTree();
};
//#endregion

// ! ----- 删除 -----
//#region
const onDelete = async (row: MaterialCategory) => {
  // 预检
  if (row.children && row.children.length > 0)
    return ElMessage.warning('该分类下有子分类，请先删除或移动子分类');

  try {
    await ElMessageBox.confirm(`确认删除分类 [${row.name}] ?`, '删除确认', {
      confirmButtonText: '删除',
      cancelButtonText: '取消',
      type: 'warning',
    });
  } catch {
    return;
  }

  try {
    await materialsApi.deleteCategory(row.id);
    ElMessage.success('删除成功');
    await loadTree();
  } catch {
    // 409（被材料引用等）由 request.ts 统一提示；如后端返回 {error} 文案则展示具体原因
  }
};
//#endregion

onMounted(loadTree);
</script>

<template>
  <div class="categories-page">
    <el-card>
      <template #header>
        <div class="header">
          <span>材料分类管理</span>
          <div class="header-actions">
            <el-button :icon="Refresh" :loading="loading" @click="loadTree">刷新</el-button>
            <el-button type="primary" :icon="Plus" @click="openCreateRoot">新增根分类</el-button>
          </div>
        </div>
      </template>

      <el-table
        v-loading="loading"
        :data="treeData"
        row-key="id"
        :tree-props="{ children: 'children' }"
        default-expand-all
        stripe
        empty-text="暂无分类"
      >
        <el-table-column prop="name" label="分类名称" min-width="100" />
        <el-table-column prop="slug" label="slug" min-width="100" />
        <!-- <el-table-column prop="sortOrder" label="排序" width="80" align="center" /> -->
        <el-table-column label="多语言" min-width="200">
          <template #default="{ row }: { row: MaterialCategory }">
            <el-space v-if="row.i18n && Object.keys(row.i18n).length > 0" :size="4" wrap>
              <el-tag v-for="(val, key) in row.i18n" :key="key" effect="plain" type="info">
                {{ key }}: {{ val }}
              </el-tag>
            </el-space>
            <span v-else class="placeholder">—</span>
          </template>
        </el-table-column>
        <el-table-column label="操作" width="260" fixed="right" align="center">
          <template #default="{ row }: { row: MaterialCategory }">
            <el-button
              text
              type="primary"
              size="small"
              :icon="FolderAdd"
              @click="openCreateChild(row.id)"
            >
              新增子集
            </el-button>
            <el-button text type="primary" size="small" :icon="Edit" @click="openEdit(row)">
              编辑
            </el-button>
            <el-button text type="danger" size="small" :icon="Delete" @click="onDelete(row)">
              删除
            </el-button>
          </template>
        </el-table-column>
      </el-table>
    </el-card>

    <form-dialog
      ref="dialogRef"
      title="分类"
      :fields="fields"
      :initial-data="formInitial"
      :submit-handler="onSubmit"
    >
      <template #field-parentId="{ model }">
        <el-tree-select
          v-model="model.parentId"
          :data="parentOptions"
          :props="{ label: 'name', value: 'id', children: 'children' }"
          check-strictly
          clearable
          default-expand-all
          placeholder="不选则为根分类"
          style="width: 100%"
        />
      </template>
      <template #field-i18n="{ model }">
        <div class="i18n-editor">
          <el-input
            :model-value="model.i18n?.zh ?? ''"
            placeholder="中文名称"
            @update:model-value="(v: string) => setI18n(model, 'zh', v)"
          >
            <template #prepend>中文</template>
          </el-input>
          <el-input
            :model-value="model.i18n?.en ?? ''"
            placeholder="英文名称"
            @update:model-value="(v: string) => setI18n(model, 'en', v)"
          >
            <template #prepend>英文</template>
          </el-input>
          <!-- <el-input
            :model-value="model.i18n?.ja ?? ''"
            placeholder="日文名称"
            @update:model-value="(v: string) => setI18n(model, 'ja', v)"
          >
            <template #prepend>日文</template>
          </el-input>
          <el-input
            :model-value="model.i18n?.fr ?? ''"
            placeholder="法文名称"
            @update:model-value="(v: string) => setI18n(model, 'fr', v)"
          >
            <template #prepend>法文</template>
          </el-input>
          <el-input
            :model-value="model.i18n?.de ?? ''"
            placeholder="德文名称"
            @update:model-value="(v: string) => setI18n(model, 'de', v)"
          >
            <template #prepend>德文</template>
          </el-input>
          <el-input
            :model-value="model.i18n?.ko ?? ''"
            placeholder="韩文名称"
            @update:model-value="(v: string) => setI18n(model, 'ko', v)"
          >
            <template #prepend>韩文</template>
          </el-input> -->
        </div>
      </template>
    </form-dialog>
  </div>
</template>

<style lang="less" scoped>
.categories-page {
  .header {
    display: flex;
    align-items: center;
    justify-content: space-between;

    .header-actions {
      display: flex;
      gap: @spacing-sm;
    }
  }

  .placeholder {
    color: var(--color-text-placeholder);
    font-size: @font-size-sm;
  }

  .i18n-editor {
    display: flex;
    flex-direction: column;
    gap: @spacing-sm;
    width: 100%;
  }
}
</style>
