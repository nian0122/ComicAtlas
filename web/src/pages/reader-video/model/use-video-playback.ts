import { onBeforeUnmount, ref, type ComputedRef } from 'vue'
import { seekTarget } from '../model/feed'

/** 播放器元素与播放状态：视频事件、进度拖动、倍速与缓冲。 */
export function useVideoPlayback(currentVideo: ComputedRef<boolean>) {
  const video = ref<HTMLVideoElement>(),
    isPlaying = ref(false),
    muted = ref(true),
    isBuffering = ref(false),
    mediaError = ref(''),
    currentTime = ref(0),
    duration = ref(0),
    videoRatio = ref(0),
    playbackRate = ref(1),
    speedOpen = ref(false),
    isSeeking = ref(false),
    imageVersion = ref(0)
  let playToken = 0,
    bufferingTimer: ReturnType<typeof setTimeout> | undefined,
    resumeAfterSeek = false

  function resetMediaState(): void {
    playToken++
    isPlaying.value = false
    mediaError.value = ''
    currentTime.value = 0
    duration.value = 0
    videoRatio.value = 0
    isSeeking.value = false
    resumeAfterSeek = false
    imageVersion.value = 0
    clearBuffering()
    isBuffering.value = currentVideo.value
  }
  function clearBuffering(): void {
    clearTimeout(bufferingTimer)
    bufferingTimer = undefined
    isBuffering.value = false
  }
  function attachVideo(element: unknown): void {
    if (element instanceof HTMLVideoElement) {
      video.value = element
      return
    }
    if (video.value && !video.value.isConnected) video.value = undefined
  }
  async function playCurrent(): Promise<void> {
    if (!currentVideo.value) return
    const element = video.value
    if (!element) return
    const token = ++playToken
    element.muted = muted.value
    element.playbackRate = playbackRate.value
    mediaError.value = ''
    try {
      await element.play()
    } catch (reason: unknown) {
      if (token !== playToken || element !== video.value) return
      if (reason instanceof DOMException && ['NotAllowedError', 'AbortError'].includes(reason.name)) return
      mediaError.value = '视频无法播放，请重试'
    }
  }
  function pauseCurrent(): void {
    playToken++
    video.value?.pause()
  }
  function stopCurrent(): void {
    playToken++
    const element = video.value
    if (!element) return
    element.pause()
    element.removeAttribute('src')
    element.load()
    video.value = undefined
  }
  function togglePlayback(): void {
    const element = video.value
    if (!element) return
    if (element.paused) void playCurrent()
    else {
      playToken++
      element.pause()
    }
  }
  function toggleMute(): void {
    muted.value = !muted.value
    if (video.value) video.value.muted = muted.value
  }
  function onLoadedMetadata(event: Event): void {
    const element = event.currentTarget
    if (!(element instanceof HTMLVideoElement) || element !== video.value) return
    if (Number.isFinite(element.duration)) duration.value = element.duration
    if (element.videoWidth > 0 && element.videoHeight > 0) videoRatio.value = element.videoWidth / element.videoHeight
  }
  function onTimeUpdate(event: Event): void {
    const element = event.currentTarget
    if (!(element instanceof HTMLVideoElement) || element !== video.value) return
    clearBuffering()
    if (Number.isFinite(element.duration) && element.duration > 0) duration.value = element.duration
    currentTime.value = element.currentTime
  }
  function onVideoPlay(event: Event): void {
    if (event.currentTarget !== video.value) return
    isPlaying.value = true
    clearBuffering()
  }
  function onVideoPause(event: Event): void {
    if (event.currentTarget !== video.value) return
    isPlaying.value = false
    clearBuffering()
  }
  function onVideoEnded(event: Event): void {
    if (event.currentTarget !== video.value) return
    void playCurrent()
  }
  function onVideoError(event: Event): void {
    if (event.currentTarget !== video.value) return
    clearBuffering()
    isPlaying.value = false
    mediaError.value = '视频无法播放，请重试'
  }
  function onVideoLoadStart(event: Event): void {
    if (event.currentTarget !== video.value) return
    isBuffering.value = true
  }
  function onVideoWaiting(event: Event): void {
    const element = event.currentTarget
    if (!(element instanceof HTMLVideoElement) || element !== video.value) return
    clearTimeout(bufferingTimer)
    bufferingTimer = setTimeout(() => {
      if (element === video.value && !element.paused) isBuffering.value = true
    }, 160)
  }
  function onVideoCanPlay(): void {
    clearBuffering()
  }
  function retryMedia(): void {
    mediaError.value = ''
    if (!currentVideo.value) {
      imageVersion.value++
      return
    }
    video.value?.load()
    void playCurrent()
  }
  function onSeekStart(): void {
    resumeAfterSeek = isPlaying.value
    if (resumeAfterSeek) pauseCurrent()
    isSeeking.value = true
    clearBuffering()
  }
  function onSeekInput(event: Event): void {
    const value = Number((event.target as HTMLInputElement).value)
    currentTime.value = value
    if (video.value) video.value.currentTime = value
  }
  function onSeekEnd(): void {
    isSeeking.value = false
    if (resumeAfterSeek) void playCurrent()
    resumeAfterSeek = false
  }
  function seekBy(delta: number): void {
    const element = video.value
    if (!element || duration.value <= 0) return
    const target = seekTarget(element.currentTime, delta, duration.value)
    element.currentTime = target
    currentTime.value = target
  }
  function onSeekKeydown(event: KeyboardEvent): void {
    if (event.key !== 'ArrowLeft' && event.key !== 'ArrowRight') return
    event.preventDefault()
    event.stopPropagation()
    seekBy((event.key === 'ArrowRight' ? 1 : -1) * (event.shiftKey ? 10 : 5))
  }
  function openSpeed(): void {
    speedOpen.value = true
  }
  function closeSpeed(): void {
    speedOpen.value = false
  }
  function selectRate(rate: number): void {
    playbackRate.value = rate
    if (video.value) video.value.playbackRate = rate
    closeSpeed()
  }
  onBeforeUnmount(() => clearTimeout(bufferingTimer))

  return {
    video,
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
    resetMediaState,
    clearBuffering,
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
    onSeekKeydown,
    openSpeed,
    closeSpeed,
    selectRate,
  }
}
