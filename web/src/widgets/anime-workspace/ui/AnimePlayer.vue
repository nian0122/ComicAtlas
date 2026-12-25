<script setup lang="ts">
import { computed, onBeforeUnmount, onMounted, ref, watch } from 'vue'
import {
  Captions,
  CaptionsOff,
  Maximize,
  Minimize,
  Pause,
  PictureInPicture2,
  Play,
  RotateCcw,
  RotateCw,
  Volume1,
  Volume2,
  VolumeX,
} from '@lucide/vue'
import '@videojs/html/i18n'
import '@videojs/html/i18n/locales/zh-CN/register'
import '@videojs/html/video/player'
import '@videojs/html/ui/captions-button'
import '@videojs/html/ui/captions-radio-group'
import '@videojs/html/ui/container'
import '@videojs/html/ui/controls'
import '@videojs/html/ui/controls-backdrop'
import '@videojs/html/ui/controls-content'
import '@videojs/html/ui/controls-group'
import '@videojs/html/ui/fullscreen-button'
import '@videojs/html/ui/gesture'
import '@videojs/html/ui/hotkey'
import '@videojs/html/ui/menu'
import '@videojs/html/ui/menu-content'
import '@videojs/html/ui/menu-item-indicator'
import '@videojs/html/ui/menu-radio-item'
import '@videojs/html/ui/mute-button'
import '@videojs/html/ui/pip-button'
import '@videojs/html/ui/play-button'
import '@videojs/html/ui/playback-rate-button'
import '@videojs/html/ui/playback-rate-radio-group'
import '@videojs/html/ui/seek-button'
import '@videojs/html/ui/seek-indicator'
import '@videojs/html/ui/seek-indicator-value'
import '@videojs/html/ui/slider-buffer'
import '@videojs/html/ui/slider-fill'
import '@videojs/html/ui/slider-preview'
import '@videojs/html/ui/slider-thumb'
import '@videojs/html/ui/slider-track'
import '@videojs/html/ui/slider-value'
import '@videojs/html/ui/status-announcer'
import '@videojs/html/ui/time'
import '@videojs/html/ui/time-group'
import '@videojs/html/ui/time-slider'
import '@videojs/html/ui/volume-indicator'
import '@videojs/html/ui/volume-indicator-fill'
import '@videojs/html/ui/volume-indicator-value'
import '@videojs/html/ui/volume-slider'
import {
  animeApi,
  createProgressReporter,
  safePlaybackUrl,
  subtitleTrackLabel,
  type AnimePlaybackSession,
  type AnimeProgressItem,
  type PlaybackClock,
  type ProgressReporter,
} from '@/entities/anime'
import { attachHls } from '@/shared/media/hls'
import { AppButton } from '@/shared/ui/button'
import { createPlaybackController } from '../model/playback-session'
import type { AnimeSurface } from '../model/surface'
import './anime-player.css'

const props = withDefaults(
  defineProps<{
    session: AnimePlaybackSession | null
    title: string
    episodeName?: string
    candidateName?: string
    loading?: boolean
    error?: string
    notice?: string
    canRetry?: boolean
    playbackVersion?: number
    sourceId?: string
    workUrl?: string
    episodeKey?: string
    episodeOrdinal?: number
    startPositionMs?: number
    surface?: AnimeSurface
  }>(),
  {
    episodeName: '',
    candidateName: '',
    loading: false,
    error: '',
    notice: '',
    canRetry: false,
    playbackVersion: 0,
    sourceId: '',
    workUrl: '',
    episodeKey: '',
    episodeOrdinal: -1,
    startPositionMs: 0,
    surface: 'management',
  },
)
const reader = computed(() => props.surface === 'reader')
const emit = defineEmits<{ failed: [message: string]; retry: []; completed: [progress: AnimeProgressItem] }>()

const videoRef = ref<HTMLVideoElement | null>(null)
const mediaError = ref('')
const mediaLoading = ref(false)

const contextKey = computed(() => `${props.sourceId}\u0000${props.workUrl}\u0000${props.episodeKey}`)
let appliedPositionKey = ''

function playbackClock(): PlaybackClock | null {
  const video = videoRef.value
  if (!video) return null
  return { currentTime: video.currentTime, duration: video.duration }
}

