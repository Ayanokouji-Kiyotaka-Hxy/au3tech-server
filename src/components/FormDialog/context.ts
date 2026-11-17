import type { InjectionKey } from 'vue';

/**
 * FormDialog 上传上下文：
 * 内部 UploadButton（deferred 模式）挂载时注册 flush 回调，
 * FormDialog 提交前统一 flush，确保表单里的 blob url 被替换成真实 url。
 */
export interface FormDialogUploadContext {
  registerFlusher: (fn: () => Promise<void>) => void;
  unregisterFlusher: (fn: () => Promise<void>) => void;
}

export const FormDialogUploadContextKey: InjectionKey<FormDialogUploadContext> =
  Symbol('FormDialogUploadContext');
