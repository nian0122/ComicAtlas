<script setup lang="ts">
import { computed, nextTick, onBeforeUnmount, onMounted, ref, watch } from 'vue'
import { WindowScroller } from 'vue-virtual-scroller'
import type { MediaItemInfo, MediaPageSize } from '@/entities/media'
import { chapterDisplayTitle } from '@/entities/chapter'
import type {
  ReaderPageMeasures,
  ReaderPointer,
  ReaderPosition,
  ReaderQuality,
  ReaderStripItem,
} from '@/features/reader-navigation'
import { itemIndexForPosition, pageItemIndexAt, positionAtItem } from '@/features/reader-navigation'
import { readerPageHeight, readerPageHeightRatio } from '../model/reader-page-size'
import { useReaderImages } from '../model/use-reader-images'
import ReaderPageSection from './ReaderPageSection.vue'

const props = defineProps<{
  items: ReaderStripItem[]
  position: ReaderPosition | null
  session: number
  gap: boolean
  quality: ReaderQuality
  enabled: boolean
  measures: ReaderPageMeasures
}>()
const emit = defineEmits<{
  position: [position: ReaderPosition]
  nearEnd: []
  toggle: []
  open: []
}>()

const CHAPTER_DIVIDER_HEIGHT = 56
const CHAPTER_TRANSITION_HEIGHT = 200
const root = ref<HTMLElement>()
const scroller = ref<Scroller>()
const width = ref(0)
const ready = ref(false)
const screenHeight = ref(0)
const renderBuffer = computed(() => Math.max(1200, screenHeight.value + 32))
const visiblePages = ref(new Set<string>())
const cache = useReaderImages({ quality: () => props.quality })
const { images, preloadsInFlight, notice } = cache

let frame = 0
let initialization = 0
let direction: 1 | -1 = 1
let directionAnchor: number | undefined
let jumpTargetKey: string | undefined
let pinnedPosition: ReaderPointer | undefined

type Scroller = {
  getScroll: () => { start: number; end: number }
  findItemIndex: (offset: number) => number
  getItemOffset: (index: number) => number
  getItemSize: (index: number) => number
  updateVisibleItems: (itemsChanged: boolean, checkPositionDiff?: boolean) => unknown
}

const pageItemIndexById = computed(() => {
  const map = new Map<string, number>()
  props.items.forEach((item, index) => {
    if (item.kind === 'page') map.set(item.page.id, index)
  })
  return map
})

function pageAt(index: number) {
  const item = props.items[index]
  return item?.kind === 'page' ? item : undefined
}

function readerPositionFor(pointer: ReaderPointer): ReaderPosition | null {
  const index = itemIndexForPosition(props.items, pointer)
  return index >= 0 ? positionAtItem(props.items, index) : null
}

function startImage(index: number, background = false) {
  const item = pageAt(index)
  return item ? cache.start(item.page, background) : false
}

function settleImage(index: number, source: string | undefined, loaded: boolean) {
  const item = pageAt(index)
  if (!item) return
  cache.settle(item.page.id, source, loaded)
  scheduleUpdate()
}

function updateImages(visible: number[], candidates: number[], retained: (pageId: string) => boolean) {
  const keys = new Set(visible.map((index) => props.items[index]?.key).filter((key): key is string => !!key))
  if (keys.size !== visiblePages.value.size || [...keys].some((key) => !visiblePages.value.has(key))) {
    visiblePages.value = keys
  }
  cache.prune(retained)
  const target = jumpTargetKey
  jumpTargetKey = undefined
  if (target) {
    const index = props.items.findIndex((item) => item.key === target)
    if (index >= 0 && visible.includes(index) && startImage(index)) {
      scheduleUpdate()
      return
    }
  }
  for (const index of visible) startImage(index)
  for (const index of candidates) {
    if (preloadsInFlight.size >= 4) break
    startImage(index, true)
  }
}