/** 每个剧集上下文独立上报：保存闭包固定剧集身份，切换剧集时旧进度不会写到新剧集。 */
function buildReporter(): ProgressReporter {
  const sourceId = props.sourceId
  const workUrl = props.workUrl
  const episodeKey = props.episodeKey
  const episodeTitle = props.episodeName.trim()
  const episodeOrdinal = props.episodeOrdinal >= 0 ? props.episodeOrdinal : undefined
  return createProgressReporter(async (input, options) => {
    if (!sourceId || !workUrl || !episodeKey) return
    const saved = await animeApi.saveProgress(
      {
        sourceId,
        url: workUrl,
        episodeKey,
        ...(episodeTitle ? { episodeTitle } : {}),
        ...(episodeOrdinal !== undefined ? { episodeOrdinal } : {}),
        ...input,
      },
      options.keepalive,
    )
    if (saved.completed) emit('completed', saved)
  })
}

let reporter = buildReporter()

watch(
  contextKey,
  () => {
    const clock = playbackClock()
    void reporter.dispose(clock ?? undefined)
    reporter = buildReporter()
    appliedPositionKey = ''
  },
  { flush: 'sync' },
)

/** 与共享 HLS 适配层协作：播放器只管理原生/HLS 生命周期与错误上报，失败回退由工作区模型决策。 */
const controller = createPlaybackController({
  attachHls: (video, url, callbacks) => attachHls(video, url, callbacks),
  onError: (message) => {
    mediaError.value = message
    mediaLoading.value = false
    emit('failed', message)
  },
})

watch(
  [() => props.session, () => props.playbackVersion],
  ([next], [previous]) => {
    if (previous && !next) {
      const clock = playbackClock()
      if (clock) void reporter.flush(clock, { keepalive: false })
    }
    mediaError.value = ''
    mediaLoading.value = Boolean(next)
    if (next && videoRef.value) controller.load(videoRef.value, next)
    else controller.clear()
  },
  { immediate: true, flush: 'post' },
)

function onVisibilityChange() {
  if (document.visibilityState === 'hidden') flushOnLeave()
}
function onPageHide() {
  flushOnLeave()
}
function flushOnLeave() {
  const clock = playbackClock()
  if (clock) void reporter.flush(clock, { keepalive: true })
}
onMounted(() => {
  document.addEventListener('visibilitychange', onVisibilityChange)
  window.addEventListener('pagehide', onPageHide)
})
onBeforeUnmount(() => {
  document.removeEventListener('visibilitychange', onVisibilityChange)
  window.removeEventListener('pagehide', onPageHide)
  const clock = playbackClock()
  void reporter.dispose(clock ?? undefined)
  controller.destroy()
})

const resolvedUrl = computed(() => (props.session ? (safePlaybackUrl(props.session.playbackUrl) ?? '') : ''))
const subtitleTracks = computed(() =>
  (props.session?.subtitles ?? [])
    .map((subtitle, index) => {
      if (subtitle.format !== 'vtt') return null
      const url = safePlaybackUrl(subtitle.url)
      if (!url) return null
      return { url, lang: subtitle.lang?.trim() || 'und', label: subtitleTrackLabel(subtitle.lang, index) }
    })
    .filter((track): track is { url: string; lang: string; label: string } => track !== null),
)
const displayError = computed(() => (props.loading ? '' : props.error || mediaError.value))
const slateState = computed(() => {
  if (displayError.value) return '放映受阻'
  if (props.session) return props.loading ? '正在接通放映机' : '正在放映'
  return props.loading ? '正在准备' : '等待开场'
})
const protocolLabel = computed(() => (props.session ? (props.session.protocol === 'hls' ? 'HLS' : '文件') : ''))
const showBuffering = computed(() =>
  Boolean(props.session && !displayError.value && (props.loading || mediaLoading.value)),
)
const metaLine = computed(() =>
  [props.episodeName, props.candidateName ? `当前线路：${props.candidateName}` : ''].filter(Boolean).join(' · '),
)

