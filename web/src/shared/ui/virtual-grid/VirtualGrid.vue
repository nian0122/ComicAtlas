<script setup lang="ts" generic="T">
import { computed, onBeforeUnmount, onMounted, ref } from 'vue'
import { WindowScroller } from 'vue-virtual-scroller'
import { useVirtualFocus } from '@/shared/lib/virtual-focus'
import { computeVirtualGridLayout } from './model/layout'

const props = withDefaults(
  defineProps<{
    items: T[]
    itemKey: string
    columns?: number
    compactColumns?: number
    aspectRatio?: number
    columnGap?: number
    rowGap?: number
    compactColumnGap?: number
    compactRowGap?: number
    extraRowHeight?: number
    compactExtraRowHeight?: number
    /** ≤359px 的列数；用于保住 320 下的页码与来源。 */
    narrowColumns?: number
    narrowExtraRowHeight?: number
    breakpoint?: number
    narrowBreakpoint?: number
    buffer?: number
  }>(),
  {
    columns: 4,
    compactColumns: 3,
    aspectRatio: 1.5,
    columnGap: 20,
    rowGap: 38,
    compactColumnGap: 10,
    compactRowGap: 26,
    extraRowHeight: 0,
    compactExtraRowHeight: undefined,
    narrowColumns: undefined,
    narrowExtraRowHeight: undefined,
    breakpoint: 900,
    narrowBreakpoint: 360,
    buffer: 400,
  },
)
defineSlots<{ default(props: { item: T; index: number; active: boolean }): unknown }>()

const root = ref<HTMLElement>()
const scroller = ref<{ updateVisibleItems: (itemsChanged: boolean, checkPositionDiff?: boolean) => void }>()
const width = ref(0)
const compact = ref(false)
const narrow = ref(false)
let scrollFrame = 0
let observer: ResizeObserver | undefined
let media: MediaQueryList | undefined
let narrowMedia: MediaQueryList | undefined

const layout = computed(() =>
  computeVirtualGridLayout({
    width: width.value,
    compact: compact.value,
    columns: props.columns,
    compactColumns: narrow.value && props.narrowColumns ? props.narrowColumns : props.compactColumns,
    aspectRatio: props.aspectRatio,
    columnGap: props.columnGap,
    rowGap: props.rowGap,
    compactColumnGap: props.compactColumnGap,
    compactRowGap: props.compactRowGap,
    extraRowHeight: props.extraRowHeight,
    compactExtraRowHeight:
      narrow.value && props.narrowExtraRowHeight != null ? props.narrowExtraRowHeight : props.compactExtraRowHeight,
  }),
)

function measure() {
  const next = root.value?.clientWidth ?? 0
  if (next > 0) width.value = next
}
function syncCompact(event?: MediaQueryListEvent) {
  compact.value = event?.matches ?? media?.matches ?? false
}
function syncNarrow(event?: MediaQueryListEvent) {
  narrow.value = event?.matches ?? narrowMedia?.matches ?? false
}
function keyOf(item: T) {
  return item && typeof item === 'object' ? String((item as Record<string, unknown>)[props.itemKey]) : String(item)
}
/* 列数/行高变化（包括 320 降列）后必须重建窗口，旧列才不会留在视口外撑出横向溢出。 */
const gridKey = computed(() =>
  layout.value
    ? `${layout.value.columns}-${Math.round(layout.value.rowHeight)}-${Math.round(layout.value.stride)}`
    : 'empty',
)
/* 焦点恢复与页块、目录树共用同一规则：回收后仍属于同一 item 才交还焦点。 */
const { onFocusIn, onFocusOut } = useVirtualFocus({
  keyOf: (element) => element.closest<HTMLElement>('[data-virtual-key]')?.dataset.virtualKey ?? '',
  within: () => root.value,
})
function onScroll() {
  if (scrollFrame) return
  scrollFrame = requestAnimationFrame(() => {
    scrollFrame = 0
    /*
     * WindowScroller 默认要等滚动起点跨过一整行才重算窗口。
     * 封面网格的行高较大，部分滚动会让视口底部落在已渲染窗口之外；
     * 这里在每帧滚动后强制重算，避免出现空白行。
     */
    scroller.value?.updateVisibleItems(false, false)
  })
}

onMounted(() => {
  measure()
  media = window.matchMedia(`(max-width: ${Math.max(0, props.breakpoint - 1)}px)`)
  narrowMedia = window.matchMedia(`(max-width: ${Math.max(0, props.narrowBreakpoint - 1)}px)`)
  syncCompact()
  syncNarrow()
  media.addEventListener('change', syncCompact)
  narrowMedia.addEventListener('change', syncNarrow)
  window.addEventListener('scroll', onScroll, { passive: true })
  if (typeof ResizeObserver === 'undefined' || !root.value) return
  observer = new ResizeObserver((entries) => {
    const next = entries[0]?.contentRect.width ?? 0
    if (next > 0 && Math.abs(next - width.value) > 0.5) width.value = next
  })
  observer.observe(root.value)
})
onBeforeUnmount(() => {
  observer?.disconnect()
  media?.removeEventListener('change', syncCompact)
  narrowMedia?.removeEventListener('change', syncNarrow)
  window.removeEventListener('scroll', onScroll)
  cancelAnimationFrame(scrollFrame)
})
</script>

<template>
  <div
    ref="root"
    class="virtual-grid"
    :data-columns="layout?.columns ?? 0"
    :data-total="items.length"
    @focusin="onFocusIn"
    @focusout="onFocusOut"
  >
    <WindowScroller
      v-if="layout"
      :key="gridKey"
      ref="scroller"
      class="virtual-grid-scroller"
      :items="items"
      :key-field="itemKey"
      :grid-items="layout.columns"
      :item-size="layout.rowHeight"
      :item-secondary-size="layout.stride"
      :buffer="buffer"
      item-class="virtual-grid-item"
    >
      <template #default="{ item, index, active }">
        <div
          class="virtual-grid-cell"
          :data-virtual-key="keyOf(item)"
          :style="{ paddingRight: `${layout.columnGap}px`, paddingBottom: `${layout.rowGap}px` }"
        >
          <slot :item="item as T" :index="index" :active="active" />
        </div>
      </template>
    </WindowScroller>
  </div>
</template>

<style scoped>
.virtual-grid {
  position: relative;
  width: 100%;
}

/*
 * WindowScroller 走窗口滚动，但组件根节点没有 page-mode 类；
 * 库里的 overflow-y:auto 会把它误当成内部滚动容器，导致横向溢出和焦点轮廓被裁剪。
 */
.virtual-grid :deep(.vue-recycle-scroller),
.virtual-grid :deep(.vue-recycle-scroller__item-wrapper) {
  overflow: visible;
}

.virtual-grid-cell {
  width: 100%;
  height: 100%;
}
</style>
