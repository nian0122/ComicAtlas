<script setup lang="ts">
import '@videojs/html/i18n'
import '@videojs/html/i18n/locales/zh-CN/register'
import '@videojs/html/ui/buffering-indicator'
import '@videojs/html/ui/container'
import '@videojs/html/ui/fullscreen-button'
import '@videojs/html/ui/mute-button'
import '@videojs/html/ui/pip-button'
import '@videojs/html/ui/play-button'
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
import '@videojs/html/ui/volume-slider'
import ManagementIcon from './ManagementIcon.vue'
import '@/shared/media/videojs-player'

/*
 * 管理端视频预览的唯一实现入口：三处弹窗只提供地址与标题，
 * 播放状态、可访问控件、进度/音量滑轨、全屏与画中画都由最小 Video.js 播放器承担。
 * 控制条是压在画面下方的控制台，不用阅读端的玻璃/胶囊语言。
 */
withDefaults(defineProps<{ src: string; label?: string }>(), { label: '视频预览' })
const emit = defineEmits<{ failed: [] }>()

function onError() {
  emit('failed')
}
</script>
<template>
  <div class="mw-video-preview" data-testid="mw-video-preview">
    <media-i18n lang="zh-CN" class="mw-video-i18n">
      <ca-video-player class="mw-video-player">
        <media-container class="mw-video-frame">
          <div class="mw-video-stage">
            <video
              class="mw-video-element"
              :src="src"
              playsinline
              preload="metadata"
              draggable="false"
              :aria-label="label"
              @error="onError"
            />
            <media-play-button class="mw-video-big-play" data-testid="mw-video-big-play">
              <ManagementIcon class="mw-video-icon mw-video-play-icon" name="play" :size="24" />
              <ManagementIcon class="mw-video-icon mw-video-pause-icon" name="pause" :size="24" />
              <ManagementIcon class="mw-video-icon mw-video-replay-icon" name="replay" :size="22" />
            </media-play-button>
            <media-buffering-indicator class="mw-video-buffering">
              <span class="mw-video-spinner" aria-hidden="true" />
            </media-buffering-indicator>
          </div>
          <div class="mw-video-bar" role="group" aria-label="视频控制">
            <media-play-button class="mw-video-control mw-video-play-toggle" data-testid="mw-video-toggle">
              <ManagementIcon class="mw-video-icon mw-video-play-icon" name="play" :size="17" />
              <ManagementIcon class="mw-video-icon mw-video-pause-icon" name="pause" :size="17" />
              <ManagementIcon class="mw-video-icon mw-video-replay-icon" name="replay" :size="16" />
            </media-play-button>
            <media-time-group class="mw-video-time">
              <media-time type="current" />
              <span class="mw-video-time-separator" aria-hidden="true">/</span>
              <media-time type="duration" class="mw-video-duration" />
            </media-time-group>
            <media-time-slider class="mw-video-time-slider" data-testid="mw-video-progress" label="播放进度">
              <media-slider-track class="mw-video-track">
                <media-slider-buffer class="mw-video-buffer" />
                <media-slider-fill class="mw-video-fill" />
              </media-slider-track>
              <media-slider-thumb class="mw-video-thumb mw-video-time-thumb" />
              <media-slider-preview class="mw-video-slider-preview" overflow="clamp">
                <media-slider-value type="pointer" class="mw-video-slider-value" />
              </media-slider-preview>
            </media-time-slider>
            <media-mute-button class="mw-video-control mw-video-mute" data-testid="mw-video-mute">
              <ManagementIcon class="mw-video-icon mw-video-vol-off" name="volumeOff" :size="17" />
              <ManagementIcon class="mw-video-icon mw-video-vol-low" name="volumeLow" :size="17" />
              <ManagementIcon class="mw-video-icon mw-video-vol-high" name="volumeHigh" :size="17" />
            </media-mute-button>
            <media-volume-slider class="mw-video-volume-slider" label="音量">
              <media-slider-track class="mw-video-track mw-video-volume-track">
                <media-slider-fill class="mw-video-fill" />
              </media-slider-track>
              <media-slider-thumb class="mw-video-thumb mw-video-volume-thumb" />
            </media-volume-slider>
            <media-pip-button class="mw-video-control mw-video-pip" data-testid="mw-video-pip">
              <ManagementIcon class="mw-video-pip-icon" name="pip" :size="17" />
            </media-pip-button>
            <media-fullscreen-button class="mw-video-control mw-video-fullscreen" data-testid="mw-video-fullscreen">
              <ManagementIcon class="mw-video-icon mw-video-enter-icon" name="maximize" :size="17" />
              <ManagementIcon class="mw-video-icon mw-video-exit-icon" name="minimize" :size="17" />
            </media-fullscreen-button>
          </div>
          <media-status-announcer class="mw-video-announcer" />
        </media-container>
      </ca-video-player>
    </media-i18n>
  </div>
