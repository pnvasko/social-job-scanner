<template>
  <n-layout has-sider style="height: 100vh">
    <left-sider v-model:sider-collapsed="siderCollapsed" />
    <n-layout-content class="assistant-content" style="height: 100vh; width: 100%" content-style="padding: 8px">
      <router-view />
    </n-layout-content>
  </n-layout>
</template>

<script setup>
  import { ref } from 'vue'
  import { NLayout, NLayoutContent } from 'naive-ui'
  import LeftSider from '@/components/siders/LeftSider'
  const siderCollapsed = ref(false)
  console.log('todo.DefaultLayouts')
</script>

<style scoped lang="scss">
  .assistant-content {
    background: $surface;
    :deep(.n-layout-scroll-container) {
      background: $surface;
    }
  }
</style>
