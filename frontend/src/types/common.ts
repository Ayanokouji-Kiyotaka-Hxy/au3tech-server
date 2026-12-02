/** 后端统一分页响应 */
export interface PageResult<T> {
  data: T[];
  total: number;
  page: number;
  size: number;
}

/** 分页查询基础参数 */
export interface PageQuery {
  page?: number;
  size?: number;
}

/** 后端失败响应体 */
export interface ApiErrorBody {
  error: string;
}

/** 文件上传响应 */
export interface UploadResult {
  message: string;
  /** 相对路径，形如 /uploads/uuid.ext */
  url: string;
}

/** 引用位置样例：指出被谁引用 */
export interface ReferenceSample {
  id: number;
  name: string;
  /** 补充说明（如「默认方案」） */
  note?: string;
}

/** 删除前引用预检结果 */
export interface DeleteReferenceInfo {
  /** 被引用的关联总数 */
  total: number;
  /** 引用位置样例 */
  samples: ReferenceSample[];
  /** 归属对象（如工艺方案的所属材料） */
  owners?: ReferenceSample[];
  /** 删除会造成的额外影响提示 */
  warnings?: string[];
}
