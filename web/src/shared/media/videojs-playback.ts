import { onScopeDispose, ref, shallowRef, watch, type Ref } from 'vue'
import { videoErrorMessage } from '@/shared/lib/media-error'
import { seekTarget } from '@/shared/lib/video-time'
import './videojs-player'

export interface VideoJsPlaybackOptions {
  /** 初始静音状态；短视频默认静音，阅读器默认有声。 */
  muted?: boolean
  /** 初始播放倍速。 */
  playbackRate?: number
  /** waiting 后延迟进入缓冲态的毫秒数；0 表示立即。 */
  bufferingDelay?: number
  /** 只在媒体未暂停时于 waiting 后进入缓冲态。 */
  bufferOnlyWhilePlaying?: boolean
  /** loadstart 时回到载入态。 */
  loadingOnLoadStart?: boolean
  /** 元数据或时长有效时结束载入态。 */
  settleLoadingOnDuration?: boolean
  /** 元数据或时长更新完成后调用。 */
  onDuration?: (element: HTMLVideoElement) => void
  /** 播放时间同步后调用。 */
  onTimeUpdate?: (element: HTMLVideoElement) => void
  /** 原生暂停事件同步状态后调用。 */
  onPause?: () => void
  /** 播放结束、当前时间落到末尾后调用。 */
  onEnded?: () => void
  /** 媒体错误或 play() 失败并写入 error 后调用。 */
  onError?: (element: HTMLVideoElement, message: string) => void
}

interface PlaybackStoreState {
  paused: boolean
  ended: boolean
  currentTime: number
  duration: number
  muted: boolean
  playbackRate?: number
}
interface PlaybackStore {
  state: PlaybackStoreState
  target: unknown
  subscribe(callback: () => void): () => void
  play(): Promise<void>
  pause(): void
  setMuted(muted: boolean): boolean
  setPlaybackRate(rate: number): void
  dismissError?: () => void
}
export type VideoJsPlayerElement = HTMLElement & { store: PlaybackStore }

/**
 * 把共享 Video.js 播放器的状态与动作桥接给需要自定义交互层的界面。
 * 播放/暂停、音量、时长等以 Video.js store 为准；阅读器进度记忆、信息流循环与缓冲文案
 * 继续作为调用方的真实行为契约叠加在原生事件钩子上。
 */
