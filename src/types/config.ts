/**
 * configData：json.RawMessage 解析后的任意 JSON 结构。
 * 通常是 object，也可能是 array 或 null，具体业务结构由后端定义。
 */
export type MachineConfigData = Record<string, unknown> | unknown[] | null;

/** 机型完整配置实体 */
export interface MachineConfig {
  machineId: string;
  machineName: string;
  configData: MachineConfigData;
  createdAt: string;
  updatedAt: string;
}

/** 保存配置请求 */
export interface MachineConfigPayload {
  machineId: string;
  machineName: string;
  configData: MachineConfigData;
}

/** 机型基础信息 */
export interface MachineBasic {
  machineId: string;
  machineName: string;
}
