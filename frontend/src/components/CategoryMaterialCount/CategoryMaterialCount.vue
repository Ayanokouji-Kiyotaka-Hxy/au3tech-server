<script setup lang="ts">
import { computed } from 'vue';

interface Props {
  /** 子树累计材料数（自己 + 所有后代分类） */
  total?: number;
  /** 本级直接关联的材料数 */
  direct?: number;
  /** 是否存在子分类 */
  hasChildren?: boolean;
  /** 当前行是否处于展开状态 */
  expanded?: boolean;
}

const props = withDefaults(defineProps<Props>(), {
  total: 0,
  direct: 0,
  hasChildren: false,
  expanded: false,
});

/** 总计（子树合计），始终是视觉主体 */
const totalCount = computed(() => props.total ?? 0);
/** 本级直接关联数 */
const directCount = computed(() => props.direct ?? 0);

/** 折叠时只给总数；展开且本级与累计不一致时才补充「本级 N」 */
const showDirect = computed(
  () => props.expanded && props.hasChildren && directCount.value !== totalCount.value,
);
/** 本级为 0、材料全在子分类中：副信息加深一档，避免被当成 0 而忽略 */
const inheritedOnly = computed(
  () => props.hasChildren && directCount.value === 0 && totalCount.value > 0,
);
/** 直属占子树的比例（仅本级有材料且小于累计时有意义） */
const ratio = computed(() =>
  totalCount.value > 0 ? Math.round((directCount.value / totalCount.value) * 100) : 0,
);
/** 占比条与「本级 N」同属展开态的补充信息，保持一致的显隐时机 */
const showRatio = computed(
  () =>
    props.expanded &&
    props.hasChildren &&
    directCount.value > 0 &&
    directCount.value < totalCount.value,
);

const tooltipText = computed(() => {
  if (!props.hasChildren) return '';
  if (totalCount.value === 0) return '本级与子分类均未关联材料';
  if (directCount.value === 0) return `本级未关联材料，${totalCount.value} 个均在子分类中`;
  return `本级 ${directCount.value} 个，含子分类共 ${totalCount.value} 个`;
});
</script>

<template>
  <el-tooltip :content="tooltipText" placement="top" :disabled="!tooltipText">
    <div class="category-count">
      <span class="category-count__total">{{ totalCount }}</span>
      <span
        v-if="showDirect"
        class="category-count__direct"
        :class="{ 'is-inherited': inheritedOnly }"
      >
        ({{ directCount }})
      </span>
      <span v-if="showRatio" class="category-count__ratio">
        <span class="category-count__ratio-fill" :style="{ width: `${ratio}%` }" />
      </span>
    </div>
  </el-tooltip>
</template>

<style scoped lang="less">
/* 单行横向排布：展开与否行高恒定，不会把父级行撑高 */
.category-count {
  display: inline-flex;
  flex-direction: row;
  align-items: center;
  justify-content: center;
  gap: 4px;
  min-height: 22px;
  line-height: 22px;
  white-space: nowrap;
}

/* 主次分层：总计放大加粗，本级缩小置灰 */
.category-count__total {
  font-size: 15px;
  font-weight: 600;
  color: var(--color-text-primary);
}

.category-count__direct {
  font-size: @font-size-xs;
  color: var(--color-text-placeholder);
}

.category-count__direct.is-inherited {
  color: var(--color-text-secondary);
}

/* 直属占比条：与文字同行，横向排布不额外占行高 */
.category-count__ratio {
  flex: none;
  width: 30px;
  height: 4px;
  border-radius: 2px;
  background: var(--color-border-light);
  overflow: hidden;
}

.category-count__ratio-fill {
  display: block;
  height: 100%;
  border-radius: 2px;
  background: var(--color-primary);
}
</style>
