<script setup lang="ts">
import { computed, ref, useId } from 'vue'
import {
  MAX_PLAYBACK_RATE,
  MIN_PLAYBACK_RATE,
  PLAYBACK_RATE_MARKERS,
  playbackRateFromPosition,
  playbackRateToPosition,
} from '../model/playback-rate'

/**
 * 短视频倍速滑块：0.1–10 的对数刻度，1× 在正中。
 * 拖动连续调节，轻点刻度吸附到常用档；方向键切换刻度，Shift 加方向键微调。
 */
const props = defineProps<{ modelValue: number }>()
const emit = defineEmits<{ 'update:modelValue': [value: number]; commit: [value: number] }>()

const hintId = `feed-speed-hint-${useId()}`
const ruler = ref<HTMLElement>()
const dragging = ref(false)
let pointerStartX = 0
let pointerMoved = false
let tapTolerance = 3

function formatRate(rate: number): string {
  return String(rate)
}

const ratio = computed(() => playbackRateToPosition(props.modelValue))
/** 填充从 1× 参照向当前值延伸，不假设 1× 在轨道正中：重调刻度后 3× 才是中点。 */
const referencePosition = playbackRateToPosition(1)
const fill = computed(() => {
  const start = Math.min(ratio.value, referencePosition)
  const end = Math.max(ratio.value, referencePosition)
  return { left: `${start * 100}%`, width: `${(end - start) * 100}%` }
})
const markers = PLAYBACK_RATE_MARKERS.map((rate) => ({
  rate,
  label: formatRate(rate),
  far: rate === 0.75 || rate === 1.25,
  reference: rate === 1,
  position: playbackRateToPosition(rate),
}))
const activeRate = computed(() => {
  const match = markers.find((marker) => Math.abs(marker.rate - props.modelValue) < 0.001)
  return match?.rate ?? null
})

function positionFromClientX(clientX: number): number {
  const box = ruler.value?.getBoundingClientRect()
  if (!box || box.width <= 0) return 0
  return Math.min(1, Math.max(0, (clientX - box.left) / box.width))
}

/** 轻点才吸附，拖动保持连续值，避免常用刻度之间的自定义倍速被吞掉。 */
function rateAt(position: number, snap: boolean): number {
  if (snap) {
    const width = ruler.value?.getBoundingClientRect().width ?? 0
    const limit = width > 0 ? 12 / width : 0
    let nearest = markers[0]
    let distance = Number.POSITIVE_INFINITY
    for (const marker of markers) {
      const next = Math.abs(marker.position - position)
      if (next < distance) {
        nearest = marker
        distance = next
      }
    }
    if (distance <= limit) return nearest.rate
  }
  return playbackRateFromPosition(position)
}

function apply(rate: number, commit = false): void {
  if (rate !== props.modelValue) emit('update:modelValue', rate)
  if (commit) emit('commit', rate)
}

function pointerdown(event: PointerEvent): void {
  if (event.button !== 0) return
  event.preventDefault()
  pointerStartX = event.clientX
  pointerMoved = false
  tapTolerance = event.pointerType === 'mouse' ? 3 : 10
  dragging.value = true
  ruler.value?.setPointerCapture(event.pointerId)
  ruler.value?.focus({ preventScroll: true })
  apply(rateAt(positionFromClientX(event.clientX), false))
}

function pointermove(event: PointerEvent): void {
  if (!dragging.value) return
  if (Math.abs(event.clientX - pointerStartX) > tapTolerance) pointerMoved = true
  apply(rateAt(positionFromClientX(event.clientX), false))
}

function pointerup(event: PointerEvent): void {
  if (!dragging.value) return
  const position = positionFromClientX(event.clientX)
  dragging.value = false
  if (ruler.value?.hasPointerCapture(event.pointerId)) ruler.value.releasePointerCapture(event.pointerId)
  apply(rateAt(position, !pointerMoved), true)
}

function pointercancel(event: PointerEvent): void {
  if (!dragging.value) return
  dragging.value = false
  if (ruler.value?.hasPointerCapture(event.pointerId)) ruler.value.releasePointerCapture(event.pointerId)
  emit('commit', props.modelValue)
}

function lostPointerCapture(): void {
  if (!dragging.value) return
  dragging.value = false
  emit('commit', props.modelValue)
}

function keydown(event: KeyboardEvent): void {
  if (!['ArrowLeft', 'ArrowRight', 'ArrowUp', 'ArrowDown', 'Home', 'End'].includes(event.key)) return
  event.preventDefault()
  event.stopPropagation()
  let next: number
  if (event.key === 'Home') next = MIN_PLAYBACK_RATE
  else if (event.key === 'End') next = MAX_PLAYBACK_RATE
  else {
    const direction = event.key === 'ArrowRight' || event.key === 'ArrowUp' ? 1 : -1
    if (event.shiftKey) {
      next = playbackRateFromPosition(playbackRateToPosition(props.modelValue + direction * 0.05))
    } else {
      const marker =
        direction > 0
          ? markers.find((item) => item.rate > props.modelValue + 0.001)
          : [...markers].reverse().find((item) => item.rate < props.modelValue - 0.001)
      next = marker?.rate ?? (direction > 0 ? MAX_PLAYBACK_RATE : MIN_PLAYBACK_RATE)
    }
  }
  apply(next, true)
}
</script>

