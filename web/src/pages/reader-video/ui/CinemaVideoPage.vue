<script setup lang="ts">
import { computed, nextTick, onBeforeUnmount, onMounted, ref, watch } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { comicApi } from '@/entities/comic'
import { useHistoryStore } from '@/entities/history'
import { getApiErrorMessage } from '@/shared/api/http'
import { ReadingIcon, VideoSeekBar } from '@/shared/ui/reading'
import { AppDialog } from '@/shared/ui/dialog'
import { useReadingNavigation } from '@/features/reading-navigation'
import { useScreenWakeLock } from '@/shared/lib/screen-wake-lock'
import { formatTime } from '@/shared/lib/video-time'
import { isVideoItem, sourceOf } from '../model/feed'
import { useChapterFeed } from '../model/use-chapter-feed'
import { useFeedSwipe } from '../model/use-feed-swipe'
import { useVideoPlayback } from '../model/use-video-playback'
import { useMediaReactions } from '../model/use-media-reactions'

const route = useRoute(),
  router = useRouter(),
  history = useHistoryStore(),
  navigation = useReadingNavigation()
useScreenWakeLock()
const {
  chapter,
  items,
  index,
  loading,
  error,
  current,
  title: chapterTitle,
  hasNext,
  hasPrevious,
  nextItem,
  previousItem,
  load,
  move: moveFeed,
  goToMedia,
} = useChapterFeed()

const stage = ref<HTMLElement>(),
  titleEl = ref<HTMLElement>(),
  playButton = ref<HTMLButtonElement>(),
  contentInset = ref(0),
  ready = ref(false),
  isSliding = ref(false),
  slideDirection = ref<'up' | 'down'>('up'),
  cue = ref(''),
  notice = ref(''),
  noticeRole = ref<'alert' | 'status'>('alert'),
  saveError = ref(''),
  comicTitle = ref('')

const playbackRates = [0.5, 1, 1.25, 1.5, 2] as const
const DOUBLE_TAP_MS = 320
const currentVideo = computed(() => isVideoItem(current.value))
const stageRatio = computed(() => {
  if (!currentVideo.value) return 9 / 16
  if (videoRatio.value > 0) return videoRatio.value
  const width = current.value?.width,
    height = current.value?.height
  if (width && height && width > 0 && height > 0) return width / height
  return 9 / 16
})
const nextVideo = computed(() => (isVideoItem(nextItem.value) ? nextItem.value : undefined))
const playback = useVideoPlayback(currentVideo)
const {
  isPlaying,
  muted,
  isBuffering,
  mediaError,
  currentTime,
  duration,
  videoRatio,
  playbackRate,
  speedOpen,
  isSeeking,
  imageVersion,
  resetMediaState: resetPlaybackState,
  attachVideo,
  playCurrent,
  pauseCurrent,
  stopCurrent,
  togglePlayback,
  toggleMute,
  onLoadedMetadata,
  onTimeUpdate,
  onVideoPlay,
  onVideoPause,
  onVideoEnded,
  onVideoError,
  onVideoLoadStart,
  onVideoWaiting,
  onVideoCanPlay,
  retryMedia,
  onSeekStart,
  onSeekInput,
  onSeekEnd,
  seekBy,
  openSpeed,
  closeSpeed,
  selectRate,
} = playback
const { reactionReady, reactionPending, currentReaction, burst, loadReaction, toggleReaction, showBurst, clearBurst } =
  useMediaReactions(current, showNotice)
const frameKey = computed(() => (current.value ? `${current.value.id}:${imageVersion.value}` : 'empty'))
const showDots = computed(() => !currentVideo.value && items.value.length <= 9)

/** 视频以 contain 居中时，画面上下多出的黑边；手机上用它把文案锚回画面底边。 */
function updateContentInset(): void {
  const element = stage.value
  if (!element) {
    contentInset.value = 0
    return
  }
  const width = element.clientWidth,
    height = element.clientHeight,
    ratio = stageRatio.value
  if (!width || !height || ratio <= 0) {
    contentInset.value = 0
    return
  }
  contentInset.value = Math.max(0, (height - Math.min(height, width / ratio)) / 2)
}

const swipe = useFeedSwipe({
  hasPrevious,
  hasNext,
  previousItem,
  nextItem,
  canStart: () => !speedOpen.value && !isSliding.value,
  move: (direction) => move(direction),
  onTap: (point) => handleTap(point),
})
const {
  isTouchDragging,
  isTouchSettling,
  skipMediaTransition,
  previewItem,
  currentFrameStyle,
  previewFrameStyle,
  onTouchStart,
  onTouchMove,
  onTouchEnd,
  cancelTouchGesture,
  disposeSwipe,
} = swipe
const transitionName = computed(() => (skipMediaTransition.value ? '' : `feed-slide-${slideDirection.value}`))

