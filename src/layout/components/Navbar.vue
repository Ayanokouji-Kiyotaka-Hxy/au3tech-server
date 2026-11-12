<script setup lang="ts">
import { useRouter } from 'vue-router';
import { ElMessageBox } from 'element-plus';
import { ArrowDown, Expand, Fold, SwitchButton, User } from '@element-plus/icons-vue';
import { useAppStore, type ThemeMode } from '@/stores';
import { useAuthStore } from '@/stores/auth';
import Breadcrumb from './Breadcrumb.vue';

const router = useRouter();
const appStore = useAppStore();
const authStore = useAuthStore();

const onLogout = async () => {
  try {
    await ElMessageBox.confirm('确认退出登录？', '提示', {
      confirmButtonText: '退出',
      cancelButtonText: '取消',
      type: 'warning',
    });
  } catch {
    return;
  }
  authStore.logout();
  router.replace('/login');
};

const onCommand = (cmd: string) => {
  if (cmd === 'logout') onLogout();
  else if (cmd === 'profile') router.push('/profile');
};

const onThemeCommand = (mode: ThemeMode) => {
  appStore.setTheme(mode);
};
</script>

<template>
  <div class="navbar">
    <div class="navbar-left">
      <el-icon class="icon-btn" @click="appStore.toggleSidebar">
        <Expand v-if="appStore.sidebarCollapsed" />
        <Fold v-else />
      </el-icon>
      <Breadcrumb />
    </div>

    <div class="navbar-right">
      <el-tag size="small" type="success" effect="plain">
        {{ authStore.user?.role ?? 'admin' }}
      </el-tag>

      <!-- 主体下拉框 -->
      <el-dropdown trigger="click" @command="onThemeCommand">
        <el-icon class="icon-btn">
          <Sunny v-if="appStore.resolvedTheme === 'light'" />
          <Moon v-else />
        </el-icon>
        <template #dropdown>
          <el-dropdown-menu>
            <el-dropdown-item
              command="light"
              :class="{ 'is-theme-active': appStore.themeMode === 'light' }"
            >
              <el-icon><Sunny /></el-icon>&nbsp;日间
            </el-dropdown-item>
            <el-dropdown-item
              command="dark"
              :class="{ 'is-theme-active': appStore.themeMode === 'dark' }"
            >
              <el-icon><Moon /></el-icon>&nbsp;夜间
            </el-dropdown-item>
            <el-dropdown-item
              command="auto"
              :class="{ 'is-theme-active': appStore.themeMode === 'auto' }"
            >
              <el-icon><Monitor /></el-icon>&nbsp;跟随系统
            </el-dropdown-item>
          </el-dropdown-menu>
        </template>
      </el-dropdown>

      <!-- 头像下拉框 -->
      <el-dropdown trigger="click" @command="onCommand">
        <span class="user-trigger">
          <el-avatar :size="28" class="avatar">
            {{ authStore.displayName.charAt(0) }}
          </el-avatar>
          <span class="user-name">{{ authStore.displayName }}</span>
          <el-icon><ArrowDown /></el-icon>
        </span>
        <template #dropdown>
          <el-dropdown-menu>
            <el-dropdown-item command="profile" :icon="User">个人中心</el-dropdown-item>
            <el-dropdown-item command="logout" :icon="SwitchButton" divided>
              退出登录
            </el-dropdown-item>
          </el-dropdown-menu>
        </template>
      </el-dropdown>
    </div>
  </div>
</template>

<style scoped lang="less">
.navbar {
  height: 100%;
  display: flex;
  align-items: center;
  justify-content: space-between;

  .navbar-left {
    display: flex;
    align-items: center;
    gap: @spacing-sm;

    .icon-btn {
      font-size: 20px;
      cursor: pointer;
      color: var(--color-text-regular);
      transition: color 0.2s;

      &:hover {
        color: var(--color-primary);
      }
    }
  }

  .navbar-right {
    display: flex;
    align-items: center;
    gap: @spacing-md;

    .user-trigger {
      display: flex;
      align-items: center;
      gap: @spacing-sm;
      cursor: pointer;
      padding: @spacing-xs @spacing-sm;
      border-radius: @border-radius-small;
      user-select: none;

      &:hover {
        background: var(--color-bg-hover);
      }

      .avatar {
        background: var(--color-primary);
        color: #fff;
        font-size: @font-size-sm;
      }

      .user-name {
        font-size: @font-size-base;
        color: var(--color-text-primary);
        max-width: 120px;
        overflow: hidden;
        text-overflow: ellipsis;
        white-space: nowrap;
      }
    }
  }
}

:deep(.is-theme-active) {
  color: var(--color-primary) !important;
  font-weight: 600;
}
</style>
