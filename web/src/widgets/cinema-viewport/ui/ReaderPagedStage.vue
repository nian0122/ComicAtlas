<script setup lang="ts">
import { computed, nextTick, onBeforeUnmount, ref, watch } from 'vue'
import type { MediaItemInfo, MediaPageSize } from '@/entities/media'
import { resolveMediaPageSize } from '@/entities/media'
import type { ReaderDirection, ReaderFit, ReaderPageMeasures, ReaderQuality } from '@/features/reader-navigation'
import {
  buildSpreads,
  effectiveReaderMode,
  leadingPageAt,
  spreadIndexForPage,
  swipeOffset,
  swipeTurn,
} from '@/features/reader-navigation'
import { readerPageAspectRatio } from '../model/reader-page-size'
import { useReaderImages } from '../model/use-reader-images'
import ReaderPageSection from './ReaderPageSection.vue'

const props = defineProps<{
  pages: MediaItemInfo[]
  current: number
  mode: 'single' | 'double'
  direction: ReaderDirection
  fit: ReaderFit
  quality: ReaderQuality
  width: number
  enabled: boolean
  preparedImage?: { source: string; url: string }
  measures: ReaderPageMeasures
  /** 首次进入沉浸态时，侧边点按只唤出工具栏，不直接翻页。 */
  firstTapGuard?: boolean
}>()
const emit = defineEmits<{
  position: [page: number]
  toggle: []
  open: []
  prepareNext: []
  chapterEnd: [value: boolean]
}>()

const effectiveMode = computed(() => effectiveReaderMode(props.mode, props.width))
const spreads = computed(() => buildSpreads(props.pages, props.measures.get))
const spreadIndex = computed(() => spreadIndexForPage(spreads.value, props.current))
const active = computed(() => spreads.value[spreadIndex.value] ?? { pages: [0], leading: 1, landscape: false })
const pageIndices = computed(() => {
  const last = props.pages.length - 1
  if (effectiveMode.value === 'single') return [Math.min(Math.max(0, props.current - 1), last)]
  return active.value.pages
})
const visualOrder = computed(() => (props.direction === 'rtl' ? [...pageIndices.value].reverse() : pageIndices.value))
const actionSide = computed(() => (props.direction === 'rtl' ? -1 : 1))
const activeIndices = computed(() => new Set(pageIndices.value))
const renderIndices = computed(() => {
  if (effectiveMode.value === 'single') {
    const next = Math.min(props.pages.length - 1, props.current)
    return [...new Set([props.current - 1, next])].filter((index) => props.pages[index])
  }
  return visualOrder.value
})
const nextSpread = computed(() => spreads.value[spreadIndex.value + 1])
const secondNextSpread = computed(() => spreads.value[spreadIndex.value + 2])
const preloadIndices = computed(() => {
  if (effectiveMode.value === 'single') {
    const index = props.current + 1
    return props.pages[index] ? [index] : []
  }
  return [nextSpread.value, secondNextSpread.value].flatMap((spread) => spread?.pages ?? [])
})
// 单页模式不能用跨页分组判断章末：第 2 页可能正好落在 2–3 跨页里。
const chapterEnd = computed(() => pageIndices.value.includes(props.pages.length - 1))
watch(chapterEnd, (value) => emit('chapterEnd', value), { immediate: true })

function pageAspect(index: number) {
  const page = props.pages[index]
  return page ? readerPageAspectRatio(page, props.measures.get(page)) : '2 / 3'
}

/** 分页视频页高于视口（适应宽度）或宽于视口（适应高度）时，控制条交给视口底边。 */
function fixedBar(page: MediaItemInfo) {
  if (page.mediaType !== 'video') return false
  const size = resolveMediaPageSize(page, props.measures.get(page))
  if (!size.width || !size.height) return false
  if (props.fit === 'width') {
    const width = root.value?.clientWidth ?? props.width
    return Math.round((width * size.height) / size.width) > window.innerHeight + 1
  }
  if (props.fit === 'height') {
    return Math.round((window.innerHeight * size.width) / size.height) > props.width + 1
  }
  return false
}

/** 实测尺寸可能改变宽图判定与跨页分组；只同步取图与适配，不重放入场动画。 */
function measuredImage(page: MediaItemInfo, size: MediaPageSize) {
  if (!props.measures.measure(page, size)) return
  void nextTick(() => {
    if (!root.value) return
    syncPageImages()
    if (pageIndices.value.some((index) => props.pages[index]?.id === page.id)) resetPan()
  })
}

