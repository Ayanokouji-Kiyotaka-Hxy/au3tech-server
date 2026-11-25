<script setup lang="ts">
import { computed, onMounted, ref, useTemplateRef, watch } from 'vue';
import { useRoute, useRouter } from 'vue-router';
import { ElMessage, ElMessageBox } from 'element-plus';
import { Delete, Edit, Plus, Star } from '@element-plus/icons-vue';
import { DictTag, FormDialog, JsonEditor } from '@/components';
import type { FormField } from '@/components/FormDialog/types';
import type { Material, MaterialCategory, MaterialScheme, MaterialSchemePayload } from '@/types';
import { configsApi, materialsApi } from '@/api';

const route = useRoute();
const router = useRouter();

const materialId = computed(() => Number(route.params.id));
const loading = ref(false);
const material = ref<Material | null>(null);

// ! ----- 分类 / 特性 / 机型名称映射 -----
const categoryMap = ref<Map<number, string>>(new Map());
const featureMap = ref<Map<number, string>>(new Map());
const machines = ref<{ label: string; value: string }[]>([]);

async function loadCategories() {
  try {
    const tree = await materialsApi.getCategoryTree();
    const m = new Map<number, string>();
    const walk = (nodes: MaterialCategory[]) => {
      for (const n of nodes) {
        m.set(n.id, n.name);
        if (n.children) walk(n.children);
      }
    };
    walk(tree);
    categoryMap.value = m;
  } catch {
    /* 静默 */
  }
}

async function loadFeatures() {
  try {
    const list = (await materialsApi.listFeatures({ size: 1_000 })).data;
    const m = new Map<number, string>();
    for (const f of list) m.set(f.id, f.content);
    featureMap.value = m;
  } catch {
    /* 静默 */
  }
}

const loadMachines = async () => {
  try {
    const list = await configsApi.listBasicConfigs();
    machines.value = list.map((m) => ({ label: m.machineId, value: m.machineId }));
  } catch {
    machines.value = [];
  }
};

// ---------- 材料加载 ----------
async function loadMaterial() {
  if (!materialId.value || Number.isNaN(materialId.value)) {
    material.value = null;
    return;
  }
  loading.value = true;
  try {
    material.value = await materialsApi.getMaterial(materialId.value);
  } catch {
    material.value = null;
  } finally {
    loading.value = false;
  }
}

watch(
  materialId,
  () => {
    if (materialId.value) loadMaterial();
  },
  { immediate: true },
);

onMounted(() => {
  loadCategories();
  loadFeatures();
  loadMachines();
});

// ---------- 方案 FormDialog ----------
const schemeDialogRef = useTemplateRef('schemeDialogRef');

const schemeFields: FormField[] = [
  {
    prop: 'schemeName',
    label: '方案名',
    span: 12,
    rules: [{ required: true, message: '请输入方案名', trigger: 'blur' }],
  },
  { prop: 'isDefault', label: '设为默认', type: 'switch', span: 12 },
  {
    prop: 'machineId',
    label: '机器型号',
    span: 12,
    type: 'slot',
    slot: 'field-machine',
    rules: [{ required: true, message: '请选择机器型号', trigger: 'blur' }],
  },
  {
    prop: 'modeId',
    label: '模式 ID',
    span: 12,
    type: 'select',
    dictType: 'operatingMode',
    rules: [{ required: true, message: '请选择工作模式', trigger: 'blur' }],
  },
  { prop: 'processType', label: '工艺类型', type: 'select', dictType: 'processType', span: 12 },
  { prop: 'laserType', label: '激光类型', type: 'select', dictType: 'laserType', span: 12 },
  {
    prop: 'paramsList',
    label: '参数列表',
    type: 'slot',
    slot: 'field-paramsList',
    defaultValue: [],
    span: 24,
  },
];

