import { http } from '@/utils/request';
import * as packageApi from './package';
import type { AxiosRequestConfig } from 'axios';
import type {
  AssetQuery,
  AssetTag,
  AssetTagPayload,
  AssetTagQuery,
  DeleteReferenceInfo,
  DesignAsset,
  DesignAssetPayload,
  PackageExportParams,
  PackageImportResult,
  PackagePreview,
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

/** 导出素材包（ZIP） */
export function exportAssetPackage(params: PackageExportParams): Promise<Blob> {
  return packageApi.exportPackage('/assets/export', params);
}

/** 下载导入模板（示例 ZIP 包） */
export function downloadAssetImportTemplate(): Promise<Blob> {
  return packageApi.downloadPackageTemplate('/assets/import/template');
}

/** 导入预览（不写库） */
export function previewAssetPackage(
  file: File,
  autoCreateTags: boolean,
): Promise<PackagePreview> {
  return packageApi.previewPackage('/assets/import/preview', file, {
    autoCreateTags: String(autoCreateTags),
  });
}

/** 导入提交（整批事务） */
export function importAssetPackage(
  file: File,
  autoCreateTags: boolean,
): Promise<PackageImportResult> {
  return packageApi.importPackage('/assets/import', file, {
    autoCreateTags: String(autoCreateTags),
  });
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

// ! ----- 标签导入导出包（ZIP + Excel）-----
//#region

/** 导出标签包（ZIP） */
export function exportTagPackage(params: PackageExportParams): Promise<Blob> {
  return packageApi.exportPackage('/assets/tags/export', params);
}

/** 下载标签导入模板（示例 ZIP 包） */
export function downloadTagImportTemplate(): Promise<Blob> {
  return packageApi.downloadPackageTemplate('/assets/tags/import/template');
}

/** 标签导入预览（不写库） */
export function previewTagPackage(file: File): Promise<PackagePreview> {
  return packageApi.previewPackage('/assets/tags/import/preview', file);
}

/** 标签导入提交（整批事务） */
export function importTagPackage(file: File): Promise<PackageImportResult> {
  return packageApi.importPackage('/assets/tags/import', file);
}

//#endregion
