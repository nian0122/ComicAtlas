<script setup lang="ts">
import ManagementIcon from './ManagementIcon.vue'

defineProps<{ modelValue: 'grid' | 'list' }>()
const emit = defineEmits<{ 'update:modelValue': [value: 'grid' | 'list'] }>()
</script>

<template>
  <div class="mw-view-switch" role="group" aria-label="显示方式">
    <button
      type="button"
      class="mw-icon-button"
      aria-label="网格视图"
      :aria-pressed="modelValue === 'grid'"
      :class="{ active: modelValue === 'grid' }"
      @click="emit('update:modelValue', 'grid')"
    >
      <ManagementIcon name="grid" />
    </button>
    <button
      type="button"
      class="mw-icon-button"
      aria-label="列表视图"
      :aria-pressed="modelValue === 'list'"
      :class="{ active: modelValue === 'list' }"
      @click="emit('update:modelValue', 'list')"
    >
      <ManagementIcon name="list" />
    </button>
  </div>
</template>
