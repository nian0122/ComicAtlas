<script setup lang="ts">
import { ref, watch } from 'vue'
import { AppButton } from '@/shared/ui/button'
import ReadingIcon from './ReadingIcon.vue'

const props = defineProps<{ src: string; preload: 'metadata' | 'none' }>()
const version = ref(0),
  error = ref(''),
  playing = ref(false),
  video = ref<HTMLVideoElement>()
watch(
  () => props.src,
  () => {
    error.value = ''
    playing.value = false
    version.value++
  },
)
function toggle() {
  const element = video.value
  if (!element) return
  if (element.paused) {
    void element.play().catch(() => {
      error.value = '当前浏览器无法播放此视频，可在管理端转为浏览器支持的格式后重试。'
    })
    return
  }
  element.pause()
}
function fail(event: Event) {
  const code = (event.target as HTMLVideoElement).error?.code
  error.value =
    code === 3 || code === 4
      ? '当前浏览器无法播放此视频，可在管理端转为浏览器支持的格式后重试。'
      : '视频加载失败，请检查连接后重试。'
}
function retry() {
  error.value = ''
  version.value++
}
</script>
<template>
  <div class="reading-video">
    <template v-if="!error">
      <video
        ref="video"
        :key="version"
        :src="src"
        :preload="preload"
        playsinline
        aria-label="章节视频"
        @click="toggle"
        @play="playing = true"
        @pause="playing = false"
        @ended="playing = false"
        @error="fail"
      />
      <button
        type="button"
        class="reading-video-toggle"
        :class="{ 'is-playing': playing }"
        :aria-label="playing ? '暂停视频' : '播放视频'"
        @click.stop="toggle"
      >
        <ReadingIcon :name="playing ? 'pause' : 'play'" :size="playing ? 18 : 26" />
      </button>
    </template>
    <div v-else class="reading-video-error" role="alert">
      <p>{{ error }}</p>
      <AppButton size="sm" @click="retry">重新加载视频</AppButton>
    </div>
  </div>
</template>
<style scoped>
.reading-video {
  position: relative;
  width: 100%;
  background: #0b0b0a;
}
.reading-video video {
  display: block;
  width: 100%;
  max-height: 100dvh;
  background: #0b0b0a;
  object-fit: contain;
}
.reading-video-toggle {
  position: absolute;
  top: 50%;
  left: 50%;
  display: grid;
  place-items: center;
  width: 72px;
  height: 72px;
  padding: 0;
  color: #141311;
  background: #f2f0ec;
  border: 0;
  border-radius: 0;
  cursor: pointer;
  transform: translate(-50%, -50%);
  transition:
    width 160ms ease,
    height 160ms ease,
    background 160ms ease,
    transform 160ms ease;
  box-shadow: 0 1px 18px #00000059;
}
.reading-video-toggle.is-playing {
  top: auto;
  right: 12px;
  bottom: 12px;
  left: auto;
  width: 44px;
  height: 44px;
  color: #f2f0ec;
  background: #0e0e0dcc;
  border: 1px solid #ffffff33;
  transform: none;
  box-shadow: none;
}
.reading-video-toggle:focus-visible {
  outline: 2px solid #f2f0ec;
  outline-offset: 3px;
}
.reading-video-error {
  min-height: 220px;
  padding: 28px;
  display: flex;
  flex-direction: column;
  align-items: center;
  justify-content: center;
  text-align: center;
  gap: 15px;
  background: #0e0e0d;
  color: #8e8b86;
  font-size: 13px;
  line-height: 1.8;
}
.reading-video-error p {
  max-width: 420px;
  margin: 0;
}
@media (prefers-reduced-motion: reduce) {
  .reading-video-toggle {
    transition: none;
  }
}
</style>
