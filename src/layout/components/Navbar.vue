<script setup lang="ts">
import { useRouter } from 'vue-router';
import { ElMessageBox } from 'element-plus';
import { ArrowDown, Expand, Fold, SwitchButton, User } from '@element-plus/icons-vue';
import { useAppStore } from '@/stores/app';
import { useAuthStore } from '@/stores/auth';
import Breadcrumb from './Breadcrumb.vue';

const router = useRouter();
const appStore = useAppStore();
const authStore = useAuthStore();

async function onLogout() {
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
}

function onCommand(cmd: string) {
  if (cmd === 'logout') onLogout();
  else if (cmd === 'profile') router.push('/profile');
}
</script>

<template>
  <div class="navbar">
    <div class="navbar-left">
      <el-icon class="collapse-btn" @click="appStore.toggleSidebar">
        <Expand v-if="appStore.sidebarCollapsed" />
        <Fold v-else />
      </el-icon>
      <Breadcrumb />
    </div>

    <div class="navbar-right">
      <el-tag size="small" type="success" effect="plain">
        {{ authStore.user?.role ?? 'admin' }}
      </el-tag>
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
    gap: 12px;

    .collapse-btn {
      font-size: 20px;
      cursor: pointer;
      color: #4b5563;
      transition: color 0.2s;
    }
    &:hover {
      color: #2563eb;
    }
  }

  .navbar-right {
    display: flex;
    align-items: center;
    gap: 16px;
  }
}

.user-trigger {
  display: flex;
  align-items: center;
  gap: 8px;
  cursor: pointer;
  padding: 4px 8px;
  border-radius: 4px;
  user-select: none;

  &:hover {
    background: #f3f4f6;
  }

  .avatar {
    background: #2563eb;
    color: #fff;
    font-size: 13px;
  }

  .user-name {
    font-size: 14px;
    color: #1f2937;
    max-width: 120px;
    overflow: hidden;
    text-overflow: ellipsis;
    white-space: nowrap;
  }
}
</style>
