<script setup lang="ts">
import { nextTick } from 'vue'

const props = withDefaults(
  defineProps<{
    tabs: { id: string; label: string; count?: number | null }[]
    modelValue: string
    label: string
    idPrefix: string
    testIdPrefix?: string
  }>(),
  { testIdPrefix: 'tab' },
)
const emit = defineEmits<{ 'update:modelValue': [value: string] }>()

const tabId = (id: string) => `${props.idPrefix}-tab-${id}`
const panelId = (id: string) => `${props.idPrefix}-panel-${id}`

function select(id: string, focus = false) {
  if (id !== props.modelValue) emit('update:modelValue', id)
  if (focus) void nextTick(() => document.getElementById(tabId(id))?.focus())
}

function onKeydown(event: KeyboardEvent, current: string) {
  const index = props.tabs.findIndex((tab) => tab.id === current)
  if (index < 0) return
  if (event.key === 'Home' || event.key === 'End') {
    event.preventDefault()
    const next = props.tabs[event.key === 'Home' ? 0 : props.tabs.length - 1]
    if (next) select(next.id, true)
    return
  }
  const delta = event.key === 'ArrowRight' ? 1 : event.key === 'ArrowLeft' ? -1 : 0
  if (!delta) return
  event.preventDefault()
  const next = props.tabs[(index + delta + props.tabs.length) % props.tabs.length]
  if (next) select(next.id, true)
}
</script>
<template>
  <div class="mw-tabs" role="tablist" :aria-label="label">
    <button
      v-for="tab in tabs"
      :id="tabId(tab.id)"
      :key="tab.id"
      type="button"
      role="tab"
      :aria-selected="modelValue === tab.id"
      :aria-controls="panelId(tab.id)"
      :tabindex="modelValue === tab.id ? 0 : -1"
      :data-testid="`${testIdPrefix}-${tab.id}`"
      @click="select(tab.id)"
      @keydown="onKeydown($event, tab.id)"
    >
      {{ tab.label }}<span v-if="tab.count != null">{{ tab.count }}</span>
    </button>
  </div>
</template>
<style scoped>
.mw-tabs {
  display: flex;
  gap: 26px;
  border-bottom: 1px solid var(--atlas-line);
}
.mw-tabs button {
  position: relative;
  display: inline-flex;
  align-items: center;
  gap: 8px;
  padding: 0 0 10px;
  border: 0;
  background: none;
  color: var(--atlas-muted);
  font: inherit;
  font-size: 13px;
  cursor: pointer;
}
.mw-tabs button:hover {
  color: var(--atlas-text);
}
.mw-tabs button:focus-visible {
  outline: 2px solid var(--atlas-control-focus);
  outline-offset: 2px;
  border-radius: 4px;
}
.mw-tabs button[aria-selected='true'] {
  color: var(--atlas-text);
  font-weight: 600;
}
.mw-tabs button[aria-selected='true']::after {
  position: absolute;
  right: 0;
  bottom: -1px;
  left: 0;
  height: 2px;
  background: var(--atlas-accent);
  content: '';
}
.mw-tabs button span {
  color: var(--atlas-faint);
  font-size: 10px;
  font-weight: 400;
  font-variant-numeric: tabular-nums;
}
</style>