async function onSubmitScheme(
  data: MaterialSchemePayload,
  ctx: { mode: 'create' | 'edit'; original?: MaterialScheme },
) {
  const payload: MaterialSchemePayload = {
    schemeName: data.schemeName,
    machineId: data.machineId || '',
    modeId: data.modeId || '',
    processType: data.processType || '',
    laserType: data.laserType || '',
    isDefault: !!data.isDefault,
    paramsList: Array.isArray(data.paramsList) ? data.paramsList : null,
  };
  if (ctx.mode === 'create') {
    await materialsApi.createScheme(materialId.value, payload);
  } else if (ctx.original) {
    await materialsApi.updateScheme(ctx.original.id, payload);
  }
  await loadMaterial();
}

function openCreateScheme() {
  schemeDialogRef.value?.open('create');
}

function openEditScheme(s: MaterialScheme) {
  schemeDialogRef.value?.open('edit', s);
}

async function onDeleteScheme(s: MaterialScheme) {
  try {
    await ElMessageBox.confirm(`确认删除方案「${s.schemeName}」？`, '删除确认', {
      confirmButtonText: '删除',
      cancelButtonText: '取消',
      type: 'warning',
    });
  } catch {
    return;
  }
  await materialsApi.deleteScheme(s.id);
  ElMessage.success('删除成功');
  await loadMaterial();
}

async function onSetDefault(s: MaterialScheme) {
  if (s.isDefault) {
    ElMessage.info('该方案已是默认方案');
    return;
  }
  try {
    await ElMessageBox.confirm(`确认将「${s.schemeName}」设为默认方案？`, '设置默认', {
      confirmButtonText: '确认',
      cancelButtonText: '取消',
      type: 'info',
    });
  } catch {
    return;
  }
  await materialsApi.setDefaultScheme(s.id);
  ElMessage.success('设置成功');
  await loadMaterial();
}

