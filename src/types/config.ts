/**
 * 机器配置四个 JSON 块。结构由业务定义，
 * 前端以 unknown 承载，JsonEditor 层校验合法性。
 */
export type MachineConfigBlock = Record<string, unknown> | null;

export interface MachineConfig {
  axisParams: MachineConfigBlock;
  cameraCalibration: MachineConfigBlock;
  heightCalibration: MachineConfigBlock;
  scannerCalibration: MachineConfigBlock;
}

/** 保存配置请求（upsert） */
export type MachineConfigPayload = MachineConfig;

/** GET /api/configs 返回 map[machineId]MachineConfig */
export type MachineConfigMap = Record<string, MachineConfig>;

/** 前端展示用：将 map 转数组行 */
export interface MachineConfigRow extends MachineConfig {
  machineId: string;
}
