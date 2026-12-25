<script setup lang="ts">
import ManagementIcon from './ManagementIcon.vue'

withDefaults(
  defineProps<{
    label: string
    summary?: string
    loading?: boolean
  }>(),
  { summary: '', loading: false },
)
</script>

<template>
  <p class="management-registry-status" :class="{ 'is-loading': loading }">
    <ManagementIcon v-if="loading" name="loading" :size="14" class="management-registry-spin" />
    <span v-else class="management-registry-dot" aria-hidden="true" />
    <span class="management-registry-label">{{ label }}</span>
    <span v-if="summary" class="management-registry-summary">{{ summary }}</span>
  </p>
</template>

<style scoped>
/* 书源与动漫两个宿主的状态条：同一高度、同一边界、同一处信号点。 */
.management-registry-status {
  display: flex;
  flex-wrap: wrap;
  align-items: center;
  gap: 6px 10px;
  width: fit-content;
  max-width: 100%;
  margin: 0;
  padding: 8px 10px;
  border: 1px solid var(--atlas-line);
  border-radius: var(--atlas-radius-control);
  background: color-mix(in srgb, var(--atlas-surface) 72%, transparent);
  color: var(--atlas-muted);
  font-size: 11.5px;
  line-height: 1.6;
}
.management-registry-dot {
  flex: none;
  width: 6px;
  height: 6px;
  border-radius: 50%;
  background: var(--atlas-success);
}
.management-registry-label {
  color: var(--atlas-text);
  font-weight: 500;
}
.management-registry-summary {
  font-variant-numeric: tabular-nums;
}
.management-registry-status.is-loading {
  color: var(--atlas-muted);
}
.management-registry-spin {
  flex: none;
  animation: registry-spin 900ms linear infinite;
}
@keyframes registry-spin {
  to {
    transform: rotate(360deg);
  }
}
@media (prefers-reduced-motion: reduce) {
  .management-registry-spin {
    animation: none;
  }
}
</style>
