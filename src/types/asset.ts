import type { PageQuery } from './common';

/** GET /api/assets/tags -> [{id,name}] */
export interface AssetTag {
  id: number;
  name: string;
}

/** 标签创建/更新请求 */
export interface AssetTagPayload {
  name: string;
}

/** 素材 */
export interface DesignAsset {
  id: number;
  name: string;
  fileURL: string;
  tagIds: number[];
  type: string;
  size: number;
  thumbnail: string;
  metadata: Record<string, unknown> | null;
  createdAt: string;
  updatedAt: string;
}

/** 素材创建/更新请求 */
export interface DesignAssetPayload {
  name: string;
  fileURL: string;
  tagIds?: number[];
  type?: string;
  size?: number;
  thumbnail?: string;
  metadata?: Record<string, unknown> | null;
}

export interface AssetQuery extends PageQuery {
  keyword?: string;
  type?: string;
  tagIds?: number;
}
