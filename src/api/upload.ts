import { http } from '@/utils/request';
import type { UploadResult } from '@/types';

/**
 * 上传文件（multipart 字段 file）
 * - 后端 10MB 限制，仅图片：svg/png/jpg/jpeg/webp
 * - 返回 {message,url}，url 形如 /uploads/<uuid>.<ext>
 */
export function uploadFile(file: File) {
  const form = new FormData();
  form.append('file', file);
  return http.post<UploadResult>('/admin/upload', form, {
    headers: { 'Content-Type': 'multipart/form-data' },
  });
}
