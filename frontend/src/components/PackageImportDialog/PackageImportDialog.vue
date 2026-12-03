<script setup lang="ts">
import { computed, ref, useTemplateRef, watch } from 'vue';
import { ElMessage } from 'element-plus';
import { Download } from '@element-plus/icons-vue';
import { exportCsv } from '@/utils/export';
import { downloadBlob } from '@/utils/file';
import type { PackageImportResult, PackagePreview, PackageRowPreview } from '@/types';

interface Props {
  modelValue: boolean;
  /** 业务名称，用于标题与提示文案 */
  entity?: string;
  /** 包结构说明 */
  structureTip?: string;
  /** 导入预览（不写库） */
  onPreview: (file: File, autoCreateTags: boolean) => Promise<PackagePreview>;
  /** 导入提交 */
  onImport: (file: File, autoCreateTags: boolean) => Promise<PackageImportResult>;
  /** 示例包下载方法；不传则不显示下载入口 */
  downloadTemplate?: () => Promise<Blob>;
  /** 示例包文件名 */
  templateFileName?: string;
  /** 是否显示「自动创建缺失标签」选项（仅素材域需要） */
  showAutoCreateTags?: boolean;
}

const props = withDefaults(defineProps<Props>(), {
  entity: '素材',
  structureTip: '',
  downloadTemplate: undefined,
  templateFileName: '导入示例包.zip',
  showAutoCreateTags: false,
});

const emit = defineEmits<{
  'update:modelValue': [value: boolean];
  imported: [result: PackageImportResult];
}>();

/** 导入包大小上限（与后端一致） */
const MAX_SIZE = 200 * 1024 * 1024;

const file = ref<File | null>(null);
const uploadRef = useTemplateRef('uploadRef');
const preview = ref<PackagePreview | null>(null);
const previewing = ref(false);
const submitting = ref(false);
/** 自动创建缺失标签 */
const autoCreateTags = ref(false);

const visible = computed({
  get: () => props.modelValue,
  set: (v) => emit('update:modelValue', v),
});

/** 无效行（用于表格展示与错误清单） */
const invalidRows = computed<PackageRowPreview[]>(() =>
  (preview.value?.rows ?? []).filter((row) => row.status === 'invalid'),
);

/** 是否可以提交导入：必须先预览通过校验 */
const canImport = computed(
  () => !!preview.value && preview.value.invalid === 0 && preview.value.valid > 0,
);

watch(
  () => props.modelValue,
  (v) => {
    if (!v) reset();
  },
);

/** 重置状态 */
const reset = () => {
  file.value = null;
  preview.value = null;
  autoCreateTags.value = false;
};

// ! ----- 文件选择 -----
//#region
const onFileChange = (uploadFile: { raw?: File }) => {
  const raw = uploadFile.raw;
  if (!raw) return;

  if (!/\.zip$/i.test(raw.name)) {
    ElMessage.warning('仅支持 .zip 格式的导入包');
    reset();
    uploadRef.value?.clearFiles();
    return;
  }
  if (raw.size > MAX_SIZE) {
    ElMessage.warning('导入包不能超过 200MB');
    reset();
    uploadRef.value?.clearFiles();
    return;
  }

  file.value = raw;
  preview.value = null;
};

/** 重新选择时替换当前文件 */
const onExceed = (files: File[]) => {
  const raw = files[0];
  if (!raw) return;
  uploadRef.value?.clearFiles();
  uploadRef.value?.handleStart(raw);
};
//#endregion

// ! ----- 下载示例包 -----
//#region
const downloadingTemplate = ref(false);

const handleDownloadTemplate = async () => {
  if (!props.downloadTemplate) return;

  downloadingTemplate.value = true;
  try {
    const blob = await props.downloadTemplate();
    downloadBlob(props.templateFileName, blob);
    ElMessage.success('示例包下载完成，填写后回传即可导入');
  } catch (error) {
    ElMessage.error((error as Error)?.message || '示例包下载失败');
  } finally {
    downloadingTemplate.value = false;
  }
};
//#endregion

// ! ----- 校验预览 -----
//#region
const doPreview = async () => {
  if (!file.value) return ElMessage.warning('请先选择导入包');

  previewing.value = true;
  try {
    const result = await props.onPreview(file.value, autoCreateTags.value);
    preview.value = result;

    if (result.invalid > 0) {
      ElMessage.warning(`校验完成：有效 ${result.valid} 行，无效 ${result.invalid} 行`);
    } else {
      ElMessage.success(`校验完成：${result.valid} 行均可导入`);
    }
  } catch (error) {
    preview.value = null;
    ElMessage.error((error as Error)?.message || '导入包解析失败');
  } finally {
    previewing.value = false;
  }
};
//#endregion

// ! ----- 提交导入 -----
//#region
const doImport = async () => {
  if (!file.value || !canImport.value) return;

  submitting.value = true;
  try {
    const result = await props.onImport(file.value, autoCreateTags.value);
    const refTip = result.createdRefs?.length ? `，新建关联项 ${result.createdRefs.length} 个` : '';
    ElMessage.success(`导入成功：新增${props.entity} ${result.created} 条${refTip}`);
    emit('imported', result);
    visible.value = false;
  } catch (error) {
    ElMessage.error((error as Error)?.message || '导入失败');
  } finally {
    submitting.value = false;
  }
};
//#endregion

