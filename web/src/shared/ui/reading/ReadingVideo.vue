<script setup lang="ts">
import { computed, onBeforeUnmount, onMounted, ref, watch } from 'vue'
import { videoErrorMessage } from '@/shared/lib/media-error'
import { clearVideoPosition, recallVideoPosition, rememberVideoPosition } from '@/shared/lib/video-position-memory'
import { formatTime } from '@/shared/lib/video-time'
import { AppButton } from '@/shared/ui/button'
import ReadingIcon from './ReadingIcon.vue'
import VideoSeekBar from './VideoSeekBar.vue'

const props = withDefaults(
  defineProps<{
    src: string
    preload: 'metadata' | 'none'
    /** 页面进入视口；离开视口时暂停，避免滚走后声音继续。 */
    visible?: boolean
    /** 视频页高于视口：播放键跟随视口中心，不随页高掉出首屏。 */
    tall?: boolean
    /**
     * 点视频面即播放/暂停。分页模式下画面触区属于阅读器（侧边翻页、中央唤出），
     * 只保留播放键，避免整块视频面吞掉翻页手势。
     */
    tapToPlay?: boolean
    /** 当前页：连续滚动只为正在读的视频页常驻控制层，避免多页同时挂一条。 */
    active?: boolean
    /** 分页模式：控制层是页面家具，需要跟随阅读器底栏让位。 */
    paged?: boolean
    /** 视频所在页的页码，用于给读屏用户提供章节内位置。 */
    pageNumber?: number
  }>(),
  { tapToPlay: true, active: true, pageNumber: undefined },
)
const emit = defineEmits<{ toggle: []; open: [] }>()
const version = ref(0),
  error = ref(''),
  playing = ref(false),
  video = ref<HTMLVideoElement>(),
  root = ref<HTMLElement>(),
  barRoot = ref<HTMLElement>()
const currentTime = ref(0),
  duration = ref(0),
  muted = ref(false),
  seeking = ref(false),
  barOpen = ref(false),
  hovering = ref(false),
  focused = ref(false),
  loading = ref(true),
  buffering = ref(false),
  hint = ref(false)
let resumeAfterSeek = false,
  retryAt = 0,
  restored = false,
  lastRemembered = 0,
  hideTimer: ReturnType<typeof setTimeout> | undefined,
  hintDelay: ReturnType<typeof setTimeout> | undefined,
  hintTimer: ReturnType<typeof setTimeout> | undefined
const barOpenNow = computed(() => barOpen.value && props.visible !== false)
const barHidden = computed(() => !barOpenNow.value)
const timeLabel = computed(() =>
  duration.value > 0 ? `${formatTime(currentTime.value)} / ${formatTime(duration.value)}` : '--:--',
)
const videoLabel = computed(() => (props.pageNumber ? `第 ${props.pageNumber} 页 · 视频` : '章节视频'))

function clearHide() {
  clearTimeout(hideTimer)
  hideTimer = undefined
}
/** 播放中 2.5s 后收起；暂停、悬停、焦点、拖动进度时保持可见。 */
function scheduleHide() {
  clearHide()
  if (!playing.value || hovering.value || focused.value || seeking.value) return
  hideTimer = setTimeout(hideBar, 2500)
}
function showBar() {
  barOpen.value = true
  scheduleHide()
}
/** 控制条常驻 DOM，只收起可见性；焦点还在条内时交给阅读器根节点，避免掉到 body。 */
function hideBar() {
  if (barRoot.value?.contains(document.activeElement)) {
    document.querySelector<HTMLElement>('.cinema-reader')?.focus({ preventScroll: true })
  }
  barOpen.value = false
  clearHide()
}
const HINT_KEY = 'comicatlas.web.reader.video-hint.v1'
function dismissHint() {
  clearTimeout(hintDelay)
  clearTimeout(hintTimer)
  hint.value = false
}
/** 首次进入视频页给一次入口提示，之后只靠控制条常驻的「阅读工具栏」按钮。 */
function maybeShowHint() {
  if (hint.value || hintDelay || !props.active || props.visible === false || error.value) return
  try {
    if (localStorage.getItem(HINT_KEY)) return
  } catch {
    return
  }
  hintDelay = setTimeout(() => {
    hintDelay = undefined
    if (!props.active || props.visible === false || error.value) return
    try {
      localStorage.setItem(HINT_KEY, '1')
    } catch {
      /* 存储不可用时提示只显示这一次，不阻断播放。 */
    }
    hint.value = true
    hintTimer = setTimeout(() => {
      hint.value = false
    }, 5200)
  }, 500)
}
/** 控制层只属于当前视频页；暂停时默认露出，播放时让位给画面。 */
function syncBar() {
  if (error.value || props.visible === false) {
    hideBar()
    return
  }
  if (!playing.value && props.active) {
    barOpen.value = true
    clearHide()
    return
  }
  if (!playing.value && !hovering.value && !focused.value) {
    hideBar()
    return
  }
  scheduleHide()
}
watch([() => props.src, () => props.active, () => props.visible, playing, error], syncBar, { immediate: true })