</template>
<style scoped>
.mw-video-preview {
  --mw-video-preview-max-height: 75dvh;
  --mw-video-bar-height: 46px;
  --mw-video-control-size: 34px;
  display: flex;
  flex-direction: column;
  width: 100%;
  min-width: 0;
  max-width: 100%;
  max-height: var(--mw-video-preview-max-height);
  margin-inline: auto;
  overflow: hidden;
  background: var(--atlas-bg, #080808);
  color: var(--atlas-text, #f5f5f5);
  border: 1px solid var(--atlas-line, #292929);
  border-radius: var(--atlas-radius-cover);
  box-sizing: border-box;
}
.mw-video-preview,
.mw-video-preview * {
  box-sizing: border-box;
}
.mw-video-preview [hidden] {
  display: none !important;
}
.mw-video-i18n,
.mw-video-player,
.mw-video-frame {
  display: flex;
  flex: 1 1 auto;
  flex-direction: column;
  width: 100%;
  min-width: 0;
  min-height: 0;
}
.mw-video-frame {
  position: relative;
}
.mw-video-stage {
  position: relative;
  display: flex;
  flex: 0 1 auto;
  align-items: center;
  justify-content: center;
  min-width: 0;
  min-height: 0;
  overflow: hidden;
  background: var(--atlas-bg, #080808);
}
.mw-video-element {
  display: block;
  width: 100%;
  height: auto;
  max-height: calc(var(--mw-video-preview-max-height) - var(--mw-video-bar-height) - 2px);
  background: #000;
  object-fit: contain;
}
.mw-video-frame:fullscreen {
  width: 100vw;
  height: 100vh;
  background: #000;
}
.mw-video-frame:fullscreen .mw-video-stage {
  flex: 1 1 auto;
  min-height: 0;
}
.mw-video-frame:fullscreen .mw-video-element {
  height: 100%;
  max-height: none;
}

/* ── 控制条：压印在画面下沿的一行管理端铭牌控件 ── */
.mw-video-bar {
  position: relative;
  z-index: 1;
  display: flex;
  flex: none;
  align-items: center;
  gap: 6px;
  height: var(--mw-video-bar-height);
  padding: 0 8px;
  background: var(--atlas-surface, #141414);
  border-top: 1px solid var(--atlas-line, #292929);
}
.mw-video-control {
  -webkit-appearance: none;
  appearance: none;
  display: inline-grid;
  flex: none;
  place-items: center;
  width: var(--mw-video-control-size);
  height: var(--mw-video-control-size);
  margin: 0;
  padding: 0;
  color: var(--atlas-muted, #b3b3b3);
  background: transparent;
  border: 0;
  border-radius: var(--atlas-radius-control);
  font: inherit;
  cursor: pointer;
  transition:
    background-color 160ms ease,
    color 160ms ease,
    opacity 160ms ease;
}
.mw-video-control:hover:not([disabled]):not([aria-disabled='true']) {
  color: var(--atlas-text, #f5f5f5);
  background: var(--atlas-control-fill-hover, #22262a);
}
.mw-video-control:active:not([disabled]):not([aria-disabled='true']) {
  background: var(--atlas-selected, #222);
}
.mw-video-control:focus-visible {
  outline: 2px solid var(--atlas-control-focus, #8b959f);
  outline-offset: 2px;
}
.mw-video-control[disabled],
.mw-video-control[aria-disabled='true'] {
  opacity: 0.42;
  cursor: not-allowed;
}
.mw-video-icon {
  display: none;
  flex: none;
}
.mw-video-big-play {
  position: absolute;
  top: 50%;
  left: 50%;
  z-index: 2;
  display: inline-grid;
  place-items: center;
  width: 52px;
  height: 52px;
  margin: 0;
  padding: 0;
  color: #fff;
  background: var(--atlas-accent, #e50914);
  border: 1px solid var(--atlas-accent, #e50914);
  border-radius: var(--atlas-radius-control);
  box-shadow: 0 8px 24px #00000073;
  cursor: pointer;
  transform: translate(-50%, -50%);
  transition:
    background-color 160ms ease,
    border-color 160ms ease;
}
.mw-video-big-play:hover {
  background: var(--atlas-accent-hover, #c90812);
  border-color: var(--atlas-accent-hover, #c90812);
}
.mw-video-big-play:focus-visible {
  outline: 2px solid var(--atlas-text, #f5f5f5);
  outline-offset: 3px;
}
.mw-video-big-play:not([data-paused]):not([data-ended]) {
  display: none;
}
.mw-video-big-play[data-paused]:not([data-ended]) .mw-video-play-icon,
.mw-video-play-toggle[data-paused]:not([data-ended]) .mw-video-play-icon,
.mw-video-big-play[data-ended] .mw-video-replay-icon,
.mw-video-play-toggle[data-ended] .mw-video-replay-icon,
.mw-video-big-play:not([data-paused]):not([data-ended]) .mw-video-pause-icon,
.mw-video-play-toggle:not([data-paused]):not([data-ended]) .mw-video-pause-icon {
  display: block;
}
.mw-video-mute[data-volume-level='off'] .mw-video-vol-off,
.mw-video-mute[data-volume-level='low'] .mw-video-vol-low,
.mw-video-mute[data-volume-level='medium'] .mw-video-vol-low,
.mw-video-mute[data-volume-level='high'] .mw-video-vol-high,
.mw-video-mute:not([data-volume-level]) .mw-video-vol-high {
  display: block;
}
.mw-video-fullscreen:not([data-fullscreen]) .mw-video-enter-icon,
.mw-video-fullscreen[data-fullscreen] .mw-video-exit-icon,
.mw-video-pip-icon {
  display: block;
}

/* ── 时间与滑轨：白色读数、细轨、矩形片门滑块 ── */
.mw-video-time {
  display: inline-flex;
  flex: none;
  align-items: center;
  gap: 3px;
  margin-right: 2px;
  color: var(--atlas-text, #f5f5f5);
  font-family: var(--atlas-mono, 'Cascadia Code', Consolas, monospace);
  font-size: 11px;
  line-height: 1;
  font-variant-numeric: tabular-nums;
  white-space: nowrap;
  pointer-events: none;
}
.mw-video-time media-time {
  display: inline-block;
}
.mw-video-time media-time[data-unavailable] {
  opacity: 0.55;
}
.mw-video-time-separator,
.mw-video-duration {
  color: var(--atlas-muted, #b3b3b3);
}
.mw-video-time-slider {
  position: relative;
  display: flex;
  flex: 1 1 auto;
  align-items: center;
  min-width: 48px;
  height: 32px;
  margin: 0 2px;
  color: var(--atlas-text, #f5f5f5);
  cursor: pointer;
  touch-action: none;
}
.mw-video-volume-slider {
  position: relative;
  display: flex;
  flex: none;
  align-items: center;
  width: 68px;
  height: 32px;
  margin: 0 4px 0 0;
  color: var(--atlas-text, #f5f5f5);
  cursor: pointer;
  touch-action: none;
}
.mw-video-time-slider:has(:focus-visible),
.mw-video-volume-slider:has(:focus-visible) {
  border-radius: 2px;
  outline: 2px solid var(--atlas-control-focus, #8b959f);
  outline-offset: 3px;
}
.mw-video-track {
  position: absolute;
  top: 50%;
  right: 0;
  left: 0;
  display: block;
  height: 3px;
  background: #ffffff2e;
  border-radius: 2px;
  transform: translateY(-50%);
}
.mw-video-buffer,
.mw-video-fill {
  position: absolute;
  inset-block: 0;
  left: 0;
  display: block;
  height: 100%;
  border-radius: inherit;
}
.mw-video-buffer {
  width: var(--media-slider-buffer);
  background: #ffffff4d;
}
.mw-video-fill {
  width: var(--media-slider-fill);
  background: var(--atlas-text, #f5f5f5);
}
.mw-video-volume-track {
  height: 2px;
}
.mw-video-time-slider[data-interactive] .mw-video-track {
  height: 5px;
}
.mw-video-volume-slider[data-interactive] .mw-video-volume-track {
  height: 4px;
}
.mw-video-thumb {
  position: absolute;
  top: 50%;
  display: block;
  pointer-events: none;
}
.mw-video-time-thumb {
  left: var(--media-slider-fill);
  width: 6px;
  height: 14px;
  background: var(--atlas-text, #f5f5f5);
  border-radius: 2px;
  box-shadow: 0 1px 4px #00000080;
  transform: translate(-50%, -50%) scaleY(0.72);
  transition: transform 160ms ease;
}
.mw-video-time-slider[data-interactive] .mw-video-time-thumb,
.mw-video-time-slider[data-dragging] .mw-video-time-thumb {
  transform: translate(-50%, -50%) scaleY(1);
}
.mw-video-time-slider[data-dragging] .mw-video-time-thumb {
  left: var(--media-slider-pointer);
}
.mw-video-time-slider[data-dragging] .mw-video-fill {
  width: var(--media-slider-pointer);
}
.mw-video-time-slider[data-seeking] .mw-video-fill {
  opacity: 0.82;
}
.mw-video-volume-thumb {
  left: var(--media-slider-fill);
  width: 8px;
  height: 8px;
  background: var(--atlas-text, #f5f5f5);
  border-radius: 2px;
  box-shadow: 0 1px 4px #00000080;
  transform: translate(-50%, -50%) scale(0.72);
  transition: transform 160ms ease;
}
.mw-video-volume-slider[data-interactive] .mw-video-volume-thumb {
  transform: translate(-50%, -50%) scale(1);
}
.mw-video-volume-slider[data-dragging] .mw-video-volume-thumb {
  left: var(--media-slider-pointer);
}
.mw-video-volume-slider[data-dragging] .mw-video-fill {
  width: var(--media-slider-pointer);
}
.mw-video-slider-preview {
  position: absolute;
  bottom: calc(100% + 4px);
  left: var(--media-slider-pointer);
  z-index: 2;
  display: flex;
  padding: 3px 6px;
  color: var(--atlas-text, #f5f5f5);
  background: var(--atlas-popup-fill, #1b1e22);
  border: 1px solid var(--atlas-popup-border, #454d56);
  border-radius: 4px;
  font-family: var(--atlas-mono, 'Cascadia Code', Consolas, monospace);
  font-size: 11px;
  line-height: 1.2;
  font-variant-numeric: tabular-nums;
  white-space: nowrap;
  opacity: 0;
  pointer-events: none;
  transform: translateX(-50%);
  transition: opacity 140ms ease;
}
.mw-video-time-slider[data-interactive] .mw-video-slider-preview,
.mw-video-time-slider[data-dragging] .mw-video-slider-preview {
  opacity: 1;
}
.mw-video-slider-value {
  display: block;
}

/* ── 缓冲指示与读屏状态 ── */
.mw-video-buffering {
  position: absolute;
  top: 50%;
  left: 50%;
  z-index: 3;
  display: grid;
  place-items: center;
  width: 44px;
  height: 44px;
  background: #141414e6;
  border: 1px solid var(--atlas-line, #292929);
  border-radius: var(--atlas-radius-control);
  opacity: 0;
  visibility: hidden;
  pointer-events: none;
  transform: translate(-50%, -50%);
  transition:
    opacity 140ms ease,
    visibility 0s linear 140ms;
}
.mw-video-buffering[data-visible] {
  opacity: 1;
  visibility: visible;
  transition: opacity 140ms ease;
}
.mw-video-spinner {
  width: 18px;
  height: 18px;
  border: 2px solid #ffffff40;
  border-top-color: var(--atlas-text, #f5f5f5);
  border-radius: 50%;
  animation: mw-video-spin 800ms linear infinite;
}
@keyframes mw-video-spin {
  to {
    transform: rotate(360deg);
  }
}
.mw-video-announcer {
  position: absolute;
  width: 1px;
  height: 1px;
  margin: -1px;
  padding: 0;
  overflow: hidden;
  white-space: nowrap;
  border: 0;
  clip: rect(0 0 0 0);
  clip-path: inset(50%);
}

@media (max-width: 600px) {
  .mw-video-volume-slider {
    display: none;
  }
  .mw-video-time {
    margin-right: 0;
  }
}
/* 窄屏先收起画中画与总时长，再按组件真实可用宽度让出进度条的伸展空间。 */
@media (max-width: 470px) {
  .mw-video-pip {
    display: none;
  }
}
@media (max-width: 385px) {
  .mw-video-duration,
  .mw-video-time-separator {
    display: none;
  }
}
@media (max-width: 360px) {
  .mw-video-bar {
    gap: 4px;
    padding: 0 6px;
  }
  .mw-video-time-slider {
    min-width: 32px;
    margin: 0;
  }
}
@media (max-width: 359px) {
  .mw-video-time {
    display: none;
  }
}
@media (pointer: coarse) {
  .mw-video-preview {
    --mw-video-bar-height: 52px;
    --mw-video-control-size: 44px;
  }
}
/* 触屏窄屏把时间读数让给进度条，保证三枚 44px 触控按钮之外仍有可拖动的轨道。 */
@media (max-width: 415px) and (pointer: coarse) {
  .mw-video-bar {
    gap: 4px;
    padding: 0 6px;
  }
  .mw-video-time {
    display: none;
  }
  .mw-video-time-slider {
    min-width: 32px;
    margin: 0;
  }
}
@media (prefers-reduced-motion: reduce) {
  .mw-video-control,
  .mw-video-big-play,
  .mw-video-buffering,
  .mw-video-time-thumb,
  .mw-video-volume-thumb,
  .mw-video-slider-preview,
  .mw-video-spinner {
    transition: none;
    animation: none;
  }
}
</style>
