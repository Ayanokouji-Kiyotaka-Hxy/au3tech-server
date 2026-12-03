<script setup lang="ts">
import { uploadFile } from '@/api/upload';
import { Delete, Plus } from '@element-plus/icons-vue';
import { ElMessage } from 'element-plus';
import { computed, inject, onBeforeUnmount, ref, useTemplateRef, watch } from 'vue';
import { FormDialogUploadContextKey } from '../FormDialog/context';

interface Props {
  /** 已上传的 url 或 deferred 模式下的本地 blob url */
  modelValue?: string;
  /** 允许的扩展名（不带点），默认与后端一致 */
  accept?: string[];
  /** 最大字节数，默认 10MB（后端限制） */
  maxSize?: number;
  disabled?: boolean;
  /** 预览框边长，数字按 px */
  size?: number | string;
  /** 无图时的占位文案 */
  placeholder?: string;
  /** 是否显示类型/大小提示 */
  showTip?: boolean;
  /** 上传模式
   * - auto（默认）：在 FormDialog 内自动 deferred，独立使用时 immediate
   * - immediate：选文件后立即上传（原行为）
   * - deferred：选文件仅本地预览，FormDialog 提交时才真正上传；取消则不会在服务端留文件
   */
  mode?: 'auto' | 'immediate' | 'deferred';
}

const props = withDefaults(defineProps<Props>(), {
  modelValue: '',
  accept: () => ['svg', 'png', 'jpg', 'jpeg', 'webp'],
  maxSize: 10 * 1024 * 1024,
  disabled: false,
  size: 100,
  placeholder: '点击上传',
  showTip: true,
  mode: 'auto',
});

const emit = defineEmits<{
  'update:modelValue': [v: string];
  change: [v: string];
  success: [url: string];
  error: [err: unknown];
}>();

// ! ----- 上传上下文 -----
const uploadCtx = inject(FormDialogUploadContextKey, null);
const isDeferred = computed(() => {
  if (props.mode === 'immediate') return false;
  if (props.mode === 'deferred') return true;
  return !!uploadCtx;
});

// ! ----- ref -----
const fileInputRef = useTemplateRef<HTMLInputElement>('fileInputRef');
const uploading = ref(false);
const pendingFile = ref<File | null>(null);
const blobUrl = ref('');

// ! ----- 计算 -----
const previewUrl = computed(() => {
  if (isDeferred.value && blobUrl.value) return blobUrl.value;
  return props.modelValue || '';
});
const previewList = computed(() => (previewUrl.value ? [previewUrl.value] : []));
const acceptAttr = computed(() => props.accept.map((e) => `.${e}`).join(','));
const acceptTip = computed(() => props.accept.map((e) => e.toUpperCase()).join(' / '));
const sizeTip = computed(() => {
  if (props.maxSize >= 1024 * 1024) return `${(props.maxSize / 1024 / 1024).toFixed(0)}MB`;
  return `${Math.round(props.maxSize / 1024)}KB`;
});
const boxStyle = computed(() => {
  const s = typeof props.size === 'number' ? `${props.size}px` : props.size;
  return { width: s, height: s };
});

// ! ----- blob 生命周期 -----
const revokeBlob = () => {
  if (blobUrl.value) {
    URL.revokeObjectURL(blobUrl.value);
    blobUrl.value = '';
  }
};

// ! ----- 交互 -----
const triggerSelect = () => {
  if (props.disabled || uploading.value) return;
  fileInputRef.value?.click();
};

const onFileChange = (e: Event) => {
  const input = e.target as HTMLInputElement;
  const file = input.files?.[0];
  input.value = ''; // 允许重复选同一文件
  if (!file) return;
  void handleFile(file);
};

const validDate = (file: File): string | null => {
  const ext = (file.name.split('.').pop() || '').toLowerCase();
  if (!props.accept.includes(ext)) return `仅支持 ${acceptTip.value} 格式`;
  if (file.size > props.maxSize) return `文件大小不能超过 ${sizeTip.value}`;
  return null;
};

const handleFile = async (file: File) => {
  const err = validDate(file);
  if (err) return ElMessage.warning(err);

  if (isDeferred.value) {
    // 仅本地预览，占位 modelValue 为 blob url（保证 required 校验通过）
    revokeBlob();
    pendingFile.value = file;
    blobUrl.value = URL.createObjectURL(file);
    emit('update:modelValue', blobUrl.value);
    emit('change', blobUrl.value);
    return;
  }

  uploading.value = true;
  try {
    const res = await uploadFile(file);
    if (!res?.url) return ElMessage.error('上传成功但未返回地址');

    emit('update:modelValue', res.url);
    emit('change', res.url);
    emit('success', res.url);
    ElMessage.success('上传成功');
  } catch (e) {
    // 错误提示已由 request.ts 统一处理，这里仅透传给调用方
    emit('error', e);
  } finally {
    uploading.value = false;
  }
};

/**
 * flush：由 FormDialog 在提交前调用。
 * deferred 模式下把 pendingFile 真正上传，modelValue 换成真实 url。
 * 上传失败会抛出，FormDialog 中断提交。
 */
async function flush() {
  if (!isDeferred.value) return;
  const file = pendingFile.value;
  if (!file) return;

  uploading.value = true;
  try {
    const res = await uploadFile(file);
    if (!res?.url) throw new Error('upload-no-url');
    pendingFile.value = null;
    revokeBlob();
    emit('update:modelValue', res.url);
    emit('change', res.url);
    emit('success', res.url);
  } finally {
    uploading.value = false;
  }
}

