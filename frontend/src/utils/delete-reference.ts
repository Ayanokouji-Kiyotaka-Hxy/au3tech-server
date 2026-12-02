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

const sampleList = (samples: ReferenceSample[]): VNode =>
  h(
    'ul',
    { class: 'delete-reference__samples' },
    samples.map((sample) =>
      h('li', { class: 'delete-reference__sample' }, [
        h('span', { class: 'delete-reference__sample-dot', 'aria-hidden': 'true' }),
        h('span', { class: 'delete-reference__sample-name' }, sample.name),
        sample.note ? h('span', { class: 'delete-reference__sample-note' }, sample.note) : null,
      ]),
    ),
  );

/** 构建带影响范围的删除确认内容 */
const buildDeleteMessage = (
  info: DeleteReferenceInfo,
  options: DeleteReferenceConfirmOptions,
): VNode => {
  const referenceLabel = options.refLabel ?? '对象';
  const children: VNode[] = [
    h('div', { class: 'delete-reference__lead' }, [
      h('span', null, `确认删除${options.entity}`),
      h('strong', { class: 'delete-reference__entity' }, options.name),
      h('span', null, '？'),
    ]),
  ];

  if (info.owners && info.owners.length > 0) {
    children.push(
      h('div', { class: 'delete-reference__meta' }, [
        h('span', { class: 'delete-reference__meta-label' }, `所属${options.ownerLabel ?? '对象'}`),
        h(
          'span',
          { class: 'delete-reference__meta-value' },
          info.owners.map((owner) => owner.name).join('、'),
        ),
      ]),
    );
  }

  if (info.total > 0) {
    children.push(
      h('div', { class: 'delete-reference__impact' }, [
        h('div', { class: 'delete-reference__impact-count' }, [
          h('strong', null, info.total),
          h('span', null, `个${referenceLabel}`),
        ]),
        h('div', { class: 'delete-reference__impact-copy' }, [
          h('span', { class: 'delete-reference__impact-title' }, '当前存在关联引用'),
          h('span', null, options.impact ?? '删除后关联将被解除'),
        ]),
      ]),
    );
    children.push(
      h('section', { class: 'delete-reference__section' }, [
        h('div', { class: 'delete-reference__section-header' }, [
          h('span', { class: 'delete-reference__section-title' }, '引用位置'),
          h(
            'span',
            { class: 'delete-reference__section-count' },
            info.total > info.samples.length
              ? `展示 ${info.samples.length} / ${info.total}`
              : `${info.samples.length} 项`,
          ),
        ]),
        sampleList(info.samples),
      ]),
    );
  } else {
    children.push(
      h('div', { class: 'delete-reference__safe' }, [
        h('span', { class: 'delete-reference__safe-title' }, '未发现关联引用'),
        h('span', null, '删除后不会解除现有数据关联'),
      ]),
    );
  }

  (info.warnings ?? []).forEach((warning) => {
    children.push(
      h('div', { class: 'delete-reference__warning' }, [
        h('strong', null, '请注意'),
        h('span', null, warning),
      ]),
    );
  });

  return h('div', { class: 'delete-reference' }, children);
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
      customClass: 'delete-reference-dialog',
      confirmButtonClass: 'delete-reference-dialog__confirm',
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
