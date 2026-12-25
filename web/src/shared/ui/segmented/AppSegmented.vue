<script setup lang="ts">
defineProps<{
  modelValue: string
  label: string
  options: { value: string; label: string; count?: number; disabled?: boolean; testId?: string }[]
}>()
const emit = defineEmits<{ 'update:modelValue': [value: string] }>()
</script>
<template>
  <div class="app-segmented" role="group" :aria-label="label">
    <button
      v-for="option in options"
      :key="option.value"
      type="button"
      :class="{ 'is-on': option.value === modelValue }"
      :aria-pressed="option.value === modelValue"
      :disabled="option.disabled"
      :data-testid="option.testId || undefined"
      @click="emit('update:modelValue', option.value)"
    >
      {{ option.label }}<span v-if="option.count != null" class="app-segmented-count">{{ option.count }}</span>
    </button>
  </div>
</template>
