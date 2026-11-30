<script setup lang="ts">
import { computed, onBeforeUnmount, onMounted, ref } from 'vue'
import { canUseDouble, pageFromRatio, rulerRatio, rulerTickCount } from '../model/reader-layout'

const props = defineProps<{
  page: number
  total: number
  disabled?: boolean
  pageLabel?: string
  pageLabelFor?: (page: number) => string
  direction?: 'ltr' | 'rtl'
  stepNext?: number
  stepPrevious?: number
  /** 轨道位置总数；缺省按总页数。双页按跨页数。 */
  positionTotal?: number
  /** 当前轨道位置（1 起）；缺省按当前页。 */
  position?: number
  /** 轨道位置对应的页码；缺省为自身。双页取跨页领先页。 */
  pageForPosition?: (position: number) => number
}>()
const emit = defineEmits<{ seek: [page: number]; preview: [page: number | null] }>()
const root = ref<HTMLElement>()
const width = ref(0)
const compact = ref(false)
const dragging = ref(false)
const previewPosition = ref(props.position ?? props.page)
let pressPointer: number | undefined
let observer: ResizeObserver | undefined

const positions = computed(() => Math.max(1, props.positionTotal ?? props.total))
const ticks = computed(() =>
  Array.from(
    { length: Math.min(rulerTickCount(props.total, width.value, compact.value), positions.value) },
    (_, index) => index,
  ),
)
const activePosition = computed(() => (dragging.value ? previewPosition.value : (props.position ?? props.page)))
const activePage = computed(() => props.pageForPosition?.(activePosition.value) ?? activePosition.value)
const ratio = computed(() => rulerRatio(activePosition.value, positions.value))

function positionAt(clientX: number) {
  const rect = root.value?.getBoundingClientRect()
  if (!rect || rect.width <= 0) return props.position ?? props.page
  return pageFromRatio((clientX - rect.left) / rect.width, positions.value)
}
function previewAt(position: number) {
  emit('preview', props.pageForPosition?.(position) ?? position)
}
function down(event: PointerEvent) {
  if (props.disabled || !event.isPrimary || event.button !== 0) return
  event.preventDefault()
  dragging.value = true
  pressPointer = event.pointerId
  previewPosition.value = positionAt(event.clientX)
  previewAt(previewPosition.value)
  root.value?.setPointerCapture(event.pointerId)
}
function move(event: PointerEvent) {
  if (dragging.value && event.pointerId === pressPointer) {
    previewPosition.value = positionAt(event.clientX)
    previewAt(previewPosition.value)
  }
}
function up(event: PointerEvent) {
  if (!dragging.value || event.pointerId !== pressPointer) return
  dragging.value = false
  pressPointer = undefined
  const position = positionAt(event.clientX)
  emit('preview', null)
  emit('seek', props.pageForPosition?.(position) ?? position)
}
/** 指针捕获被系统收回时收起气泡，不提交未松手的预览。 */
function release(event: PointerEvent) {
  if (event.pointerId !== pressPointer) return
  dragging.value = false
  pressPointer = undefined
  emit('preview', null)
}
function keydown(event: KeyboardEvent) {
  if (props.disabled) return
  // Shift+←/→ 是切章，Ctrl/Meta/Alt 组合也留给页面级快捷键。
  if (event.shiftKey || event.ctrlKey || event.metaKey || event.altKey) return
  const handled = ['ArrowLeft', 'ArrowRight', 'ArrowUp', 'ArrowDown', 'PageUp', 'PageDown', 'Home', 'End'].includes(
    event.key,
  )
  // 页尺自己消费这些键，避免窗口级翻页再次处理同一次按键。
  if (handled || event.key === ' ') event.stopPropagation()
  if (event.key === ' ') {
    event.preventDefault()
    return
  }
  const stepNext = props.stepNext ?? 1
  const stepPrevious = props.stepPrevious ?? 1
  const left = props.direction === 'rtl' ? stepNext : -stepPrevious
  const right = props.direction === 'rtl' ? -stepPrevious : stepNext
  const delta =
    event.key === 'ArrowLeft' || event.key === 'ArrowDown'
      ? left
      : event.key === 'ArrowRight' || event.key === 'ArrowUp'
        ? right
        : event.key === 'PageUp'
          ? -10
          : event.key === 'PageDown'
            ? 10
            : 0
  const target =
    event.key === 'Home'
      ? 1
      : event.key === 'End'
        ? props.total
        : Math.min(props.total, Math.max(1, props.page + delta))
  if (!delta && !['Home', 'End'].includes(event.key)) return
  event.preventDefault()
  emit('seek', target)
}
function measureViewport() {
  compact.value = typeof window !== 'undefined' && !canUseDouble(window.innerWidth)
}
onMounted(() => {
  if (typeof ResizeObserver !== 'undefined' && root.value) {
    observer = new ResizeObserver(() => (width.value = root.value?.clientWidth ?? 0))
    observer.observe(root.value)
  }
  width.value = root.value?.clientWidth ?? 0
  measureViewport()
  window.addEventListener('resize', measureViewport)
})
onBeforeUnmount(() => {
  observer?.disconnect()
  window.removeEventListener('resize', measureViewport)
})
</script>
<template>
  <div
    ref="root"
    class="reader-ruler"
    :class="{ 'is-dragging': dragging, 'is-disabled': disabled }"
    role="slider"
    tabindex="0"
    aria-label="阅读进度"
    :aria-valuemin="1"
    :aria-valuemax="Math.max(1, total)"
    :aria-valuenow="activePage"
    :aria-valuetext="`${pageLabelFor?.(activePage) ?? pageLabel ?? activePage} / ${total} 页`"
    :aria-disabled="disabled || undefined"
    @pointerdown="down"
    @pointermove="move"
    @pointerup="up"
    @pointercancel="release"
    @lostpointercapture="release"
    @keydown="keydown"
  >
    <span class="reader-ruler-track" />
    <span class="reader-ruler-fill" :style="{ width: `${ratio * 100}%` }" />
    <span class="reader-ruler-ticks">
      <i
        v-for="(tick, index) in ticks"
        :key="tick"
        :class="{ 'is-on': ticks.length > 1 ? index / (ticks.length - 1) <= ratio : true }"
      />
    </span>
    <span class="reader-ruler-needle" :style="{ left: `${ratio * 100}%` }" />
    <span v-if="dragging" class="reader-ruler-bubble" :style="{ left: `${ratio * 100}%` }"
      >{{ pageLabelFor?.(activePage) ?? activePage }} / {{ total }}</span
    >
  </div>
