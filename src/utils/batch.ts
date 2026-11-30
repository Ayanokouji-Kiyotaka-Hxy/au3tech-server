import { ElMessage, ElMessageBox } from 'element-plus';

export const BATCH_MAX = 200;
export const BATCH_CONCURRENCY = 5;

export interface BatchFailure<T = unknown> {
  label: string;
  reason: string;
  item?: T;
}

export interface BatchResult<T = unknown> {
  succeeded: string[];
  failed: BatchFailure<T>[];
}

const resolveApiError = (reason: unknown) => {
  const response = (reason as { response?: { data?: { error?: string } } })?.response;
  if (response?.data?.error) return response.data.error;
  if (reason instanceof Error && reason.message) return reason.message;
  return '操作失败';
};

export const runBatch = async <T,>(
  items: T[],
  task: (item: T) => Promise<void>,
  label: (item: T) => string,
): Promise<BatchResult<T>> => {
  const succeeded: string[] = [];
  const failed: BatchFailure<T>[] = [];

  for (let i = 0; i < items.length; i += BATCH_CONCURRENCY) {
    const chunk = items.slice(i, i + BATCH_CONCURRENCY);
    const results = await Promise.allSettled(chunk.map(task));

    results.forEach((result, index) => {
      const item = chunk[index]!;
      const text = label(item);
      if (result.status === 'fulfilled') succeeded.push(text);
      else failed.push({ item, label: text, reason: resolveApiError(result.reason) });
    });
  }

  return { succeeded, failed };
};

export const runBatchSequential = async <T,>(
  items: T[],
  task: (item: T) => Promise<void>,
  label: (item: T) => string,
): Promise<BatchResult<T>> => {
  const succeeded: string[] = [];
  const failed: BatchFailure<T>[] = [];

  for (const item of items) {
    const text = label(item);
    try {
      await task(item);
      succeeded.push(text);
    } catch (reason) {
      failed.push({ item, label: text, reason: resolveApiError(reason) });
    }
  }

  return { succeeded, failed };
};

const formatFailures = (failed: BatchFailure[]) => {
  const detail = failed
    .slice(0, 5)
    .map((failure) => `${failure.label}（${failure.reason}）`)
    .join('；');
  return `${detail}${failed.length > 5 ? '；……' : ''}`;
};

export const showBatchResult = async <T,>(
  action: string,
  result: BatchResult<T>,
  entity: string,
  onRetry?: () => void | Promise<void>,
) => {
  if (result.failed.length === 0) {
    ElMessage.success(`已${action} ${result.succeeded.length} ${entity}`);
    return;
  }

  const message = `成功${action} ${result.succeeded.length} ${entity}，失败 ${result.failed.length} ${entity}。失败项：${formatFailures(result.failed)}`;
  const title = `批量${action}结果`;

  if (!onRetry) {
    await ElMessageBox.alert(message, title, {
      confirmButtonText: '知道了',
      type: 'warning',
    });
    return;
  }

  try {
    await ElMessageBox.confirm(message, title, {
      confirmButtonText: '重试失败项',
      cancelButtonText: '关闭',
      type: 'warning',
    });
    await onRetry();
  } catch {
    // 用户关闭结果弹窗
  }
};

export const checkBatchLimit = (action: string, count: number, entity: string) => {
  if (count <= BATCH_MAX) return true;
  ElMessage.warning(`单次最多批量${action} ${BATCH_MAX} ${entity}，请缩小选择范围后重试`);
  return false;
};
