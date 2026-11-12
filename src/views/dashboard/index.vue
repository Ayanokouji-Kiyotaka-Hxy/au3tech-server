<template>
  <div class="dashboard">
    <el-card>
      <template #header>
        <div class="header">
          <span>工作台（T4-1 完善）</span>
          <el-button text type="danger" @click="onLogout">退出登录</el-button>
        </div>
      </template>

      <el-descriptions title="当前登录用户" :column="2" border>
        <el-descriptions-item label="用户 ID">{{ authStore.user?.id ?? '-' }}</el-descriptions-item>
        <el-descriptions-item label="显示名">{{ authStore.displayName }}</el-descriptions-item>
        <el-descriptions-item label="邮箱">{{ authStore.user?.email || '-' }}</el-descriptions-item>
        <el-descriptions-item label="角色">
          <el-tag :type="authStore.isAdmin ? 'success' : 'info'">
            {{ authStore.user?.role ?? '-' }}
          </el-tag>
        </el-descriptions-item>
      </el-descriptions>

      <el-divider />
      <el-alert
        title="登录态验证通过"
        type="success"
        :closable="false"
        description="若你看到本页，说明 token 注入、守卫、登出闭环均正常。后续 T4-1 将替换为真实统计卡片。"
      />
    </el-card>
  </div>
</template>

<script setup lang="ts">
import { useRouter } from 'vue-router';
import { ElMessageBox } from 'element-plus';
import { useAuthStore } from '@/stores/auth';

const router = useRouter();
const authStore = useAuthStore();

async function onLogout() {
  await ElMessageBox.confirm('确认退出登录？', '提示', {
    confirmButtonText: '退出',
    cancelButtonText: '取消',
    type: 'warning',
  }).catch(() => 'cancel');
  authStore.logout();
  router.replace('/login');
}
</script>

<style scoped>
.dashboard {
  padding: 24px;
  max-width: 960px;
  margin: 0 auto;
}

.header {
  display: flex;
  align-items: center;
  justify-content: space-between;
}
</style>
