import { http } from '@/utils/request';
import * as packageApi from './package';
import type { AxiosRequestConfig } from 'axios';
import type {
  MachineBasic,
  MachineConfig,
  MachineConfigPayload,
  PackageExportParams,
  PackageImportResult,
  PackagePreview,
} from '@/types';

export function listConfigs() {
  return http.get<MachineConfig[]>('/configs');
}

export function listBasicConfigs() {
  return http.get<MachineBasic[]>('/configs/machines');
}

export function getConfig(machineId: string) {
  return http.get<MachineConfig>(`/configs/${machineId}`);
}

export function createConfig(data: MachineConfigPayload) {
  return http.post<MachineConfig>('/configs', data);
}

export function updateConfig(machineId: string, data: MachineConfigPayload) {
  return http.put<MachineConfig>(`/configs/${machineId}`, data);
}

export function deleteConfig(machineId: string, config?: AxiosRequestConfig) {
  return http.delete<void>(`/configs/${machineId}`, config);
}

// ---------- 机型配置导入导出包（ZIP + Excel） ----------

/** 导出机型配置包（ZIP） */
export function exportConfigPackage(params: PackageExportParams): Promise<Blob> {
  return packageApi.exportPackage('/configs/export', params);
}

/** 下载机型配置导入模板（示例 ZIP 包） */
export function downloadConfigImportTemplate(): Promise<Blob> {
  return packageApi.downloadPackageTemplate('/configs/import/template');
}

/** 机型配置导入预览（不写库） */
export function previewConfigPackage(file: File): Promise<PackagePreview> {
  return packageApi.previewPackage('/configs/import/preview', file);
}

/** 机型配置导入提交（整批事务） */
export function importConfigPackage(file: File): Promise<PackageImportResult> {
  return packageApi.importPackage('/configs/import', file);
}
