<template>
  <n-layout has-sider style="height: 100vh">
    <n-layout-content style="height: 100vh; width: 100%" content-style="padding: 8px">
      <router-view />
    </n-layout-content>
  </n-layout>
</template>

<script setup>
  import { NLayout, NLayoutContent } from 'naive-ui'
</script>

<style scoped lang="scss"></style>