watch(
  () => props.src,
  (src, previous) => {
    if (previous && previous !== src) rememberVideoPosition(previous, currentTime.value)
    error.value = ''
    playing.value = false
    seeking.value = false
    resumeAfterSeek = false
    currentTime.value = 0
    duration.value = 0
    loading.value = true
    buffering.value = false
    retryAt = 0
    restored = false
    lastRemembered = 0
    barOpen.value = false
    dismissHint()
    version.value++
    syncBar()
  },
)
watch([() => props.active, () => props.visible], () => maybeShowHint())
watch(
  () => props.visible,
  (visible) => {
    if (visible === false) pause()
  },
)
onBeforeUnmount(() => {
  clearHide()
  dismissHint()
  window.removeEventListener('keydown', onKeydown)
  if (currentTime.value > 0 && (duration.value <= 0 || currentTime.value < duration.value - 1))
    rememberVideoPosition(props.src, currentTime.value)
  else clearVideoPosition(props.src)
  pause()
})

/** 视频页的播放/暂停快捷键：Space 仍属于阅读器工具栏，K 只作用于当前视频页。 */
function onKeydown(event: KeyboardEvent) {
  if (!props.active || props.visible === false || error.value || event.repeat) return
  if (event.defaultPrevented || event.ctrlKey || event.metaKey || event.altKey) return
  if (event.key.toLowerCase() !== 'k') return
  const target = event.target
  if (target instanceof Element && target.closest('input, textarea, select, dialog')) return
  event.preventDefault()
  toggle()
}
onMounted(() => {
  window.addEventListener('keydown', onKeydown)
  maybeShowHint()
})

