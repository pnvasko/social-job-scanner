<template>
  <n-card class="channel-expand">
    <div v-if="estimate" class="estimate">
      <div class="estimate-tags">
        <n-tag size="small" :bordered="false" :type="recommendationType">
          {{ formatRecommendation(estimate.recommendation) }}
        </n-tag>
        <n-tag size="small" :bordered="false" type="default">
          {{ estimate.window_days ?? 0 }}d window
        </n-tag>
        <n-tag size="small" :bordered="false" type="success">
          {{ fmt(estimate.full_per_week) }} full/wk
        </n-tag>
        <n-tag size="small" :bordered="false" type="info">
          {{ fmt(estimate.relevant_per_week) }} relevant/wk
        </n-tag>
      </div>

      <dl class="estimate-grid">
        <div v-for="item in stats" :key="item.label" class="estimate-item">
          <dt>{{ item.label }}</dt>
          <dd>{{ item.value }}</dd>
        </div>
      </dl>
    </div>

    <p v-else class="estimate-empty">No estimate for this channel yet.</p>
  </n-card>
</template>

<script setup>
  import { computed } from 'vue'
  import { NCard, NTag } from 'naive-ui'

  const props = defineProps({
    row: {
      type: Object,
      required: true,
    },
  })

  const estimate = computed(() => props.row.estimate || null)

  const recommendationTypes = {
    primary: 'success',
    secondary: 'info',
    drop: 'default',
  }

  const recommendationType = computed(
    () => recommendationTypes[estimate.value?.recommendation] || 'default'
  )

  const formatRecommendation = (value) => (value ? value.replace(/_/g, ' ') : '—')

  // Render numbers as-is; only integer counts stay integers, rates keep their
  // decimals as the backend produced them.
  const fmt = (value) => (value ?? 0)

  const stats = computed(() => {
    const e = estimate.value
    if (!e) return []
    return [
      { label: 'Total messages', value: fmt(e.total_messages) },
      { label: 'Unique vacancies', value: fmt(e.unique_vacancies) },
      { label: 'Full matches', value: fmt(e.full_matches) },
      { label: 'Partial matches', value: fmt(e.partial_matches) },
      { label: 'Insufficient', value: fmt(e.insufficient_evidence) },
      { label: 'Non matches', value: fmt(e.non_matches) },
      { label: 'Candidate posts', value: fmt(e.candidate_posts) },
      { label: 'Signal rate', value: fmt(e.signal_rate) },
      { label: 'Full fit rate', value: fmt(e.full_fit_rate) },
      { label: 'Normalized', value: fmt(e.normalized) },
    ]
  })
</script>

<style scoped lang="scss">
  .channel-expand {
    width: calc(100vw - 290px);

    .estimate {
      padding: 10px 12px;
      border-radius: 6px;
      background-color: rgba(128, 128, 128, 0.08);
    }

    .estimate-tags {
      display: flex;
      gap: 6px;
      flex-wrap: wrap;
      margin-bottom: 12px;
    }

    .estimate-grid {
      display: grid;
      grid-template-columns: repeat(auto-fill, minmax(150px, 1fr));
      gap: 8px 16px;
      margin: 0;
    }

    .estimate-item {
      display: flex;
      justify-content: space-between;
      gap: 8px;
      font-size: 13px;
      line-height: 1.5;

      dt {
        color: $text-secondary;
      }

      dd {
        margin: 0;
        font-weight: 600;
        color: $text-primary;
      }
    }

    .estimate-empty {
      margin: 0;
      color: $text-secondary;
    }
  }
</style>
