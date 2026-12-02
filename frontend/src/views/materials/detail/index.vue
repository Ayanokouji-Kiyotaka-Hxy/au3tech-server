<script setup lang="ts">
import { computed, ref } from 'vue';
import { useRoute, useRouter } from 'vue-router';
import { MaterialDetailContent } from '@/components/MaterialDetail';
import type { Material } from '@/types';

const route = useRoute();
const router = useRouter();

const materialId = computed(() => Number(route.params.id));
const material = ref<Material | null>(null);

const onLoaded = (value: Material) => {
  material.value = value;
};

function goBack() {
  router.push({ name: 'Materials' });
}
</script>

<template>
  <div class="material-detail">
    <el-page-header @back="goBack">
      <template #content>
        <span class="page-title">{{ material?.name || '材料详情' }}</span>
      </template>
    </el-page-header>

    <MaterialDetailContent :material-id="materialId" @loaded="onLoaded" />
  </div>
</template>

<style scoped lang="less">
.material-detail {
  display: flex;
  flex-direction: column;
  gap: @spacing-md;
  padding: @spacing-md;
  min-height: 400px;
}
.page-title {
  font-size: @font-size-lg;
  font-weight: 500;
  color: var(--color-text-primary);
}
</style>
