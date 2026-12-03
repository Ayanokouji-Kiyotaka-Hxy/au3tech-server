// ! ----- 导入导出包（ZIP + Excel）通用类型-----
// 各业务域（素材 / 标签 / 材料 / 机型配置）共用同一套包结构与交互。

/** 导入导出包范围 */
export type PackageScope = 'current' | 'all' | 'selected';

/** 导出参数（其余筛选条件按业务域追加） */
export interface PackageExportParams {
  /** 导出范围：当前页 / 全部筛选结果 / 选中行 */
  scope: PackageScope;
  /** 选中行导出的主键 */
  ids?: number[];
  /** 当前页（scope=current） */
  page?: number;
  /** 每页条数（scope=current） */
  size?: number;
  /** 导出列（顺序即列序），为空时导出全部列 */
  fields: string[];
  [key: string]: unknown;
}

/** 导入行的问题 */
export interface PackageIssue {
  /** 出问题的字段名 */
  field: string;
  /** 问题原因 */
  message: string;
}

/** 导入单行的预览结果 */
export interface PackageRowPreview {
  /** Excel 中的行号 */
  rowNumber: number;
  /** 行主名称 */
  name: string;
  /** 校验状态 */
  status: 'valid' | 'invalid';
  /** 校验不通过的原因 */
  issues?: PackageIssue[];
}

/** 导入预览结果（不写库） */
export interface PackagePreview {
  total: number;
  valid: number;
  invalid: number;
  rows: PackageRowPreview[];
  /** 包内引用但系统中不存在的关联项（标签、分类、特性等） */
  missingRefs: string[];
}

/** 导入提交结果 */
export interface PackageImportResult {
  /** 新增条数 */
  created: number;
  /** 本次自动创建的关联项 */
  createdRefs: string[];
  /** 新建记录的主键 */
  ids: string[];
}