const cache = useReaderImages({
  quality: () => props.quality,
  preparedImage: () => props.preparedImage,
})
const { images, preloadsInFlight, notice } = cache

const turn = ref<'next' | 'previous'>('next')
const pressed = ref(false)
const pannable = ref(false)
const root = ref<HTMLElement>()
const dragOffset = ref(0)
const dragging = ref(false)
const dragReleasing = ref(false)
const spreadStyle = computed(() =>
  dragging.value || dragReleasing.value
    ? {
        transform: `translate3d(${dragOffset.value}px, 0, 0)`,
        transition: dragReleasing.value ? 'transform 140ms cubic-bezier(0.16, 1, 0.3, 1)' : 'none',
      }
    : undefined,
)
let wheelAt = 0
let pressX = 0
let pressY = 0
let pressPointer: number | undefined
let dragPointer: number | undefined
let dragStartX = 0
let dragStartY = 0
let dragStartAt = 0
let dragTimer: ReturnType<typeof setTimeout> | undefined
let suppressClick = false
let panActive = false
let panStartX = 0
let panStartScroll = 0

/** 适应高度下页面可能宽于视口，拖动平移与翻页手势不能同时成立。 */
function horizontalOverflow() {
  const element = root.value
  return !!element && element.scrollWidth > element.clientWidth + 1
}
function resetPan() {
  const element = root.value
  if (!element) return
  pannable.value = props.fit === 'height' && element.scrollWidth > element.clientWidth + 1
  if (props.fit !== 'height') return
  element.scrollLeft = props.direction === 'rtl' ? element.scrollWidth : 0
}

function canGoNext() {
  if (effectiveMode.value === 'single') return props.current < props.pages.length
  return spreadIndex.value + 1 < spreads.value.length
}

function canGoPrevious() {
  if (effectiveMode.value === 'single') return props.current > 1
  return spreadIndex.value > 0
}

function next() {
  const last = props.pages.length - 1
  if (effectiveMode.value === 'single') {
    if (props.current >= last + 1) return
    turn.value = 'next'
    emit('position', props.current + 1)
    return
  }
  const nextIndex = spreadIndex.value + 1
  if (nextIndex >= spreads.value.length) return
  turn.value = 'next'
  emit('position', leadingPageAt(spreads.value, nextIndex))
}

function previous() {
  if (effectiveMode.value === 'single') {
    if (props.current <= 1) return
    turn.value = 'previous'
    emit('position', props.current - 1)
    return
  }
  const previousIndex = spreadIndex.value - 1
  if (previousIndex < 0) return
  turn.value = 'previous'
  emit('position', leadingPageAt(spreads.value, previousIndex))
}

function resetDrag() {
  clearTimeout(dragTimer)
  dragTimer = undefined
  dragPointer = undefined
  dragging.value = false
  dragReleasing.value = false
  dragOffset.value = 0
}

/** 松手：提交时先让当前页沿手势方向滑出，再换页；取消则回弹到原位。 */
function finishDrag(event: PointerEvent) {
  const width = root.value?.clientWidth ?? 0
  const dx = event.clientX - dragStartX
  const result = swipeTurn({
    dx,
    dy: event.clientY - dragStartY,
    elapsed: Date.now() - dragStartAt,
    width,
    actionSide: actionSide.value,
    canNext: canGoNext(),
    canPrevious: canGoPrevious(),
  })
  dragPointer = undefined
  dragging.value = false
  dragReleasing.value = true
  if (result) {
    dragOffset.value = Math.sign(dx || 1) * width
    // 让“松手后换页”与 150ms 入场动画衔接；不把旧页留在半空。
    dragTimer = setTimeout(() => {
      resetDrag()
      if (result === 'next') next()
      else previous()
    }, 140)
    return
  }
  dragOffset.value = 0
  dragTimer = setTimeout(resetDrag, 160)
}

function visualTap(side: 'left' | 'center' | 'right') {
  if (side === 'center') {
    // 视频页中央触区与暂停对称：暂停时点中央开始播放，播放时点中央暂停。
    if (togglePlayingVideo()) return
    emit('toggle')
    return
  }
  // 进入后第一次点侧边只唤出工具栏，避免把“找控件”误读成翻页。
  if (props.firstTapGuard) {
    emit('toggle')
    return
  }
  const forward = (side === 'right' && actionSide.value === 1) || (side === 'left' && actionSide.value === -1)
  if (forward) next()
  else previous()
}
function togglePlayingVideo() {
  const video = root.value?.querySelector<HTMLVideoElement>(`[data-reader-page="${props.current}"] video`)
  if (!video) return false
  if (video.paused) void video.play().catch(() => undefined)
  else video.pause()
  return true
}