function updateViewport() {
  if (!props.enabled || !ready.value || !props.items.length) return
  const list = scroller.value
  if (!list) return
  const { start, end } = list.getScroll()
  const last = props.items.length - 1
  const bottom = (index: number) => list.getItemOffset(index) + list.getItemSize(index)
  if (directionAnchor === undefined || (start - directionAnchor) * direction >= 0) directionAnchor = start
  else if (Math.abs(start - directionAnchor) >= 32) {
    direction = start > directionAnchor ? 1 : -1
    directionAnchor = start
  }
  const firstVisible = Math.max(0, list.findItemIndex(start))
  const visible: number[] = []
  let cursor = firstVisible
  while (cursor <= last && list.getItemOffset(cursor) < end && bottom(cursor) > start) {
    if (props.items[cursor]?.kind === 'page') visible.push(cursor)
    cursor += 1
  }
  const candidates: number[] = []
  function collect(step: 1 | -1, limit: number, distance: number) {
    const total = candidates.length + limit
    let index = step === 1 ? (visible.at(-1) ?? last) + 1 : firstVisible - 1
    while (index >= 0 && index <= last && candidates.length < total) {
      const fromScreen = step === 1 ? list!.getItemOffset(index) - end : start - bottom(index)
      if (fromScreen > distance) break
      const item = props.items[index]
      if (item?.kind === 'page' && item.page.mediaType === 'image') candidates.push(index)
      index += step
    }
  }
  collect(direction, 4, screenHeight.value * 1.5)
  collect(direction === 1 ? -1 : 1, 2, screenHeight.value / 2)
  const retained = (pageId: string) => {
    const index = pageItemIndexById.value.get(pageId)
    if (index === undefined) return false
    return bottom(index) > start - renderBuffer.value && list.getItemOffset(index) < end + renderBuffer.value
  }
  updateImages(visible, candidates, retained)
  if (pinnedPosition) {
    const target = readerPositionFor(pinnedPosition)
    if (target) emit('position', target)
  } else {
    const targetIndex = pageItemIndexAt(props.items, list.findItemIndex(start + (end - start) * 0.4))
    const target = targetIndex >= 0 ? positionAtItem(props.items, targetIndex) : null
    if (target) emit('position', target)
  }
  if (bottom(last) <= end + screenHeight.value) emit('nearEnd')
}

function scheduleUpdate() {
  if (frame) return
  frame = requestAnimationFrame(() => {
    frame = 0
    updateViewport()
  })
}

function itemSize(item: ReaderStripItem) {
  if (item.kind === 'chapter') {
    return item.previousOrder === null ? CHAPTER_DIVIDER_HEIGHT : CHAPTER_TRANSITION_HEIGHT
  }
  return readerPageHeight(item.page, width.value, props.gap, item.chapterPage === 1, props.measures.get(item.page))
}

/** 视频页按列宽铺排后可能高于视口，播放键要跟随视口而不是固定在这页中央。 */
function tallPage(page: MediaItemInfo) {
  return page.mediaType === 'video' && Math.round(width.value * readerPageHeightRatio(page)) > screenHeight.value
}

/**
 * 图片实际尺寸到达后修正页高，并让虚拟列表重算后续页偏移。
 * 视口上方的页变高时同步补偿滚动，避免正在读的页被推走。
 */
let measureAnchor: { index: number; offset: number } | undefined

function measuredImage(page: MediaItemInfo, size: MediaPageSize) {
  const list = scroller.value
  let anchor: { index: number; offset: number } | undefined
  if (list && !measureAnchor) {
    const pinned = pinnedPosition ? itemIndexForPosition(props.items, pinnedPosition) : -1
    const index = pinned >= 0 ? pinned : Math.max(0, list.findItemIndex(list.getScroll().start + 1))
    anchor = { index, offset: list.getItemOffset(index) }
  }
  if (!props.measures.measure(page, size)) return
  if (anchor) measureAnchor = anchor
  void nextTick(flushMeasures)
}

function flushMeasures() {
  const list = scroller.value
  const anchor = measureAnchor
  measureAnchor = undefined
  if (!list || !root.value) return
  list.updateVisibleItems(true)
  if (anchor && anchor.index < props.items.length) {
    const shift = list.getItemOffset(anchor.index) - anchor.offset
    if (shift) window.scrollBy(0, shift)
  }
  scheduleUpdate()
}

function releasePin() {
  pinnedPosition = undefined
}

const scrollKeys = new Set(['ArrowDown', 'ArrowUp', 'PageDown', 'PageUp'])
function releasePinOnKey(event: KeyboardEvent) {
  if (scrollKeys.has(event.key)) releasePin()
}

async function jump(position: ReaderPointer, insetTop = 0) {
  await nextTick()
  if (!scroller.value || !root.value || !props.items.length) return
  const target = itemIndexForPosition(props.items, position)
  if (target < 0) return
  jumpTargetKey = props.items[target]!.key
  // 使用列表在文档中的绝对位置，避免窗口滚动定位把已有滚动量重复加到目标偏移上。
  // 顶栏补偿在同一次定位中完成，目标页落在栏下。
  const top = window.scrollY + root.value.getBoundingClientRect().top
  window.scrollTo({ top: top + scroller.value.getItemOffset(target) - insetTop, behavior: 'instant' })
  directionAnchor = undefined
  scheduleUpdate()
}

