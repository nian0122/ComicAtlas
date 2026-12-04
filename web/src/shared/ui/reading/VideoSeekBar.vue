<script setup lang="ts">
import { computed, ref } from 'vue'
import { formatTime, seekTarget } from '@/shared/lib/video-time'

/**
 * 视频进度：2px 轨道 + 44px 命中盒，外观由所在表面决定。
 * `center` 用于阅读器页底控制层，`bottom` 用于短视频贴屏幕底边。
 */
const props = withDefaults(
  defineProps<{
    current: number
    duration: number
    label?: string
    align?: 'center' | 'bottom'
    bubble?: boolean
    /** 拖动时只更新预览，松手才提交；阅读器视频使用，短视频仍即时跟手。 */
    commitOnRelease?: boolean
  }>(),
  { label: '播放进度', align: 'center', bubble: true, commitOnRelease: false },
)
const emit = defineEmits<{ seekstart: []; seek: [seconds: number]; seekend: [] }>()
const seeking = ref(false),
  draft = ref<number | null>(null)
const shown = computed(() => draft.value ?? props.current)
const ratio = computed(() => (props.duration > 0 ? Math.min(1, Math.max(0, shown.value / props.duration)) : 0))
const bubbleStyle = computed(() => ({
  left: `clamp(24px, ${ratio.value * 100}%, calc(100% - 24px))`,
}))

function start() {
  if (props.duration <= 0) return
  draft.value = null
  seeking.value = true
  emit('seekstart')
}
function input(event: Event) {
  const value = Number((event.target as HTMLInputElement).value)
  if (!Number.isFinite(value)) return
  if (props.commitOnRelease) {
    draft.value = value
    return
  }
  emit('seek', value)
}
function end() {
  if (!seeking.value && draft.value === null) return
  if (props.commitOnRelease && draft.value !== null) {
    const value = draft.value
    draft.value = null
    emit('seek', value)
  }
  seeking.value = false
  emit('seekend')
}
/** 键盘按 5 秒步进，Shift 按 10 秒；原生 range 的默认步进太细，对长视频不可用。 */
function keydown(event: KeyboardEvent) {
  if (props.duration <= 0) return
  if (event.key !== 'ArrowLeft' && event.key !== 'ArrowRight') return
  event.preventDefault()
  event.stopPropagation()
  draft.value = null
  const delta = (event.key === 'ArrowRight' ? 1 : -1) * (event.shiftKey ? 10 : 5)
  emit('seek', seekTarget(props.current, delta, props.duration))
}
</script>
<template>
  <div
    class="video-seek"
    :class="[`is-${align}`, { 'is-seeking': seeking }]"
    @pointerdown="start"
    @pointerup="end"
    @pointercancel="end"
  >
    <span class="video-seek-rail" aria-hidden="true"><i :style="{ width: `${ratio * 100}%` }" /></span>
    <input
      class="video-seek-input"
      type="range"
      min="0"
      :max="duration || 0"
      step="0.1"
      :value="shown"
      :disabled="duration <= 0"
      :aria-label="label"
      :aria-valuetext="duration > 0 ? `${formatTime(shown)} / ${formatTime(duration)}` : '--:--'"
      @input="input"
      @change="end"
      @blur="end"
      @keydown="keydown"
    />
    <span v-if="seeking && bubble" class="video-seek-bubble" :style="bubbleStyle">
      {{ formatTime(shown) }} / {{ formatTime(duration) }}
    </span>
  </div>
</template>
<style scoped>
.video-seek {
  position: relative;
  height: 44px;
  min-width: 64px;
  flex: 1 1 0;
  touch-action: none;
}
.video-seek-rail {
  position: absolute;
  right: 0;
  left: 0;
  height: 2px;
  /* 40% 骨白叠在幕布上约 3.4:1，保证 2px 未播放轨道达到非文本对比度。 */
  background: color-mix(in srgb, var(--reader-bone, #f2f0ec) 40%, transparent);
  pointer-events: none;
}
.video-seek.is-center .video-seek-rail {
  top: 21px;
}
.video-seek.is-bottom .video-seek-rail {
  bottom: 0;
}
.video-seek-rail i {
  display: block;
  height: 100%;
  background: var(--reader-bone, #f2f0ec);
}
/* 视觉轨道只有 2px，命中盒仍占满 44px；原生 range 只为语义与键盘保留。 */
.video-seek-input {
  appearance: none;
  position: absolute;
  inset: 0;
  display: block;
  width: 100%;
  height: 44px;
  margin: 0;
  padding: 0;
  background: transparent;
  cursor: pointer;
}
.video-seek-input::-webkit-slider-runnable-track {
  height: 44px;
  background: transparent;
}
.video-seek-input::-webkit-slider-thumb {
  appearance: none;
  width: 10px;
  height: 10px;
  margin-top: 17px;
  background: transparent;
  border: 0;
  border-radius: 0;
}
.video-seek-input::-moz-range-track {
  height: 44px;
  background: transparent;
}
.video-seek-input::-moz-range-progress {
  background: transparent;
}
.video-seek-input::-moz-range-thumb {
  width: 10px;
  height: 10px;
  background: transparent;
  border: 0;
  border-radius: 0;
}
.video-seek-input:focus-visible {
  outline: 2px solid var(--reader-bone, #f2f0ec);
  outline-offset: -2px;
}
.video-seek-input:disabled {
  cursor: default;
}
.video-seek-bubble {
  position: absolute;
  bottom: calc(100% + 6px);
  padding: 5px 9px;
  color: var(--reader-bone, #f2f0ec);
  background: var(--reader-panel, #0e0e0d);
  border: 1px solid color-mix(in srgb, var(--reader-bone, #f2f0ec) 12%, transparent);
  font-size: 12px;
  font-variant-numeric: tabular-nums;
  letter-spacing: 0.04em;
  white-space: nowrap;
  transform: translateX(-50%);
  pointer-events: none;
}
</style>
