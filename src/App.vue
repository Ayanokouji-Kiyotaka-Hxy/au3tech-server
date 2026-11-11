<script setup lang="ts">
import { ref } from 'vue'
import { http } from '@/utils/request'

interface Dashboard {
  assetCount: number
  tagCount: number
  materialCount: number
  categoryCount: number
}

const count = ref(0)
const dashboard = ref<Dashboard | null>(null)
const loading = ref(false)

async function loadDashboard() {
  loading.value = true
  try {
    dashboard.value = await http.get<Dashboard>('/dashboard')
  } finally {
    loading.value = false
  }
}
</script>

<template>
  <div style="padding: 40px; max-width: 720px; margin: 0 auto">
    <el-card>
      <template #header><span>T1-2 请求层联通验证</span></template>
      <el-space>
        <el-button type="primary" @click="count++">点击 +1（{{ count }}）</el-button>
        <el-button :loading="loading" @click="loadDashboard">请求 /api/dashboard</el-button>
      </el-space>
      <el-divider />
      <pre v-if="dashboard" style="background: #f5f7fa; padding: 12px; border-radius: 4px">
  {{ JSON.stringify(dashboard, null, 2) }}
</pre>
      <el-empty v-else description="尚未请求" :image-size="60" />
    </el-card>
  </div>
</template>
