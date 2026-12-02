import { http } from '@/utils/request';
import type { AxiosRequestConfig } from 'axios';
import type {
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
