<script setup lang="ts">
import { AppSegmented } from '@/shared/ui/segmented'
import type { OnlineMedium } from '../model/query'

withDefaults(defineProps<{ modelValue: OnlineMedium; surface?: 'management' | 'reader' }>(), { surface: 'management' })
const emit = defineEmits<{ 'update:modelValue': [value: OnlineMedium] }>()

const options = [
  { value: 'manga', label: '漫画' },
  { value: 'anime', label: '动漫' },
]

function select(value: string) {
  if (value === 'manga' || value === 'anime') emit('update:modelValue', value)
}
</script>

<template>
  <div class="online-medium-switch" :class="`online-medium-switch--${surface}`">
    <AppSegmented
      :model-value="modelValue"
      :options="options"
      label="在线内容类型"
      data-testid="online-medium"
      @update:model-value="select"
    />
  </div>
</template>

<style scoped>
.online-medium-switch {
  display: inline-flex;
  min-width: 0;
}
.online-medium-switch :deep(.app-segmented) {
  width: 148px;
}
.online-medium-switch--reader :deep(.app-segmented) {
  background: transparent;
}
.online-medium-switch--reader :deep(.app-segmented button) {
  min-height: 44px;
  padding: 0 14px;
  font-size: 12.5px;
  letter-spacing: 0.08em;
}
</style>
