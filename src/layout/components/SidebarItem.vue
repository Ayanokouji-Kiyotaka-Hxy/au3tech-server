<script setup lang="ts">
import { computed } from 'vue';
import type { RouteRecordRaw } from 'vue-router';

const props = defineProps<{
  item: RouteRecordRaw;
  basePath: string;
}>();

function resolvePath(base: string, path: string) {
  if (path.startsWith('/')) return path;
  if (path === '') return base;
  return `${base.replace(/\/$/, '')}/${path}`;
}

const fullPath = computed(() => resolvePath(props.basePath, props.item.path));

const visibleChildren = computed(() => (props.item.children || []).filter((c) => !c.meta?.hidden));

/** 唯一子项且该子项无进一步 children → 直接渲染为叶子菜单，避免空分组 */
const singleChild = computed<RouteRecordRaw | null>(() => {
  if (visibleChildren.value.length !== 1) return null;
  const child = visibleChildren.value[0]!;
  return child.children?.length ? null : child;
});

const leafTitle = computed(() => singleChild.value?.meta?.title ?? props.item.meta?.title);
const leafIcon = computed(() => singleChild.value?.meta?.icon ?? props.item.meta?.icon);
const leafIndex = computed(() =>
  singleChild.value ? resolvePath(fullPath.value, singleChild.value.path) : fullPath.value,
);
</script>

<template>
  <!-- 叶子菜单 -->
  <el-menu-item v-if="visibleChildren.length === 0 || singleChild" :index="leafIndex">
    <el-icon v-if="leafIcon">
      <component :is="leafIcon" />
    </el-icon>
    <template #title>{{ leafTitle }}</template>
  </el-menu-item>

  <!-- 分组菜单 -->
  <el-sub-menu v-else :index="fullPath">
    <template #title>
      <el-icon v-if="item.meta?.icon">
        <component :is="item.meta.icon" />
      </el-icon>
      <span>{{ item.meta?.title }}</span>
    </template>
    <SidebarItem
      v-for="child in visibleChildren"
      :key="child.path"
      :item="child"
      :base-path="fullPath"
    />
  </el-sub-menu>
</template>
