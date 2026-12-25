<script setup lang="ts">
import { computed } from 'vue'
import { RecycleScroller } from 'vue-virtual-scroller'
import type { AnimeEpisode } from '@/entities/anime'
import type { AnimeSurface } from '../model/surface'

const props = withDefaults(defineProps<{ episodes: AnimeEpisode[]; activeData?: string; surface?: AnimeSurface }>(), {
  activeData: '',
  surface: 'management',
})
const emit = defineEmits<{ select: [episode: AnimeEpisode] }>()

const reader = computed(() => props.surface === 'reader')
const rowHeight = computed(() => (reader.value ? 58 : 50))
const listHeight = computed(() => Math.min(props.episodes.length, 10) * rowHeight.value)

function episodeLabel(episode: AnimeEpisode, index: number) {
  const name = episode.name.trim()
  if (name) return name
  if (episode.season !== undefined && episode.episode !== undefined)
    return `第 ${episode.season} 季 第 ${episode.episode} 集`
  if (episode.episode !== undefined) return `第 ${episode.episode} 集`
  return `第 ${index + 1} 集`
}
function sequenceLabel(index: number) {
  return String(index + 1).padStart(2, '0')
}
</script>

<template>
  <section
    class="anime-episode-panel"
    :class="{ 'anime-episode-panel--reader': reader }"
    aria-label="剧集列表"
    data-testid="anime-episodes"
  >
    <header class="anime-panel-head">
      <h3>{{ reader ? '放映场次' : '剧集排期' }}</h3>
      <span class="anime-panel-meta">{{ props.episodes.length }} 集</span>
    </header>
    <p v-if="!props.episodes.length" class="anime-episode-empty" data-testid="anime-episodes-empty">
      这个作品暂时没有可播放的剧集。
    </p>
    <RecycleScroller
      v-else
      class="anime-episode-scroller"
      :items="props.episodes"
      :item-size="rowHeight"
      key-field="data"
      :style="{ height: `${listHeight}px` }"
    >
      <template #default="{ item, index }">
        <button
          type="button"
          class="anime-episode-row"
          :class="{ 'is-active': item.data === props.activeData }"
          :aria-pressed="item.data === props.activeData"
          :data-testid="`anime-episode-${index}`"
          :title="episodeLabel(item, index)"
          @click="emit('select', item)"
        >
          <span class="anime-episode-number" aria-hidden="true">{{ sequenceLabel(index) }}</span>
          <span class="anime-episode-title">{{ episodeLabel(item, index) }}</span>
          <span v-if="item.data === props.activeData" class="anime-episode-current">
            <i aria-hidden="true" />正在放映
          </span>
        </button>
      </template>
    </RecycleScroller>
  </section>
</template>

<style scoped>
.anime-episode-panel {
  display: flex;
  flex-direction: column;
  min-width: 0;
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
.anime-episode-empty {
  margin: 14px 0 0;
  color: var(--atlas-muted);
  font-size: 12px;
}
.anime-episode-scroller {
  overflow-y: auto;
  overscroll-behavior: contain;
  scrollbar-width: none;
}
.anime-episode-scroller::-webkit-scrollbar {
  display: none;
}
.anime-episode-row {
  display: flex;
  align-items: center;
  gap: 12px;
  width: 100%;
  height: 50px;
  padding: 0 6px 0 2px;
  border: 0;
  border-bottom: 1px solid var(--atlas-line);
  background: none;
  color: var(--atlas-text);
  font: inherit;
  text-align: left;
  cursor: pointer;
  transition:
    background-color 140ms ease,
    color 140ms ease;
}
.anime-episode-row:hover {
  background: var(--atlas-surface);
}
.anime-episode-row.is-active {
  background: var(--atlas-raised);
}
.anime-episode-row:focus-visible {
  outline: 2px solid var(--atlas-control-focus);
  outline-offset: -2px;
}
.anime-episode-number {
  flex: 0 0 30px;
  color: var(--atlas-faint);
  font-family: var(--atlas-mono);
  font-size: 11px;
  font-variant-numeric: tabular-nums;
  letter-spacing: 0.04em;
  text-align: right;
}
.anime-episode-row.is-active .anime-episode-number {
  color: var(--atlas-text);
}
.anime-episode-title {
  flex: 1;
  min-width: 0;
  overflow: hidden;
  font-size: 12.5px;
  line-height: 1.5;
  text-overflow: ellipsis;
  white-space: nowrap;
}
.anime-episode-row.is-active .anime-episode-title {
  font-weight: 600;
}
.anime-episode-current {
  display: inline-flex;
  flex: none;
  align-items: center;
  gap: 6px;
  color: var(--atlas-text);
  font-size: 10.5px;
  font-weight: 500;
  line-height: 1.5;
  white-space: nowrap;
}
.anime-episode-current i {
  width: 5px;
  height: 5px;
  border-radius: 50%;
  background: var(--atlas-accent);
}
.anime-episode-panel--reader .anime-panel-head {
  padding-bottom: 12px;
  border-bottom-color: var(--atlas-text);
}
.anime-episode-panel--reader .anime-panel-head h3 {
  font-family: var(--reader-display-font);
  font-size: 19px;
  font-weight: 400;
  letter-spacing: 0.1em;
}
.anime-episode-panel--reader .anime-panel-meta {
  font-size: 10.5px;
  letter-spacing: 0.08em;
}
.anime-episode-panel--reader .anime-episode-row {
  gap: 14px;
  height: 58px;
  padding: 0 12px 0 4px;
  border-bottom-color: var(--atlas-line);
  transition:
    background-color 140ms ease,
    color 140ms ease;
}
.anime-episode-panel--reader .anime-episode-row:hover {
  background: var(--atlas-surface);
}
.anime-episode-panel--reader .anime-episode-row.is-active {
  background: var(--atlas-text);
  color: var(--atlas-bg);
}
.anime-episode-panel--reader .anime-episode-number {
  flex-basis: 26px;
  color: inherit;
  font-family: var(--atlas-mono);
  font-size: 10.5px;
  opacity: 0.7;
}
.anime-episode-panel--reader .anime-episode-row.is-active .anime-episode-number {
  color: inherit;
  opacity: 0.86;
}
.anime-episode-panel--reader .anime-episode-title {
  font-family: var(--reader-display-font);
  font-size: 16px;
  letter-spacing: 0.06em;
}
.anime-episode-panel--reader .anime-episode-row.is-active .anime-episode-title {
  font-weight: 400;
}
.anime-episode-panel--reader .anime-episode-current {
  color: inherit;
  font-size: 10.5px;
  font-weight: 400;
  letter-spacing: 0.08em;
}
.anime-episode-panel--reader .anime-episode-current i {
  background: currentColor;
}
@media (prefers-reduced-motion: reduce) {
  .anime-episode-row {
    transition: none;
  }
}
</style>
