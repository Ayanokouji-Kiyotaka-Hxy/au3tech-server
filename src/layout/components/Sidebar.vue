<script setup lang="ts">
import { computed } from 'vue';
import { useRoute, useRouter } from 'vue-router';
import type { RouteRecordRaw } from 'vue-router';
import { useAppStore } from '@/stores/app';
import SidebarItem from './SidebarItem.vue';

const route = useRoute();
const router = useRouter();
const appStore = useAppStore();

// 从运行时路由表读取 Layout 的 children，避免循环依赖
const menuRoutes = computed<RouteRecordRaw[]>(() => {
  const layout = (router.options.routes as RouteRecordRaw[]).find((r) => r.path === '/');
  return (layout?.children || []).filter((r) => !r.meta?.hidden);
});

const activeMenu = computed(() => route.path);
</script>

<template>
  <div class="sidebar">
    <div class="logo">
      <span v-if="!appStore.sidebarCollapsed">Goserver Admin</span>
      <span v-else>G</span>
    </div>
    <el-scrollbar class="menu-scroll">
      <el-menu
        :default-active="activeMenu"
        :collapse="appStore.sidebarCollapsed"
        :collapse-transition="false"
        background-color="#001529"
        text-color="#b7bdc7"
        active-text-color="#ffffff"
        router
        unique-opened
      >
        <SidebarItem v-for="item in menuRoutes" :key="item.path" :item="item" base-path="/" />
      </el-menu>
    </el-scrollbar>
  </div>
</template>

<style scoped lang="less">
.sidebar {
  height: 100%;
  display: flex;
  flex-direction: column;

  .logo {
    height: 56px;
    flex-shrink: 0;
    display: flex;
    align-items: center;
    justify-content: center;
    color: #fff;
    font-weight: 600;
    font-size: 16px;
    background: #002140;
    white-space: nowrap;
    overflow: hidden;
    letter-spacing: 0.5px;
  }

  .menu-scroll {
    flex: 1;
    overflow: hidden;

    :deep(.el-menu) {
      border-right: none;
    }
  }
}
</style>
