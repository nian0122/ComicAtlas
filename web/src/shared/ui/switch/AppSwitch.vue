<script setup lang="ts">
withDefaults(
  defineProps<{
    modelValue: boolean
    label: string
    disabled?: boolean
    variant?: 'default' | 'reader'
  }>(),
  { disabled: false, variant: 'default' },
)
const emit = defineEmits<{ 'update:modelValue': [value: boolean] }>()
</script>

<template>
  <button
    type="button"
    class="app-switch"
    :class="{ 'is-on': modelValue, 'app-switch--reader': variant === 'reader' }"
    role="switch"
    :aria-checked="modelValue"
    :aria-label="label"
    :disabled="disabled"
    @click="emit('update:modelValue', !modelValue)"
  >
    <span class="app-switch-track" aria-hidden="true"><span class="app-switch-dot" /></span>
    <span v-if="$slots.default" class="app-switch-text"><slot /></span>
  </button>
</template>
