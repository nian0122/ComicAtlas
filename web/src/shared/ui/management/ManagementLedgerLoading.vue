<script setup lang="ts">
withDefaults(defineProps<{ label: string; rows?: number }>(), { rows: 4 })
</script>

<template>
  <div class="management-ledger-loading" role="status">
    <span class="management-ledger-loading-label">{{ label }}</span>
    <span v-for="index in rows" :key="index" class="management-ledger-loading-row" aria-hidden="true" />
  </div>
</template>

<style scoped>
.management-ledger-loading {
  display: grid;
  gap: 10px;
  margin-top: 16px;
  color: var(--atlas-muted);
  font-size: 12px;
  line-height: 1.6;
}
.management-ledger-loading-row {
  display: block;
  height: 58px;
  border: 1px solid var(--atlas-line);
  border-radius: var(--atlas-radius-control);
  background: var(--atlas-surface);
  animation: ledger-breathe 1.6s ease-in-out infinite;
}
@keyframes ledger-breathe {
  50% {
    opacity: 0.55;
  }
}
@media (prefers-reduced-motion: reduce) {
  .management-ledger-loading-row {
    animation: none;
  }
}
</style>
