import { http } from '@/utils/request';
import { readBlobError } from '@/utils/file';
import type { PackageExportParams, PackageImportResult, PackagePreview } from '@/types';

/**
 * 导入导出包（ZIP + Excel）通用接口。
 * 各业务域只需给出自己的路由前缀即可复用。
 */

/** 导出包（ZIP）。后端返回二进制流，这里静默处理错误，由调用方给出具体提示。 */
export async function exportPackage(url: string, params: PackageExportParams): Promise<Blob> {
  const query: Record<string, unknown> = { ...params };

  // 数组参数统一转成逗号分隔（ids / tagIds 等）
  Object.keys(query).forEach((key) => {
    const value = query[key];
    if (Array.isArray(value)) query[key] = value.join(',');
  });
  query.fields = Array.isArray(params.fields) ? params.fields.join(',') : '';

  try {
    return await http.get<Blob>(url, query, {
      responseType: 'blob',
      slient: true,
      timeout: 0,
    });
  } catch (error) {
    const blob = (error as { response?: { data?: Blob } })?.response?.data;
    if (blob instanceof Blob) {
      const message = await readBlobError(blob);
      throw new Error(message || '导出失败');
    }
    throw error;
  }
}

/** 下载导入模板（示例 ZIP 包） */
export async function downloadPackageTemplate(url: string): Promise<Blob> {
  try {
    return await http.get<Blob>(url, undefined, {
      responseType: 'blob',
      slient: true,
    });
  } catch (error) {
    const blob = (error as { response?: { data?: Blob } })?.response?.data;
    if (blob instanceof Blob) {
      const message = await readBlobError(blob);
      throw new Error(message || '模板下载失败');
    }
    throw error;
  }
}

/** 导入预览（不写库） */
export function previewPackage(
  url: string,
  file: File,
  extra?: Record<string, string>,
): Promise<PackagePreview> {
  const form = new FormData();
  form.append('file', file);
  Object.entries(extra ?? {}).forEach(([key, value]) => form.append(key, value));
  return http.post<PackagePreview>(url, form, { timeout: 0 });
}

/** 导入提交（整批事务） */
export function importPackage(
  url: string,
  file: File,
  extra?: Record<string, string>,
): Promise<PackageImportResult> {
  const form = new FormData();
  form.append('file', file);
  Object.entries(extra ?? {}).forEach(([key, value]) => form.append(key, value));
  return http.post<PackageImportResult>(url, form, { timeout: 0 });
}
