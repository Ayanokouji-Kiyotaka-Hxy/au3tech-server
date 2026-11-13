<script setup lang="ts">
import { computed } from 'vue';
import { useRoute } from 'vue-router';
import { useAppStore, usePermissionStore } from '@/stores';
import SidebarItem from './SidebarItem.vue';

const route = useRoute();
const appStore = useAppStore();
const permission = usePermissionStore();

// 选中菜单
const menuRoutes = computed(() => permission.menus);
const activeMenu = computed(() => route.path);
</script>

<template>
  <div class="sidebar">
    <!-- 顶部 logo -->
    <div class="logo">
      <span v-if="!appStore.sidebarCollapsed">Au3tech</span>
      <span v-else>G</span>
    </div>
    <!-- 菜单表 -->
    <el-scrollbar class="menu-scroll">
      <el-menu
        :default-active="activeMenu"
        :collapse="appStore.sidebarCollapsed"
        :collapse-transition="false"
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
  background: var(--sidebar-bg);
  transition: background-color 0.3s;

  .logo {
    height: @navbar-height;
    flex-shrink: 0;
    display: flex;
    align-items: center;
    justify-content: center;
    color: var(--color-primary);
    font-weight: bolder;
    font-size: @font-size-xl;
    border-bottom: 1px solid var(--sidebar-border);
    white-space: nowrap;
    overflow: hidden;
    letter-spacing: 0.5px;
  }

  .menu-scroll {
    flex: 1;
    overflow: hidden;

    :deep(.el-menu) {
      border-right: none;
      background: transparent;

      .el-menu-item {
        &,
        .el-sub-menu__title {
          color: var(--sidebar-text);
          &:hover {
            background: var(--color-bg-hover);
            color: var(--color-primary);
          }
        }

        &.is-active {
          background: var(--sidebar-bg-active) !important;
          color: var(--sidebar-text-active) !important;
          font-weight: 500;
        }
      }
    }
  }
}
</style>
