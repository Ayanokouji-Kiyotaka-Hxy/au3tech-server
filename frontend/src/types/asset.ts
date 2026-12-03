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
  /** withCount=true 时返回 */
  assetCount?: number;
  /** keyword 非空时返回：标签名命中 / 素材名命中 */
  matchedBy?: 'tagName' | 'assetName';
}

/** 标签创建/更新 */
export interface AssetTagPayload {
  name: string;
  i18n?: Record<string, AssetTagI18n> | null;
}

/** 标签列表查询 */
export interface AssetTagQuery extends PageQuery {
  locale?: string;
  /** 按标签名 / i18n 名，或命中素材的标签过滤 */
  keyword?: string;
  /** 是否返回 assetCount */
  withCount?: boolean;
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
  /** searchFields 包含 tag 且 keyword 非空时返回 */
  matchedTagIds?: number[];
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
  tagIds?: number | number[];
  /** tagIds 的匹配方式：all=交集（默认），any=并集 */
  tagMatch?: 'all' | 'any';
  /** keyword 的匹配范围：name=素材名（默认），tag=标签名，name,tag=两者 */
  searchFields?: 'name' | 'tag' | 'name,tag';
  /** 按 locale 动态填充 name */
  locale?: string;
  /** 服务端排序字段（后端白名单校验） */
  sortBy?: string;
  /** 服务端排序方向 */
  sortOrder?: 'asc' | 'desc';
}

// ! ----- 素材导入导出包（ZIP + Excel）-----
//#region

/** 素材包导出范围 */
export type AssetPackageScope = 'current' | 'all' | 'selected';

/** 素材包导出参数 */
export interface AssetPackageExportParams {
  /** 导出范围：当前页 / 全部筛选结果 / 选中行 */
  scope: AssetPackageScope;
  /** 选中行导出的素材 ID */
  ids?: number[];
  /** 当前页（scope=current） */
  page?: number;
  /** 每页条数（scope=current） */
  size?: number;
  keyword?: string;
  type?: string;
  tagIds?: number[];
  tagMatch?: 'all' | 'any';
  searchFields?: 'name' | 'tag' | 'name,tag';
  locale?: string;
  sortBy?: string;
  sortOrder?: string;
  /** 导出列（顺序即列序） */
  fields: string[];
}

/** 导入行的问题 */
export interface AssetPackageIssue {
  field: string;
  message: string;
}

/** 导入行的预览结果 */
export interface AssetPackageRowPreview {
  /** Excel 中的行号 */
  rowNumber: number;
  name: string;
  status: 'valid' | 'invalid';
  issues?: AssetPackageIssue[];
}

/** 导入预览结果（不写库） */
export interface AssetPackagePreview {
  total: number;
  valid: number;
  invalid: number;
  rows: AssetPackageRowPreview[];
  /** 包内引用但系统中不存在的标签 */
  missingTags: string[];
}

/** 导入提交结果 */
export interface AssetPackageImportResult {
  created: number;
  /** 本次自动创建的标签 */
  createdTags: string[];
  assetIds: number[];
}

//#endregion