function pause() {
  const element = video.value
  if (element && !element.paused) element.pause()
}
function playVideo() {
  const element = video.value
  if (!element) return
  element.muted = muted.value
  void element.play().catch((reason: unknown) => {
    if (reason instanceof DOMException && ['NotAllowedError', 'AbortError'].includes(reason.name)) return
    retryAt = element.currentTime
    loading.value = false
    buffering.value = false
    dismissHint()
    error.value = videoErrorMessage(element.error)
  })
}
function toggle() {
  const element = video.value
  if (!element) return
  dismissHint()
  if (element.paused) playVideo()
  else element.pause()
  showBar()
}
function openChrome() {
  dismissHint()
  emit('open')
}
function surfaceClick() {
  if (props.tapToPlay) toggle()
}
function toggleMute() {
  dismissHint()
  muted.value = !muted.value
  if (video.value) video.value.muted = muted.value
  showBar()
}
function seekTo(value: number) {
  if (!Number.isFinite(value)) return
  const limit = duration.value > 0 ? duration.value : Number.POSITIVE_INFINITY
  const target = Math.min(limit, Math.max(0, value))
  currentTime.value = target
  if (video.value) video.value.currentTime = target
}
function onSeekStart() {
  resumeAfterSeek = playing.value
  if (resumeAfterSeek) pause()
  seeking.value = true
  dismissHint()
  clearHide()
  barOpen.value = true
}
function onSeekEnd() {
  seeking.value = false
  if (resumeAfterSeek) playVideo()
  resumeAfterSeek = false
  scheduleHide()
}
function onTimeUpdate(event: Event) {
  const element = event.currentTarget
  if (!(element instanceof HTMLVideoElement)) return
  currentTime.value = element.currentTime
  if (Math.abs(element.currentTime - lastRemembered) >= 1) {
    lastRemembered = element.currentTime
    rememberVideoPosition(props.src, element.currentTime)
  }
}
function onDuration(event: Event) {
  const element = event.currentTarget
  if (!(element instanceof HTMLVideoElement)) return
  if (!Number.isFinite(element.duration) || element.duration <= 0) return
  duration.value = element.duration
  loading.value = false
  // 重试时保留原来的播放位置，不把用户送回片头。
  if (retryAt > 0) {
    const target = Math.min(retryAt, element.duration)
    element.currentTime = target
    currentTime.value = target
    lastRemembered = target
    retryAt = 0
    restored = true
    return
  }
  if (restored) return
  restored = true
  const saved = recallVideoPosition(props.src)
  if (saved > 0 && saved < element.duration - 1) {
    element.currentTime = saved
    currentTime.value = saved
    lastRemembered = saved
  }
}
function onLoadedData() {
  loading.value = false
  buffering.value = false
}
function onPlaying() {
  playing.value = true
  loading.value = false
  buffering.value = false
}
function onWaiting() {
  if (!loading.value) buffering.value = true
}
function onPlay() {
  playing.value = true
}
function onPause() {
  playing.value = false
  buffering.value = false
  rememberVideoPosition(props.src, currentTime.value)
}
function onEnded() {
  playing.value = false
  buffering.value = false
  currentTime.value = duration.value
  clearVideoPosition(props.src)
}
function pointerEnter(event: PointerEvent) {
  if (event.pointerType !== 'mouse') return
  hovering.value = true
  showBar()
}
function pointerLeave(event: PointerEvent) {
  if (event.pointerType !== 'mouse') return
  // 竖长页的控制层被传送到视口底边：从画面移到控制层不算离开。
  const related = event.relatedTarget
  if (related instanceof Node && (root.value?.contains(related) || barRoot.value?.contains(related))) return
  hovering.value = false
  scheduleHide()
}
function focusIn(event: FocusEvent) {
  const target = event.target as HTMLElement | null
  // 鼠标点按钮不显示焦点环，也不应把控制层永久留住；键盘焦点才保持可见。
  if (!target?.matches?.(':focus-visible')) return
  focused.value = true
  showBar()
}
function focusOut(event: FocusEvent) {
  const related = event.relatedTarget
  if (related instanceof Node && (root.value?.contains(related) || barRoot.value?.contains(related))) return
  focused.value = false
  scheduleHide()
}
function fail(event: Event) {
  const element = event.target
  if (!(element instanceof HTMLVideoElement)) return
  retryAt = element.currentTime
  loading.value = false
  buffering.value = false
  dismissHint()
  error.value = videoErrorMessage(element.error)
}
function retry() {
  error.value = ''
  loading.value = true
  buffering.value = false
  version.value++
  syncBar()
}
/** 控制层自己消费指针与点击：分页两侧翻页、连续滚动唤出工具栏都不能从控制层穿透。 */
function stop(event: Event) {
  event.stopPropagation()
}
</script>
<template>
  <div
    ref="root"
    class="reading-video"
    :aria-busy="loading || buffering ? 'true' : undefined"
    @pointerenter="pointerEnter"
    @pointerleave="pointerLeave"
    @focusin="focusIn"
    @focusout="focusOut"
  >
    <template v-if="!error">
      <video
        ref="video"
        :key="version"
        :src="src"
        :preload="preload"
        :muted="muted"
        playsinline
        draggable="false"
        :aria-label="videoLabel"
        @click="surfaceClick"
        @play="onPlay"
        @pause="onPause"
        @playing="onPlaying"
        @waiting="onWaiting"
        @loadeddata="onLoadedData"
        @canplay="onLoadedData"
        @ended="onEnded"
        @timeupdate="onTimeUpdate"
        @loadedmetadata="onDuration"
        @durationchange="onDuration"
        @error="fail"
      />
      <div v-if="loading || buffering" class="reading-video-status" role="status" aria-live="polite">
        <span class="reading-video-squares" aria-hidden="true"><i /><i /><i /></span>
        <span>{{ buffering ? '缓冲中' : '视频载入中' }}</span>
      </div>
      <Teleport to=".cinema-reader" :disabled="!(tall && active)">
        <p
          v-if="hint"
          class="reading-video-hint"
          :class="{ 'is-fixed': tall && active, 'is-paged': paged }"
          role="status"
        >
          视频页 · 点画面播放，⋯ 打开阅读工具栏
        </p>
        <div
          class="reading-video-bar-wrap"
          :class="{ 'is-fixed': tall && active, 'is-paged': paged, 'is-open': barOpenNow }"
          :inert="barHidden"
          :aria-hidden="barHidden ? 'true' : undefined"
        >
          <div
            ref="barRoot"
            class="reading-video-bar"
            role="group"
            aria-label="视频控制"
            @pointerenter="pointerEnter"
            @pointerleave="pointerLeave"
            @focusin="focusIn"
            @focusout="focusOut"
            @pointerdown="stop"
            @click="stop"
          >
            <button
              type="button"
              class="reading-video-bar-button"
              :aria-label="playing ? '暂停视频' : '播放视频'"
              @click.stop="toggle"
            >
              <ReadingIcon :name="playing ? 'pause' : 'play'" :size="18" />
            </button>
            <span class="reading-video-time" aria-hidden="true">{{ timeLabel }}</span>
            <VideoSeekBar
              :current="currentTime"
              :duration="duration"
              label="播放进度"
              commit-on-release
              @seekstart="onSeekStart"
              @seek="seekTo"
              @seekend="onSeekEnd"
            />
            <button
              type="button"
              class="reading-video-bar-button"
              :aria-label="muted ? '开启声音' : '静音'"
              @click.stop="toggleMute"
            >
              <ReadingIcon :name="muted ? 'mute' : 'volume'" :size="18" />
            </button>
            <button
              type="button"
              class="reading-video-bar-button"
              aria-label="打开阅读工具栏"
              title="打开阅读工具栏"
              @click.stop="openChrome"
            >
              <ReadingIcon name="more" :size="18" />
            </button>
          </div>
        </div>
      </Teleport>
    </template>
    <div v-else class="reading-video-error" role="alert">
      <h2>视频无法播放</h2>
      <p>{{ error }}</p>
      <AppButton class="reading-video-retry" variant="primary" @click="retry">重试</AppButton>
    </div>
  </div>