let openSequence = 0,
  slideTimer: ReturnType<typeof setTimeout> | undefined,
  cueTimer: ReturnType<typeof setTimeout> | undefined,
  noticeTimer: ReturnType<typeof setTimeout> | undefined,
  tapTimer: ReturnType<typeof setTimeout> | undefined,
  saveTimer: ReturnType<typeof setTimeout> | undefined,
  stageObserver: ResizeObserver | undefined,
  saveChain = Promise.resolve(),
  lastTouchTap = 0,
  lastTapAt = 0,
  lastWheel = 0,
  comicTitleId = '',
  previousOverflow = ''

function formatRate(rate: number): string {
  return String(rate)
}

function resetMediaState(): void {
  resetPlaybackState()
  clearBurst()
  clearTimeout(tapTimer)
  tapTimer = undefined
  lastTapAt = 0
}

function onImageError(): void {
  mediaError.value = '图片无法加载，请重试'
}

/** 单击延迟 320ms，双击取消单击并点赞；位置用于心形反馈。 */
function handleTap(point: { x: number; y: number }): void {
  const now = performance.now()
  if (now - lastTapAt < DOUBLE_TAP_MS) {
    lastTapAt = 0
    clearTimeout(tapTimer)
    tapTimer = undefined
    doubleTap(point)
    return
  }
  lastTapAt = now
  clearTimeout(tapTimer)
  tapTimer = setTimeout(() => {
    tapTimer = undefined
    lastTapAt = 0
    if (currentVideo.value) togglePlayback()
  }, DOUBLE_TAP_MS)
}

function doubleTap(point: { x: number; y: number }): void {
  if (!reactionReady.value || reactionPending.value || mediaError.value) return
  const bounds = stage.value?.getBoundingClientRect()
  if (!bounds) return
  const x = Math.min(bounds.width - 24, Math.max(24, point.x - bounds.left))
  const y = Math.min(bounds.height - 80, Math.max(80, point.y - bounds.top))
  showBurst(x, y)
  if (currentReaction.value !== 'like') void toggleReaction('like')
}

function onStageClick(event: MouseEvent): void {
  if ((event.target as HTMLElement).closest('button, a, input')) return
  if (performance.now() - lastTouchTap < 600) return
  handleTap({ x: event.clientX, y: event.clientY })
}

function touchStart(event: TouchEvent): void {
  lastTouchTap = performance.now()
  onTouchStart(event)
}

function onTouchMoveStage(event: TouchEvent): void {
  if (event.touches.length > 1) return
  if (event.target instanceof Element && event.target.closest('input[type="range"]')) return
  event.preventDefault()
  onTouchMove(event)
}

function finishSlide(): void {
  isSliding.value = false
  clearTimeout(slideTimer)
  slideTimer = undefined
}

async function move(direction: 1 | -1): Promise<void> {
  if (speedOpen.value || isSliding.value) return
  slideDirection.value = direction > 0 ? 'up' : 'down'
  isSliding.value = true
  clearTimeout(slideTimer)
  slideTimer = setTimeout(finishSlide, 380)
  try {
    const result = await moveFeed(direction)
    if (result === 'chapter') showCue(chapterTitle.value)
  } catch (reason: unknown) {
    showNotice(getApiErrorMessage(reason, '相邻章节加载失败'))
  }
}

function showCue(text: string): void {
  cue.value = text
  clearTimeout(cueTimer)
  cueTimer = setTimeout(() => (cue.value = ''), 1600)
}

function showNotice(text: string, tone: 'alert' | 'status' = 'alert'): void {
  noticeRole.value = tone
  notice.value = text
  clearTimeout(noticeTimer)
  noticeTimer = setTimeout(() => (notice.value = ''), 2600)
}

function syncRoute(): void {
  const data = chapter.value,
    item = current.value
  if (!ready.value || !data || !item) return
  if (String(route.params.chapterId) === data.chapter.id && route.query.media === item.id) return
  void router.replace({
    name: 'reader-video',
    params: { chapterId: data.chapter.id },
    query: { ...route.query, media: item.id },
  })
}

function snapshot() {
  const data = chapter.value,
    item = current.value
  return data && item ? { comicId: data.comicId, chapterId: data.chapter.id, mediaId: item.id } : null
}

