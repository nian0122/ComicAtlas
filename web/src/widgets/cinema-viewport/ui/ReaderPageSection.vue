<script setup lang="ts">
import { computed, onBeforeUnmount } from 'vue'
import type { MediaItemInfo, MediaPageSize } from '@/entities/media'
import { resolveMediaPageSize } from '@/entities/media'
import { ReadingVideo, RetryImage } from '@/shared/ui/reading'
import { readerPageAspectRatio } from '../model/reader-page-size'
const props = defineProps<{
  page: MediaItemInfo
  pageNumber: number
  src?: string
  overlaySrc: string | null
  visible: boolean
  gap: boolean
  fit?: 'screen' | 'width' | 'height'
  measured?: MediaPageSize
  /** 该页地址在阅读器缓存里已加载过，复用 DOM 时直接显示图片。 */
  preloaded?: boolean
  /** 视频页高于视口时，播放键跟随视口中心。 */
  tall?: boolean
  /** 分页模式把画面触区交还阅读器（侧边翻页、中央唤出），只保留播放键。 */
  videoPageGestures?: boolean
  /** 当前页：视频控制层只为正在读的页常驻。 */
  active?: boolean
  /** 分页模式：视频条需要跟随阅读器底栏让位。 */
  paged?: boolean
}>()
const emit = defineEmits<{
  upgrade: [event: MouseEvent]
  highQualityLoaded: []
  highQualityFailed: []
  imageSettled: [loaded: boolean]
  measured: [size: MediaPageSize]
  toggle: []
  open: []
}>()
const aspectRatio = computed(() => readerPageAspectRatio(props.page, props.measured))
const size = computed(() => resolveMediaPageSize(props.page, props.measured))

function imageLoaded(size: MediaPageSize) {
  emit('measured', size)
  emit('imageSettled', true)
}

let pressTimer: ReturnType<typeof setTimeout> | undefined
let startX = 0
let startY = 0
let longPressed = false

function clearPress() {
  clearTimeout(pressTimer)
  pressTimer = undefined
}
function press(event: PointerEvent) {
  if (event.pointerType === 'mouse' && event.button !== 0) return
  if ((event.target as HTMLElement).closest('button,a,input,video')) return
  clearPress()
  longPressed = false
  startX = event.clientX
  startY = event.clientY
  pressTimer = setTimeout(() => {
    longPressed = true
    emit('upgrade', event)
  }, 500)
}
function move(event: PointerEvent) {
  if (!pressTimer) return
  if (Math.hypot(event.clientX - startX, event.clientY - startY) > 10) clearPress()
}
function release() {
  clearPress()
}
function click(event: MouseEvent) {
  if (!longPressed) return
  longPressed = false
  event.stopPropagation()
  event.preventDefault()
}
onBeforeUnmount(clearPress)
</script>
<template>
  <section
    class="cinema-reader-image"
    :class="{ 'has-gap': gap, 'paged-fit': !!fit, [`is-${fit}`]: !!fit }"
    :data-reader-page="pageNumber"
    :data-reader-item="page.id"
    @pointerdown="press"
    @pointermove="move"
    @pointerup="release"
    @pointercancel="release"
    @pointerleave="release"
    @click="click"
    @contextmenu.prevent
  >
    <div
      v-if="page.mediaType === 'video'"
      class="cinema-reader-video-frame"
      :style="fit === 'width' || !fit ? { aspectRatio } : undefined"
    >
      <ReadingVideo
        :src="page.autoContentUrl"
        :preload="visible ? 'metadata' : 'none'"
        :visible="visible"
        :tall="tall"
        :active="active"
        :page-number="pageNumber"
        :paged="paged"
        :tap-to-play="!videoPageGestures"
        @toggle="emit('toggle')"
        @open="emit('open')"
      />
    </div>
    <div v-else class="cinema-reader-stack" :style="fit === 'width' || !fit ? { aspectRatio } : undefined">
      <RetryImage
        :src="src ?? ''"
        :pending="src === undefined"
        :loading-label="`载入第 ${pageNumber} 页`"
        :alt="`第 ${pageNumber} 页`"
        :width="size.width"
        :height="size.height"
        :initial-loaded="!!preloaded"
        eager
        :priority="visible ? 'high' : 'low'"
        :retries="visible ? 2 : 0"
        @loaded="imageLoaded"
        @failed="emit('imageSettled', false)"
      />
      <RetryImage
        v-if="overlaySrc"
        class="cinema-reader-hq"
        :src="overlaySrc"
        alt=""
        eager
        :retries="0"
        @loaded="emit('highQualityLoaded')"
        @failed="emit('highQualityFailed')"
      />
    </div>
  </section>
</template>
<style scoped>
.cinema-reader-image {
  width: 100%;
  touch-action: manipulation;
  user-select: none;
  -webkit-user-select: none;
  -webkit-touch-callout: none;
}
.cinema-reader-image.has-gap {
  padding-top: 8px;
}
.cinema-reader-stack {
  position: relative;
}
.cinema-reader-stack > :deep(.ca-image) {
  height: 100%;
}
.cinema-reader-video-frame {
  width: 100%;
  background: var(--atlas-bg);
}
.cinema-reader-image.paged-fit {
  width: 100%;
  height: 100%;
}
.cinema-reader-image.paged-fit .cinema-reader-stack,
.cinema-reader-image.paged-fit .cinema-reader-video-frame {
  width: 100%;
  height: 100%;
}
.cinema-reader-image.paged-fit .cinema-reader-stack > :deep(.ca-image) {
  background: transparent;
}
.cinema-reader-image.paged-fit.is-width {
  height: auto;
}
.cinema-reader-image.paged-fit.is-width .cinema-reader-stack,
.cinema-reader-image.paged-fit.is-width .cinema-reader-video-frame {
  height: auto;
}
.cinema-reader-video-frame :deep(.reading-video),
.cinema-reader-video-frame :deep(video) {
  height: 100%;
}
.cinema-reader-video-frame :deep(video) {
  object-fit: contain;
}
.cinema-reader-hq {
  position: absolute;
  inset: 0;
  background: transparent;
  opacity: 0;
  pointer-events: none;
  transition: opacity var(--atlas-control-transition);
}
.cinema-reader-hq.is-loaded {
  opacity: 1;
}
.cinema-reader-hq :deep(.ca-image-loading),
.cinema-reader-hq :deep(.ca-image-failure) {
  display: none;
}
</style>