function seek(position: ReaderPointer, insetTop = 0) {
  pinnedPosition = position
  void jump(position, insetTop)
}

function upgradeCurrent() {
  if (!props.position) return
  const item = pageAt(itemIndexForPosition(props.items, props.position))
  if (item) cache.upgrade(item.page)
}

let pressX = 0
let pressY = 0
function press(event: PointerEvent) {
  pressX = event.clientX
  pressY = event.clientY
}
function tap(event: MouseEvent) {
  if (event.detail > 1) return
  if ((event.target as HTMLElement).closest('button,a,input,video')) return
  if (Math.hypot(event.clientX - pressX, event.clientY - pressY) > 10) return
  if (event.clientX > window.innerWidth * 0.2 && event.clientX < window.innerWidth * 0.8) emit('toggle')
}

async function initialize() {
  const sequence = ++initialization
  ready.value = false
  await nextTick()
  if (width.value > 0) {
    const target = props.position ?? positionAtItem(props.items, 0)
    if (target) await jump(target)
  }
  if (sequence !== initialization) return
  ready.value = true
  scheduleUpdate()
}

function measure() {
  const next = root.value?.clientWidth ?? 0
  if (next > 0) width.value = next
  screenHeight.value = window.innerHeight
  scheduleUpdate()
}

watch(
  [() => props.session, () => props.quality],
  () => {
    cache.clear()
    cache.highQualityPages.clear()
    visiblePages.value = new Set()
    direction = 1
    directionAnchor = undefined
    jumpTargetKey = undefined
    pinnedPosition = undefined
    measureAnchor = undefined
    void initialize()
  },
  { immediate: true },
)

watch(
  () => props.items,
  async () => {
    await nextTick()
    scroller.value?.updateVisibleItems(true)
    scheduleUpdate()
  },
)

watch(
  () => props.enabled,
  () => scheduleUpdate(),
)

watch(width, async (next, previous) => {
  await nextTick()
  scroller.value?.updateVisibleItems(true)
  if (previous === 0 && next > 0) void initialize()
  else scheduleUpdate()
})

watch(
  () => props.gap,
  async () => {
    await nextTick()
    scroller.value?.updateVisibleItems(true)
    scheduleUpdate()
  },
)

let observer: ResizeObserver | undefined
onMounted(() => {
  measure()
  window.addEventListener('scroll', scheduleUpdate, { passive: true })
  window.addEventListener('resize', measure)
  window.addEventListener('wheel', releasePin, { passive: true })
  window.addEventListener('touchstart', releasePin, { passive: true })
  window.addEventListener('pointerdown', releasePin, { passive: true })
  window.addEventListener('keydown', releasePinOnKey)
  if (typeof ResizeObserver !== 'undefined' && root.value) {
    observer = new ResizeObserver(measure)
    observer.observe(root.value)
  }
})

onBeforeUnmount(() => {
  initialization++
  measureAnchor = undefined
  cancelAnimationFrame(frame)
  window.removeEventListener('scroll', scheduleUpdate)
  window.removeEventListener('resize', measure)
  window.removeEventListener('wheel', releasePin)
  window.removeEventListener('touchstart', releasePin)
  window.removeEventListener('pointerdown', releasePin)
  window.removeEventListener('keydown', releasePinOnKey)
  observer?.disconnect()
  cache.dispose()
})