function down(event: PointerEvent) {
  if (event.pointerType === 'mouse' && event.button !== 0) return
  if ((event.target as HTMLElement).closest('button,a,input')) return
  clearTimeout(dragTimer)
  dragTimer = undefined
  dragReleasing.value = false
  dragOffset.value = 0
  pressPointer = event.pointerId
  pressed.value = true
  pressX = event.clientX
  pressY = event.clientY
  suppressClick = false
  panActive = false
  dragPointer = event.pointerId
  dragStartX = event.clientX
  dragStartY = event.clientY
  dragStartAt = Date.now()
  if (props.fit === 'height' && horizontalOverflow() && event.pointerType !== 'touch') {
    panActive = true
    dragPointer = undefined
    panStartX = event.clientX
    panStartScroll = root.value?.scrollLeft ?? 0
    root.value?.setPointerCapture?.(event.pointerId)
  }
}

function move(event: PointerEvent) {
  if (panActive) {
    if (!root.value) return
    const dx = event.clientX - panStartX
    if (Math.abs(dx) < 4) return
    suppressClick = true
    root.value.scrollLeft = panStartScroll - dx
    return
  }
  if (dragPointer !== event.pointerId) return
  const dx = event.clientX - dragStartX
  const dy = event.clientY - dragStartY
  if (!dragging.value) {
    if (Math.abs(dx) <= 12 || Math.abs(dx) <= Math.abs(dy)) return
    dragging.value = true
    suppressClick = true
    root.value?.setPointerCapture?.(event.pointerId)
  }
  dragOffset.value = swipeOffset(dx, canGoNext(), canGoPrevious(), actionSide.value, root.value?.clientWidth ?? 0)
}

function up(event: PointerEvent) {
  pressed.value = false
  if (pressPointer !== event.pointerId) return
  pressPointer = undefined
  const target = event.target as HTMLElement
  if (target.closest('button,a,input')) {
    panActive = false
    resetDrag()
    return
  }
  if (dragging.value) {
    finishDrag(event)
    return
  }
  resetDrag()
  const dx = event.clientX - pressX
  const dy = event.clientY - pressY
  if (Math.abs(dx) > 10 || Math.abs(dy) > 10) suppressClick = true
  if (panActive) {
    panActive = false
    return
  }
  // 触屏在适应高度下由原生横向滚动接管，不再把同一次拖动解释成翻页。
  if (props.fit === 'height' && horizontalOverflow() && Math.abs(dx) > 10) return
}

function cancelPointer() {
  pressed.value = false
  pressPointer = undefined
  panActive = false
  resetDrag()
}

function tap(event: MouseEvent) {
  if (event.detail > 1) return
  if (dragging.value || dragReleasing.value) return
  if ((event.target as HTMLElement).closest('button,a,input')) return
  if (suppressClick) {
    suppressClick = false
    return
  }
  const rect = (event.currentTarget as HTMLElement).getBoundingClientRect()
  const fraction = (event.clientX - rect.left) / rect.width
  const side = fraction < 1 / 3 ? 'left' : fraction > 2 / 3 ? 'right' : 'center'
  visualTap(side)
}

function wheel(event: WheelEvent) {
  if (Math.abs(event.deltaY) < 8) return
  // 适应高度下横向触控板/Shift 滚轮用于平移页面，不抢翻页。
  if (props.fit === 'height' && (event.shiftKey || Math.abs(event.deltaX) > Math.abs(event.deltaY))) return
  if (props.fit === 'width') {
    const scroller = event.currentTarget as HTMLElement
    const max = scroller.scrollHeight - scroller.clientHeight
    if (max > 1) {
      if (event.deltaY > 0 && scroller.scrollTop < max - 1) return
      if (event.deltaY < 0 && scroller.scrollTop > 1) return
    }
  }
  event.preventDefault()
  const now = Date.now()
  if (now - wheelAt < 220) return
  wheelAt = now
  if (event.deltaY > 0) next()
  else previous()
}

/** 单页跨页节点保持复用，翻页只在原节点上重放 150ms 入场动画。 */
function restartTurnAnimation() {
  const spread = root.value?.querySelector<HTMLElement>('.reader-spread')
  if (!spread) return
  spread.classList.remove('is-entering')
  // 强制回流，保证同一节点连续翻页也能从头播放。
  void spread.offsetWidth
  spread.classList.add('is-entering')
}

