import { http } from '@/utils/request';
import { readBlobError } from '@/utils/file';
import type { AxiosRequestConfig } from 'axios';
import type {
  AssetPackageExportParams,
  AssetPackageImportResult,
  AssetPackagePreview,
  AssetQuery,
  AssetTag,
  AssetTagPayload,
  AssetTagQuery,
  DeleteReferenceInfo,
  DesignAsset,
  DesignAssetPayload,
  PageResult,
} from '@/types';

// ! ----- 素材 -----
export function listAssets(params?: AssetQuery) {
  const query: Record<string, unknown> = { ...params };
  if (Array.isArray(query.tagIds))
    query.tagIds = query.tagIds.length > 0 ? query.tagIds.join(',') : undefined;
  return http.get<PageResult<DesignAsset>>('/assets', query);
}

export function getAsset(id: number) {
  return http.get<DesignAsset>(`/assets/${id}`);
}

export function createAsset(data: DesignAssetPayload, config?: AxiosRequestConfig) {
  return http.post<DesignAsset>('/assets', data, config);
}

export function updateAsset(
  id: number,
  data: DesignAssetPayload,
  config?: AxiosRequestConfig,
) {
  return http.put<DesignAsset>(`/assets/${id}`, data, config);
}

export function deleteAsset(id: number, config?: AxiosRequestConfig) {
  return http.delete<void>(`/assets/${id}`, config);
}

// ! ----- 素材导入导出包（ZIP + Excel）-----
//#region

/**
 * 导出素材包（ZIP）。
 * 后端返回二进制流，这里静默处理错误，由调用方给出具体提示。
 */
export async function exportAssetPackage(params: AssetPackageExportParams): Promise<Blob> {
  const query: Record<string, unknown> = { ...params };
  if (params.ids && params.ids.length > 0) query.ids = params.ids.join(',');
  if (params.tagIds && params.tagIds.length > 0) query.tagIds = params.tagIds.join(',');
  query.fields = params.fields.join(',');

  try {
    return await http.get<Blob>('/assets/export', query, {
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
export async function downloadAssetImportTemplate(): Promise<Blob> {
  try {
    return await http.get<Blob>('/assets/import/template', undefined, {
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
export function previewAssetPackage(
  file: File,
  autoCreateTags: boolean,
): Promise<AssetPackagePreview> {
  const form = new FormData();
  form.append('file', file);
  form.append('autoCreateTags', String(autoCreateTags));
  return http.post<AssetPackagePreview>('/assets/import/preview', form, {
    timeout: 0,
  });
}

/** 导入提交（整批事务） */
export function importAssetPackage(
  file: File,
  autoCreateTags: boolean,
): Promise<AssetPackageImportResult> {
  const form = new FormData();
  form.append('file', file);
  form.append('autoCreateTags', String(autoCreateTags));
  return http.post<AssetPackageImportResult>('/assets/import', form, { timeout: 0 });
}

//#endregion

// ! ----- 标签 -----
export function listTags(params?: AssetTagQuery) {
  return http.get<AssetTag[]>('/assets/tags', params);
}

export function getTag(id: number) {
  return http.get<AssetTag>(`/assets/tags/${id}`);
}

export function createTag(data: AssetTagPayload) {
  return http.post<AssetTag>('/assets/tags', data);
}

export function updateTag(id: number, data: AssetTagPayload) {
  return http.put<AssetTag>(`/assets/tags/${id}`, data);
}

export function deleteTag(id: number, config?: AxiosRequestConfig) {
  return http.delete<void>(`/assets/tags/${id}`, config);
}

/** 删除前引用预检：该标签被哪些素材引用 */
export function getTagReferences(id: number, config?: AxiosRequestConfig) {
  return http.get<DeleteReferenceInfo>(`/assets/tags/${id}/references`, undefined, config);
}
