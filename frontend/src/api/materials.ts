import { http } from '@/utils/request';
import * as packageApi from './package';
import type { AxiosRequestConfig } from 'axios';
import type {
  CategoryTreeQuery,
  DeleteReferenceInfo,
  FeatureQuery,
  Material,
  MaterialCategory,
  MaterialCategoryPayload,
  MaterialFeature,
  MaterialFeaturePayload,
  MaterialPayload,
  MaterialQuery,
  MaterialScheme,
  MaterialSchemePayload,
  PackageExportParams,
  PackageImportResult,
  PackagePreview,
  PageResult,
} from '@/types';

// ---------- 分类 ----------
export function getCategoryTree(params?: CategoryTreeQuery) {
  return http.get<MaterialCategory[]>('/materials/categories/tree', params);
}

export function getCategory(id: number) {
  return http.get<MaterialCategory>(`/materials/categories/${id}`);
}

export function createCategory(data: MaterialCategoryPayload) {
  return http.post<MaterialCategory>('/materials/categories', data);
}

export function updateCategory(id: number, data: MaterialCategoryPayload) {
  return http.put<MaterialCategory>(`/materials/categories/${id}`, data);
}

export function deleteCategory(id: number, config?: AxiosRequestConfig) {
  return http.delete<void>(`/materials/categories/${id}`, config);
}

// ---------- 特性（只读，CRUD 属 B7 可裁剪） ----------
export function listFeatures(params?: FeatureQuery) {
  return http.get<PageResult<MaterialFeature>>('/materials/features', params);
}

export function getFeature(id: number) {
  return http.get<MaterialFeature>(`/materials/features/${id}`);
}

export function createFeature(data: MaterialFeaturePayload) {
  return http.post<MaterialFeature>('/materials/features', data);
}

export function updateFeature(id: number, data: MaterialFeaturePayload) {
  return http.put<MaterialFeature>(`/materials/features/${id}`, data);
}

export function deleteFeature(id: number, config?: AxiosRequestConfig) {
  return http.delete<void>(`/materials/features/${id}`, config);
}

/** 删除前引用预检：该特性被哪些材料引用 */
export function getFeatureReferences(id: number, config?: AxiosRequestConfig) {
  return http.get<DeleteReferenceInfo>(`/materials/features/${id}/references`, undefined, config);
}

// ---------- 材料 ----------
export function listMaterials(params?: MaterialQuery) {
  return http.get<PageResult<Material>>('/materials', params);
}

export function getMaterial(id: number, params?: { locale?: string }) {
  return http.get<Material>(`/materials/${id}`, params);
}

export function createMaterial(data: MaterialPayload) {
  return http.post<Material>('/materials', data);
}

export function updateMaterial(id: number, data: MaterialPayload) {
  return http.put<Material>(`/materials/${id}`, data);
}

export function deleteMaterial(id: number, config?: AxiosRequestConfig) {
  return http.delete<void>(`/materials/${id}`, config);
}

// ---------- 材料导入导出包（ZIP + Excel） ----------

/** 导出材料包（ZIP） */
export function exportMaterialPackage(params: PackageExportParams): Promise<Blob> {
  return packageApi.exportPackage('/materials/export', params);
}

/** 下载材料导入模板（示例 ZIP 包） */
export function downloadMaterialImportTemplate(): Promise<Blob> {
  return packageApi.downloadPackageTemplate('/materials/import/template');
}

/** 材料导入预览（不写库） */
export function previewMaterialPackage(file: File): Promise<PackagePreview> {
  return packageApi.previewPackage('/materials/import/preview', file);
}

/** 材料导入提交（整批事务） */
export function importMaterialPackage(file: File): Promise<PackageImportResult> {
  return packageApi.importPackage('/materials/import', file);
}

// ---------- 工艺方案 ----------
export function createScheme(materialId: number, data: MaterialSchemePayload) {
  return http.post<MaterialScheme>(`/materials/${materialId}/schemes`, data);
}

export function updateScheme(schemeId: number, data: MaterialSchemePayload) {
  return http.put<MaterialScheme>(`/materials/schemes/${schemeId}`, data);
}

export function deleteScheme(schemeId: number) {
  return http.delete<void>(`/materials/schemes/${schemeId}`);
}

/** 删除前引用预检：方案的归属材料与删除影响 */
export function getSchemeReferences(schemeId: number, config?: AxiosRequestConfig) {
  return http.get<DeleteReferenceInfo>(`/materials/schemes/${schemeId}/references`, undefined, config);
}

export function setDefaultScheme(schemeId: number) {
  return http.put<void>(`/materials/schemes/${schemeId}/default`);
}
