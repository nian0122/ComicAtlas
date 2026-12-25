<script setup lang="ts">
import { nextTick, onMounted, onBeforeUnmount, ref, useId, watch } from 'vue'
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
const emit = defineEmits<{ 'open-change': [open: boolean] }>()
const root = ref<HTMLDetailsElement>()
const content = ref<HTMLElement>()
const open = ref(false)
const panelStyle = ref<Record<string, string>>({})
const menuId = useId()

function onToggle(event: Event) {
  open.value = (event.target as HTMLDetailsElement).open
  emit('open-change', open.value)
}

function close(restore = false) {
  if (!root.value?.open) return
  root.value.open = false
  open.value = false
  if (restore) root.value.querySelector('summary')?.focus({ preventScroll: true })
}
/* 菜单里的面板可以在提交后主动收起，并沿用同一套焦点归还。 */
defineExpose({ close })
function outside(event: PointerEvent) {
  const target = event.target as Node
  if (root.value?.contains(target) || content.value?.contains(target)) return
  close()
}
/**
 * 捕获阶段先记录目标：子组件可能同步移除触发按钮，冒泡时再访问祖先会丢失 keep-open 判定。
 * 真正收起延后到冒泡阶段，让菜单里的子组件先完成事件派发和向外 emit。
 */
let dismissOnClick = false
function prepareAction(event: MouseEvent) {
  const target = event.target as Element | null
  dismissOnClick = Boolean(target?.closest('button,a') && !target.closest('[data-menu-keep-open]'))
}
function action() {
  if (!dismissOnClick) return
  dismissOnClick = false
  close(true)
}
function escape(event: KeyboardEvent) {
  if (event.key === 'Escape' && root.value?.open) {
    event.preventDefault()
    event.stopPropagation()
    close(true)
  }
}
/**
 * 焦点移出菜单即视为放弃：不能让浮层留在页面上方却只剩鼠标能关。
 * 菜单面板自身可聚焦（tabindex=-1），点中下拉选项这类不可聚焦内容时焦点落在面板上而不是页面 main，
 * 避免同一次点击既收起菜单又丢掉选择。
 */
function onFocusOut(event: FocusEvent) {
  const next = event.relatedTarget as Node | null
  if (!next) return
  if (root.value?.contains(next) || content.value?.contains(next)) return
  close()
}

function menuItems() {
  return [...(content.value?.querySelectorAll<HTMLElement>('button:not([disabled]), a[href]') ?? [])].filter(
    (element) => element.offsetParent !== null,
  )
}

function focusFirstItem() {
  menuItems()[0]?.focus({ preventScroll: true })
}

function onMenuKeydown(event: KeyboardEvent) {
  escape(event)
  if (event.defaultPrevented) return
  if (!['ArrowDown', 'ArrowUp', 'Home', 'End'].includes(event.key)) return
  const items = menuItems()
  if (!items.length) return
  event.preventDefault()
  const current = items.indexOf(document.activeElement as HTMLElement)
  const index =
    event.key === 'Home'
      ? 0
      : event.key === 'End'
        ? items.length - 1
        : event.key === 'ArrowDown'
          ? (current + 1) % items.length
          : (current - 1 + items.length) % items.length
  items[index]?.focus({ preventScroll: true })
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
  if (!value) return
  await nextTick()
  if (props.teleport) position()
  focusFirstItem()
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
    @toggle="onToggle"
    @keydown="escape"
    @focusout="onFocusOut"
  >
    <summary
      :data-menu-id="menuId"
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
        :data-menu-id="menuId"
        class="mw-action-menu-content atlas-menu"
        :class="{ 'is-teleported': props.teleport }"
        :style="props.teleport ? panelStyle : undefined"
        tabindex="-1"
        @click.capture="prepareAction"
        @click="action"
        @keydown="onMenuKeydown"
        @focusout="onFocusOut"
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
