<script setup lang="ts">
withDefaults(
  defineProps<{
    modelValue: number
    label?: string
    min?: number
    max?: number
    step?: number
  }>(),
  { label: '封面', min: 112, max: 220, step: 2 },
)
const emit = defineEmits<{ 'update:modelValue': [value: number] }>()
</script>
<template>
  <label class="mw-density"
    >{{ label
    }}<input
      :value="modelValue"
      type="range"
      :min="min"
      :max="max"
      :step="step"
      :aria-label="`${label}大小`"
      @input="emit('update:modelValue', Number(($event.target as HTMLInputElement).value))"
  /></label>
</template>
<style scoped>
.mw-density input {
  width: 64px;
}
</style>