</template>
<style scoped>
.reading-video {
  position: relative;
  width: 100%;
  height: 100%;
  background: #0b0b0a;
}
.reading-video video {
  display: block;
  width: 100%;
  height: 100%;
  background: #0b0b0a;
  object-fit: contain;
}
/* 控制层是页内幕布：暂停时出现，播放时收起；竖长页传送到视口底边，不被虚拟列表的滚动容器困住。 */
.reading-video-bar-wrap {
  position: absolute;
  right: 0;
  bottom: 0;
  left: 0;
  z-index: 3;
  height: 44px;
  opacity: 0;
  visibility: hidden;
  transition:
    opacity 160ms ease,
    visibility 0s linear 160ms;
  pointer-events: none;
}
.reading-video-bar-wrap.is-open {
  opacity: 1;
  visibility: visible;
  transition: opacity 160ms ease;
}
.reading-video-bar-wrap.is-fixed {
  position: fixed;
  z-index: 30;
  right: 0;
  bottom: calc(8px + env(safe-area-inset-bottom) + var(--reader-video-bar-inset, 0px));
  left: 0;
  display: flex;
  justify-content: center;
  height: 44px;
  padding: 0 max(0px, env(safe-area-inset-right)) 0 max(0px, env(safe-area-inset-left));
  box-sizing: border-box;
}
.reading-video-bar-wrap.is-fixed .reading-video-bar {
  position: relative;
  bottom: auto;
  left: auto;
  width: min(880px, 100%);
  transform: none;
}
.reading-video-bar {
  position: absolute;
  bottom: 0;
  left: 50%;
  display: flex;
  align-items: center;
  gap: 4px;
  width: min(880px, 100%);
  height: 44px;
  padding: 0 4px;
  background: rgba(11, 11, 10, 0.9);
  border-top: 1px solid #ffffff14;
  backdrop-filter: blur(14px);
  -webkit-backdrop-filter: blur(14px);
  transform: translateX(-50%);
  transition: bottom 160ms ease;
  pointer-events: auto;
}
/* 分页模式的控制层是页面家具：底栏或章末条出现时整体上移，保持可点。 */
.reading-video-bar-wrap.is-paged .reading-video-bar {
  bottom: var(--reader-video-bar-inset, 0px);
}
.reading-video-bar-button {
  display: grid;
  flex: none;
  place-items: center;
  width: 44px;
  height: 44px;
  padding: 0;
  color: var(--reader-bone, #f2f0ec);
  background: none;
  border: 0;
  cursor: pointer;
}
.reading-video-bar-button:hover {
  background: #ffffff0f;
}
.reading-video-bar-button:focus-visible {
  outline: 2px solid var(--reader-bone, #f2f0ec);
  outline-offset: -2px;
}
.reading-video-time {
  flex: none;
  padding: 0 6px;
  color: var(--reader-muted, #8e8b86);
  font-size: 11px;
  font-variant-numeric: tabular-nums;
  letter-spacing: 0.03em;
  white-space: nowrap;
}
.reading-video-status {
  position: absolute;
  top: 50%;
  left: 50%;
  z-index: 2;
  display: flex;
  align-items: center;
  gap: 9px;
  padding: 8px 12px;
  color: var(--reader-muted, #8e8b86);
  background: #0e0e0de6;
  border: 1px solid #ffffff1f;
  font-size: 11px;
  letter-spacing: 0.14em;
  transform: translate(-50%, -50%);
  pointer-events: none;
}
.reading-video-squares {
  display: flex;
  gap: 4px;
}
.reading-video-squares i {
  width: 3px;
  height: 3px;
  background: var(--reader-bone, #f2f0ec);
  opacity: 0.35;
  animation: reading-video-pulse 900ms ease-in-out infinite;
}
.reading-video-squares i:nth-child(2) {
  animation-delay: 120ms;
}
.reading-video-squares i:nth-child(3) {
  animation-delay: 240ms;
}
@keyframes reading-video-pulse {
  0%,
  100% {
    opacity: 0.25;
  }
  50% {
    opacity: 1;
  }
}
.reading-video-hint {
  position: absolute;
  left: 50%;
  bottom: calc(var(--reader-video-bar-inset, 0px) + 56px);
  z-index: 31;
  max-width: min(560px, calc(100% - 24px));
  margin: 0;
  padding: 8px 12px;
  color: var(--reader-bone, #f2f0ec);
  background: #0e0e0de6;
  border: 1px solid #ffffff1f;
  font-size: 11.5px;
  line-height: 1.6;
  letter-spacing: 0.05em;
  text-align: center;
  transform: translateX(-50%);
  pointer-events: none;
}
.reading-video-hint.is-fixed {
  position: fixed;
  bottom: calc(8px + env(safe-area-inset-bottom) + var(--reader-video-bar-inset, 0px) + 56px);
}
.reading-video-error {
  position: absolute;
  inset: 0;
  display: flex;
  flex-direction: column;
  align-items: center;
  justify-content: center;
  gap: 14px;
  padding: 28px;
  background: #0e0e0d;
  color: var(--reader-muted, #8e8b86);
  font-size: 13px;
  line-height: 1.8;
  text-align: center;
}
.reading-video-error h2 {
  margin: 0;
  color: var(--reader-bone, #f2f0ec);
  font-family: var(--reader-display-font);
  font-size: 24px;
  font-weight: 400;
  letter-spacing: 0.12em;
}
.reading-video-error p {
  max-width: 420px;
  margin: 0;
  font-size: 12.5px;
}
.reading-video-retry {
  min-height: 46px;
  padding: 0 28px;
  color: #0b0b0a;
  background: var(--reader-bone, #f2f0ec);
  border: 0;
  border-radius: 0;
  font-size: 13px;
  letter-spacing: 0.08em;
}
.reading-video-retry:hover {
  background: #ffffff;
}
.reading-video-retry:focus-visible {
  outline: 2px solid var(--reader-bone, #f2f0ec);
  outline-offset: 3px;
}
@media (prefers-reduced-motion: reduce) {
  .reading-video-bar-wrap,
  .reading-video-bar-wrap.is-open,
  .reading-video-bar,
  .reading-video-hint {
    transition: none;
  }
  .reading-video-squares i {
    animation: none;
    opacity: 0.7;
  }
}
</style>