function persist(): void {
  clearTimeout(saveTimer)
  if (!ready.value) return
  const value = snapshot()
  if (!value) return
  saveChain = saveChain
    .catch(() => {})
    .then(async () => {
      try {
        await history.recordProgress(value.comicId, value.chapterId, value.mediaId)
        if (chapter.value?.chapter.id === value.chapterId) saveError.value = ''
      } catch (reason: unknown) {
        if (chapter.value?.chapter.id === value.chapterId) saveError.value = getApiErrorMessage(reason, '进度保存失败')
      }
    })
}

function schedulePersist(): void {
  clearTimeout(saveTimer)
  saveTimer = setTimeout(persist, 700)
}

async function loadComicTitle(id: string): Promise<void> {
  if (!id || id === comicTitleId) return
  comicTitleId = id
  try {
    const data = await comicApi.detail(id)
    comicTitle.value = data.title
  } catch {
    comicTitle.value = ''
  }
}

function onWheel(event: WheelEvent): void {
  if (event.ctrlKey || speedOpen.value || Math.abs(event.deltaY) < 12 || Date.now() - lastWheel < 450) return
  event.preventDefault()
  lastWheel = Date.now()
  void move(event.deltaY > 0 ? 1 : -1)
}

function enterNextChapter(): void {
  const nextChapterId = chapter.value?.nextChapterId
  if (!nextChapterId) return
  void router.replace({ name: 'reader-video', params: { chapterId: nextChapterId }, query: {} })
}

async function toggleFullscreen(): Promise<void> {
  if (document.fullscreenEnabled === false || typeof document.documentElement.requestFullscreen !== 'function') return
  try {
    if (document.fullscreenElement) await document.exitFullscreen()
    else await document.documentElement.requestFullscreen({ navigationUI: 'hide' })
  } catch {
    // 浏览器拒绝全屏时保持窗口内播放。
  }
}

function keydown(event: KeyboardEvent): void {
  if (event.defaultPrevented || event.isComposing || event.ctrlKey || event.metaKey || event.altKey) return
  const target = event.target instanceof Element ? event.target : null
  if (target?.closest('input, textarea, select, [contenteditable]:not([contenteditable="false"])')) return
  if (speedOpen.value) {
    if (event.key === 'Escape') closeSpeed()
    return
  }
  const key = event.key.toLowerCase()
  if (key === 'arrowup' || key === 'arrowdown') {
    event.preventDefault()
    void move(key === 'arrowdown' ? 1 : -1)
    return
  }
  if (key === 'f') {
    event.preventDefault()
    void toggleFullscreen()
    return
  }
  if (!currentVideo.value) return
  if (event.code === 'Space' || key === 'k') {
    if (target?.closest('button, a')) return
    event.preventDefault()
    togglePlayback()
    return
  }
  if (key === 'm') {
    event.preventDefault()
    toggleMute()
    return
  }
  if (key === 'arrowleft' || key === 'arrowright') {
    event.preventDefault()
    seekBy((key === 'arrowright' ? 1 : -1) * (event.shiftKey ? 10 : 5))
  }
}

function pagehide(): void {
  const value = snapshot()
  if (ready.value && value) history.recordProgressKeepalive(value)
}

async function open(): Promise<void> {
  const chapterId = String(route.params.chapterId ?? '')
  const mediaId = typeof route.query.media === 'string' ? route.query.media : ''
  const sequence = ++openSequence
  ready.value = false
  saveError.value = ''
  pauseCurrent()
  resetMediaState()
  const ok = await load(chapterId, mediaId)
  if (sequence !== openSequence) return
  if (!ok) {
    await nextTick()
    titleEl.value?.focus({ preventScroll: true })
    return
  }
  ready.value = true
  syncRoute()
  await nextTick()
  if (sequence !== openSequence) return
  titleEl.value?.focus({ preventScroll: true })
  schedulePersist()
  void loadReaction()
  void playCurrent()
}

watch(
  () => route.params.chapterId,
  (value) => {
    if (value === chapter.value?.chapter.id) return
    void open()
  },
  { immediate: true },
)

/** 关闭倍速面板后把焦点交给常驻播放键，避免 Space 又触发“更多”按钮。 */
watch(speedOpen, async (open) => {
  if (open) return
  await nextTick()
  window.setTimeout(() => {
    if (playButton.value && !playButton.value.disabled) playButton.value.focus({ preventScroll: true })
  }, 0)
})

watch(stage, (element) => {
  stageObserver?.disconnect()
  if (element && typeof ResizeObserver !== 'undefined') {
    stageObserver = new ResizeObserver(updateContentInset)
    stageObserver.observe(element)
  }
  void nextTick(updateContentInset)
})

watch([stageRatio, () => current.value?.id], () => void nextTick(updateContentInset))

watch(
  () => route.query.media,
  (value) => {
    if (!ready.value || typeof value !== 'string') return
    goToMedia(value)
  },
)

