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
