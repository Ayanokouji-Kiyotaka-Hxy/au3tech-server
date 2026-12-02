<script setup lang="ts">
import { computed } from 'vue';
import { useAppStore } from '@/stores';
import Sidebar from './components/Sidebar.vue';
import Navbar from './components/Navbar.vue';

const appStore = useAppStore();
const sidebarWidth = computed(() =>
  appStore.sidebarCollapsed ? 'var(--sidebar-w-collapsed)' : 'var(--sidebar-w)',
);
</script>

<template>
  <el-container class="layout">
    <!-- 侧边栏 -->
    <el-aside :width="sidebarWidth" class="layout-aside">
      <Sidebar />
    </el-aside>
    <el-container>
      <!-- 顶栏 -->
      <el-header height="56px" class="layout-header">
        <Navbar />
      </el-header>
      <!-- 内容区 -->
      <el-main class="layout-main">
        <router-view v-slot="{ Component, route }">
          <transition name="fade-transform" mode="out-in">
            <component :is="Component" :key="route.path" />
          </transition>
        </router-view>
      </el-main>
    </el-container>
  </el-container>
</template>

<style scoped lang="less">
.layout {
  height: 100vh;

  // 右侧内容容器允许收缩，宽表格不会把整个布局撑宽（滚动条留在表格内部）
  > .el-container {
    min-width: 0;
  }

  .layout-aside {
    background: var(--sidebar-bg);
    border-right: 1px solid var(--sidebar-border);
    transition:
      width 0.28s ease,
      background-color 0.3s,
      border-color 0.3s;
    overflow: hidden;
  }

  .layout-header {
    background: var(--navbar-bg);
    border-bottom: 1px solid var(--navbar-border);
    padding: 0 @spacing-md;
    transition:
      background-color 0.3s,
      border-color 0.3s;
  }

  .layout-main {
    background: var(--color-bg-page);
    padding: @spacing-md;
    overflow-y: auto;
    overflow-x: hidden;
    min-width: 0;
    // 纵向 flex：页面根容器可作为 flex 子项撑满可用高度（列表页表格内部滚动）
    display: flex;
    flex-direction: column;
    min-height: 0;
    transition: background-color 0.3s;
  }
}

.fade-transform-enter-active,
.fade-transform-leave-active {
  transition: all 0.2s;
}
.fade-transform-enter-from {
  opacity: 0;
  transform: translateX(-16px);
}
.fade-transform-leave-to {
  opacity: 0;
  transform: translateX(16px);
}
</style>
