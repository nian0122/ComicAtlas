<script setup lang="ts">
import { nextTick, ref } from 'vue'
import { AppButton } from '@/shared/ui/button'
import ManagementIcon from './ManagementIcon.vue'

const props = withDefaults(
  defineProps<{
    filters: readonly { key: string; label: string; title?: string }[]
    testIdPrefix?: string
    focusFallback?: string
  }>(),
  { testIdPrefix: 'filter-chip', focusFallback: '[role="toolbar"] .atlas-search input' },
)
const emit = defineEmits<{ remove: [key: string] }>()
const root = ref<HTMLElement>()

async function remove(key: string) {
  const index = props.filters.findIndex((filter) => filter.key === key)
  emit('remove', key)
  await nextTick()
  if (!root.value?.isConnected) return
  const chips = [...root.value.querySelectorAll<HTMLButtonElement>('[data-filter-chip]')]
  if (chips.length) {
    chips[Math.min(Math.max(index, 0), chips.length - 1)]?.focus()
    return
  }
  document.querySelector<HTMLElement>(props.focusFallback)?.focus()
}
</script>

<template>
  <div v-if="filters.length" ref="root" class="management-applied-filters" role="group" aria-label="已应用筛选">
    <span class="management-applied-label" aria-hidden="true">已筛选</span>
    <AppButton
      v-for="filter in filters"
      :key="filter.key"
      size="sm"
      class="management-applied-chip"
      data-filter-chip="true"
      :title="filter.title || filter.label"
      :aria-label="`移除筛选：${filter.label}`"
      :data-testid="`${testIdPrefix}-${filter.key}`"
      @click="remove(filter.key)"
    >
      <span class="management-applied-chip-text">{{ filter.label }}</span>
      <ManagementIcon name="close" :size="12" />
    </AppButton>
  </div>
</template>

<style scoped>
.management-applied-filters {
  display: flex;
  flex-wrap: wrap;
  align-items: center;
  gap: 6px;
  min-width: 0;
  margin-top: 10px;
}
.management-applied-label {
  margin-right: 2px;
  color: var(--atlas-faint);
  font-size: 11px;
  line-height: 1.6;
}
.management-applied-chip {
  max-width: min(300px, 100%);
  gap: 6px;
  padding: 0 9px;
  border-radius: var(--atlas-radius-inner);
  color: var(--atlas-muted);
  font-weight: 400;
}
.management-applied-chip:hover:not(:disabled) {
  color: var(--atlas-text);
}
.management-applied-chip-text {
  min-width: 0;
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}
</style>
