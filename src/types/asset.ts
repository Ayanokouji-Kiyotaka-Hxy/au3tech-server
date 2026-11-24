import type { PageQuery } from './common';

// ! ----- 标签 -----

/** 标签多语言内容 */
export interface AssetTagI18n {
  name: string;
}

/** 标签实体 */
export interface AssetTag {
  id: number;
  name: string;
  createdAt: string;
  updatedAt: string;
  locale: string[];
  i18n: Record<string, AssetTagI18n> | null;
}

/** 标签创建/更新 */
export interface AssetTagPayload {
  name: string;
  i18n?: Record<string, AssetTagI18n> | null;
}

/** */
export interface AssetTagQuery extends PageQuery {
  locale?: string;
}

// ! ----- 素材 -----

/** 素材多语言内容 */
export interface AssetI18n {
  name: string;
}

/** 素材实体 */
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
  locale: string[];
  i18n: Record<string, AssetI18n> | null;
}

/** 素材创建/更新 */
export interface DesignAssetPayload {
  name: string;
  fileURL: string;
  tagIds?: number[];
  thumbnail?: string | null;
  metadata?: Record<string, unknown> | null;
  i18n?: Record<string, AssetI18n> | null;
}

/** 素材列表查询 */
export interface AssetQuery extends PageQuery {
  keyword?: string;
  type?: string;
  tagIds?: number;
  /** 按 locale 动态填充 name */
  locale?: string;
}