defineExpose({ jump, seek, upgradeCurrent })
</script>
<template>
  <div ref="root" class="reader-strip" @pointerdown="press" @click="tap">
    <WindowScroller
      v-if="width > 0"
      ref="scroller"
      class="reader-strip-scroller"
      :items="items"
      key-field="key"
      :item-size="itemSize"
      :min-item-size="120"
      :buffer="renderBuffer"
      emit-update
      @update="scheduleUpdate"
    >
      <template #default="{ item, index, active }">
        <div
          v-if="item.kind === 'chapter' && active"
          :key="item.key"
          class="reader-chapter-boundary"
          :class="{ 'is-transition': item.previousOrder !== null }"
          :data-chapter-id="item.chapterId"
        >
          <div v-if="item.previousOrder === null" class="reader-chapter-divider" role="heading" aria-level="2">
            <span class="reader-chapter-order">第 {{ String(item.order).padStart(3, '0') }} 话</span>
            <span class="reader-chapter-title">{{ chapterDisplayTitle(item.title) }}</span>
          </div>
          <div
            v-else
            class="reader-chapter-transition"
            role="group"
            :aria-label="`阅读过第 ${item.previousOrder} 话，最近阅读第 ${item.order} 话${chapterDisplayTitle(item.title) ? ` ${chapterDisplayTitle(item.title)}` : ''}`"
          >
            <div class="reader-chapter-transition-item">
              <span class="reader-chapter-transition-label">阅读过:</span>
              <span class="reader-chapter-transition-value">第 {{ item.previousOrder }} 话</span>
            </div>
            <div class="reader-chapter-transition-item">
              <span class="reader-chapter-transition-label">最近阅读:</span>
              <span class="reader-chapter-transition-value">
                第 {{ item.order }} 话<template v-if="chapterDisplayTitle(item.title)">
                  · {{ chapterDisplayTitle(item.title) }}</template
                >
              </span>
            </div>
          </div>
        </div>
        <ReaderPageSection
          v-else-if="item.kind === 'page' && active"
          :key="item.key"
          :page="item.page"
          :page-number="item.chapterPage"
          :src="images.get(item.page.id)?.source"
          :overlay-src="cache.overlaySource(item.page)"
          :visible="visiblePages.has(item.key)"
          :active="item.key === position?.key"
          :gap="gap && item.chapterPage > 1"
          :measured="measures.get(item.page)"
          :preloaded="cache.isLoaded(item.page.id)"
          :tall="tallPage(item.page)"
          @upgrade="cache.upgrade(item.page, $event)"
          @image-settled="settleImage(index, images.get(item.page.id)?.source, $event)"
          @measured="measuredImage(item.page, $event)"
          @high-quality-loaded="cache.confirmHighQuality(item.page)"
          @high-quality-failed="cache.dropHighQuality(item.page)"
          @toggle="emit('toggle')"
          @open="emit('open')"
        />
      </template>
    </WindowScroller>
    <p v-if="notice" class="reader-strip-notice" role="status">{{ notice }}</p>
  </div>
</template>
<style scoped>
.reader-strip {
  max-width: 880px;
  margin: 0 auto;
  padding: env(safe-area-inset-top) env(safe-area-inset-right) env(safe-area-inset-bottom) env(safe-area-inset-left);
}
.reader-strip-scroller {
  width: 100%;
}
.reader-chapter-boundary {
  width: 100%;
}
.reader-chapter-divider {
  display: flex;
  align-items: baseline;
  gap: 12px;
  height: 56px;
  padding: 0 20px;
  border-top: 1px solid #ffffff14;
  color: #f2f0ec;
  user-select: none;
  -webkit-user-select: none;
}
.reader-chapter-transition {
  display: flex;
  flex-direction: column;
  align-items: center;
  justify-content: center;
  gap: 28px;
  height: 200px;
  padding: 0 20px;
  color: var(--reader-bone);
  text-align: center;
  user-select: none;
  -webkit-user-select: none;
}
.reader-chapter-transition-item {
  display: flex;
  flex-direction: column;
  align-items: center;
  gap: 6px;
}
.reader-chapter-transition-label {
  color: var(--reader-muted);
  font-size: 11px;
  letter-spacing: 0.1em;
}
.reader-chapter-transition-value {
  color: var(--reader-bone);
  font-family: var(--reader-display-font);
  font-size: 14px;
  line-height: 1.6;
  letter-spacing: 0.06em;
}
.reader-chapter-order {
  flex: none;
  color: var(--reader-muted);
  font-size: 11px;
  font-variant-numeric: tabular-nums;
  letter-spacing: 0.06em;
}
.reader-chapter-title {
  overflow: hidden;
  font-family: var(--reader-display-font);
  font-size: 13px;
  letter-spacing: 0.06em;
  white-space: nowrap;
  text-overflow: ellipsis;
}
.reader-strip-notice {
  position: fixed;
  left: 50%;
  bottom: calc(88px + env(safe-area-inset-bottom));
  z-index: 30;
  max-width: calc(100% - 32px);
  margin: 0;
  padding: var(--atlas-space-2) var(--atlas-space-4);
  color: #f2f0ec;
  background: #0e0e0d;
  border: 1px solid #ffffff14;
  border-radius: 0;
  font-size: 12px;
  letter-spacing: 0.06em;
  text-align: center;
  transform: translateX(-50%);
  pointer-events: none;
}
</style>
