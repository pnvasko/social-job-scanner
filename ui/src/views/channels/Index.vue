<template>
  <n-card class="channels-shell" title="Channels" size="small" :bordered="false">
    <template #header-extra>
      <n-space>
        <n-button size="small" secondary :loading="loadingChannels" @click="onLoadChannels">
          <template #icon>
            <n-icon :component="CloudUploadOutline" />
          </template>
          Load Channels
        </n-button>
        <n-button size="small" secondary :loading="loading" @click="refresh">
          <template #icon>
            <n-icon :component="ReloadOutline" />
          </template>
        </n-button>
      </n-space>
    </template>
    <div v-if="loading && !channelsRows.length" class="page-loading">
      <n-spin size="large" />
    </div>
    <n-data-table
      v-else
      size="small"
      :loading="loading"
      :columns="channelsColumns"
      :data="channelsRows"
      :row-key="(row) => row.id"
      :pagination="pagination"
      :max-height="900"
      @update:filters="onFiltersUpdate"
    />
  </n-card>
</template>

<script setup>
  import { computed, h, onMounted, ref } from 'vue'
  import { NCard, NSpin, NDataTable, NTag, NButton, NIcon, NSpace, useNotification } from 'naive-ui'
  import { ReloadOutline, CloudUploadOutline } from '@vicons/ionicons5'
  import { useChannelsStore } from '@/stores/channels'
  import ChannelExpand from '@/components/ChannelExpand.vue'

  const channelsStore = useChannelsStore()
  const notification = useNotification()
  const loadedChannelUrls = ref([])

  const refresh = () => channelsStore.fetchChannels(true)

  // Controlled filter state, kept outside the table so it survives a data
  // refresh (which rebuilds the columns and re-renders the table).
  const filterValues = ref({})
  const onFiltersUpdate = (filters) => {
    filterValues.value = filters
  }

  const channelUrlPattern = /^https:\/\/(?:lnkd\.in|t\.me)\/[A-Za-z0-9_-]+\/?$/

  const parseChannelUrls = (contents) => {
    const invalidLines = []
    const urls = []

    contents.split(/\r?\n/).forEach((line, index) => {
      const value = line.trim()
      if (!value) return

      if (!channelUrlPattern.test(value)) {
        invalidLines.push(index + 1)
        return
      }

      urls.push(value)
    })

    if (!urls.length && !invalidLines.length) {
      throw new Error('The selected file does not contain any URLs.')
    }

    if (invalidLines.length) {
      const lines = invalidLines.slice(0, 10).join(', ')
      const remainder = invalidLines.length > 10 ? ` and ${invalidLines.length - 10} more` : ''
      throw new Error(
        `Invalid URL on ${invalidLines.length === 1 ? 'line' : 'lines'} ${lines}${remainder}. ` +
          'Expected https://lnkd.in/<id> or https://t.me/<channel>.'
      )
    }

    return urls
  }

  const onLoadChannels = () => {
    const input = document.createElement('input')
    input.type = 'file'
    input.accept = '.txt,.md,text/plain,text/markdown'

    input.addEventListener(
      'change',
      async () => {
        const file = input.files?.[0]
        if (!file) return

        channelsStore.state.loadingChannels = true
        try {
          loadedChannelUrls.value = parseChannelUrls(await file.text())
          notification.success({
            title: 'Channel list loaded',
            content: `${loadedChannelUrls.value.length} channel URL${loadedChannelUrls.value.length === 1 ? '' : 's'} loaded from ${file.name}.`,
          })
          await channelsStore.uploadChannels(loadedChannelUrls.value)
        } catch (error) {
          loadedChannelUrls.value = []
          notification.error({
            title: 'Unable to load channel list',
            content: error instanceof Error ? error.message : 'The selected file could not be read.',
            duration: 8000,
          })
        } finally {
          channelsStore.state.loadingChannels = false
        }
      },
      { once: true }
    )

    input.click()
  }

  const loading = computed(() => channelsStore.state.channelsLoading)
  const loadingChannels = computed(() => channelsStore.state.loadingChannels)
  const channelsRows = computed(() => channelsStore.state.channels)

  const pagination = { pageSize: 20, showSizePicker: true, pageSizes: [20, 50, 100] }

  // models.Status palette, kept in sync with the prescreen message table so a
  // status reads the same everywhere.
  const statusType = {
    incoming: 'default',
    recommended: 'primary',
    review: 'info',
    pending: 'warning',
    approved: 'success',
    rejected: 'error',
    closed: 'default',
  }

  // Filter options derived from the loaded rows (client-side filtering).
  const optionsFrom = (key) => {
    const set = new Set()
    channelsRows.value.forEach((r) => {
      if (r[key]) set.add(r[key])
    })
    return [...set].sort().map((v) => ({ label: v, value: v }))
  }

  // Per-status counts share one shape: numeric, sortable, tagged by status
  // colour, with zero rendered as a dash so populated buckets stand out.
  const countColumn = (title, key, type) => ({
    title,
    key,
    width: 110,
    sorter: (a, b) => (a[key] ?? 0) - (b[key] ?? 0),
    render: (row) => {
      const value = row[key] ?? 0
      if (!value) return '—'
      return h(NTag, { size: 'small', bordered: false, type }, { default: () => value })
    },
  })

  const channelsColumns = computed(() => [
    {
      type: 'expand',
      // Only channels with a stored estimate can be expanded.
      expandable: (row) => !!row.estimate,
      renderExpand: (row) => h(ChannelExpand, { row }),
    },
    {
      title: 'Channel',
      key: 'title',
      ellipsis: { tooltip: true },
      sorter: (a, b) => (a.title || '').localeCompare(b.title || ''),
      filter: (value, row) => row.title === value,
      filterOptions: optionsFrom('title'),
      filterOptionValues: filterValues.value.title ?? null,
      render: (row) => row.title || '—',
    },
    {
      title: 'Status',
      key: 'status',
      width: 120,
      sorter: (a, b) => (a.status || '').localeCompare(b.status || ''),
      filter: (value, row) => row.status === value,
      filterOptions: optionsFrom('status'),
      filterOptionValues: filterValues.value.status ?? null,
      render: (row) =>
        h(
          NTag,
          { size: 'small', bordered: false, type: statusType[row.status] || 'default' },
          { default: () => row.status || '—' }
        ),
    },
    {
      title: 'Total',
      key: 'total',
      width: 100,
      sorter: (a, b) => (a.total ?? 0) - (b.total ?? 0),
      render: (row) => row.total ?? 0,
    },
    countColumn('Incoming', 'incoming', 'info'),
    countColumn('Pending', 'pending', 'warning'),
    countColumn('Closed', 'closed', 'default'),
    countColumn('Rejected', 'rejected', 'error'),
  ])

  onMounted(async () => {
    await channelsStore.fetchChannels()
  })
</script>

<style scoped lang="scss">
  .channels-shell {
    background-color: transparent;
  }

  .page-loading {
    display: flex;
    justify-content: center;
    padding: 48px 0;
  }
</style>