// ! ----- 注册到 FormDialog -----
if (uploadCtx && isDeferred.value) {
  uploadCtx.registerFlusher(flush);
  onBeforeUnmount(() => {
    uploadCtx.unregisterFlusher(flush);
    revokeBlob();
  });
} else {
  onBeforeUnmount(revokeBlob);
}

// 外部清空（如父组件重置表单）时，同步清空 pending 与 blob
watch(
  () => props.modelValue,
  (v) => {
    if (!v && blobUrl.value) {
      pendingFile.value = null;
      revokeBlob();
    }
  },
);

const onClear = () => {
  if (props.disabled || uploading.value) return;
  emit('update:modelValue', '');
  emit('change', '');
};

defineExpose({ clear: onClear, triggerSelect, flush });
</script>

<template>
  <div class="upload-button">
    <input
      ref="fileInputRef"
      type="file"
      class="upload-button__input"
      :accept="acceptAttr"
      @change="onFileChange"
    />

    <!-- 无图：上传占位 -->
    <div
      v-if="!previewUrl"
      class="upload-button__trigger"
      :class="{ 'is-disabled': disabled, 'is-loading': uploading }"
      :style="boxStyle"
      @click="triggerSelect"
    >
      <el-icon class="upload-button__icon" :class="{ 'is-loading': uploading }">
        <Loading v-if="uploading" />
        <Plus v-else />
      </el-icon>
      <span class="upload-button__text">{{ uploading ? '上传中' : placeholder }}</span>
    </div>

    <!-- 有图：预览 + mask -->
    <div v-else class="upload-button__preview" :style="boxStyle">
      <el-image
        :src="previewUrl"
        :preview-src-list="previewList"
        :initial-index="0"
        fit="cover"
        class="upload-button__img"
        preview-teleported
        :hide-on-click-modal="true"
      >
        <template #error>
          <div class="upload-button__error">
            <el-icon><Picture /></el-icon>
          </div>
        </template>
      </el-image>

      <div class="upload-button__mask">
        <el-tooltip content="替换" placement="top">
          <el-button circle size="small" :icon="Plus" @click.stop="triggerSelect" />
        </el-tooltip>
        <el-tooltip content="删除" placement="top">
          <el-button circle size="small" type="danger" :icon="Delete" @click.stop="onClear" />
        </el-tooltip>
      </div>

      <!-- deferred 且未提交：显示“待上传”提示，帮助用户理解 -->
      <div v-if="isDeferred && pendingFile" class="upload-button__pending">待提交上传</div>

      <div v-if="uploading" class="upload-button__loading">
        <el-icon class="is-loading"><Loading /></el-icon>
      </div>
    </div>

    <div v-if="showTip" class="upload-button__tip">{{ acceptTip }}，不超过 {{ sizeTip }}</div>
  </div>
</template>

<style scoped lang="less">
.upload-button {
  display: inline-flex;
  flex-direction: column;
  align-items: flex-start;
  gap: @spacing-xs;

  .upload-button__input {
    display: none;
  }

  // 上传占位
  .upload-button__trigger {
    display: flex;
    flex-direction: column;
    align-items: center;
    justify-content: center;
    gap: @spacing-xs;
    border: 1px dashed var(--color-border-dark);
    border-radius: @border-radius-base;
    background: var(--color-bg-page);
    color: var(--color-text-secondary);
    cursor: pointer;
    transition:
      border-color 0.2s,
      color 0.2s,
      background-color 0.3s;

    &:hover {
      border-color: var(--color-primary);
      color: var(--color-primary);
    }
    &.is-disabled {
      cursor: not-allowed;
      opacity: 0.6;
    }
    &.is-loading {
      cursor: wait;
    }

    .upload-button__icon {
      font-size: 22px;
    }

    .upload-button__text {
      font-size: @font-size-xs;
      line-height: 1.2;
    }
  }

  .upload-button__preview {
    position: relative;
    border-radius: @border-radius-base;
    overflow: hidden;
    border: 1px solid var(--color-border-light);
    background: var(--color-bg-page);

    .upload-button__img {
      width: 100%;
      height: 100%;
      display: block;
      cursor: zoom-in;

      .upload-button__error {
        width: 100%;
        height: 100%;
        display: flex;
        align-items: center;
        justify-content: center;
        color: var(--color-text-placeholder);
        font-size: 24px;
      }
    }

    .upload-button__mask {
      position: absolute;
      inset: 0;
      background: rgba(0, 0, 0, 0.45);
      display: flex;
      align-items: center;
      justify-content: center;
      gap: @spacing-sm;
      opacity: 0;
      transition: opacity 0.2s;
      // 关键：整块不拦截点击，让 el-image 仍可被点开预览
      pointer-events: none;

      .el-button {
        pointer-events: auto;
      }
    }

    &:hover .upload-button__mask {
      opacity: 1;
    }

    .upload-button__pending {
      position: absolute;
      left: 0;
      right: 0;
      bottom: 0;
      background: color-mix(in srgb, var(--color-warning) 85%, transparent);
      color: #fff;
      font-size: 10px;
      line-height: 18px;
      text-align: center;
      pointer-events: none;
    }

    .upload-button__loading {
      position: absolute;
      inset: 0;
      display: flex;
      align-items: center;
      justify-content: center;
      background: rgba(0, 0, 0, 0.35);
      color: #fff;
      font-size: 24px;
    }
  }

  .upload-button__tip {
    font-size: @font-size-xs;
    color: var(--color-text-placeholder);
    line-height: 1.3;
    // max-width: 240px;
  }
}
</style>