<template>
  <div class="speed-slider">
    <div class="speed-readout" aria-hidden="true">
      <strong>{{ formatRate(modelValue) }}×</strong>
      <span>0.1–10×</span>
    </div>
    <div
      ref="ruler"
      class="speed-ruler"
      :class="{ 'is-dragging': dragging }"
      role="slider"
      tabindex="0"
      autofocus
      aria-label="播放速度"
      :aria-valuemin="MIN_PLAYBACK_RATE"
      :aria-valuemax="MAX_PLAYBACK_RATE"
      :aria-valuenow="modelValue"
      :aria-valuetext="`${formatRate(modelValue)} 倍`"
      :aria-describedby="hintId"
      @pointerdown="pointerdown"
      @pointermove="pointermove"
      @pointerup="pointerup"
      @pointercancel="pointercancel"
      @lostpointercapture="lostPointerCapture"
      @keydown="keydown"
    >
      <span class="speed-rail" aria-hidden="true" />
      <span class="speed-fill" :style="fill" aria-hidden="true" />
      <span class="speed-thumb" :style="{ left: `${ratio * 100}%` }" aria-hidden="true" />
      <span
        v-for="marker in markers"
        :key="marker.rate"
        class="speed-marker"
        :class="{
          'is-far': marker.far,
          'is-reference': marker.reference,
          'is-active': activeRate === marker.rate,
        }"
        :style="{ left: `${marker.position * 100}%` }"
        aria-hidden="true"
      >
        <i class="speed-tick" />
        <span v-if="marker.label" class="speed-label">{{ marker.label }}</span>
      </span>
    </div>
    <p :id="hintId" class="speed-hint">
      <span class="speed-hint-touch">拖动或点选刻度，立即生效</span>
      <span class="speed-hint-keyboard">拖动或点选刻度；方向键切换，Shift 微调</span>
    </p>
  </div>
</template>

<style scoped>
.speed-slider {
  --speed-rail-y: 22px;
}
.speed-readout {
  display: flex;
  align-items: baseline;
  justify-content: space-between;
  gap: 12px;
  margin-bottom: 10px;
}
.speed-readout strong {
  color: var(--reader-bone, #f2f0ec);
  font-size: 30px;
  font-weight: 500;
  font-variant-numeric: tabular-nums;
  letter-spacing: -0.03em;
  line-height: 1;
}
.speed-readout span {
  color: var(--reader-muted);
  font-size: 11px;
  font-variant-numeric: tabular-nums;
  letter-spacing: 0.06em;
}
.speed-ruler {
  position: relative;
  height: 74px;
  cursor: pointer;
  touch-action: none;
  outline: none;
}
.speed-ruler:focus-visible {
  outline: 2px solid var(--reader-bone, #f2f0ec);
  outline-offset: 4px;
}
.speed-rail,
.speed-fill {
  position: absolute;
  top: var(--speed-rail-y);
  height: 2px;
  pointer-events: none;
}
.speed-rail {
  right: 0;
  left: 0;
  background: color-mix(in srgb, var(--reader-bone, #f2f0ec) 40%, transparent);
  transition: background-color 160ms ease;
}
.speed-fill {
  background: var(--reader-bone, #f2f0ec);
}
.speed-thumb {
  position: absolute;
  top: calc(var(--speed-rail-y) - 11px);
  width: 2px;
  height: 22px;
  background: var(--reader-bone, #f2f0ec);
  transform: translateX(-50%);
  pointer-events: none;
}
.speed-thumb::after {
  position: absolute;
  top: 9px;
  left: 50%;
  width: 6px;
  height: 6px;
  background: var(--reader-bone, #f2f0ec);
  transform: translateX(-50%);
  content: '';
}
@media (hover: hover) {
  .speed-ruler:hover .speed-rail {
    background: color-mix(in srgb, var(--reader-bone, #f2f0ec) 48%, transparent);
  }
  .speed-ruler:hover .speed-thumb {
    width: 3px;
  }
}
.speed-ruler.is-dragging .speed-thumb {
  width: 3px;
}
.speed-ruler.is-dragging .speed-thumb::after {
  top: 8px;
  width: 8px;
  height: 8px;
}
.speed-marker {
  position: absolute;
  top: 0;
  bottom: 0;
  width: 0;
  pointer-events: none;
}
.speed-tick {
  position: absolute;
  top: var(--speed-rail-y);
  left: 0;
  width: 1px;
  height: 7px;
  background: color-mix(in srgb, var(--reader-bone, #f2f0ec) 44%, transparent);
  transform: translateX(-50%);
}
.speed-marker.is-far .speed-tick {
  height: 10px;
}
.speed-marker.is-reference .speed-tick {
  height: 12px;
  background: color-mix(in srgb, var(--reader-bone, #f2f0ec) 70%, transparent);
}
.speed-label {
  position: absolute;
  top: 35px;
  left: 0;
  color: var(--reader-muted);
  font-size: 11px;
  font-variant-numeric: tabular-nums;
  letter-spacing: 0.02em;
  white-space: nowrap;
  transform: translateX(-50%);
}
.speed-marker.is-far .speed-label {
  top: 51px;
}
.speed-marker.is-reference .speed-label {
  color: var(--reader-tool);
  font-weight: 500;
}
.speed-marker.is-active .speed-label {
  color: var(--reader-bone, #f2f0ec);
}
.speed-hint {
  margin: 12px 0 0;
  color: var(--reader-hint);
  font-size: 12px;
  line-height: 1.5;
  letter-spacing: 0.03em;
}
.speed-hint-keyboard {
  display: none;
}
@media (pointer: fine) {
  .speed-hint-touch {
    display: none;
  }
  .speed-hint-keyboard {
    display: inline;
  }
}
</style>
