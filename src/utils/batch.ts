import { ElMessage, ElMessageBox } from 'element-plus';

export const BATCH_MAX = 200;
export const BATCH_CONCURRENCY = 5;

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
) => {
  const succeeded: string[] = [];
  const failed: string[] = [];

  for (let i = 0; i < items.length; i += BATCH_CONCURRENCY) {
    const chunk = items.slice(i, i + BATCH_CONCURRENCY);
    const results = await Promise.allSettled(chunk.map(task));

    results.forEach((result, index) => {
      const item = chunk[index]!;
      const text = label(item);
      if (result.status === 'fulfilled') succeeded.push(text);
      else failed.push(`${text}（${resolveApiError(result.reason)}）`);
    });
  }

  return { succeeded, failed };
};

export const showBatchResult = async (
  action: string,
  succeeded: string[],
  failed: string[],
  entity: string,
) => {
  if (failed.length === 0) {
    ElMessage.success(`已${action} ${succeeded.length} ${entity}`);
    return;
  }

  const detail = failed.slice(0, 5).join('；');
  const more = failed.length > 5 ? '；……' : '';
  await ElMessageBox.alert(
    `成功${action} ${succeeded.length} ${entity}，失败 ${failed.length} ${entity}。失败项：${detail}${more}`,
    `批量${action}结果`,
    {
      confirmButtonText: '知道了',
      type: 'warning',
    },
  );
};

export const checkBatchLimit = (action: string, count: number, entity: string) => {
  if (count <= BATCH_MAX) return true;
  ElMessage.warning(`单次最多批量${action} ${BATCH_MAX} ${entity}，请缩小选择范围后重试`);
  return false;
};
