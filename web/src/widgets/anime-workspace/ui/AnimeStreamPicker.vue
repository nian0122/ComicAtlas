<script setup lang="ts">
import { computed } from 'vue'
import { candidateLabel, candidateUnavailableReason, type AnimeStreamCandidate } from '@/entities/anime'
import type { AnimeSurface } from '../model/surface'

const props = withDefaults(
  defineProps<{
    candidates: AnimeStreamCandidate[]
    activeId?: string
    failedIds?: string[]
    surface?: AnimeSurface
  }>(),
  { activeId: '', failedIds: () => [], surface: 'management' },
)
const emit = defineEmits<{ select: [candidate: AnimeStreamCandidate] }>()

const reader = computed(() => props.surface === 'reader')
const playableCount = computed(() => props.candidates.filter((item) => item.playable).length)
</script>

<template>
  <section
    class="anime-stream-panel"
    :class="{ 'anime-stream-panel--reader': reader }"
    data-testid="anime-candidates"
    aria-label="播放线路"
  >
    <header class="anime-panel-head">
      <h3>{{ reader ? '放映机' : '放映机线路' }}</h3>
      <span class="anime-panel-meta">{{ playableCount }} / {{ props.candidates.length }} 条可播</span>
    </header>
    <ul class="anime-candidate-list">
      <li v-for="(candidate, index) in props.candidates" :key="candidate.id">
        <button
          type="button"
          class="anime-candidate"
          :class="{
            'is-active': candidate.id === props.activeId,
            'is-unavailable': !candidate.playable,
            'is-failed': props.failedIds?.includes(candidate.id),
          }"
          :disabled="!candidate.playable"
          :aria-pressed="candidate.id === props.activeId"
          :data-testid="`anime-candidate-${index}`"
          :data-playable="candidate.playable"
          @click="emit('select', candidate)"
        >
          <i class="anime-candidate-lamp" aria-hidden="true" />
          <span class="anime-candidate-copy">
            <span class="anime-candidate-label">{{ candidateLabel(candidate) }}</span>
            <span class="anime-candidate-meta">
              <template v-if="candidate.playable">
                <span v-if="props.failedIds?.includes(candidate.id)" class="anime-candidate-failed"
                  >上次放映失败，可点击重试</span
                >
                <span v-else>可放映</span>
              </template>
              <span v-else class="anime-candidate-reason">{{ candidateUnavailableReason(candidate) }}</span>
            </span>
          </span>
          <span class="anime-candidate-state" aria-hidden="true">
            {{ candidate.id === props.activeId ? '在映' : candidate.playable ? '换机' : '不可用' }}
          </span>
        </button>
      </li>
    </ul>
  </section>
</template>