watch(
  () => chapter.value?.comicId,
  (id) => {
    if (id) void loadComicTitle(id)
  },
)

watch(
  () => current.value?.id,
  async (value) => {
    if (!ready.value || !value) return
    pauseCurrent()
    resetMediaState()
    syncRoute()
    schedulePersist()
    void loadReaction()
    if (speedOpen.value) speedOpen.value = false
    await nextTick()
    if (!ready.value || current.value?.id !== value) return
    void playCurrent()
  },
)

onMounted(() => {
  previousOverflow = document.body.style.overflow
  document.body.style.overflow = 'hidden'
  document.addEventListener('keydown', keydown)
  window.addEventListener('pagehide', pagehide)
  updateContentInset()
})

onBeforeUnmount(() => {
  persist()
  openSequence++
  stageObserver?.disconnect()
  clearTimeout(saveTimer)
  clearTimeout(slideTimer)
  clearTimeout(cueTimer)
  clearTimeout(noticeTimer)
  clearTimeout(tapTimer)
  disposeSwipe()
  stopCurrent()
  document.removeEventListener('keydown', keydown)
  window.removeEventListener('pagehide', pagehide)
  document.body.style.overflow = previousOverflow
})

function leave(): void {
  persist()
  const chapterId = chapter.value?.chapter.id ?? String(route.params.chapterId ?? '')
  const item = current.value
  if (!chapterId) {
    navigation.goToSource()
    return
  }
  navigation.goToReader(chapterId, { ...route.query, ...(item ? { media: item.id } : {}) })
}
</script>

