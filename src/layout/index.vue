<template>
  <el-container class="layout">
    <el-aside :width="sidebarWidth" class="layout-aside">
      <Sidebar />
    </el-aside>
    <el-container>
      <el-header height="56px" class="layout-header">
        <Navbar />
      </el-header>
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

<script setup lang="ts">
import { computed } from 'vue';
import { useAppStore } from '@/stores/app';
import Sidebar from './components/Sidebar.vue';
import Navbar from './components/Navbar.vue';

const appStore = useAppStore();
const sidebarWidth = computed(() => (appStore.sidebarCollapsed ? '64px' : '220px'));
</script>

<style scoped lang="less">
.layout {
  height: 100vh;

  .layout-aside {
    background: #001529;
    transition: width 0.28s ease;
    overflow: hidden;
  }
  .layout-header {
    background: #fff;
    border-bottom: 1px solid #e5e7eb;
    padding: 0 16px;
  }
  .layout-main {
    background: #f5f7fa;
    padding: 16px;
    overflow-y: auto;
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
