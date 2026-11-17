<script setup lang="ts">
import { getDashboard } from '@/api/dashboard';
import { useAuthStore } from '@/stores/auth';
import type { DashboardStats } from '@/types';
import {
  Box,
  FolderOpened,
  Picture,
  PriceTag,
  Refresh,
  Setting,
  User,
} from '@element-plus/icons-vue';
import { ElMessage } from 'element-plus';
import { computed, onMounted, ref, type Component } from 'vue';
import { useRouter } from 'vue-router';

const router = useRouter();
const authStore = useAuthStore();

// ! ----- 统计 -----
const loading = ref(false);
const stats = ref<DashboardStats>({
  assetCount: 0,
  tagCount: 0,
  materialCount: 0,
  categoryCount: 0,
});

const cards = computed(() => [
  {
    key: 'asset',
    label: '素材总数',
    value: stats.value.assetCount,
    icon: Picture,
    color: 'var(--color-primary)',
  },
  {
    key: 'tag',
    label: '素材标签',
    value: stats.value.tagCount,
    icon: PriceTag,
    color: 'var(--color-success)',
  },
  {
    key: 'material',
    label: '材料总数',
    value: stats.value.materialCount,
    icon: Box,
    color: 'var(--color-warning)',
  },
  {
    key: 'category',
    label: '材料分类',
    value: stats.value.categoryCount,
    icon: FolderOpened,
    color: 'var(--color-danger)',
  },
]);

const fetchStats = async () => {
  loading.value = true;
  try {
    stats.value = await getDashboard();
  } catch {
    // 错误提示由 request.ts 统一处理
  } finally {
    loading.value = false;
  }
};

// ! ----- 快捷入口 -----
interface QuickEntry {
  label: string;
  icon: Component;
  routeName: string;
  path: string;
}

const quickEntries: QuickEntry[] = [
  { label: '素材管理', icon: Picture, routeName: 'Assets', path: '/assets' },
  { label: '材料列表', icon: Box, routeName: 'Materials', path: '/materials' },
  {
    label: '材料分类',
    icon: FolderOpened,
    routeName: 'MaterialCategories',
    path: '/materials/categories',
  },
  { label: '机器配置', icon: Setting, routeName: 'Configs', path: '/configs' },
  { label: '用户管理', icon: User, routeName: 'Users', path: '/users' },
];

const goEntry = (entry: QuickEntry) => {
  if (router.hasRoute(entry.routeName)) {
    router.push(entry.path);
  } else {
    ElMessage.info(`${entry.label}模块开发中, 敬请期待`);
  }
};

// ! ----- 系统信息 -----
const greeting = computed(() => {
  const hour = new Date().getHours();
  if (hour < 6) return '凌晨好';
  if (hour < 12) return '上午好';
  if (hour < 14) return '中午好';
  if (hour < 18) return '下午好';
  return '晚上好';
});

const apiBaseUrl = computed(() => import.meta.env.VITE_API_BASE_URL || '/api');

const browserInfo = computed(() => {
  const ua = navigator.userAgent;
  if (ua.includes('Edg/')) return 'Edge';
  if (ua.includes('Chrome/')) return 'Chrome';
  if (ua.includes('Firefox/')) return 'Firefox';
  if (ua.includes('Safari/')) return 'Safari';
  return '未知浏览器';
});

onMounted(fetchStats);
</script>

