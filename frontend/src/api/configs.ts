import { http } from '@/utils/request';
import type { AxiosRequestConfig } from 'axios';
import type { MachineBasic, MachineConfig, MachineConfigPayload } from '@/types';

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