export function useVideoJsPlayback<T extends HTMLElement | null | undefined>(
  player: Ref<T>,
  options: VideoJsPlaybackOptions = {},
) {
  const video = shallowRef<HTMLVideoElement>()
  const playing = ref(false)
  const muted = ref(options.muted ?? false)
  const currentTime = ref(0)
  const duration = ref(0)
  const loading = ref(true)
  const buffering = ref(false)
  const error = ref('')
  const seeking = ref(false)
  const playbackRate = ref(options.playbackRate ?? 1)
  let playToken = 0
  let bufferingTimer: ReturnType<typeof setTimeout> | undefined
  let resumeAfterSeek = false
  let store: PlaybackStore | null = null
  let unsubscribeStore: (() => void) | null = null
  let attachedVideo: HTMLVideoElement | null = null

  function clearBuffering(): void {
    clearTimeout(bufferingTimer)
    bufferingTimer = undefined
    buffering.value = false
  }
  function activeStore(): PlaybackStore | null {
    return store && store.target ? store : null
  }
  function syncFromState(forceTime = false): void {
    if (!store || !store.target) return
    const state = store.state
    playing.value = !state.paused && !error.value
    if (typeof state.muted === 'boolean') muted.value = state.muted
    if (typeof state.duration === 'number') {
      duration.value = Number.isFinite(state.duration) && state.duration > 0 ? state.duration : 0
    }
    if (forceTime && typeof state.currentTime === 'number') currentTime.value = state.currentTime
  }
  function bindPlayer(element: T | null | undefined): void {
    unsubscribeStore?.()
    unsubscribeStore = null
    store = null
    if (!element) return
    const next = (element as VideoJsPlayerElement).store
    if (!next) return
    store = next
    unsubscribeStore = next.subscribe(() => syncFromState())
    queueMicrotask(() => {
      syncFromState(true)
      if (typeof requestAnimationFrame === 'function') requestAnimationFrame(() => syncFromState(true))
    })
  }
  function target(event: Event): HTMLVideoElement | null {
    const element = event.currentTarget
    return element && element === video.value ? (element as HTMLVideoElement) : null
  }
  function fail(element: HTMLVideoElement, message: string): void {
    loading.value = false
    clearBuffering()
    playing.value = false
    error.value = message
    options.onError?.(element, message)
  }
  async function play(): Promise<void> {
    const element = video.value
    if (!element) return
    const token = ++playToken
    const active = activeStore()
    error.value = ''
    element.muted = muted.value
    if (active) active.setPlaybackRate(playbackRate.value)
    else element.playbackRate = playbackRate.value
    try {
      const started = active ? active.play() : element.play()
      syncFromState()
      await started
      syncFromState()
    } catch (reason: unknown) {
      if (token !== playToken || element !== video.value) return
      if (reason instanceof DOMException && ['NotAllowedError', 'AbortError'].includes(reason.name)) return
      fail(
        element,
        reason instanceof DOMException && reason.name === 'NotSupportedError'
          ? videoErrorMessage({ code: 4 } as MediaError)
          : videoErrorMessage(element.error),
      )
    }
  }
  function pause(): void {
    playToken++
    const active = activeStore()
    if (active) {
      active.pause()
      syncFromState()
      return
    }
    if (video.value && !video.value.paused) video.value.pause()
  }
  function stop(): void {
    playToken++
    const element = video.value
    if (!element) return
    const active = activeStore()
    if (active) active.pause()
    else element.pause()
    element.removeAttribute('src')
    element.load()
    video.value = undefined
    clearBuffering()
  }
  function toggle(): void {
    const element = video.value
    if (!element) return
    if (element.paused) void play()
    else pause()
  }
  function toggleMute(): void {
    const active = activeStore()
    if (active) {
      muted.value = active.setMuted(!muted.value)
      return
    }
    muted.value = !muted.value
    if (video.value) video.value.muted = muted.value
  }
  function seekTo(value: number): void {
    if (!Number.isFinite(value)) return
    const limit = duration.value > 0 ? duration.value : Number.POSITIVE_INFINITY
    const next = Math.min(limit, Math.max(0, value))
    currentTime.value = next
    if (video.value) video.value.currentTime = next
  }
  function beginSeek(): void {
    resumeAfterSeek = playing.value
    if (resumeAfterSeek) pause()
    seeking.value = true
    clearBuffering()
  }
  function endSeek(): void {
    seeking.value = false
    if (resumeAfterSeek) void play()
    resumeAfterSeek = false
  }
  function seekBy(delta: number): void {
    const element = video.value
    if (!element || duration.value <= 0) return
    seekTo(seekTarget(element.currentTime, delta, duration.value))
  }
  function setPlaybackRate(rate: number): void {
    playbackRate.value = rate
    const active = activeStore()
    if (active) active.setPlaybackRate(rate)
    else if (video.value) video.value.playbackRate = rate
  }
  function reset(): void {
    playToken++
    playing.value = false
    error.value = ''
    currentTime.value = 0
    duration.value = 0
    seeking.value = false
    resumeAfterSeek = false
    clearBuffering()
    loading.value = true
  }
  function beginLoad(): void {
    playToken++
    playing.value = false
    error.value = ''
    seeking.value = false
    resumeAfterSeek = false
    clearBuffering()
    loading.value = true
    store?.dismissError?.()
  }
  function onMeta(event: Event): void {
    const element = target(event)
    if (!element) return
    if (Number.isFinite(element.duration) && element.duration > 0) {
      duration.value = element.duration
      if (options.settleLoadingOnDuration) loading.value = false
    }
    options.onDuration?.(element)
  }
  function onTime(event: Event): void {
    const element = target(event)
    if (!element) return
    clearBuffering()
    currentTime.value = element.currentTime
    if (Number.isFinite(element.duration) && element.duration > 0) duration.value = element.duration
    options.onTimeUpdate?.(element)
  }
  function onPlay(event: Event): void {
    if (!target(event)) return
    clearBuffering()
  }
  function onPlaying(event: Event): void {
    if (!target(event)) return
    loading.value = false
    clearBuffering()
    syncFromState(true)
  }
  function onPause(event: Event): void {
    if (!target(event)) return
    clearBuffering()
    options.onPause?.()
    syncFromState(true)
  }
  function onEnded(event: Event): void {
    const element = target(event)
    if (!element) return
    clearBuffering()
    currentTime.value = duration.value || element.currentTime
    options.onEnded?.()
    syncFromState(true)
  }
  function onWaiting(event: Event): void {
    const element = target(event)
    if (!element) return
    clearTimeout(bufferingTimer)
    const delay = options.bufferingDelay ?? 0
    if (delay <= 0) {
      if (!loading.value && (!options.bufferOnlyWhilePlaying || !element.paused)) buffering.value = true
      return
    }
    bufferingTimer = setTimeout(() => {
      if (element === video.value && (!options.bufferOnlyWhilePlaying || !element.paused)) buffering.value = true
    }, delay)
  }
  function onLoadStart(event: Event): void {
    if (!target(event)) return
    if (options.loadingOnLoadStart) loading.value = true
  }
  function onReady(event: Event): void {
    if (!target(event)) return
    loading.value = false
    clearBuffering()
  }
  function onError(event: Event): void {
    const element = target(event)
    if (!element) return
    fail(element, videoErrorMessage(element.error))
  }
  function attachNative(element: HTMLVideoElement | null | undefined): void {
    const next = element ?? null
    if (attachedVideo === next) return
    if (attachedVideo) {
      attachedVideo.removeEventListener('loadedmetadata', onMeta)
      attachedVideo.removeEventListener('durationchange', onMeta)
      attachedVideo.removeEventListener('timeupdate', onTime)
      attachedVideo.removeEventListener('play', onPlay)
      attachedVideo.removeEventListener('playing', onPlaying)
      attachedVideo.removeEventListener('pause', onPause)
      attachedVideo.removeEventListener('ended', onEnded)
      attachedVideo.removeEventListener('waiting', onWaiting)
      attachedVideo.removeEventListener('loadstart', onLoadStart)
      attachedVideo.removeEventListener('loadeddata', onReady)
      attachedVideo.removeEventListener('canplay', onReady)
      attachedVideo.removeEventListener('seeked', onReady)
      attachedVideo.removeEventListener('error', onError)
    }
    attachedVideo = next
    if (!next) return
    next.addEventListener('loadedmetadata', onMeta)
    next.addEventListener('durationchange', onMeta)
    next.addEventListener('timeupdate', onTime)
    next.addEventListener('play', onPlay)
    next.addEventListener('playing', onPlaying)
    next.addEventListener('pause', onPause)
    next.addEventListener('ended', onEnded)
    next.addEventListener('waiting', onWaiting)
    next.addEventListener('loadstart', onLoadStart)
    next.addEventListener('loadeddata', onReady)
    next.addEventListener('canplay', onReady)
    next.addEventListener('seeked', onReady)
    next.addEventListener('error', onError)
  }
  function attachVideo(element: unknown): void {
    if (typeof HTMLVideoElement !== 'undefined' && element instanceof HTMLVideoElement) {
      video.value = element
      return
    }
    if (video.value && !video.value.isConnected) video.value = undefined
  }

  watch(player, (element) => bindPlayer(element), { flush: 'sync' })
  watch(
    video,
    (element) => {
      attachNative(element)
      if (element) {
        queueMicrotask(() => syncFromState(true))
      }
    },
    { flush: 'sync' },
  )
  onScopeDispose(() => {
    clearTimeout(bufferingTimer)
    unsubscribeStore?.()
    attachNative(null)
  })

  return {
    video,
    playing,
    muted,
    currentTime,
    duration,
    loading,
    buffering,
    error,
    seeking,
    playbackRate,
    attachVideo,
    clearBuffering,
    play,
    pause,
    stop,
    toggle,
    toggleMute,
    seekTo,
    beginSeek,
    endSeek,
    seekBy,
    setPlaybackRate,
    reset,
    beginLoad,
  }
}
