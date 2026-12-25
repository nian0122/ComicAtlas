<script setup lang="ts">
import { computed } from 'vue'
import ManagementIcon from './ManagementIcon.vue'

const props = withDefaults(
  defineProps<{
    tone?: 'neutral' | 'success' | 'warning' | 'error'
    icon?: 'warning' | 'success' | 'info' | null
  }>(),
  { tone: 'neutral', icon: null },
)

const iconName = computed(() => {
  if (props.icon) return props.icon
  if (props.tone === 'warning' || props.tone === 'error') return 'warning'
  if (props.tone === 'success') return 'success'
  return null
})
</script>

<template>
  <div class="management-callout" :class="`is-${tone}`">
    <ManagementIcon v-if="iconName" :name="iconName" :size="16" class="management-callout-icon" />
    <div class="management-callout-content"><slot /></div>
    <div v-if="$slots.actions" class="management-callout-actions"><slot name="actions" /></div>
  </div>
</template>

<style scoped>
/* 宿主提示、操作反馈与目录告警共用同一条内联提示带；危险色只染边界与图标，不刷整块底。 */
.management-callout {
  display: flex;
  flex-wrap: wrap;
  align-items: center;
  gap: 8px 10px;
  min-width: 0;
  padding: 9px 12px;
  border: 1px solid var(--atlas-line);
  border-radius: var(--atlas-radius-control);
  background: color-mix(in srgb, var(--atlas-surface) 72%, transparent);
  color: var(--atlas-text);
  font-size: 12px;
  line-height: 1.6;
}
.management-callout-icon {
  flex: 0 0 auto;
}
.management-callout-content {
  flex: 1 1 180px;
  min-width: 0;
  overflow-wrap: anywhere;
}
.management-callout-actions {
  display: flex;
  flex: 0 0 auto;
  flex-wrap: wrap;
  align-items: center;
  gap: 6px;
}
.management-callout.is-neutral {
  color: var(--atlas-muted);
}
.management-callout.is-success {
  border-color: color-mix(in srgb, var(--atlas-success) 35%, var(--atlas-line));
  background: var(--atlas-success-surface);
}
.management-callout.is-success .management-callout-icon {
  color: var(--atlas-success);
}
.management-callout.is-warning {
  border-color: color-mix(in srgb, var(--atlas-warning) 40%, var(--atlas-line));
  background: color-mix(in srgb, var(--atlas-warning) 8%, var(--atlas-bg));
}
.management-callout.is-warning .management-callout-icon {
  color: var(--atlas-warning);
}
.management-callout.is-error {
  border-color: color-mix(in srgb, var(--atlas-error) 40%, var(--atlas-line));
  background: var(--atlas-error-surface);
}
.management-callout.is-error .management-callout-icon {
  color: var(--atlas-error);
}
</style>