// ---------- 工具 ----------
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
  <div v-loading="loading" class="material-detail">
    <el-page-header @back="goBack">
      <template #content>
        <span class="page-title">{{ material?.name || '材料详情' }}</span>
      </template>
    </el-page-header>

    <template v-if="material">
      <!-- 基础信息 -->
      <el-card class="info-card">
        <template #header>
          <div class="card-header">
            <span>基础信息</span>
          </div>
        </template>
        <el-descriptions :column="2" border>
          <el-descriptions-item label="材料 ID">{{ material.id }}</el-descriptions-item>
          <el-descriptions-item label="分类">
            {{ categoryMap.get(material.categoryId) ?? `#${material.categoryId}` }}
          </el-descriptions-item>
          <el-descriptions-item label="名称">{{ material.name }}</el-descriptions-item>
          <el-descriptions-item label="品牌">{{ material.brand || '—' }}</el-descriptions-item>
          <el-descriptions-item label="厚度">
            {{ material.thicknessMm ?? '—' }} mm
          </el-descriptions-item>
          <el-descriptions-item label="创建时间">
            {{ formatTime(material.createdAt) }}
          </el-descriptions-item>
          <el-descriptions-item label="描述" :span="2">
            <pre class="pre-wrap">{{ material.characteristics || '—' }}</pre>
          </el-descriptions-item>
          <el-descriptions-item label="多语言" :span="2">
            <el-space v-if="material.i18n && Object.keys(material.i18n).length > 0" :size="6" wrap>
              <el-tag v-for="(v, k) in material.i18n" :key="k" effect="plain" type="info">
                {{ k }}: {{ v }}
              </el-tag>
            </el-space>
            <span v-else class="placeholder">—</span>
          </el-descriptions-item>
          <el-descriptions-item label="特性标签" :span="2">
            <el-space v-if="material.featureIds && material.featureIds.length > 0" :size="6" wrap>
              <el-tag v-for="fid in material.featureIds" :key="fid" type="success" effect="plain">
                {{ featureMap.get(fid) ?? `#${fid}` }}
              </el-tag>
            </el-space>
            <span v-else class="placeholder">—</span>
          </el-descriptions-item>
        </el-descriptions>
      </el-card>

      <!-- 工艺方案 -->
      <el-card class="scheme-card">
        <template #header>
          <div class="card-header">
            <span>工艺方案（{{ material.schemes?.length ?? 0 }}）</span>
            <el-button type="primary" :icon="Plus" @click="openCreateScheme">新建方案</el-button>
          </div>
        </template>

        <el-table :data="material.schemes || []" stripe empty-text="暂无工艺方案">
          <el-table-column type="index" label="#" width="60" align="center" />
          <el-table-column prop="schemeName" label="方案名" min-width="160">
            <template #default="{ row }">
              <span>{{ row.schemeName }}</span>
              <el-tag
                v-if="row.isDefault"
                type="success"
                size="small"
                effect="dark"
                class="default-tag"
              >
                默认
              </el-tag>
            </template>
          </el-table-column>
          <el-table-column prop="machineId" label="机器 ID" width="120" />
          <el-table-column prop="modeId" label="模式 ID" width="120" />
          <el-table-column label="工艺" width="100" align="center">
            <template #default="{ row }">
              <DictTag v-if="row.processType" type="processType" :value="row.processType" />
              <span v-else class="placeholder">—</span>
            </template>
          </el-table-column>
          <el-table-column label="激光" width="100" align="center">
            <template #default="{ row }">
              <DictTag v-if="row.laserType" type="laserType" :value="row.laserType" />
              <span v-else class="placeholder">—</span>
            </template>
          </el-table-column>
          <el-table-column label="参数" width="90" align="center">
            <template #default="{ row }">
              {{ Array.isArray(row.paramsList) ? `${row.paramsList.length} 项` : '—' }}
            </template>
          </el-table-column>
          <el-table-column label="操作" width="260" fixed="right" align="center">
            <template #default="{ row }">
              <el-button
                text
                type="warning"
                size="small"
                :icon="Star"
                :disabled="row.isDefault"
                @click="onSetDefault(row)"
              >
                {{ row.isDefault ? '已默认' : '设默认' }}
              </el-button>
              <el-button text type="primary" size="small" :icon="Edit" @click="openEditScheme(row)">
                编辑
              </el-button>
              <el-button
                text
                type="danger"
                size="small"
                :icon="Delete"
                @click="onDeleteScheme(row)"
              >
                删除
              </el-button>
            </template>
          </el-table-column>
        </el-table>
      </el-card>
    </template>

    <!-- 兜底 -->
    <el-empty v-else-if="!loading" description="材料不存在或已被删除" :image-size="100">
      <el-button type="primary" @click="goBack">返回列表</el-button>
    </el-empty>

    <!-- 方案编辑弹窗 -->
    <FormDialog
      ref="schemeDialogRef"
      title="工艺方案"
      :fields="schemeFields"
      :submit-handler="onSubmitScheme"
      width="720px"
    >
      <template #field-machine="{ model }">
        <el-select v-model="model.machineId" placeholder="请选择机器型号">
          <el-option v-for="m in machines" :key="m.value" :label="m.label" :value="m.value" />
        </el-select>
      </template>

      <template #field-paramsList="{ model }">
        <JsonEditor
          v-model="model.paramsList"
          :rows="8"
          placeholder='例如 [{"key":"power","value":80}]'
          :export-filename="`${model.machineId}-${model.modeId}-${model.schemeName}`"
        />
      </template>
    </FormDialog>
  </div>
</template>

<style scoped lang="less">
.material-detail {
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
.pre-wrap {
  white-space: pre-wrap;
  word-break: break-word;
  margin: 0;
  font-family: inherit;
  line-height: 1.6;
}
.placeholder {
  color: var(--color-text-placeholder);
  font-size: @font-size-sm;
}
.default-tag {
  margin-left: @spacing-sm;
}
</style>
