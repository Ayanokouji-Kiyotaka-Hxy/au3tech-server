import type { PageQuery } from './common';

/** 材料分类 */
export interface MaterialCategory {
  id: number;
  parentId: number | null;
  slug: string;
  source: string;
  name: string;
  sortOrder: number;
  vendorKey: string | null;
  createdAt: string;
  updatedAt: string;
  locale: string[];
  i18n?: Record<string, CategoryI18n> | null;
  children?: MaterialCategory[];
  /** withCount=true 时返回：该分类及其所有后代分类关联的材料数合计（子树累计） */
  materialCount?: number;
  /** withCount=true 时返回：该分类直接关联的材料数（不含子分类），与删除校验口径一致 */
  directMaterialCount?: number;
}

/** 分类创建/更新请求 */
export interface MaterialCategoryPayload {
  parentId: number | null;
  name: string;
  sortOrder: number;
  source?: string;
  vendorKey?: string | null;
  i18n?: Record<string, CategoryI18n> | null;
}

/** 材料分类多语言 */
export interface CategoryI18n {
  name: string;
}

/** 材料特性：GET /api/materials/features */
export interface MaterialFeature {
  id: number;
  content: string;
  iconUrl: string;
  detailUrl: string;
  sortOrder: number;
  createdAt: string;
  updatedAt: string;
  description: string;
  locale: string[];
  i18n: Record<string, FeatureI18n> | null;
  /** withCount=true 时返回：引用该特性的材料数 */
  materialCount?: number;
}

/** 材料特性创建/更新请求 */
export interface MaterialFeaturePayload {
  content: string;
  iconUrl: string | null;
  detailUrl: string | null;
  sortOrder: number;
  i18n?: Record<string, FeatureI18n> | null; // 国际化页
}

/** 材料特性多语言 */
export interface FeatureI18n {
  content: string;
  description: string | null;
}

/** 工艺方案（paramsList 为参数列表，结构由后端定义） */
export interface MaterialScheme {
  id: number;
  materialId: number;
  schemeName: string;
  machineId: string;
  modeId: string;
  processType: string;
  laserType: string;
  isDefault: boolean;
  paramsList: Record<string, unknown>[] | null;
}

/** 方案创建/更新请求 */
export interface MaterialSchemePayload {
  schemeName: string;
  machineId: string;
  modeId: string;
  processType: string;
  laserType: string;
  isDefault: boolean;
  paramsList?: Record<string, unknown>[] | null;
}

/** 材料实体（注意：材料字段为 camelCase createdAt/updatedAt） */
export interface Material {
  id: number;
  categoryId: number;
  source: string;
  name: string;
  brand: string;
  thicknessMm: number;
  /** 特性描述（自由文本，与 featureIds 关联的特性标签不同） */
  characteristics: string;
  locale: string[];
  i18n: Record<string, MaterialI18n> | null;
  featureIds: number[];
  createdAt: string;
  updatedAt: string;
  schemes: MaterialScheme[];
  schemeCount: number;
}

/** 材料创建/更新请求 */
export interface MaterialPayload {
  categoryId: number;
  source: string;
  name: string;
  brand: string;
  thicknessMm: number;
  characteristics: string;
  featureIds?: number[];
  schemes?: MaterialSchemePayload[];
  i18n?: Record<string, MaterialI18n> | null;
}

/** 材料多语言 */
export interface MaterialI18n {
  name: string;
}

/** 材料列表查询 */
export interface MaterialQuery extends PageQuery {
  categoryId?: number;
  keyword?: string;
  locale?: string;
  /** 服务端排序字段（后端白名单校验） */
  sortBy?: string;
  /** 服务端排序方向 */
  sortOrder?: 'asc' | 'desc';
}

/** 分类树查询 */
export interface CategoryTreeQuery {
  locale?: string;
  /** 是否返回 materialCount（该分类直接关联的材料数） */
  withCount?: boolean;
}

/** 特性列表查询（无分页） */
export interface FeatureQuery extends PageQuery {
  keyword?: string;
  locale?: string;
  /** 服务端排序字段（后端白名单校验） */
  sortBy?: string;
  /** 服务端排序方向 */
  sortOrder?: 'asc' | 'desc';
  /** 是否返回 materialCount（引用该特性的材料数） */
  withCount?: boolean;
}