// ! ----- 错误清单 -----
//#region
const downloadErrors = () => {
  if (invalidRows.value.length === 0) return;

  const columns = [
    { title: '行号', key: 'rowNumber' },
    { title: '名称', key: 'name' },
    {
      title: '错误字段',
      value: (row: PackageRowPreview) => row.issues?.map((i) => i.field).join(' / ') ?? '',
    },
    {
      title: '错误原因',
      value: (row: PackageRowPreview) => row.issues?.map((i) => i.message).join('；') ?? '',
    },
  ];
  exportCsv(`${props.entity}导入错误清单.csv`, invalidRows.value, columns);
};
//#endregion
</script>

<template>
  <el-dialog v-model="visible" :title="`导入${entity}（ZIP 包）`" width="760px" destroy-on-close>
    <el-alert type="info" :closable="false" class="tip-alert">
      <template #title>
        {{
          structureTip ||
          '导入包结构：Excel 数据表（业务数据 + i18n 多语言表）。导出得到什么结构，导入时就提交什么结构。'
        }}
      </template>
    </el-alert>

    <div v-if="downloadTemplate" class="template-entry">
      <el-button
        text
        type="primary"
        :icon="Download"
        :loading="downloadingTemplate"
        @click="handleDownloadTemplate"
      >
        下载导入示例包
      </el-button>
      <span class="template-tip">示例包内含包结构说明与示例数据，填写后回传即可导入</span>
    </div>

    <el-upload
      ref="uploadRef"
      drag
      :auto-upload="false"
      :limit="1"
      accept=".zip"
      :on-change="onFileChange"
      :on-exceed="onExceed"
    >
      <div class="upload-inner">
        <p>将 ZIP 导入包拖到此处，或<em>点击选择</em></p>
        <p class="upload-tip">仅支持 .zip，最大 200MB</p>
      </div>
    </el-upload>

    <div v-if="showAutoCreateTags" class="options">
      <el-checkbox v-model="autoCreateTags">
        自动创建缺失标签（关闭时，包内引用的标签若系统中不存在将校验失败）
      </el-checkbox>
    </div>

    <div v-if="preview" class="summary">
      <el-tag type="info">共 {{ preview.total }} 行</el-tag>
      <el-tag type="success">有效 {{ preview.valid }} 行</el-tag>
      <el-tag v-if="preview.invalid > 0" type="danger">无效 {{ preview.invalid }} 行</el-tag>
      <el-button v-if="invalidRows.length > 0" link type="primary" @click="downloadErrors">
        下载错误清单
      </el-button>
    </div>

    <el-alert
      v-if="preview && preview.missingRefs.length > 0"
      type="warning"
      :closable="false"
      class="tip-alert"
    >
      <template #title>
        包内引用了系统中不存在的关联项：{{ preview.missingRefs.join('、') }}
        <template v-if="showAutoCreateTags && !autoCreateTags">
          ，请勾选「自动创建缺失标签」或先创建这些关联项
        </template>
      </template>
    </el-alert>

    <el-table v-if="invalidRows.length > 0" :data="invalidRows" height="240" class="error-table">
      <el-table-column prop="rowNumber" label="行号" width="70" />
      <el-table-column prop="name" label="名称" width="160" show-overflow-tooltip />
      <el-table-column label="问题">
        <template #default="{ row }">
          <div v-for="(issue, i) in row.issues" :key="i" class="issue-line">
            {{ issue.field }}：{{ issue.message }}
          </div>
        </template>
      </el-table-column>
    </el-table>

    <template #footer>
      <el-button @click="visible = false">取消</el-button>
      <el-button :disabled="!file" :loading="previewing" @click="doPreview">校验预览</el-button>
      <el-button type="primary" :disabled="!canImport" :loading="submitting" @click="doImport">
        开始导入
      </el-button>
    </template>
  </el-dialog>
</template>

<style scoped lang="less">
.tip-alert {
  margin-bottom: @spacing-md;
}

.template-entry {
  display: flex;
  align-items: center;
  gap: @spacing-sm;
  margin-bottom: @spacing-sm;
}

.template-tip {
  font-size: @font-size-xs;
  color: var(--color-text-placeholder);
}

.upload-inner {
  padding: @spacing-lg 0;
  color: var(--color-text-secondary);

  em {
    color: var(--el-color-primary);
    font-style: normal;
  }
}

.upload-tip {
  margin-top: @spacing-xs;
  font-size: @font-size-xs;
  color: var(--color-text-placeholder);
}

.options {
  margin: @spacing-md 0;
  font-size: @font-size-sm;
}

.summary {
  display: flex;
  align-items: center;
  gap: @spacing-sm;
  margin-bottom: @spacing-sm;
}

.error-table {
  margin-top: @spacing-sm;
}

.issue-line {
  font-size: @font-size-sm;
  line-height: 1.6;
}
</style>