<template>
  <main class="ca-scope feed-page" aria-labelledby="feed-title" @wheel="onWheel">
    <h1 id="feed-title" ref="titleEl" class="ca-sr-only" tabindex="-1">
      {{ comicTitle || chapterTitle || '短视频' }}<template v-if="items.length"> · 第 {{ index + 1 }} 项</template>
    </h1>
    <section v-if="loading" class="feed-state" aria-busy="true" aria-label="短视频加载中">
      <p role="status">正在加载…</p>
      <button class="feed-state-button is-quiet" @click="leave">返回漫画阅读</button>
    </section>
    <section v-else-if="error" class="feed-state" role="alert">
      <p>{{ error }}</p>
      <button class="feed-state-button" @click="open">重试</button>
      <button class="feed-state-button is-quiet" @click="leave">返回漫画阅读</button>
    </section>
    <section v-else-if="!current" class="feed-state">
      <p>本章暂无可播放内容</p>
      <button v-if="chapter?.nextChapterId" class="feed-state-button" @click="enterNextChapter">进入下一章</button>
      <button class="feed-state-button is-quiet" @click="leave">返回漫画阅读</button>
    </section>
    <div
      v-else
      ref="stage"
      class="feed-stage"
      :style="{ '--stage-ratio': String(stageRatio), '--video-content-inset': `${contentInset}px` }"
      role="region"
      aria-label="短视频阅读内容"
      tabindex="-1"
      @click="onStageClick"
      @touchstart="touchStart"
      @touchmove="onTouchMoveStage"
      @touchend="onTouchEnd"
      @touchcancel="cancelTouchGesture"
    >
      <Transition
        :name="transitionName"
        :css="!skipMediaTransition"
        @after-enter="finishSlide"
        @after-leave="finishSlide"
      >
        <div
          :key="frameKey"
          class="feed-frame"
          :class="{ 'is-touch-dragging': isTouchDragging, 'is-touch-settling': isTouchSettling }"
          :style="currentFrameStyle"
        >
          <template v-if="currentVideo">
            <video
              :ref="attachVideo"
              class="feed-media is-video"
              :src="sourceOf(current) || undefined"
              :muted="muted"
              playsinline
              webkit-playsinline
              preload="auto"
              loop
              draggable="false"
              aria-label="章节视频"
              @loadedmetadata="onLoadedMetadata"
              @timeupdate="onTimeUpdate"
              @loadstart="onVideoLoadStart"
              @waiting="onVideoWaiting"
              @loadeddata="onVideoCanPlay"
              @canplay="onVideoCanPlay"
              @seeked="onVideoCanPlay"
              @playing="onVideoPlay"
              @play="onVideoPlay"
              @pause="onVideoPause"
              @ended="onVideoEnded"
              @error="onVideoError"
            />
          </template>
          <template v-else>
            <img class="feed-backdrop" :src="sourceOf(current)" alt="" aria-hidden="true" draggable="false" />
            <img
              :key="imageVersion"
              class="feed-media is-image"
              :src="sourceOf(current)"
              :alt="`第 ${current.pageNumber} 页`"
              draggable="false"
              @error="onImageError"
            />
          </template>
        </div>
      </Transition>
      <div
        v-if="previewItem"
        class="feed-frame feed-preview"
        :class="{ 'is-touch-dragging': isTouchDragging, 'is-touch-settling': isTouchSettling }"
        :style="previewFrameStyle"
        aria-hidden="true"
      >
        <template v-if="isVideoItem(previewItem)">
          <video
            class="feed-media is-video"
            :src="sourceOf(previewItem)"
            muted
            playsinline
            preload="none"
            draggable="false"
          />
        </template>
        <template v-else>
          <img class="feed-backdrop" :src="sourceOf(previewItem)" alt="" aria-hidden="true" draggable="false" />
          <img class="feed-media is-image" :src="sourceOf(previewItem)" alt="" draggable="false" />
        </template>
      </div>
      <div class="feed-scrim" aria-hidden="true" />
      <div
        v-if="currentVideo && isBuffering && !mediaError"
        class="feed-buffering"
        role="status"
        aria-label="视频缓冲中"
      >
        <span aria-hidden="true" />
      </div>
      <div v-if="mediaError" class="feed-error">
        <p role="alert">{{ mediaError }}</p>
        <div class="feed-error-actions">
          <button class="feed-state-button" @click.stop="retryMedia">重试</button>
          <button v-if="hasNext" class="feed-state-button is-quiet" @click.stop="move(1)">下一条</button>
          <button class="feed-state-button is-quiet" @click.stop="leave">返回阅读</button>
        </div>
      </div>
      <button
        v-else-if="currentVideo && !isPlaying && !isBuffering && !isSeeking"
        class="feed-play"
        aria-label="播放视频"
        @click.stop="togglePlayback"
      >
        <ReadingIcon name="play" :size="28" />
      </button>
      <span
        v-if="burst"
        :key="burst.key"
        class="feed-burst"
        :style="{ left: `${burst.x}px`, top: `${burst.y}px` }"
        aria-hidden="true"
      >
        <ReadingIcon name="heart" :size="86" />
      </span>
      <header class="feed-top">
        <button class="feed-top-button" aria-label="返回漫画阅读" @click.stop="leave">
          <ReadingIcon name="back" :size="25" />
        </button>
        <span class="feed-top-spacer" />
        <span class="feed-counter" aria-live="polite"
          ><b>{{ index + 1 }}</b> / {{ items.length }}</span
        >
        <button
          v-if="currentVideo"
          ref="playButton"
          class="feed-top-button"
          :aria-label="isPlaying ? '暂停' : '播放'"
          :disabled="Boolean(mediaError)"
          @click.stop="togglePlayback"
        >
          <ReadingIcon :name="isPlaying ? 'pause' : 'play'" :size="21" />
        </button>
        <button
          v-if="currentVideo"
          class="feed-top-button"
          :aria-label="muted ? '开启声音' : '静音'"
          @click.stop="toggleMute"
        >
          <ReadingIcon :name="muted ? 'mute' : 'volume'" :size="21" />
        </button>
      </header>
      <aside class="feed-rail" aria-label="短视频操作">
        <button
          class="feed-rail-button"
          :class="{ 'is-on': currentReaction === 'like' }"
          aria-label="喜欢"
          :aria-pressed="currentReaction === 'like'"
          :disabled="!reactionReady || reactionPending || Boolean(mediaError)"
          @click.stop="toggleReaction('like')"
        >
          <ReadingIcon name="heart" :size="31" />
        </button>
        <button
          class="feed-rail-button"
          :class="{ 'is-on': currentReaction === 'dislike' }"
          aria-label="不喜欢"
          :aria-pressed="currentReaction === 'dislike'"
          :disabled="!reactionReady || reactionPending || Boolean(mediaError)"
          @click.stop="toggleReaction('dislike')"
        >
          <ReadingIcon name="dislike" :size="31" />
        </button>
        <button v-if="currentVideo" class="feed-rail-button" aria-label="播放速度" @click.stop="openSpeed">
          <ReadingIcon name="more" :size="31" />
        </button>
      </aside>
      <div class="feed-caption">
        <b>{{ comicTitle || chapterTitle }}</b>
        <p>{{ chapterTitle }}</p>
        <small v-if="currentVideo && !isSeeking">{{ formatTime(currentTime) }} / {{ formatTime(duration) }}</small>
      </div>
      <div v-if="currentVideo" class="feed-progress-wrap">
        <VideoSeekBar
          :current="currentTime"
          :duration="duration"
          align="bottom"
          @seekstart="onSeekStart"
          @seek="onSeekInput"
          @seekend="onSeekEnd"
        />
      </div>
      <div v-else-if="showDots" class="feed-dots" aria-hidden="true">
        <i v-for="(item, position) in items" :key="item.id" :class="{ on: position === index }" />
      </div>
      <div v-if="cue" class="feed-cue" role="status">{{ cue }}</div>
      <div v-if="notice" class="feed-notice" :role="noticeRole">{{ notice }}</div>
      <div v-if="saveError" class="feed-save-error" role="alert">
        <span>{{ saveError }}</span
        ><button class="feed-toast-action" @click="persist">重试保存</button>
      </div>
    </div>
    <video
      v-if="nextVideo"
      class="feed-preload"
      :src="sourceOf(nextVideo)"
      muted
      playsinline
      preload="metadata"
      aria-hidden="true"
    />
    <AppDialog scope="reading" class="feed-sheet" :open="speedOpen" title="播放速度" @close="closeSpeed">
      <div class="feed-speeds" role="group" aria-label="选择播放速度">
        <button
          v-for="rate in playbackRates"
          :key="rate"
          :class="{ on: playbackRate === rate }"
          :aria-pressed="playbackRate === rate"
          :autofocus="playbackRate === rate"
          @click="selectRate(rate)"
        >
          {{ formatRate(rate) }}×
        </button>
      </div>
    </AppDialog>
  </main>
