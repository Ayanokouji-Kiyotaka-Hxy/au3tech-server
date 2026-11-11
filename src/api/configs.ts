import { http } from '@/utils/request';
import type { MachineConfig, MachineConfigMap, MachineConfigPayload } from '@/types';

/** GET /api/configs 返回 map[machineId]cfg */
export function listConfigs() {
  return http.get<MachineConfigMap>('/configs');
}

/** 单机配置；不存在时后端返回空配置结构 */
export function getConfig(machineId: string) {
  return http.get<MachineConfig>(`/configs/${machineId}`);
}

/** upsert 保存 4 个 JSON 块 */
export function saveConfig(machineId: string, data: MachineConfigPayload) {
  return http.put<MachineConfig>(`/configs/${machineId}`, data);
}

export function deleteConfig(machineId: string) {
  return http.delete<void>(`/configs/${machineId}`);
}
