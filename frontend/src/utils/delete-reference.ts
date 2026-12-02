import { ElLoading, ElMessageBox } from 'element-plus';
import { h, type VNode } from 'vue';
import type { DeleteReferenceInfo, ReferenceSample } from '@/types';

/** 删除确认弹窗配置 */
export interface DeleteReferenceConfirmOptions {
  /** 弹窗标题 */
  title?: string;
  /** 被删除对象的类型名，如「标签」「特性」「方案」 */
  entity: string;
  /** 被删除对象的名称 */
  name: string;
  /** 引用对象的中文名，如「素材」「材料」 */
  refLabel?: string;
  /** 解除引用后的影响说明 */
  impact?: string;
  /** 归属对象的中文名，如「材料」 */
  ownerLabel?: string;
}

const text = (value: string, style: string) => h('div', { style }, value);

const sampleList = (samples: ReferenceSample[]): VNode =>
  h(
    'ul',
    {
      style:
        'margin:4px 0 8px;padding-left:20px;max-height:180px;overflow:auto;color:#606266;font-size:13px;line-height:1.7;',
    },
    samples.map((sample) =>
      h('li', null, sample.note ? `${sample.name}（${sample.note}）` : sample.name),
    ),
  );

/** 构建带影响范围的删除确认内容 */
const buildDeleteMessage = (
  info: DeleteReferenceInfo,
  options: DeleteReferenceConfirmOptions,
): VNode => {
  const blocks: VNode[] = [];

  blocks.push(
    text(
      `确认删除${options.entity}「${options.name}」？`,
      'font-size:14px;font-weight:600;margin-bottom:10px;',
    ),
  );

  if (info.owners && info.owners.length > 0) {
    blocks.push(
      text(
        `所属${options.ownerLabel ?? '对象'}：${info.owners.map((owner) => owner.name).join('、')}`,
        'color:#909399;font-size:13px;margin-bottom:8px;',
      ),
    );
  }

  if (info.total > 0) {
    const impact = options.impact ? `，${options.impact}` : '，删除后关联将被解除';
    blocks.push(
      text(
        `被 ${info.total} 个${options.refLabel ?? '对象'}引用${impact}：`,
        'color:#e6a23c;font-size:13px;',
      ),
    );
    blocks.push(sampleList(info.samples));
    if (info.total > info.samples.length) {
      blocks.push(
        text(
          `另有 ${info.total - info.samples.length} 条引用未展示`,
          'color:#909399;font-size:12px;margin-bottom:8px;',
        ),
      );
    }
  }

  (info.warnings ?? []).forEach((warning) => {
    blocks.push(text(`⚠ ${warning}`, 'color:#f56c6c;font-size:13px;margin-bottom:4px;'));
  });

  return h('div', null, blocks);
};

/**
 * 删除前引用预检确认：
 * 先拉取引用情况，再弹出带影响范围（引用数量 + 引用位置 + 风险提示）的确认框。
 * 用户确认返回 true；取消或预检失败返回 false。
 */
export const confirmDeleteWithReferences = async (
  loadInfo: () => Promise<DeleteReferenceInfo>,
  options: DeleteReferenceConfirmOptions,
): Promise<boolean> => {
  let info: DeleteReferenceInfo;
  try {
    info = await loadInfo();
  } catch {
    // 预检失败：错误提示已由 request 拦截器统一展示，此处阻断删除
    return false;
  }

  try {
    await ElMessageBox.confirm(buildDeleteMessage(info, options), options.title ?? '删除确认', {
      confirmButtonText: '删除',
      cancelButtonText: '取消',
      type: 'warning',
    });
    return true;
  } catch {
    return false;
  }
};

/** 批量预检的并发数 */
const REFERENCE_CONCURRENCY = 5;

/**
 * 批量删除前的引用预检汇总：
 * 逐条拉取引用情况并累加引用总数，返回受影响总数（并发受限，避免大量请求）。
 */
export const sumReferences = async (
  loaders: (() => Promise<DeleteReferenceInfo>)[],
): Promise<number> => {
  const loading = ElLoading.service({ text: '正在检查引用影响…', lock: true });
  let total = 0;
  try {
    for (let i = 0; i < loaders.length; i += REFERENCE_CONCURRENCY) {
      const chunk = loaders.slice(i, i + REFERENCE_CONCURRENCY);
      const results = await Promise.allSettled(chunk.map((loader) => loader()));
      results.forEach((result) => {
        if (result.status === 'fulfilled') total += result.value.total;
      });
    }
  } finally {
    loading.close();
  }
  return total;
};