<style scoped>
.anime-stream-panel {
  display: flex;
  flex-direction: column;
  min-width: 0;
  margin-top: 22px;
  padding-top: 20px;
  border-top: 1px solid var(--atlas-line);
}
.anime-panel-head {
  display: flex;
  align-items: baseline;
  justify-content: space-between;
  gap: 10px;
  padding-bottom: 10px;
  border-bottom: 1px solid var(--atlas-line);
}
.anime-panel-head h3 {
  margin: 0;
  color: var(--atlas-text);
  font-size: 13px;
  font-weight: 600;
}
.anime-panel-meta {
  color: var(--atlas-faint);
  font-size: 10.5px;
  letter-spacing: 0.04em;
  font-variant-numeric: tabular-nums;
}
.anime-candidate-list {
  display: flex;
  flex-direction: column;
  margin: 0;
  padding: 0;
  list-style: none;
}
.anime-candidate-list > li {
  min-width: 0;
}
.anime-candidate {
  display: flex;
  align-items: center;
  gap: 11px;
  width: 100%;
  min-height: 50px;
  padding: 8px 6px 8px 2px;
  border: 0;
  border-bottom: 1px solid var(--atlas-line);
  background: none;
  color: var(--atlas-text);
  font: inherit;
  text-align: left;
  cursor: pointer;
  transition: background-color 140ms ease;
}
.anime-candidate-list > li:last-child .anime-candidate {
  border-bottom-color: transparent;
}
.anime-candidate:hover:not(:disabled) {
  background: var(--atlas-raised);
}
.anime-candidate:focus-visible {
  outline: 2px solid var(--atlas-control-focus);
  outline-offset: -2px;
}
.anime-candidate.is-active {
  background: var(--atlas-raised);
}
.anime-candidate-lamp {
  flex: none;
  width: 7px;
  height: 7px;
  border: 1px solid var(--atlas-control-border);
  border-radius: 50%;
  background: transparent;
}
.anime-candidate.is-active .anime-candidate-lamp {
  border-color: var(--atlas-accent);
  background: var(--atlas-accent);
  box-shadow: 0 0 0 3px color-mix(in srgb, var(--atlas-accent) 18%, transparent);
}
.anime-candidate.is-failed:not(.is-active) .anime-candidate-lamp {
  border-color: var(--atlas-warning);
  background: var(--atlas-warning);
}
.anime-candidate.is-unavailable,
.anime-candidate:disabled {
  color: var(--atlas-muted);
  cursor: not-allowed;
}
.anime-candidate.is-unavailable .anime-candidate-label,
.anime-candidate.is-unavailable .anime-candidate-state {
  color: var(--atlas-faint);
}
.anime-candidate.is-unavailable .anime-candidate-lamp {
  border-color: var(--atlas-line);
  background: transparent;
}
.anime-candidate-copy {
  display: flex;
  flex: 1;
  flex-direction: column;
  gap: 2px;
  min-width: 0;
}
.anime-candidate-label {
  overflow: hidden;
  font-size: 12.5px;
  font-weight: 500;
  line-height: 1.45;
  text-overflow: ellipsis;
  white-space: nowrap;
}
.anime-candidate-meta {
  color: var(--atlas-muted);
  font-size: 11px;
  line-height: 1.5;
}
.anime-candidate.is-active .anime-candidate-meta {
  color: var(--atlas-text);
}
.anime-candidate-reason,
.anime-candidate-failed {
  color: var(--atlas-error);
}
.anime-candidate-state {
  flex: none;
  color: var(--atlas-faint);
  font-size: 10.5px;
  line-height: 1.6;
  letter-spacing: 0.06em;
  white-space: nowrap;
}
.anime-candidate.is-active .anime-candidate-state {
  color: var(--atlas-text);
  font-weight: 500;
}
/* 阅读端：与场次单同一份纸面，在映线路翻成墨色，灯是留白的小圆点。 */
.anime-stream-panel--reader {
  border-top-color: var(--atlas-text);
}
.anime-stream-panel--reader .anime-panel-head h3 {
  font-family: var(--reader-display-font);
  font-size: 19px;
  font-weight: 400;
  letter-spacing: 0.1em;
}
.anime-stream-panel--reader .anime-panel-meta {
  font-size: 10.5px;
  letter-spacing: 0.08em;
}
.anime-stream-panel--reader .anime-candidate {
  padding: 9px 12px 9px 4px;
  min-height: 54px;
}
.anime-stream-panel--reader .anime-candidate:hover:not(:disabled) {
  background: var(--atlas-surface);
}
.anime-stream-panel--reader .anime-candidate.is-active {
  background: var(--atlas-text);
  color: var(--atlas-bg);
}
.anime-stream-panel--reader .anime-candidate.is-active .anime-candidate-label {
  font-weight: 400;
}
.anime-stream-panel--reader .anime-candidate.is-active .anime-candidate-meta,
.anime-stream-panel--reader .anime-candidate.is-active .anime-candidate-state {
  color: inherit;
}
.anime-stream-panel--reader .anime-candidate.is-active .anime-candidate-lamp {
  border-color: var(--atlas-bg);
  background: var(--atlas-bg);
  box-shadow: none;
}
.anime-stream-panel--reader .anime-candidate.is-failed:not(.is-active) .anime-candidate-lamp {
  border-color: var(--atlas-error);
  background: transparent;
}
.anime-stream-panel--reader .anime-candidate.is-unavailable .anime-candidate-label {
  color: var(--atlas-muted);
}
@media (prefers-reduced-motion: reduce) {
  .anime-candidate {
    transition: none;
  }
}
</style>