</template>

<style scoped>
.feed-page {
  /* 与阅读器「银幕」共用令牌，进度条等控件不再各自写色值。 */
  --reader-bone: #f2f0ec;
  --reader-panel: #0e0e0d;
  --reader-muted: #8e8b86;
  --reader-tool: #cfcbc4;
  position: fixed;
  inset: 0;
  z-index: 60;
  overflow: hidden;
  background: #000;
  color: var(--reader-bone);
  touch-action: pinch-zoom;
  overscroll-behavior: none;
  user-select: none;
}
.feed-page button:not(:disabled) {
  cursor: pointer;
}
.feed-stage {
  position: absolute;
  inset: 0;
  overflow: hidden;
  background: #000;
}
.feed-stage:focus-visible {
  outline: 2px solid var(--reader-bone);
  outline-offset: -4px;
}
@media (min-width: 900px) {
  .feed-stage {
    top: 50%;
    right: auto;
    bottom: auto;
    left: 50%;
    width: min(100vw, calc(100dvh * var(--stage-ratio, 0.5625)));
    height: min(100dvh, calc(100vw / var(--stage-ratio, 0.5625)));
    transform: translate(-50%, -50%);
    transition:
      width 220ms ease,
      height 220ms ease;
  }
}
.feed-frame {
  position: absolute;
  inset: 0;
  overflow: hidden;
  background: #000;
  backface-visibility: hidden;
  will-change: transform;
}
.feed-frame.is-touch-dragging {
  transition: none;
}
.feed-frame.is-touch-settling {
  transition: transform 220ms cubic-bezier(0.22, 0.72, 0.24, 1);
}
.feed-preview {
  pointer-events: none;
}
.feed-media {
  position: absolute;
  inset: 0;
  display: block;
  width: 100%;
  height: 100%;
  user-select: none;
}
.feed-media.is-video {
  object-fit: contain;
}
.feed-media.is-image {
  object-fit: contain;
  z-index: 1;
}
.feed-backdrop {
  position: absolute;
  inset: -8%;
  width: 116%;
  height: 116%;
  object-fit: cover;
  filter: blur(26px) brightness(0.46);
  transform: scale(1.06);
}
.feed-slide-up-enter-active,
.feed-slide-up-leave-active,
.feed-slide-down-enter-active,
.feed-slide-down-leave-active {
  transition: transform 320ms cubic-bezier(0.22, 0.72, 0.24, 1);
}
.feed-slide-up-enter-from,
.feed-slide-down-leave-to {
  transform: translate3d(0, 100%, 0);
}
.feed-slide-up-leave-to,
.feed-slide-down-enter-from {
  transform: translate3d(0, -100%, 0);
}
.feed-scrim {
  position: absolute;
  inset: 0;
  z-index: 2;
  pointer-events: none;
  background:
    linear-gradient(transparent 50%, #000000d9 86%, #000000f2 100%),
    linear-gradient(#000000b8 0%, #000000b8 8%, transparent 24%);
}
.feed-top {
  position: absolute;
  z-index: 3;
  top: calc(10px + env(safe-area-inset-top));
  right: 10px;
  left: 10px;
  display: flex;
  align-items: center;
  gap: 8px;
  color: #fff;
  text-shadow:
    0 1px 2px #000c,
    0 0 12px #0009;
}
.feed-top-spacer {
  flex: 1;
}
.feed-top-button {
  display: grid;
  flex: none;
  place-items: center;
  width: 44px;
  height: 44px;
  padding: 0;
  color: #fff;
  background: none;
  border: 0;
  text-shadow:
    0 1px 2px #000c,
    0 0 12px #0009;
}
.feed-top-button:disabled {
  opacity: 0.42;
}
.feed-counter {
  color: #ffffffd9;
  font-size: 11px;
  font-variant-numeric: tabular-nums;
  letter-spacing: 0.08em;
}
.feed-counter b {
  color: #fff;
  font-size: 13px;
  font-weight: 500;
}
.feed-rail {
  position: absolute;
  z-index: 3;
  right: 10px;
  bottom: calc(138px + env(safe-area-inset-bottom));
  display: flex;
  flex-direction: column;
  align-items: center;
  gap: 22px;
  color: #fff;
}
.feed-rail-button {
  display: flex;
  flex-direction: column;
  align-items: center;
  justify-content: center;
  min-width: 48px;
  min-height: 48px;
  padding: 0;
  color: #fff;
  background: none;
  border: 0;
  text-shadow:
    0 1px 2px #000c,
    0 0 12px #0009;
}
.feed-rail-button :deep(svg) {
  filter: drop-shadow(0 1px 8px #000c);
}
.feed-rail-button.is-on :deep(svg) {
  fill: #f2f0ec;
  stroke: #f2f0ec;
}
.feed-rail-button:disabled {
  opacity: 0.42;
}
.feed-caption {
  position: absolute;
  z-index: 3;
  right: 82px;
  bottom: calc(50px + env(safe-area-inset-bottom));
  left: 16px;
  color: #fff;
  text-shadow:
    0 1px 2px #000c,
    0 0 12px #0009;
}
.feed-caption b {
  display: block;
  overflow: hidden;
  font-size: 15px;
  font-weight: 500;
  letter-spacing: 0.02em;
  white-space: nowrap;
  text-overflow: ellipsis;
}
.feed-caption p {
  margin: 6px 0 0;
  color: #ffffffe6;
  font-size: 12.5px;
  line-height: 1.5;
  letter-spacing: 0.03em;
}
.feed-caption small {
  display: block;
  margin-top: 6px;
  color: #ffffffb3;
  font-size: 11px;
  letter-spacing: 0.06em;
}
@media (max-width: 899px) {
  /* 横屏视频在竖屏里 letterbox 时，把文案锚回画面底边，而不是沉到屏幕底部。 */
  .feed-caption {
    bottom: max(calc(50px + env(safe-area-inset-bottom)), calc(var(--video-content-inset, 0px) - 86px));
  }
}
.feed-progress-wrap {
  position: absolute;
  z-index: 4;
  right: 0;
  bottom: env(safe-area-inset-bottom);
  left: 0;
  height: 44px;
}
.feed-dots {
  position: absolute;
  z-index: 4;
  right: 0;
  bottom: calc(10px + env(safe-area-inset-bottom));
  left: 0;
  display: flex;
  justify-content: center;
  gap: 6px;
}
.feed-dots i {
  width: 4px;
  height: 4px;
  background: #ffffff4d;
}
.feed-dots i.on {
  background: #f2f0ec;
}
.feed-play {
  position: absolute;
  z-index: 3;
  top: 50%;
  left: 50%;
  display: grid;
  place-items: center;
  width: 72px;
  height: 72px;
  padding: 0;
  color: #f2f0ec;
  background: none;
  border: 0;
  filter: drop-shadow(0 2px 8px #000c) drop-shadow(0 0 2px #000);
  transform: translate(-50%, -50%);
}
.feed-play :deep(svg) {
  fill: #f2f0ec;
  stroke: #f2f0ec;
}
.feed-burst {
  position: absolute;
  z-index: 5;
  color: #f2f0ec;
  transform: translate(-50%, -50%);
  animation: feed-burst 520ms ease-out forwards;
  pointer-events: none;
}
.feed-burst :deep(svg) {
  fill: #f2f0ec;
  stroke: #f2f0ec;
  filter: drop-shadow(0 2px 16px #0009);
}
.feed-buffering {
  position: absolute;
  z-index: 3;
  top: 50%;
  left: 50%;
  display: grid;
  place-items: center;
  width: 44px;
  height: 44px;
  transform: translate(-50%, -50%);
}
.feed-buffering span {
  width: 28px;
  height: 28px;
  border: 2px solid #ffffffa6;
  border-top-color: #f2f0ec;
  border-radius: 50%;
  animation: feed-spin 720ms linear infinite;
}
.feed-error {
  position: absolute;
  z-index: 3;
  top: 50%;
  left: 50%;
  display: grid;
  justify-items: center;
  gap: 14px;
  width: min(320px, 86vw);
  padding: 24px;
  color: #f2f0ec;
  background: #0b0b0aee;
  border: 1px solid #ffffff24;
  transform: translate(-50%, -50%);
  text-align: center;
}
.feed-error p {
  margin: 0;
  font-size: 12.5px;
  letter-spacing: 0.06em;
  line-height: 1.8;
}
.feed-error-actions {
  display: flex;
  flex-wrap: wrap;
  justify-content: center;
  gap: 8px;
}
.feed-cue,
.feed-notice,
.feed-save-error {
  position: absolute;
  z-index: 5;
  left: 50%;
  max-width: min(420px, calc(100% - 32px));
  padding: 8px 12px;
  color: #fff;
  background: #000000b3;
  font-size: 11px;
  letter-spacing: 0.06em;
  text-align: center;
  transform: translateX(-50%);
}
.feed-cue {
  top: calc(64px + env(safe-area-inset-top));
}
.feed-notice,
.feed-save-error {
  top: calc(104px + env(safe-area-inset-top));
  display: flex;
  align-items: center;
  gap: 8px;
}
.feed-save-error {
  top: calc(148px + env(safe-area-inset-top));
}
.feed-toast-action {
  display: inline-flex;
  align-items: center;
  min-height: 44px;
  padding: 0 8px;
  color: #f2f0ec;
  background: none;
  border: 0;
  font-size: 11px;
  text-decoration: underline;
  text-underline-offset: 3px;
}
.feed-preload {
  position: absolute;
  width: 1px;
  height: 1px;
  opacity: 0;
  pointer-events: none;
}
.feed-state {
  display: flex;
  flex-direction: column;
  align-items: center;
  justify-content: center;
  gap: 16px;
  min-height: 100dvh;
  padding: 32px;
  color: #f2f0ec;
  text-align: center;
}
.feed-state p {
  max-width: 440px;
  margin: 0;
  font-family: var(--reader-display-font);
  font-size: 18px;
  letter-spacing: 0.1em;
  line-height: 1.8;
}
.feed-state-button {
  min-height: 44px;
  padding: 0 18px;
  color: #0b0b0a;
  background: #f2f0ec;
  border: 0;
  font-size: 12px;
  letter-spacing: 0.12em;
}
.feed-state-button.is-quiet {
  color: #f2f0ec;
  background: none;
  border: 1px solid #ffffff24;
}
.feed-sheet {
  position: fixed;
  inset: auto 0 0;
  width: min(100%, 560px);
  max-width: 100%;
  margin: 0 auto;
  padding: 0;
  color: #f2f0ec;
  background: #111110f7;
  border: 1px solid #ffffff1f;
  border-bottom: 0;
  border-radius: 0;
  padding-bottom: max(0px, env(safe-area-inset-bottom));
}
.feed-sheet :deep(header) {
  height: 54px;
  margin: 0;
  padding: 0 20px;
  border-bottom: 1px solid #ffffff12;
}
.feed-sheet :deep(h2) {
  font-family: var(--reader-display-font);
  font-size: 15px;
  font-weight: 400;
  letter-spacing: 0.12em;
}
.feed-sheet :deep(.app-button) {
  border-radius: 0;
}
.feed-speeds {
  display: grid;
  grid-template-columns: repeat(5, minmax(0, 1fr));
  gap: 8px;
  padding: 18px 20px;
}
.feed-speeds button {
  height: 48px;
  color: var(--reader-tool);
  background: #171716;
  border: 1px solid #ffffff1a;
  font-size: 12px;
  font-variant-numeric: tabular-nums;
}
.feed-speeds button.on {
  color: #0b0b0a;
  background: #f2f0ec;
  border-color: #f2f0ec;
}
@keyframes feed-spin {
  to {
    transform: rotate(360deg);
  }
}
@keyframes feed-burst {
  0% {
    opacity: 0;
    transform: translate(-50%, -50%) scale(0.35);
  }
  22% {
    opacity: 1;
    transform: translate(-50%, -50%) scale(1.12);
  }
  100% {
    opacity: 0;
    transform: translate(-50%, -50%) scale(1.28);
  }
}
@media (max-width: 899px) {
  .feed-sheet {
    width: 100%;
    max-width: 100%;
    margin: 0;
    border-right: 0;
    border-left: 0;
  }
}
@media (prefers-reduced-motion: reduce) {
  .feed-slide-up-enter-active,
  .feed-slide-up-leave-active,
  .feed-slide-down-enter-active,
  .feed-slide-down-leave-active,
  .feed-frame.is-touch-settling,
  .feed-burst {
    transition: none;
    animation: none;
  }
}
</style>
