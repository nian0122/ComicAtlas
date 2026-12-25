import { computed, onBeforeUnmount, ref, type ComputedRef, type Ref } from 'vue'
import { useVideoJsPlayback } from '@/shared/media/videojs-playback'
import { readPlaybackRate, writePlaybackRate, type PlaybackRate } from './playback-rate'

/**
 * 短视频播放适配层：共享 Video.js 播放器负责播放、暂停、音量、时间与错误状态，
 * 这里只叠加短视频特有的倍速记忆、自动连播、宽高比与失败后原位置重试。
 */
export function useVideoPlayback(currentVideo: ComputedRef<boolean>, player: Ref<HTMLElement | null | undefined>) {
  const videoRatio = ref(0),
    speedOpen = ref(false),
    imageVersion = ref(0)
  let resumeAt = -1,
    retryPending = false

  function playCurrent(): Promise<void> {
    if (!currentVideo.value) return Promise.resolve()
    return playback.play()
  }

  const playback = useVideoJsPlayback(player, {
    muted: true,
    playbackRate: readPlaybackRate(),
    bufferingDelay: 160,
    bufferOnlyWhilePlaying: true,
    loadingOnLoadStart: true,
    onDuration: (element) => {
      if (element.videoWidth > 0 && element.videoHeight > 0) videoRatio.value = element.videoWidth / element.videoHeight
      if (!retryPending) return
      retryPending = false
      if (resumeAt > 0) {
        const limit = Number.isFinite(element.duration) && element.duration > 0 ? element.duration : resumeAt
        const target = Math.min(resumeAt, Math.max(0, limit - 0.5))
        playback.seekTo(target)
      }
      resumeAt = -1
      void playCurrent()
    },
    onEnded: () => void playCurrent(),
    onError: () => {
      retryPending = false
      resumeAt = -1
    },
  })

  const isBuffering = computed(() => playback.loading.value || playback.buffering.value)

  function resetMediaState(): void {
    playback.reset()
    videoRatio.value = 0
    imageVersion.value = 0
  }
  function retryMedia(): void {
    playback.error.value = ''
    if (!currentVideo.value) {
      imageVersion.value++
      return
    }
    const element = playback.video.value
    if (!element) return
    resumeAt = element.currentTime
    retryPending = true
    element.load()
  }
  function persistPlaybackRate(rate: PlaybackRate = playback.playbackRate.value): void {
    writePlaybackRate(rate)
  }
  function closeSpeed(): void {
    persistPlaybackRate()
    speedOpen.value = false
  }
  onBeforeUnmount(() => {
    persistPlaybackRate()
  })

  return {
    video: playback.video,
    isPlaying: playback.playing,
    muted: playback.muted,
    isBuffering,
    mediaError: playback.error,
    currentTime: playback.currentTime,
    duration: playback.duration,
    videoRatio,
    playbackRate: playback.playbackRate,
    speedOpen,
    isSeeking: playback.seeking,
    imageVersion,
    resetMediaState,
    clearBuffering: playback.clearBuffering,
    attachVideo: playback.attachVideo,
    playCurrent,
    pauseCurrent: playback.pause,
    stopCurrent: playback.stop,
    togglePlayback: playback.toggle,
    toggleMute: playback.toggleMute,
    onSeekStart: playback.beginSeek,
    onSeekInput: playback.seekTo,
    onSeekEnd: playback.endSeek,
    seekBy: playback.seekBy,
    retryMedia,
    openSpeed: () => {
      speedOpen.value = true
    },
    closeSpeed,
    setPlaybackRate: playback.setPlaybackRate,
    persistPlaybackRate,
  }
}