function onMediaReady() {
  mediaLoading.value = false
}
function onWaiting() {
  if (props.session && !displayError.value) mediaLoading.value = true
}
function onVideoElementError() {
  mediaLoading.value = false
}
function onLoadedMetadata() {
  const video = videoRef.value
  if (!video) return
  const startMs = props.startPositionMs
  if (startMs > 0 && appliedPositionKey !== contextKey.value) {
    const target = startMs / 1000
    const duration = video.duration
    video.currentTime = Number.isFinite(duration) && duration > 0 ? Math.min(target, duration) : target
  }
  appliedPositionKey = contextKey.value
}
function onPlayEvent() {
  const clock = playbackClock()
  if (clock) reporter.onPlay(clock)
}
function onTimeUpdateEvent() {
  const clock = playbackClock()
  if (clock) reporter.onTimeUpdate(clock)
}
function onPauseEvent() {
  const clock = playbackClock()
  if (clock) reporter.onPause(clock)
}
function onSeekedEvent() {
  const clock = playbackClock()
  if (clock) reporter.onSeeked(clock)
}
function onEndedEvent() {
  const clock = playbackClock()
  if (clock) reporter.onEnded(clock)
}
</script>

<template>
  <section
    class="anime-player"
    :class="{
      'anime-player--reader': reader,
      'anime-player--blocked': Boolean(displayError),
      'anime-player--ready': Boolean(session),
    }"
    data-testid="anime-player"
    :data-protocol="session?.protocol ?? ''"
    :data-src="resolvedUrl"
  >
    <div class="anime-player-frame anime-screen-surface">
      <header class="anime-player-slate">
        <span class="anime-player-state" :class="{ 'is-live': session && !displayError }">
          <i class="anime-player-lamp" aria-hidden="true" />
          <span>{{ slateState }}</span>
        </span>
        <div class="anime-player-copy">
          <h3 :title="title">{{ title }}</h3>
          <p v-if="metaLine" class="anime-player-meta" data-testid="anime-player-meta">{{ metaLine }}</p>
        </div>
        <span v-if="protocolLabel" class="anime-player-protocol" aria-label="播放协议">{{ protocolLabel }}</span>
      </header>

      <div class="anime-player-stage">
        <media-i18n v-if="session" lang="zh-CN" class="anime-player-i18n">
          <video-player class="anime-player-video-player">
            <media-container class="anime-player-surface" :inert="Boolean(displayError)">
              <video
                v-if="session"
                ref="videoRef"
                class="anime-player-video"
                playsinline
                preload="metadata"
                data-testid="anime-video"
                :data-protocol="session.protocol"
                :data-src="resolvedUrl"
                :aria-label="`${title}${episodeName ? ' ' + episodeName : ''} 播放器`"
                @loadeddata="onMediaReady"
                @loadedmetadata="onLoadedMetadata"
                @canplay="onMediaReady"
                @playing="onMediaReady"
                @play="onPlayEvent"
                @timeupdate="onTimeUpdateEvent"
                @pause="onPauseEvent"
                @seeked="onSeekedEvent"
                @ended="onEndedEvent"
                @waiting="onWaiting"
                @error="onVideoElementError"
              >
                <track
                  v-for="(track, index) in subtitleTracks"
                  :key="track.url"
                  kind="subtitles"
                  :src="track.url"
                  :srclang="track.lang"
                  :label="track.label"
                  :default="index === 0"
                />
              </video>

              <!-- 暂歇时只留一枚镜头盖：再点即回到放映。 -->
              <media-play-button class="anime-player-big-play" data-testid="anime-player-big-play">
                <Play class="anime-player-icon anime-player-icon--play" :size="30" :stroke-width="1.6" />
                <Pause class="anime-player-icon anime-player-icon--pause" :size="30" :stroke-width="1.6" />
                <RotateCcw class="anime-player-icon anime-player-icon--replay" :size="27" :stroke-width="1.6" />
              </media-play-button>

              <media-controls class="anime-player-controls">
                <media-controls-backdrop class="anime-player-controls-backdrop" aria-hidden="true" />
                <media-controls-content class="anime-player-controls-content">
                  <div class="anime-player-osd" aria-hidden="true">
                    <p class="anime-player-osd-title">{{ title }}</p>
                    <p v-if="episodeName" class="anime-player-osd-meta">
                      {{ episodeName }}
                      <template v-if="candidateName"> · {{ candidateName }}</template>
                    </p>
                  </div>

                  <div class="anime-player-rail">
                    <media-time-slider
                      class="anime-player-time-slider"
                      data-testid="anime-player-progress"
                      label="播放进度"
                      pause-on-drag
                    >
                      <media-slider-track class="anime-player-slider-track">
                        <media-slider-buffer class="anime-player-slider-buffer" />
                        <media-slider-fill class="anime-player-slider-fill" />
                      </media-slider-track>
                      <media-slider-thumb class="anime-player-slider-thumb anime-player-time-thumb" />
                      <media-slider-preview class="anime-player-slider-preview" overflow="clamp">
                        <media-slider-value type="pointer" class="anime-player-slider-value" />
                      </media-slider-preview>
                    </media-time-slider>
                  </div>

                  <media-controls-group class="anime-player-control-row" aria-label="播放控制">
                    <div class="anime-player-control-cluster">
                      <media-play-button
                        class="anime-player-control anime-player-play"
                        data-testid="anime-player-toggle"
                      >
                        <Play class="anime-player-icon anime-player-icon--play" :size="19" :stroke-width="1.8" />
                        <Pause class="anime-player-icon anime-player-icon--pause" :size="19" :stroke-width="1.8" />
                        <RotateCcw class="anime-player-icon anime-player-icon--replay" :size="18" :stroke-width="1.8" />
                      </media-play-button>
                      <media-seek-button
                        :seconds.prop="-10"
                        class="anime-player-control anime-player-seek"
                        data-testid="anime-player-back"
                      >
                        <RotateCcw :size="19" :stroke-width="1.7" />
                        <span class="anime-player-skip-value" aria-hidden="true">10</span>
                      </media-seek-button>
                      <media-seek-button
                        :seconds.prop="10"
                        class="anime-player-control anime-player-seek"
                        data-testid="anime-player-forward"
                      >
                        <RotateCw :size="19" :stroke-width="1.7" />
                        <span class="anime-player-skip-value" aria-hidden="true">10</span>
                      </media-seek-button>
                      <media-time-group class="anime-player-time-display" data-testid="anime-player-time">
                        <media-time type="current" class="anime-player-time-current" />
                        <span class="anime-player-time-slash" aria-hidden="true">/</span>
                        <media-time type="duration" class="anime-player-time-duration" />
                      </media-time-group>
                    </div>

                    <div class="anime-player-control-cluster anime-player-control-cluster--secondary">
                      <media-playback-rate-button
                        class="anime-player-control anime-player-rate"
                        data-testid="anime-player-rate"
                        commandfor="anime-player-speed-menu"
                        rates="0.5 0.75 1 1.25 1.5 2"
                      />
                      <media-captions-button
                        class="anime-player-control anime-player-captions"
                        data-testid="anime-player-captions"
                        menu-for="anime-player-captions-menu"
                      >
                        <Captions class="anime-player-icon anime-player-caption-on" :size="20" :stroke-width="1.7" />
                        <CaptionsOff
                          class="anime-player-icon anime-player-caption-off"
                          :size="20"
                          :stroke-width="1.7"
                        />
                      </media-captions-button>
                      <div class="anime-player-volume">
                        <media-mute-button
                          class="anime-player-control anime-player-mute"
                          data-testid="anime-player-mute"
                        >
                          <VolumeX
                            class="anime-player-icon anime-player-vol-icon anime-player-vol-off"
                            :size="20"
                            :stroke-width="1.7"
                          />
                          <Volume1
                            class="anime-player-icon anime-player-vol-icon anime-player-vol-low"
                            :size="20"
                            :stroke-width="1.7"
                          />
                          <Volume2
                            class="anime-player-icon anime-player-vol-icon anime-player-vol-high"
                            :size="20"
                            :stroke-width="1.7"
                          />
                        </media-mute-button>
                        <media-volume-slider class="anime-player-volume-slider" label="音量">
                          <media-slider-track class="anime-player-slider-track anime-player-volume-track">
                            <media-slider-fill class="anime-player-slider-fill" />
                          </media-slider-track>
                          <media-slider-thumb class="anime-player-slider-thumb anime-player-volume-thumb" />
                        </media-volume-slider>
                      </div>
                      <media-pip-button class="anime-player-control anime-player-pip" data-testid="anime-player-pip">
                        <PictureInPicture2 :size="20" :stroke-width="1.7" />
                      </media-pip-button>
                      <media-fullscreen-button
                        class="anime-player-control anime-player-fullscreen"
                        data-testid="anime-player-fullscreen"
                      >
                        <Maximize class="anime-player-icon anime-player-icon--enter" :size="20" :stroke-width="1.7" />
                        <Minimize class="anime-player-icon anime-player-icon--exit" :size="20" :stroke-width="1.7" />
                      </media-fullscreen-button>
                    </div>
                  </media-controls-group>
                </media-controls-content>
              </media-controls>

              <media-menu
                id="anime-player-speed-menu"
                class="anime-player-menu anime-player-menu--rate"
                side="top"
                align="end"
                boundary="viewport"
              >
                <media-menu-content class="anime-player-menu-content">
                  <media-playback-rate-radio-group
                    class="anime-player-radio-group"
                    label="播放速度"
                    rates="0.5 0.75 1 1.25 1.5 2"
                  />
                </media-menu-content>
              </media-menu>
              <media-menu
                id="anime-player-captions-menu"
                class="anime-player-menu anime-player-menu--captions"
                side="top"
                align="end"
                boundary="viewport"
              >
                <media-menu-content class="anime-player-menu-content">
                  <media-captions-radio-group class="anime-player-radio-group" label="字幕" />
                </media-menu-content>
              </media-menu>

              <media-hotkey keys="Space" action="togglePaused" />
              <media-hotkey keys="k" action="togglePaused" />
              <media-hotkey keys="m" action="toggleMuted" />
              <media-hotkey keys="f" action="toggleFullscreen" />
              <media-hotkey keys="c" action="toggleSubtitles" />
              <media-hotkey keys="i" action="togglePictureInPicture" />
              <media-hotkey keys="ArrowLeft" action="seekStep" value="-10" />
              <media-hotkey keys="j" action="seekStep" value="-10" />
              <media-hotkey keys="ArrowRight" action="seekStep" value="10" />
              <media-hotkey keys="l" action="seekStep" value="10" />
              <media-hotkey keys="ArrowUp" action="volumeStep" value="0.05" />
              <media-hotkey keys="ArrowDown" action="volumeStep" value="-0.05" />
              <media-hotkey keys="0-9" action="seekToPercent" />

              <media-gesture type="tap" action="togglePaused" pointer="mouse" region="center" />
              <media-gesture type="tap" action="toggleControls" pointer="touch" />
              <media-gesture type="doubletap" action="seekStep" value="-10" region="left" />
              <media-gesture type="doubletap" action="toggleFullscreen" region="center" />
              <media-gesture type="doubletap" action="seekStep" value="10" region="right" />

              <media-seek-indicator class="anime-player-seek-indicator" aria-hidden="true">
                <media-seek-indicator-value />
              </media-seek-indicator>
              <media-volume-indicator class="anime-player-volume-indicator" aria-hidden="true">
                <media-volume-indicator-fill class="anime-player-volume-indicator-fill">
                  <media-volume-indicator-value />
                </media-volume-indicator-fill>
              </media-volume-indicator>
              <media-status-announcer class="anime-player-announcer" />
            </media-container>
          </video-player>
        </media-i18n>

        <div v-if="displayError" class="anime-player-error" role="alert" data-testid="anime-player-error">
          <p>{{ displayError }}</p>
          <AppButton
            v-if="canRetry"
            variant="primary"
            size="sm"
            data-testid="anime-player-retry"
            @click="emit('retry')"
          >
            重试
          </AppButton>
        </div>
        <p v-else-if="!session" class="anime-player-standby" role="status" data-testid="anime-player-loading">
          <span v-if="props.loading" class="anime-player-spinner" aria-hidden="true" />
          {{ props.loading ? '正在接通放映机，准备播放…' : '从剧集排期选择一集开场。' }}
        </p>
        <p v-else-if="showBuffering" class="anime-player-buffering" role="status">
          <span class="anime-player-spinner" aria-hidden="true" />
          视频载入中…
        </p>
      </div>

      <p v-if="notice" class="anime-player-notice" role="status" data-testid="anime-playback-notice">{{ notice }}</p>
    </div>
  </section>
</template>