function syncPageImages() {
  for (const index of pageIndices.value) cache.start(props.pages[index]!)
  const nextPages =
    effectiveMode.value === 'double'
      ? [...(spreads.value[spreadIndex.value + 1]?.pages ?? []), ...(spreads.value[spreadIndex.value + 2]?.pages ?? [])]
      : [props.current, props.current + 1].filter((index) => index < props.pages.length)
  for (const index of nextPages) {
    if (preloadsInFlight.size >= 4) break
    cache.start(props.pages[index]!, true)
  }
  const covered = [...pageIndices.value, ...nextPages]
  cache.prefetch(props.pages, Math.max(...covered) + 1)
  const retained = new Set(covered.map((index) => props.pages[index]!.id))
  cache.prune((pageId) => retained.has(pageId))
  if (spreadIndex.value >= spreads.value.length - 2) emit('prepareNext')
}

function startCurrent() {
  resetDrag()
  syncPageImages()
  void nextTick().then(() => {
    resetPan()
    restartTurnAnimation()
  })
}

function upgradeCurrent() {
  for (const index of pageIndices.value) cache.upgrade(props.pages[index]!)
}

watch([() => props.fit, () => props.direction], () => void nextTick().then(resetPan))

watch(
  [() => props.pages, () => props.mode, () => props.quality, () => props.width],
  () => {
    cache.clear()
    cache.highQualityPages.clear()
    startCurrent()
  },
  { immediate: true },
)
watch(
  () => props.current,
  () => startCurrent(),
)
onBeforeUnmount(() => {
  clearTimeout(dragTimer)
  cache.dispose()
})

defineExpose({
  jump(page: number) {
    if (effectiveMode.value === 'single') emit('position', Math.min(props.pages.length, Math.max(1, page)))
  },
  next,
  previous,
  upgradeCurrent,
})
</script>
<template>
  <div
    ref="root"
    class="reader-paged"
    :class="[
      `is-${effectiveMode}`,
      `fit-${fit}`,
      {
        'is-rtl': direction === 'rtl',
        'is-fallback': effectiveMode !== mode,
        'is-pressed': pressed,
        'is-pannable': pannable,
      },
    ]"
    :data-current="current"
    @pointerdown="down"
    @pointermove="move"
    @pointerup="up"
    @pointerleave="pressed = false"
    @pointercancel="cancelPointer"
    @click="tap"
    @wheel="wheel"
  >
    <div
      :key="effectiveMode === 'single' ? 'single' : active.leading"
      class="reader-spread"
      :class="{
        'is-solo': pageIndices.length === 1,
        'is-turn-next': turn === 'next',
        'is-turn-previous': turn === 'previous',
        'is-dragging': dragging,
      }"
      :style="spreadStyle"
    >
      <div
        v-for="index in renderIndices"
        :key="pages[index]!.id"
        class="reader-page-slot"
        :class="{ 'is-hidden': !activeIndices.has(index) }"
        :style="{ aspectRatio: pageAspect(index) }"
      >
        <ReaderPageSection
          :page="pages[index]!"
          :page-number="index + 1"
          :src="images.get(pages[index]!.id)?.source"
          :overlay-src="cache.overlaySource(pages[index]!)"
          :visible="activeIndices.has(index) && enabled"
          :active="activeIndices.has(index)"
          :gap="false"
          :fit="fit"
          :measured="measures.get(pages[index]!)"
          :preloaded="cache.isLoaded(pages[index]!.id)"
          :tall="fixedBar(pages[index]!)"
          :paged="true"
          :video-page-gestures="true"
          @upgrade="cache.upgrade(pages[index]!, $event)"
          @image-settled="cache.settle(pages[index]!.id, images.get(pages[index]!.id)?.source, $event)"
          @measured="measuredImage(pages[index]!, $event)"
          @high-quality-loaded="cache.confirmHighQuality(pages[index]!)"
          @high-quality-failed="cache.dropHighQuality(pages[index]!)"
          @toggle="emit('toggle')"
          @open="emit('open')"
        />
      </div>
    </div>
    <div v-if="preloadIndices.length" class="reader-preload" aria-hidden="true">
      <ReaderPageSection
        v-for="index in preloadIndices"
        :key="pages[index]!.id"
        :page="pages[index]!"
        :page-number="index + 1"
        :src="images.get(pages[index]!.id)?.source"
        :overlay-src="cache.overlaySource(pages[index]!)"
        :visible="false"
        :active="false"
        :gap="false"
        :fit="fit"
        :measured="measures.get(pages[index]!)"
        :preloaded="cache.isLoaded(pages[index]!.id)"
        :video-page-gestures="true"
        @image-settled="cache.settle(pages[index]!.id, images.get(pages[index]!.id)?.source, $event)"
        @measured="measuredImage(pages[index]!, $event)"
      />
    </div>
    <p v-if="notice" class="reader-paged-notice" role="status">{{ notice }}</p>
  </div>
