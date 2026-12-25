import {
  bufferFeature,
  controlsFeature,
  createPlayer,
  errorFeature,
  fullscreenFeature,
  pipFeature,
  playbackFeature,
  playbackRateFeature,
  sourceFeature,
  timeFeature,
  volumeFeature,
} from '@videojs/html'

/**
 * 站内共用的 Video.js 10 播放器内核。
 * 阅读器、短视频与管理端预览共用同一份功能组合；不加载字幕、清晰度与直播等未使用能力。
 */
const { PlayerElement } = createPlayer({
  features: [
    playbackFeature,
    playbackRateFeature,
    volumeFeature,
    timeFeature,
    sourceFeature,
    bufferFeature,
    errorFeature,
    fullscreenFeature,
    pipFeature,
    controlsFeature,
  ],
})

if (typeof customElements !== 'undefined' && !customElements.get('ca-video-player')) {
  customElements.define('ca-video-player', PlayerElement)
}
