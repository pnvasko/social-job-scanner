<template>
  <n-layout-sider
    v-model:collapsed="collapsed"
    show-trigger
    bordered
    :width="220"
    collapse-mode="width"
    :collapsed-width="58"
    :native-scrollbar="false"
    content-style="padding: 0; height: 100%"
    style="background: var(--surface); border-right: 1px solid var(--border)"
  >
    <div class="sider-menu-wrap">
      <n-menu
        :collapsed-width="58"
        :collapsed-icon-size="16"
        :icon-size="16"
        :options="menuOptions"
        :value="activeKey"
        :theme-overrides="{
          fontSize: '13px',
          itemHeight: '34px',
          itemColorActive: 'var(--primary-soft)',
          itemColorActiveHover: 'var(--primary-soft)',
          itemTextColorActive: 'var(--primary)',
          itemTextColorChildActive: 'var(--primary)',
          itemIconColorActive: 'var(--primary)',
          itemIconColorActiveHover: 'var(--primary)',
          itemTextColorHover: 'var(--primary)',
          itemIconColorHover: 'var(--primary)',
          itemColorHover: 'var(--primary-soft)',
          arrowColorActive: 'var(--primary)',
          arrowColorChildActive: 'var(--primary)',
        }"
      />
      <div class="sider-user-menu-wrapper"></div>
    </div>
  </n-layout-sider>
</template>
<script setup>
  import { computed, ref, h } from 'vue'
  import { useRoute, RouterLink } from 'vue-router'
  import { NDivider, NLayoutSider, NIcon, NMenu, NPopover } from 'naive-ui'
  import { GridOutline, MegaphoneOutline, BriefcaseOutline } from '@vicons/ionicons5'

  const props = defineProps({
    siderCollapsed: {
      type: Boolean,
      default: false,
    },
  })
  const emit = defineEmits(['update:siderCollapsed'])

  const collapsed = computed({
    get() {
      return props.siderCollapsed
    },
    set(val) {
      emit('update:siderCollapsed', val)
    },
  })
  const showUserMenu = ref(false)

  const route = useRoute()
  const activeKey = computed(() => route.path)

  const menuOptions = [
    {
      label: () =>
        h(
          RouterLink,
          {
            to: { name: 'Index' },
          },
          { default: () => 'Home' }
        ),
      key: '/',
      icon: () => h(GridOutline),
    },
    {
      label: () =>
        h(
          RouterLink,
          {
            to: { name: 'Channels' },
          },
          { default: () => 'Channels' }
        ),
      key: '/channels',
      icon: () => h(MegaphoneOutline),
    },
    {
      label: () =>
        h(
          RouterLink,
          {
            to: { name: 'Prescreen' },
          },
          { default: () => 'Pre screen Job' }
        ),
      key: '/prescreen',
      icon: () => h(BriefcaseOutline),
    },
  ]
</script>

<style scoped lang="scss">
  .sider-menu-wrap {
    display: flex;
    flex-direction: column;
    padding: 8px 8px;
    height: 100%;
  }

  .sider-user-menu {
    &-wrapper {
      margin-top: auto;
      margin-bottom: 20px;
    }
  }

  .user-avatar {
    flex: 0 0 auto;
    display: inline-flex;
    align-items: center;
    justify-content: center;
    width: 36px;
    height: 36px;
    border-radius: 50%;
    background: $primary;
    color: $surface;
    font-size: 13px;
    font-weight: 600;
    overflow: hidden;

    img {
      width: 100%;
      height: 100%;
      object-fit: cover;
    }
  }

  .user-text {
    display: flex;
    flex-direction: column;
    min-width: 0;
    flex: 1 1 auto;

    .user-name {
      font-size: 14px;
      font-weight: 600;
      color: $text-primary;
      white-space: nowrap;
      overflow: hidden;
      text-overflow: ellipsis;
    }

    .user-subtitle {
      font-size: 12px;
      color: $text-muted;
      white-space: nowrap;
      overflow: hidden;
      text-overflow: ellipsis;
    }
  }

  .user-avatar-trigger {
    display: flex;
    align-items: center;
    gap: 10px;
    padding: 6px;
    border-radius: 12px;
    cursor: pointer;
    transition: background 0.2s ease;

    &:hover {
      background: $background;
    }

    &.is-collapsed {
      justify-content: center;
      gap: 0;
    }
  }

  .drawer-user-menu {
    padding: 4px 0;

    :deep(.n-divider:not(.n-divider--vertical)) {
      margin: 6px 0;
    }

    .user-menu-header {
      display: flex;
      align-items: center;
      gap: 12px;
      padding: 12px 16px;
      color: $text-muted;
    }

    .user-menu-list {
      .user-menu-item {
        display: flex;
        align-items: center;
        gap: 12px;
        padding: 10px 16px;
        cursor: pointer;
        color: $text-primary;
        transition: background 0.2s ease;

        &:hover {
          background: $background;
        }

        .item-icon {
          color: $text-secondary;
        }

        .item-label {
          flex: 1 1 auto;
        }

        .item-side {
          color: $text-muted;
        }
      }
    }
  }

  :deep(.n-menu-item-content) {
    padding-left: 16px !important;
  }

  :deep(.n-menu .n-menu-item-content::before) {
    right: 0;
  }
</style>