<script setup lang="ts">
withDefaults(
  defineProps<{
    tone?: 'neutral' | 'success' | 'warning' | 'danger'
    dot?: boolean
    as?: 'span' | 'button'
  }>(),
  { tone: 'neutral', dot: true, as: 'span' },
)
</script>

<template>
  <component :is="as" class="management-badge" :class="[`is-${tone}`, { 'has-dot': dot }]"><slot /></component>
</template>

<style scoped>
/* 管理端统一状态字标：2px 方角、细描边、4px 信号点；只表达状态，不拿来做装饰标签。 */
.management-badge {
  display: inline-flex;
  align-items: center;
  gap: 5px;
  padding: 1px 6px;
  border: 1px solid var(--atlas-line);
  border-radius: 2px;
  color: var(--atlas-muted);
  font-family: var(--atlas-font);
  font-size: 10px;
  font-weight: 400;
  letter-spacing: 0.04em;
  line-height: 1.6;
  white-space: nowrap;
}
.management-badge.has-dot::before {
  flex: none;
  width: 4px;
  height: 4px;
  border-radius: 50%;
  background: currentColor;
  content: '';
  opacity: 0.7;
}
.management-badge.is-success {
  border-color: color-mix(in srgb, var(--atlas-success) 45%, var(--atlas-line));
  color: var(--atlas-success);
}
.management-badge.is-warning {
  border-color: color-mix(in srgb, var(--atlas-warning) 45%, var(--atlas-line));
  color: var(--atlas-warning);
}
.management-badge.is-danger {
  border-color: color-mix(in srgb, var(--atlas-error) 45%, var(--atlas-line));
  color: var(--atlas-error);
}
button.management-badge {
  background: none;
  font-family: var(--atlas-font);
  cursor: pointer;
}
button.management-badge:hover {
  background: color-mix(in srgb, currentColor 10%, transparent);
}
</style>
