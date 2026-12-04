<script setup lang="ts">
import { ref, computed, watch, nextTick, onMounted, onBeforeUnmount } from 'vue'
import { WindowScroller } from 'vue-virtual-scroller'
import type { MediaItemInfo, MediaPageSize } from '@/entities/media'
import type { ReaderPageMeasures, ReaderQuality } from '@/features/reader-navigation'
import { readerPageHeight, readerPageHeightRatio } from '../model/reader-page-size'
import { useReaderImages } from '../model/use-reader-images'
import ReaderPageSection from './ReaderPageSection.vue'

const props = defineProps<{
  pages: MediaItemInfo[]
  current: number
  gap: boolean
  quality: ReaderQuality
  enabled: boolean
  preparingNext: boolean
  preparedImage?: { source: string; url: string }
  measures: ReaderPageMeasures
}>()
const emit = defineEmits<{
  position: [page: number]
  toggle: []
  open: []
  prepareNext: []
  chapterEnd: [value: boolean]
}>()

const root = ref<HTMLElement>()
const scroller = ref<Scroller>()
const width = ref(0)
const ready = ref(false)
const screenHeight = ref(0)
const renderBuffer = computed(() => Math.max(1200, screenHeight.value + 32))
const visiblePages = ref(new Set<number>())
const cache = useReaderImages({
  pages: () => props.pages,
  quality: () => props.quality,
  preparedImage: () => props.preparedImage,
})
const { images, preloadsInFlight, notice } = cache

let frame = 0
let initialization = 0
let direction: 1 | -1 = 1
let directionAnchor: number | undefined
let jumpTarget: number | undefined
let pinnedPage: number | undefined
let atChapterEnd = false
let lastEmittedChapterEnd = false

type Scroller = {
  getScroll: () => { start: number; end: number }
  findItemIndex: (offset: number) => number
  getItemOffset: (index: number) => number
  getItemSize: (index: number) => number
  updateVisibleItems: (itemsChanged: boolean, checkPositionDiff?: boolean) => unknown
}

function startImage(index: number, background = false) {
  return cache.start(index, background)
}

function settleImage(index: number, source: string | undefined, loaded: boolean) {
  cache.settle(index, source, loaded)
  scheduleUpdate()
}

function updateImages(visible: number[], candidates: number[], retained: (index: number) => boolean, nearEnd: boolean) {
  if (visible.length !== visiblePages.value.size || visible.some((index) => !visiblePages.value.has(index))) {
    visiblePages.value = new Set(visible)
  }
  cache.prune(retained)
  const target = jumpTarget
  jumpTarget = undefined
  if (target !== undefined && visible.includes(target) && startImage(target)) {
    scheduleUpdate()
    return
  }
  for (const index of visible) startImage(index)
  for (const index of candidates) {
    if (preloadsInFlight.size >= (props.preparingNext ? 1 : 4)) break
    startImage(index, true)
  }
  if (
    nearEnd &&
    visible.length &&
    preloadsInFlight.size < 4 &&
    visible.every((index) => props.pages[index]?.mediaType === 'video' || images.get(index)?.state === 'loaded')
  )
    emit('prepareNext')
}

function updateViewport() {
  if (!props.enabled || !ready.value || !props.pages.length) return
  const list = scroller.value
  if (!list) return
  const { start, end } = list.getScroll()
  const last = props.pages.length - 1
  const bottom = (index: number) => list.getItemOffset(index) + list.getItemSize(index)
  if (directionAnchor === undefined || (start - directionAnchor) * direction >= 0) directionAnchor = start
  else if (Math.abs(start - directionAnchor) >= 32) {
    direction = start > directionAnchor ? 1 : -1
    directionAnchor = start
  }
  const firstVisible = Math.max(0, list.findItemIndex(start))
  const visible: number[] = []
  let index = firstVisible
  while (index <= last && list.getItemOffset(index) < end && bottom(index) > start) visible.push(index++)
  const chapterEnded = visible.includes(last)
  atChapterEnd = chapterEnded
  if (chapterEnded !== lastEmittedChapterEnd) {
    lastEmittedChapterEnd = chapterEnded
    emit('chapterEnd', chapterEnded)
  }
  const candidates: number[] = []
  function collect(step: 1 | -1, limit: number, distance: number) {
    const total = candidates.length + limit
    let index = step === 1 ? (visible.at(-1) ?? last) + 1 : firstVisible - 1
    while (index >= 0 && index <= last && candidates.length < total) {
      const fromScreen = step === 1 ? list!.getItemOffset(index) - end : start - bottom(index)
      if (fromScreen > distance) break
      if (props.pages[index]?.mediaType === 'image') candidates.push(index)
      index += step
    }
  }
  collect(direction, 4, screenHeight.value * 1.5)
  collect(direction === 1 ? -1 : 1, 2, screenHeight.value / 2)
  const retain = (index: number) =>
    bottom(index) > start - renderBuffer.value && list.getItemOffset(index) < end + renderBuffer.value
  updateImages(visible, candidates, retain, bottom(last) <= end + screenHeight.value)
  syncPosition()
}