</template>
<style scoped>
.reader-ruler {
  position: relative;
  flex: 1;
  min-width: 120px;
  height: 44px;
  cursor: pointer;
  touch-action: none;
}
.reader-ruler:focus-visible {
  outline: 2px solid var(--reader-bone);
  outline-offset: 3px;
}
.reader-ruler.is-disabled {
  cursor: default;
}
.reader-ruler-track {
  position: absolute;
  top: 21px;
  right: 0;
  left: 0;
  height: 2px;
  background: color-mix(in srgb, var(--reader-bone) 12%, transparent);
}
.reader-ruler-fill {
  position: absolute;
  top: 21px;
  left: 0;
  height: 2px;
  background: var(--reader-bone);
}
.reader-ruler-ticks {
  position: absolute;
  top: 15px;
  right: 0;
  left: 0;
  display: flex;
  justify-content: space-between;
  height: 14px;
}
.reader-ruler-ticks i {
  display: block;
  width: 3px;
  height: 14px;
  flex: none;
  background: color-mix(in srgb, var(--reader-bone) 20%, transparent);
}
.reader-ruler-ticks i.is-on {
  background: var(--reader-bone);
}
.reader-ruler-needle {
  position: absolute;
  top: 11px;
  width: 1px;
  height: 22px;
  background: var(--reader-bone);
  transform: translateX(-0.5px);
}
.reader-ruler-bubble {
  position: absolute;
  bottom: 38px;
  padding: 5px 9px;
  color: var(--reader-bone);
  background: var(--reader-panel);
  border: 1px solid color-mix(in srgb, var(--reader-bone) 12%, transparent);
  font-size: 12px;
  font-variant-numeric: tabular-nums;
  letter-spacing: 0.04em;
  white-space: nowrap;
  transform: translateX(-50%);
  pointer-events: none;
}
.reader-ruler-bubble::after {
  content: '';
  position: absolute;
  top: 100%;
  left: 50%;
  width: 1px;
  height: 9px;
  background: color-mix(in srgb, var(--reader-bone) 12%, transparent);
}
</style>