</template>
<style scoped>
.reader-paged {
  position: relative;
  display: flex;
  align-items: center;
  justify-content: center;
  height: 100dvh;
  overflow: hidden;
  padding: env(safe-area-inset-top) env(safe-area-inset-right) env(safe-area-inset-bottom) env(safe-area-inset-left);
  background: #0b0b0a;
  /* 保留纵向滚动与原生双指放大；水平翻页由指针手势接管。 */
  touch-action: pan-y pinch-zoom;
}
.reader-paged.fit-width {
  align-items: flex-start;
  overflow-y: auto;
}
/* 适应高度：页面高度铺满，宽于视口时整页横向平移；不在此模式下抢翻页手势。 */
.reader-paged.fit-height {
  align-items: center;
  justify-content: flex-start;
  overflow-x: auto;
  overflow-y: hidden;
  touch-action: pan-x pan-y pinch-zoom;
  scrollbar-width: none;
}
.reader-paged.fit-height:not(.is-pannable) {
  touch-action: pan-y pinch-zoom;
}
.reader-paged.fit-height::-webkit-scrollbar {
  display: none;
}
.reader-paged.fit-height.is-pannable {
  cursor: grab;
}
.reader-paged.fit-height.is-pannable:active {
  cursor: grabbing;
}
.reader-spread {
  display: flex;
  align-items: center;
  justify-content: center;
  gap: 2px;
  width: 100%;
  height: 100%;
  --reader-turn-x: 10px;
  transition: filter 90ms ease;
}
/* 入场动画只加在 is-entering 上，单页跨页节点复用时也能重放而不重挂载。 */
.reader-spread.is-entering {
  animation: reader-page-in 150ms ease-out;
}
/* 点按即时翻页；按下给一点亮度回执，不再为双击消歧等 220ms。 */
.reader-paged.is-pressed .reader-spread {
  filter: brightness(0.94);
}
.reader-paged.is-double .reader-spread {
  width: 100%;
}
.reader-page-slot {
  display: flex;
  align-items: center;
  justify-content: center;
  width: 100%;
  height: 100%;
  min-width: 0;
}
.reader-page-slot.is-hidden {
  position: absolute;
  inset: 0;
  visibility: hidden;
  pointer-events: none;
}
.reader-preload {
  position: absolute;
  inset: 0;
  overflow: hidden;
  visibility: hidden;
  pointer-events: none;
}
/* 双页按整页高度贴合，不再把两页各自塞进 50% 槽里留下 80px 黑沟槽。 */
.reader-paged.is-double .reader-page-slot {
  width: auto;
  height: 100%;
  flex: 0 1 auto;
  max-width: calc(50% - 1px);
}
.reader-paged.is-double.fit-screen .reader-spread.is-solo .reader-page-slot {
  max-width: 100%;
}
.reader-paged.fit-height .reader-spread {
  width: max-content;
  min-width: 100%;
  height: 100%;
  flex: none;
}
.reader-paged.fit-height .reader-page-slot {
  width: auto;
  max-width: none;
  flex: none;
  height: 100%;
}
.reader-paged.fit-width .reader-spread,
.reader-paged.fit-width .reader-page-slot {
  height: auto;
  align-items: flex-start;
}
.reader-paged.fit-width .reader-spread {
  width: 100%;
}
.reader-paged.fit-width .reader-page-slot {
  width: 100%;
  max-width: 100%;
}
.reader-paged.is-double.fit-width .reader-page-slot {
  width: calc(50% - 1px);
  max-width: none;
  flex: 0 0 auto;
}
.reader-paged.is-double.fit-width .reader-spread.is-solo .reader-page-slot {
  width: 100%;
}
.reader-paged-notice {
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
/* 只做新页入场：点按即时翻，150ms 内完成，不再 out-in 等两段 170ms。 */
.reader-spread.is-turn-previous {
  --reader-turn-x: -10px;
}
.reader-paged.is-rtl .reader-spread {
  --reader-turn-x: -10px;
}
.reader-paged.is-rtl .reader-spread.is-turn-previous {
  --reader-turn-x: 10px;
}
@keyframes reader-page-in {
  from {
    opacity: 0.35;
    transform: translateX(var(--reader-turn-x));
  }
}
@media (prefers-reduced-motion: reduce) {
  .reader-spread {
    transition: none;
  }
  .reader-spread.is-entering {
    animation: none;
  }
}
</style>
