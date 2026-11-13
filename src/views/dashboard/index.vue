<script setup lang="ts">
import { useAuthStore } from '@/stores/auth';
const authStore = useAuthStore();
</script>

<template>
  <div class="dashboard">
    <el-card>
      <template #header>
        <span>工作台（T4-1 完善）</span>
      </template>
      <el-descriptions title="当前登录用户" :column="2" border>
        <el-descriptions-item label="用户 ID">
          {{ authStore.user?.id ?? '-' }}
        </el-descriptions-item>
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
        title="T2-2 布局验证通过"
        type="success"
        :closable="false"
        description="侧边菜单、折叠、面包屑、头部用户下拉均正常工作。T4-1 将替换为真实统计卡片。"
      />

      <el-divider content-position="left">T2-4 指令验收</el-divider>
      <el-space wrap>
        <el-button type="primary" v-permission="['admin']">角色 admin 可见</el-button>
        <el-button type="danger" v-permission="['nonexistent:perm']">应被隐藏</el-button>
        <el-button type="warning" v-permission.disable="['nonexistent:perm']"> 应被禁用 </el-button>
        <el-button v-permission="[]">空数组→始终显示</el-button>
      </el-space>
    </el-card>
  </div>
</template>

<style scoped lang="less">
.dashboard {
  max-width: 960px;
}
</style>