function scheduleUpdate() {
  if (frame) return
  frame = requestAnimationFrame(() => {
    frame = 0
    updateViewport()
  })
}

function itemSize(page: MediaItemInfo, index: number) {
  return readerPageHeight(page, width.value, props.gap, index === 0, props.measures.get(page))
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
    // 页尺定位后以目标页为锚点：顶栏下露出一截的上一页变高时，不能把目标页推走。
    const index =
      pinnedPage !== undefined
        ? clampedPage(pinnedPage) - 1
        : Math.max(0, list.findItemIndex(list.getScroll().start + 1))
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
  if (anchor && anchor.index < props.pages.length) {
    const shift = list.getItemOffset(anchor.index) - anchor.offset
    if (shift) window.scrollBy(0, shift)
  }
  scheduleUpdate()
}

function syncPosition() {
  if (!ready.value) return
  if (pinnedPage !== undefined) {
    emit('position', pinnedPage)
    return
  }
  const list = scroller.value
  const state = list?.getScroll()
  if (!list || !state) return
  const last = props.pages.length - 1
  const index = Math.max(0, Math.min(list.findItemIndex(state.start + (state.end - state.start) * 0.4), last))
  // 末页只要进入可见区就插章末条，但不能因此把当前页改写成末页：视频页的 active 控制层依赖当前页。
  const lastBottom = list.getItemOffset(last) + list.getItemSize(last)
  emit('position', (atChapterEnd && lastBottom <= state.end + 1 ? last : index) + 1)
}

function releasePin() {
  pinnedPage = undefined
}

const scrollKeys = new Set(['ArrowDown', 'ArrowUp', 'PageDown', 'PageUp'])
function releasePinOnKey(event: KeyboardEvent) {
  if (scrollKeys.has(event.key)) releasePin()
}

async function jump(page: number, insetTop = 0) {
  await nextTick()
  if (!scroller.value || !root.value || !props.pages.length) return
  jumpTarget = clampedPage(page) - 1
  // 使用列表在文档中的绝对位置，避免窗口滚动定位把已有滚动量重复加到目标偏移上。
  // 顶栏补偿在同一次定位中完成，目标页落在栏下。
  const top = window.scrollY + root.value.getBoundingClientRect().top
  window.scrollTo({ top: top + scroller.value.getItemOffset(jumpTarget) - insetTop, behavior: 'instant' })
  directionAnchor = undefined
  scheduleUpdate()
}

function seek(page: number, insetTop = 0) {
  pinnedPage = clampedPage(page)
  void jump(page, insetTop)
}

function clampedPage(page: number) {
  return Math.max(1, Math.min(props.pages.length, page))
}

function upgradeCurrent() {
  const page = props.pages[props.current - 1]
  if (page) cache.upgrade(page)
}

async function initialize() {
  const sequence = ++initialization
  ready.value = false
  await nextTick()
  if (width.value > 0) await jump(props.current)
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

watch(
  [() => props.pages, () => props.quality],
  () => {
    cache.clear()
    cache.highQualityPages.clear()
    visiblePages.value = new Set()
    direction = 1
    directionAnchor = undefined
    jumpTarget = undefined
    pinnedPage = undefined
    measureAnchor = undefined
    atChapterEnd = false
    lastEmittedChapterEnd = false
    emit('chapterEnd', false)
    void initialize()
  },
  { immediate: true },
)
watch([() => props.enabled, () => props.current, () => props.preparingNext], scheduleUpdate)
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
      :items="pages"
      key-field="id"
      :item-size="itemSize"
      :min-item-size="120"
      :buffer="renderBuffer"
      emit-update
      @update="scheduleUpdate"
    >
      <template #default="{ item, index, active }">
        <ReaderPageSection
          v-if="active"
          :key="item.id"
          :page="item"
          :page-number="index + 1"
          :src="images.get(index)?.source"
          :overlay-src="cache.overlaySource(item)"
          :visible="visiblePages.has(index)"
          :active="index + 1 === current"
          :gap="gap && index > 0"
          :measured="measures.get(item)"
          :preloaded="cache.isLoaded(index)"
          :tall="tallPage(item)"
          @upgrade="cache.upgrade(item, $event)"
          @image-settled="settleImage(index, images.get(index)?.source, $event)"
          @measured="measuredImage(item, $event)"
          @high-quality-loaded="cache.confirmHighQuality(item)"
          @high-quality-failed="cache.dropHighQuality(item)"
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
