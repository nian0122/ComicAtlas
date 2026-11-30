<script setup lang="ts">
import { nextTick, onMounted, onBeforeUnmount, ref, watch } from 'vue'
import ManagementIcon from './ManagementIcon.vue'
const props = withDefaults(
  defineProps<{
    label?: string
    ariaLabel?: string
    iconOnly?: boolean
    compact?: boolean
    triggerIcon?: 'down' | 'more' | 'moreHorizontal' | 'menu'
    triggerTestId?: string
    teleport?: boolean
    scope?: 'management' | 'reading'
  }>(),
  {
    label: '更多维护',
    ariaLabel: '',
    iconOnly: false,
    compact: false,
    triggerIcon: 'down',
    triggerTestId: '',
    teleport: false,
    scope: 'management',
  },
)
const root = ref<HTMLDetailsElement>()
const content = ref<HTMLElement>()
const open = ref(false)
const panelStyle = ref<Record<string, string>>({})

function close(restore = false) {
  if (!root.value?.open) return
  root.value.open = false
  open.value = false
  if (restore) root.value.querySelector('summary')?.focus({ preventScroll: true })
}
function outside(event: PointerEvent) {
  const target = event.target as Node
  if (root.value?.contains(target) || content.value?.contains(target)) return
  close()
}
function action(event: MouseEvent) {
  const target = event.target as Element
  if (target.closest('[data-menu-keep-open]')) return
  if (target.closest('button,a')) close(true)
}
function escape(event: KeyboardEvent) {
  if (event.key === 'Escape' && root.value?.open) {
    event.preventDefault()
    event.stopPropagation()
    close(true)
  }
}

/** 虚拟列表里的菜单必须 Teleport 到 body，否则会被后续行或滚动容器裁切。 */
function position() {
  if (!props.teleport || !root.value) return
  const summary = root.value.querySelector('summary')
  if (!summary) return
  const trigger = summary.getBoundingClientRect()
  const width = Math.min(260, window.innerWidth - 24)
  const height = content.value?.offsetHeight ?? 280
  const left = Math.max(12, Math.min(trigger.right - width, window.innerWidth - width - 12))
  const below = trigger.bottom + 6
  const top = below + height > window.innerHeight - 12 ? Math.max(12, trigger.top - height - 6) : below
  panelStyle.value = {
    position: 'fixed',
    top: `${Math.round(top)}px`,
    left: `${Math.round(left)}px`,
    width: `${width}px`,
    right: 'auto',
  }
}

watch(open, async (value) => {
  if (!value || !props.teleport) return
  await nextTick()
  position()
  content.value?.querySelector<HTMLElement>('button')?.focus({ preventScroll: true })
})

function reposition() {
  if (open.value) position()
}

onMounted(() => {
  document.addEventListener('pointerdown', outside)
  window.addEventListener('scroll', reposition, true)
  window.addEventListener('resize', reposition)
})
onBeforeUnmount(() => {
  document.removeEventListener('pointerdown', outside)
  window.removeEventListener('scroll', reposition, true)
  window.removeEventListener('resize', reposition)
})
</script>
<template>
  <details
    ref="root"
    class="mw-action-menu"
    :class="{
      'is-icon-only': props.iconOnly,
      'is-compact': props.compact,
      'is-reading': props.scope === 'reading',
    }"
    @toggle="open = ($event.target as HTMLDetailsElement).open"
    @keydown="escape"
  >
    <summary
      :class="
        props.scope === 'reading' ? 'app-action-menu-trigger--reading' : props.iconOnly ? 'mw-icon-button' : 'mw-button'
      "
      :aria-label="props.ariaLabel || (props.iconOnly ? props.label : undefined)"
      :data-testid="props.triggerTestId || undefined"
    >
      <template v-if="props.iconOnly">
        <ManagementIcon :name="props.triggerIcon" :size="16" />
      </template>
      <template v-else>{{ props.label }}<ManagementIcon name="down" :size="14" /></template>
    </summary>
    <Teleport to="body" :disabled="!props.teleport">
      <div
        v-if="!props.teleport || open"
        ref="content"
        class="mw-action-menu-content atlas-menu"
        :class="{ 'is-teleported': props.teleport }"
        :style="props.teleport ? panelStyle : undefined"
        @click.capture="action"
        @keydown="escape"
      >
        <slot />
      </div>
    </Teleport>
  </details>
</template>
<style scoped>
.mw-action-menu {
  position: relative;
}
summary {
  list-style: none;
  display: inline-flex;
  align-items: center;
  gap: 12px;
}
summary::-webkit-details-marker {
  display: none;
}
.is-icon-only summary {
  padding: 0;
}
.is-compact summary {
  width: 32px;
  height: 32px;
}
/* 阅读端每行右侧菜单保持 44px，compact 只用于管理端。 */
.is-compact summary.app-action-menu-trigger--reading {
  width: 44px;
  height: 44px;
}
.app-action-menu-trigger--reading {
  display: inline-flex;
  align-items: center;
  justify-content: center;
  width: 44px;
  height: 44px;
  padding: 0;
  border: 1px solid transparent;
  border-radius: 0;
  background: transparent;
  color: var(--atlas-muted);
  cursor: pointer;
  list-style: none;
}
.app-action-menu-trigger--reading::-webkit-details-marker {
  display: none;
}
.app-action-menu-trigger--reading:hover {
  background: var(--atlas-control-fill-hover);
  color: var(--atlas-text);
}
.app-action-menu-trigger--reading:focus-visible {
  outline: 2px solid var(--atlas-control-focus);
  outline-offset: 2px;
}
.mw-action-menu-content {
  position: absolute;
  right: 0;
  top: calc(100% + 8px);
  z-index: 30;
  width: min(280px, calc(100vw - 48px));
}

.mw-action-menu-content.is-teleported {
  z-index: 60;
}
.mw-action-menu-content :deep(p) {
  font-size: 11px;
  margin: 4px 8px 10px;
}
.mw-action-menu-content :deep(hr) {
  width: 100%;
  border: 0;
  border-top: 1px solid var(--atlas-line);
}
@media (max-width: 760px) {
  .mw-action-menu-content {
    position: fixed;
    left: 16px;
    right: 16px;
    top: auto;
    bottom: 16px;
    width: auto;
    max-height: 70dvh;
    overflow-y: auto;
  }
}
</style>
