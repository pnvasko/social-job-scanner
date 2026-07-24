<template>
  <n-config-provider :theme-overrides="themeOverrides">
    <n-notification-provider placement="top-right">
      <router-view />
    </n-notification-provider>
  </n-config-provider>
</template>

<script setup>
  import { NConfigProvider, NNotificationProvider } from 'naive-ui'

  const themeOverrides = {
    common: {
      primaryColor: '#00A344',
      primaryColorHover: '#008C3A',
      primaryColorPressed: '#007832',
      primaryColorSuppl: '#008C3A',
    },
  }
  console.log('todo.App')
</script>

<style lang="scss" scoped></style>
