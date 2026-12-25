<script setup lang="ts">
import ManagementIcon from './ManagementIcon.vue'

withDefaults(
  defineProps<{
    title: string
    description?: string
    icon?: 'puzzle' | 'search' | 'globe' | 'warning'
    tone?: 'neutral' | 'error'
  }>(),
  { description: '', icon: 'puzzle', tone: 'neutral' },
)
</script>

<template>
  <div class="management-empty" :class="`is-${tone}`">
    <ManagementIcon :name="icon" :size="22" />
    <h2>{{ title }}</h2>
    <p v-if="description">{{ description }}</p>
    <div v-if="$slots.default" class="management-empty-actions"><slot /></div>
  </div>
</template>

<style scoped>
/* 空结果与读取失败共用一块安静的虚线占位，动作只留在真正能前进的时候。 */
.management-empty {
  display: grid;
  justify-items: center;
  margin-top: 16px;
  padding: 38px 20px;
  border: 1px dashed var(--atlas-line);
  border-radius: var(--atlas-radius-control);
  background: color-mix(in srgb, var(--atlas-surface) 55%, transparent);
  color: var(--atlas-muted);
  text-align: center;
}
.management-empty > svg {
  margin-bottom: 10px;
  color: var(--atlas-muted);
}
.management-empty h2 {
  margin: 0;
  color: var(--atlas-text);
  font-size: 17px;
  font-weight: 500;
  letter-spacing: -0.01em;
}
.management-empty p {
  max-width: 440px;
  margin: 6px 0 0;
  font-size: 12px;
  line-height: 1.7;
}
.management-empty-actions {
  display: flex;
  flex-wrap: wrap;
  justify-content: center;
  gap: 8px;
  margin-top: 14px;
}
.management-empty.is-error > svg,
.management-empty.is-error h2 {
  color: var(--atlas-error);
}
</style>
