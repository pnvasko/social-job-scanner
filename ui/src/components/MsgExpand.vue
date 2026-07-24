<template>
  <n-card class="msg-expand">
    <a
      v-if="row.link"
      class="tg-link"
      :href="row.link"
      target="_blank"
      rel="noopener noreferrer"
    >
      Open in Telegram ↗
    </a>

    <p v-if="row.reason" class="msg-reason"><strong>Reason: </strong>{{ row.reason }}</p>

    <section v-if="result" class="msg-estimate">
      <div class="estimate-tags">
        <n-tag size="small" :bordered="false" :type="scoreType">Score {{ result.score }}/100</n-tag>
        <n-tag size="small" :bordered="false" :type="classificationType">
          {{ formatClassification(result.classification) }}
        </n-tag>
        <n-tag
          size="small"
          :bordered="false"
          :type="result.application_recommended ? 'success' : 'error'"
        >
          {{ result.application_recommended ? 'Apply recommended' : 'Not recommended' }}
        </n-tag>
      </div>

      <p v-if="result.summary" class="estimate-line">
        <strong>Summary: </strong>{{ result.summary }}
      </p>
      <p v-if="result.decision" class="estimate-line">
        <strong>Decision: </strong>{{ result.decision }}
      </p>
    </section>

    <pre class="msg-text">{{ row.text || '' }}</pre>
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

  // Only the final-stage (EstimateJob) rows carry a result; the rest are null.
  const result = computed(() => props.row.result || null)

  const classificationTypes = {
    strong_match: 'success',
    good_match: 'info',
    partial_match: 'warning',
    weak_match: 'error',
  }

  const classificationType = computed(
    () => classificationTypes[result.value?.classification] || 'default'
  )

  const scoreType = computed(() => {
    const score = result.value?.score ?? 0
    if (score >= 75) return 'success'
    if (score >= 50) return 'info'
    if (score >= 25) return 'warning'
    return 'error'
  })

  const formatClassification = (value) => (value ? value.replace(/_/g, ' ') : '—')
</script>

<style scoped lang="scss">
  .msg-expand {
    width: calc(100vw - 290px);

    .tg-link {
      display: inline-block;
      margin-bottom: 8px;
      font-weight: 600;
      color: $primary;
      text-decoration: none;

      &:hover {
        text-decoration: underline;
      }
    }

    .msg-reason {
      margin: 0 0 8px;
      color: $text-secondary;
    }

    .msg-estimate {
      margin: 0 0 12px;
      padding: 10px 12px;
      border-radius: 6px;
      background-color: rgba(128, 128, 128, 0.08);

      .estimate-tags {
        display: flex;
        gap: 6px;
        flex-wrap: wrap;
        margin-bottom: 8px;
      }

      .estimate-line {
        margin: 0 0 6px;
        font-size: 13px;
        line-height: 1.5;
        color: $text-primary;

        &:last-child {
          margin-bottom: 0;
        }

        strong {
          color: $text-secondary;
        }
      }
    }

    .msg-text {
      margin: 0;
      white-space: pre-wrap;
      word-break: break-word;
      font-family: inherit;
      font-size: 13px;
      line-height: 1.5;
      color: $text-primary;
    }
  }
</style>
