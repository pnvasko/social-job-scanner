<template>
  <n-card class="prescreen-shell" title="Pre screen Job" size="small" :bordered="false">
    <template #header-extra>
      <n-space align="center">
        <n-radio-group v-model:value="dateRange" size="small">
          <n-radio-button
            v-for="opt in dateRangeOptions"
            :key="opt.value"
            :value="opt.value"
            :label="opt.label"
          />
        </n-radio-group>
        <n-button size="small" secondary :loading="loading" @click="refresh">
          <template #icon>
            <n-icon :component="ReloadOutline" />
          </template>
        </n-button>
      </n-space>
    </template>
    <div v-if="loading && !allRows.length" class="page-loading">
      <n-spin size="large" />
    </div>
    <n-data-table
      v-else
      size="small"
      :loading="loading"
      :columns="msgsColumns"
      :data="msgsRows"
      :row-key="(row) => row.id"
      :pagination="pagination"
      :max-height="900"
      @update:filters="onFiltersUpdate"
    />
  </n-card>
</template>

<script setup>
  import { computed, h, onMounted, ref } from 'vue'
  import {
    NCard,
    NSpin,
    NDataTable,
    NTag,
    NButton,
    NIcon,
    NSpace,
    NRadioGroup,
    NRadioButton,
  } from 'naive-ui'
  import { ReloadOutline } from '@vicons/ionicons5'
  import { useMessagesStore } from '@/stores/messages'
  import MsgExpand from '@/components/MsgExpand.vue'

  const msgsStore = useMessagesStore()

  const refresh = () => msgsStore.fetchPrescreenMessages(true)

  // Controlled filter state, kept outside the table so it survives a data
  // refresh (which rebuilds the columns and re-renders the table).
  const filterValues = ref({})
  const onFiltersUpdate = (filters) => {
    filterValues.value = filters
  }

  const setStatus = async (row, status) => {
    try {
      await msgsStore.updateMessageStatus(row.id, status)
    } catch {
      // store logs and rolls back the optimistic update
    }
  }

  const statusActions = [
    { status: 'review', label: 'Review', type: 'info' },
    { status: 'pending', label: 'Pending', type: 'warning' },
    { status: 'rejected', label: 'Rejected', type: 'error' },
  ]

  const loading = computed(() => msgsStore.state.prescreenMessagesLoading)
  const allRows = computed(() => msgsStore.state.prescreenMessages)

  // Client-side date window. 0 = no bound ("All").
  const dateRangeOptions = [
    { label: '1d', value: 1 },
    { label: '3d', value: 3 },
    { label: '7d', value: 7 },
    { label: 'All', value: 0 },
  ]
  const dateRange = ref(0)

  // Rows the table renders. The per-column filter options are derived from this
  // too, so they only offer values that are actually visible in the window.
  // A row with a missing/unparseable date only shows under "All".
  const msgsRows = computed(() => {
    const days = dateRange.value
    if (!days) return allRows.value

    const cutoff = Date.now() - days * 24 * 60 * 60 * 1000
    return allRows.value.filter((r) => {
      const at = new Date(r.date).getTime()
      return !Number.isNaN(at) && at >= cutoff
    })
  })

  const pagination = { pageSize: 20, showSizePicker: true, pageSizes: [20, 50, 100] }

  const priorityType = { high: 'success', middle: 'warning', low: 'default' }

  const statusType = {
    incoming: 'default',
    review: 'info',
    pending: 'warning',
    approved: 'success',
    rejected: 'error',
    closed: 'default',
  }

  // Same score bands as MsgExpand, so the table and the expanded card agree.
  const scoreType = (score) => {
    if (score >= 75) return 'success'
    if (score >= 50) return 'info'
    if (score >= 25) return 'warning'
    return 'error'
  }

  // matched_stack may arrive as a clean array (["go","python"]) or, due to a
  // backend split bug, as fragments (["[\"go\"", "\"python\"", "\"vue\"]"]).
  // Normalize either shape into a plain string list.
  const normalizeStack = (raw) =>
    (Array.isArray(raw) ? raw : [])
      .map((s) => String(s).replace(/[[\]"]/g, '').trim())
      .filter(Boolean)

  const fmtDate = (d) => {
    if (!d) return '—'
    const dt = new Date(d)
    return Number.isNaN(dt.getTime())
      ? '—'
      : dt.toLocaleString(undefined, { month: 'short', day: '2-digit', hour: '2-digit', minute: '2-digit' })
  }

  // Filter options derived from the loaded rows (client-side filtering).
  const optionsFrom = (key) => {
    const set = new Set()
    msgsRows.value.forEach((r) => {
      if (r[key]) set.add(r[key])
    })
    return [...set].sort().map((v) => ({ label: v, value: v }))
  }

  const stackOptions = () => {
    const set = new Set()
    msgsRows.value.forEach((r) => normalizeStack(r.matched_stack).forEach((s) => set.add(s)))
    return [...set].sort().map((v) => ({ label: v, value: v }))
  }

  const msgsColumns = computed(() => [
    {
      type: 'expand',
      renderExpand: (row) => h(MsgExpand, { row }),
    },
    {
      title: 'Priority',
      key: 'priority',
      width: 90,
      sorter: (a, b) => (a.priority || '').localeCompare(b.priority || ''),
      render: (row) =>
        h(
          NTag,
          { size: 'small', bordered: false, type: priorityType[row.priority] || 'default' },
          { default: () => row.priority || '—' }
        ),
    },
    {
      title: 'Status',
      key: 'status',
      width: 100,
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
      title: 'Channel',
      key: 'title',
      width: 150,
      ellipsis: { tooltip: true },
      filter: (value, row) => row.title === value,
      filterOptions: optionsFrom('title'),
      filterOptionValues: filterValues.value.title ?? null,
      render: (row) => row.title || '—',
    },
    {
      title: 'Role',
      key: 'detected_role',
      width: 160,
      ellipsis: { tooltip: true },
      filter: (value, row) => row.detected_role === value,
      filterOptions: optionsFrom('detected_role'),
      filterOptionValues: filterValues.value.detected_role ?? null,
      render: (row) => row.detected_role || '—',
    },
    {
      title: 'Stack',
      key: 'matched_stack',
      width: 160,
      filter: (value, row) => normalizeStack(row.matched_stack).includes(value),
      filterOptions: stackOptions(),
      filterOptionValues: filterValues.value.matched_stack ?? null,
      render: (row) => {
        const items = normalizeStack(row.matched_stack)
        if (!items.length) return '—'
        return h(
          'div',
          { style: 'display: flex; gap: 4px; flex-wrap: wrap' },
          items.map((s) => h(NTag, { size: 'small', bordered: false, type: 'info' }, { default: () => s }))
        )
      },
    },
    {
      title: 'Score',
      key: 'score',
      width: 90,
      // Rows without a final-stage estimate sort below every scored row.
      sorter: (a, b) => (a.result?.score ?? -1) - (b.result?.score ?? -1),
      render: (row) => {
        const score = row.result?.score
        if (score == null) return '—'
        return h(
          NTag,
          { size: 'small', bordered: false, type: scoreType(score) },
          { default: () => `${score}/100` }
        )
      },
    },
    {
      title: 'Date',
      key: 'date',
      width: 140,
      sorter: (a, b) => new Date(a.date) - new Date(b.date),
      render: (row) => fmtDate(row.date),
    },
    {
      title: 'Actions',
      key: 'actions',
      width: 210,
      render: (row) =>
        h(
          'div',
          { style: 'display: flex; gap: 4px', onClick: (e) => e.stopPropagation() },
          statusActions.map((a) =>
            h(
              NButton,
              {
                size: 'tiny',
                secondary: true,
                type: a.type,
                disabled: row.status === a.status,
                onClick: () => setStatus(row, a.status),
              },
              { default: () => a.label }
            )
          )
        ),
    },
    {
      title: '',
      key: 'link',
      width: 60,
      render: (row) =>
        row.link
          ? h(
              'a',
              { class: 'tg-link', href: row.link, target: '_blank', rel: 'noopener noreferrer', onClick: (e) => e.stopPropagation() },
              'Open ↗'
            )
          : '—',
    },
  ])

  onMounted(async () => {
    await msgsStore.fetchPrescreenMessages()
  })
</script>

<style scoped lang="scss">
  .prescreen-shell {
    background-color: transparent;
  }

  .page-loading {
    display: flex;
    justify-content: center;
    padding: 48px 0;
  }

  .tg-link {
    color: $primary;
    text-decoration: none;

    &:hover {
      text-decoration: underline;
    }
  }
</style>
