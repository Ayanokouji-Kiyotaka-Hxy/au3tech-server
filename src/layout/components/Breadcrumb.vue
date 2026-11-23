<script setup lang="ts">
import { computed } from 'vue';
import { useRoute, useRouter } from 'vue-router';

const route = useRoute();
const router = useRouter();

const breadcrumbs = computed(() => {
  return route.matched
    .filter((r) => r.meta?.title)
    .map((r, index, arr) => ({
      title: r.meta!.title as string,
      path: r.path,
      clickable: index !== arr.length - 1 && r.path !== '',
    }));
});

function onClick(item: { path: string; clickable: boolean }) {
  if (item.clickable && item.path) router.push(item.path);
}
</script>

<template>
  <el-breadcrumb separator="/">
    <el-breadcrumb-item v-for="(item, i) in breadcrumbs" :key="i">
      <span v-if="item.clickable" class="is-link" @click="onClick(item)">
        {{ item.title }}
      </span>
      <span v-else>{{ item.title }}</span>
    </el-breadcrumb-item>
  </el-breadcrumb>
</template>

<style scoped>
.is-link {
  cursor: pointer;
  color: #2563eb;

  &:hover {
    text-decoration: underline;
  }
}
</style>