<template>
  <div class="dashboard">
    <!-- 欢迎区 -->
    <div class="welcome">
      <div class="welcome-left">
        <h2>
          {{ greeting }}, {{ authStore.displayName }}
          <el-tag v-if="authStore.isAdmin" type="success" effect="plain" size="small">
            管理员
          </el-tag>
        </h2>
        <p>欢迎回到 GoServer 后台, 这里是系统概览</p>
      </div>
      <el-button :icon="Refresh" :loading="loading" @click="fetchStats">刷新数据</el-button>
    </div>

    <!-- 统计卡片 -->
    <div v-loading="loading" class="stats-card">
      <el-card v-for="c in cards" :key="c.key" shadow="hover" class="stat-card">
        <div class="stat-inner">
          <div class="stat-icon" :style="{ '--icon-color': c.color }">
            <el-icon :size="24">
              <component :is="c.icon" />
            </el-icon>
          </div>
          <div class="stat-body">
            <div class="stat-value">{{ c.value.toLocaleString() }}</div>
            <div class="stat-label">{{ c.label }}></div>
          </div>
        </div>
      </el-card>
    </div>

    <el-row :gutter="16">
      <!-- 快捷操作 -->
      <el-col :xs="24" :md="12">
        <el-card class="quick-card">
          <template #header>
            <div class="card-header">
              <span>快捷操作</span>
            </div>
          </template>
          <div class="quick-grid">
            <div
              v-for="e in quickEntries"
              :key="e.routeName"
              class="quick-item"
              @click="goEntry(e)"
            >
              <el-icon :size="22"><component :is="e.icon" /></el-icon>
              <span>{{ e.label }}</span>
            </div>
          </div>
        </el-card>
      </el-col>

      <!-- 系统信息 -->
      <el-col :xs="24" :md="12">
        <el-card class="info-card">
          <template #header>
            <div class="card-header">
              <span>系统信息</span>
            </div>
          </template>
          <el-descriptions :column="1" size="small" border>
            <el-descriptions-item label="应用名">goserver Admin</el-descriptions-item>
            <el-descriptions-item label="前端版本">v0.1.0</el-descriptions-item>
            <el-descriptions-item label="接口地址">{{ apiBaseUrl }}</el-descriptions-item>
            <el-descriptions-item label="当前用户">
              {{ authStore.user?.email || '-' }}
            </el-descriptions-item>
            <el-descriptions-item label="角色">
              <el-tag :type="authStore.isAdmin ? 'danger' : 'info'" size="small">
                {{ authStore.user?.role ?? '-' }}
              </el-tag>
            </el-descriptions-item>
            <el-descriptions-item label="浏览器">{{ browserInfo }}</el-descriptions-item>
          </el-descriptions>
        </el-card>
      </el-col>
    </el-row>
  </div>
</template>

<style scoped lang="less">
.dashboard {
  display: flex;
  flex-direction: column;
  gap: @spacing-md;

  // * 欢迎区
  .welcome {
    display: flex;
    align-items: center;
    justify-content: space-between;
    padding: @spacing-md @spacing-lg;
    background: var(--color-bg-container);
    border-radius: @border-radius-base;
    transition: background-color 0.3s;

    .welcome-left {
      h2 {
        margin: 0;
        font-size: @font-size-xl;
        color: var(--color-text-primary);
        display: flex;
        align-items: center;
        gap: @spacing-sm;
      }

      p {
        margin: @spacing-xs 0 0;
        font-size: @font-size-sm;
        color: var(--color-text-secondary);
      }
    }
  }

  // * 统计卡片
  .stats-card {
    display: grid;
    grid-template-columns: repeat(auto-fit, minmax(200px, 1fr));
    gap: @spacing-md;

    .stat-card {
      cursor: default;

      .stat-inner {
        display: flex;
        align-items: center;
        gap: @spacing-md;

        .stat-icon {
          width: 52px;
          height: 52px;
          border-radius: @border-radius-base;
          display: flex;
          align-items: center;
          justify-content: center;
          flex-shrink: 0;
          // 用主色带 15% 透明做底：日/夜自动跟随，无需为每个卡片维护浅色值
          background: color-mix(in srgb, var(--icon-color) 15%, transparent);
          color: var(--icon-color);
          transition: background-color 0.3s;
        }

        .stat-body {
          min-width: 0;

          .stat-value {
            font-size: 26px;
            font-weight: 600;
            color: var(--color-text-primary);
            line-height: 1.2;
          }
          .stat-label {
            font-size: @font-size-sm;
            color: var(--color-text-secondary);
            margin-top: 2px;
          }
        }
      }
    }
  }

  // * 卡片头
  .card-header {
    display: flex;
    align-items: center;
    justify-content: space-between;
    font-weight: 500;
  }

  .el-row {
    row-gap: @spacing-md; // 解决 xs 换行后上下贴边 / 边框"重叠"

    // 并排时让卡片等高
    .el-col {
      display: flex;

      :deep(.el-card) {
        flex: 1; // 或 height: 100%
        display: flex;
        flex-direction: column;

        :deep(.el-card__body) {
          flex: 1;
        }
      }
    }
  }

  // * 快捷操作
  .quick-grid {
    display: grid;
    grid-template-columns: repeat(auto-fill, minmax(120px, 1fr));
    gap: @spacing-sm;

    .quick-item {
      display: flex;
      flex-direction: column;
      align-items: center;
      justify-content: center;
      gap: @spacing-xs;
      padding: @spacing-md @spacing-sm;
      border-radius: @border-radius-base;
      border: 1px solid var(--color-border-light);
      color: var(--color-text-regular);
      cursor: pointer;
      transition:
        border-color 0.2s,
        color 0.2s,
        background-color 0.2s;

      &:hover {
        border-color: var(--color-primary);
        color: var(--color-primary);
        background: var(--color-primary-light);
      }
      span {
        font-size: @font-size-sm;
      }
    }
  }

  // * 系统信息
  .info-card :deep(.el-descriptions__label) {
    width: 90px;
  }
}
</style>
