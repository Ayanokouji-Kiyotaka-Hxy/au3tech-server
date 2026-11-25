<script setup lang="ts">
import type { MaterialCategory, MaterialCategoryPayload } from '@/types';
import { Delete, Edit, FolderAdd, Plus, Refresh, Setting } from '@element-plus/icons-vue';
import { computed, nextTick, onMounted, ref, useTemplateRef } from 'vue';
import * as materialsApi from '@/api/materials';
import { FormDialog, type FormField } from '@/components';
import { ElMessage, ElMessageBox } from 'element-plus';
import { useRouter } from 'vue-router';
import { getDictLabel } from '@/constants/dict';
import { formatTime } from '@/utils/tools';

const router = useRouter();

const goI18n = (row: MaterialCategory) => {
  router.push({ name: 'MaterialCategoryI18n', params: { id: row.id } });
};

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
    prop: 'sortOrder',
    label: '排序值',
    type: 'number',
    span: 12,
    min: 0,
    defaultValue: 0,
    placeholder: '数值越小越靠前',
  },
  {
    prop: 'source',
    label: '来源',
    span: 12,
    defaultValue: 'user',
    placeholder: '如 admin / user, 默认 user',
  },
  {
    prop: 'vendorKey',
    label: '供应商 key',
    span: 12,
    placeholder: '可选',
  },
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
    parentId: data.parentId || null,
    name: data.name,
    sortOrder: data.sortOrder ?? 0,
    source: data.source || 'user',
    vendorKey: data.vendorKey || null,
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
        <el-table-column label="国际化" width="200">
          <template #default="{ row }: { row: MaterialCategory }">
            <el-space v-if="row.locale && row.locale.length > 0" :size="4" wrap>
              <el-tag
                v-for="loc in row.locale"
                :key="loc"
                size="small"
                effect="plain"
                type="primary"
              >
                {{ getDictLabel('locale', loc, loc) }}
              </el-tag>
            </el-space>
            <span v-else class="placeholder">仅主名称</span>
          </template>
        </el-table-column>
        <el-table-column label="创建时间" width="160">
          <template #default="{ row }">{{ formatTime(row.createdAt) }}</template>
        </el-table-column>
        <el-table-column label="更新时间" width="160">
          <template #default="{ row }">{{ formatTime(row.updatedAt) }}</template>
        </el-table-column>
        <el-table-column label="操作" width="400" fixed="right" align="center">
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
            <el-button text type="warning" size="small" :icon="Setting" @click="goI18n(row)">
              国际化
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
      <!-- <template #field-i18n="{ model }">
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
          <el-input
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
          </el-input>
        </div>
      </template> -->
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
