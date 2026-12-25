<script setup lang="ts">
import { computed } from 'vue'
import { Heart } from '@lucide/vue'
import {
  candidateLabel,
  useAnimeFavoriteStore,
  type AnimeEpisode,
  type AnimeMediaDetail,
  type AnimeMediaSummary,
  type AnimePlaybackSession,
  type AnimeSource,
  type AnimeStreamCandidate,
} from '@/entities/anime'
import { ManagementImage } from '@/shared/ui/management'
import { ReadingIcon, RetryImage } from '@/shared/ui/reading'
import { animeSourceMeta } from '../model/source-display'
import type { AnimeSurface } from '../model/surface'
import AnimeEpisodeList from './AnimeEpisodeList.vue'
import AnimePlayer from './AnimePlayer.vue'
import AnimeState from './AnimeState.vue'
import AnimeStreamPicker from './AnimeStreamPicker.vue'

const props = withDefaults(
  defineProps<{
    surface?: AnimeSurface
    summary: AnimeMediaSummary | null
    detail: AnimeMediaDetail | null
    loading: boolean
    error: string
    source: AnimeSource
    episode: AnimeEpisode | null
    episodeData: string
    candidates: AnimeStreamCandidate[]
    activeCandidateId: string
    failedIds: string[]
    streamsLoading: boolean
    streamsError: string
    playbackLoading: boolean
    playbackError: string
    playbackNotice: string
    session: AnimePlaybackSession | null
    playbackVersion: number
    resumePositionMs?: number
  }>(),
  { surface: 'management', resumePositionMs: 0 },
)
const emit = defineEmits<{
  back: []
  retryDetail: []
  selectEpisode: [episode: AnimeEpisode]
  selectCandidate: [candidate: AnimeStreamCandidate]
  retryPlayback: []
  playerFailed: [message: string]
}>()

const reader = computed(() => props.surface === 'reader')
const title = computed(() => props.detail?.name || props.summary?.name || '动漫作品')
const poster = computed(() => props.detail?.posterUrl || props.summary?.posterUrl || '')
const meta = computed(() => {
  const parts: string[] = []
  if (props.detail?.year) parts.push(`${props.detail.year} 年`)
  if (props.detail?.type?.trim()) parts.push(props.detail.type.trim())
  if (props.detail?.episodes.length) parts.push(`${props.detail.episodes.length} 集`)
  return parts.join(' · ')
})
const sourceMeta = computed(() => animeSourceMeta(props.source))
const sourceStamp = computed(() => props.source.name.trim().slice(0, 1) || '源')
const activeCandidateLabel = computed(() => {
  const candidate = props.candidates.find((item) => item.id === props.activeCandidateId)
  return candidate ? candidateLabel(candidate) : ''
})
const playerLoading = computed(() => props.streamsLoading || props.playbackLoading)
const playerError = computed(() => props.streamsError || props.playbackError)
const canRetry = computed(() => Boolean(props.episode && (props.streamsError || props.playbackError)))
const favorites = useAnimeFavoriteStore()
const favorite = computed(() => (props.detail ? favorites.isFavoriteUrl(props.source.id, props.detail.url) : false))
const favoritePending = computed(() => (props.detail ? favorites.isPending(props.source.id, props.detail.url) : false))
const newEpisodes = computed(() => (props.detail ? favorites.newEpisodesFor(props.source.id, props.detail.url) : 0))
const episodeOrdinal = computed(() => {
  if (!props.episode || !props.detail) return -1
  return props.detail.episodes.findIndex((item) => item.episodeKey === props.episode?.episodeKey)
})
const missingEpisode = computed(
  () => !props.episode && Boolean(props.episodeData) && Boolean(props.streamsError) && !props.playbackLoading,
)
const placeholderText = computed(() => {
  if (props.detail && !props.detail.episodes.length) return '这个作品暂时没有可播放的剧集。'
  return '正在安排首场放映…'
})

function toggleFavorite() {
  if (!props.detail || favoritePending.value) return
  void favorites.toggle({
    sourceId: props.source.id,
    url: props.detail.url,
    title: props.detail.name,
    posterUrl: props.detail.posterUrl,
    type: props.detail.type,
    sourceName: props.source.name,
  })
}

function onProgressCompleted() {
  // 完成一集后只失效收藏快照；下次进入收藏页或页面重新可见时再读取最新新剧集数。
  favorites.markStale()
}
</script>

<template>
  <section
    class="anime-detail"
    :class="[`anime-detail--${props.surface}`, { 'anime-detail--reader': reader }]"
    data-testid="anime-detail"
  >
    <div v-if="reader" class="anime-reader-back">
      <button type="button" class="anime-reader-back-button" data-testid="anime-back" @click="emit('back')">
        <ReadingIcon name="back" :size="15" />返回
      </button>
      <span class="anime-reader-crumb">
        / <span class="anime-reader-stamp">{{ sourceStamp }}</span>
        <b>{{ props.source.name }}</b>
        <template v-if="sourceMeta"> · {{ sourceMeta }}</template>
      </span>
    </div>

    <AnimeState v-if="props.loading" :surface="props.surface" loading test-id="anime-detail-loading">
      正在读取作品与剧集…
    </AnimeState>
    <AnimeState
      v-else-if="props.error"
      :surface="props.surface"
      error
      title="详情加载失败"
      :message="props.error"
      action="重试"
      test-id="anime-detail-error"
      @action="emit('retryDetail')"
    />

    <template v-else-if="props.detail">
      <!-- 作品票根：只保留识别作品所需的信息，把首屏交给银幕。 -->
      <header class="anime-work-ticket">
        <div class="anime-detail-poster">
          <RetryImage
            v-if="reader && poster"
            class="anime-detail-poster-image"
            :src="poster"
            :alt="title"
            :width="2"
            :height="3"
            eager
          />
          <ManagementImage v-else-if="!reader" :src="poster || null" :alt="title" />
          <span v-else class="anime-detail-poster-empty" role="img" :aria-label="`${title}：暂无封面`">
            <ReadingIcon name="missing" :size="24" />
          </span>
        </div>

        <div class="anime-work-ticket-copy">
          <div class="anime-work-ticket-head">
            <component :is="reader ? 'h1' : 'h2'" class="anime-detail-title" data-testid="anime-detail-title">
              {{ props.detail.name }}
            </component>
            <button
              type="button"
              class="anime-detail-favorite"
              :class="{ 'is-active': favorite }"
              :aria-pressed="favorite"
              :aria-label="favorite ? `取消收藏《${title}》` : `收藏《${title}》`"
              :disabled="favoritePending"
              data-testid="anime-detail-favorite"
              @click="toggleFavorite"
            >
              <Heart :size="17" aria-hidden="true" />
              <span>{{ favorite ? '已收藏' : '收藏' }}</span>
            </button>
            <span v-if="newEpisodes > 0" class="anime-detail-new-episodes" data-testid="anime-detail-new-episodes">
              新剧集 {{ newEpisodes }}
            </span>
            <p v-if="meta" class="anime-detail-meta" data-testid="anime-detail-meta">{{ meta }}</p>
          </div>
          <p class="anime-detail-source">
            <span class="anime-detail-stamp anime-reader-stamp">{{ sourceStamp }}</span>
            {{ props.source.name }}
            <template v-if="sourceMeta"> · {{ sourceMeta }}</template>
          </p>
          <p
            v-if="props.detail.description"
            class="anime-detail-desc"
            data-testid="anime-detail-description"
            :title="props.detail.description"
          >
            {{ props.detail.description }}
          </p>
          <ul v-if="props.detail.tags.length" class="anime-detail-tags" aria-label="作品标签">
            <li v-for="tag in props.detail.tags" :key="tag">{{ tag }}</li>
          </ul>
        </div>
      </header>

      <!-- 影厅：银幕占主位，放映单贴着银幕右侧；窄屏时放映单落到银幕下方。 -->
      <div class="anime-cinema-stage">
        <div class="anime-cinema-screen">
          <AnimePlayer
            v-if="props.episode"
            :session="props.session"
            :title="props.detail.name"
            :episode-name="props.episode.name"
            :candidate-name="activeCandidateLabel"
            :loading="playerLoading"
            :error="playerError"
            :notice="props.playbackNotice"
            :can-retry="canRetry"
            :playback-version="props.playbackVersion"
            :source-id="props.source.id"
            :work-url="props.detail.url"
            :episode-key="props.episode.episodeKey"
            :episode-ordinal="episodeOrdinal"
            :start-position-ms="props.resumePositionMs"
            :surface="props.surface"
            @failed="emit('playerFailed', $event)"
            @retry="emit('retryPlayback')"
            @completed="onProgressCompleted"
          />
          <AnimeState
            v-else-if="missingEpisode"
            :surface="props.surface"
            error
            :title="props.streamsError"
            message="换一集继续观看。"
            test-id="anime-episode-error"
          />
          <div v-else class="anime-player-placeholder" data-testid="anime-player-hint">
            <ReadingIcon :name="props.detail.episodes.length ? 'play' : 'video'" :size="24" />
            <p>{{ placeholderText }}</p>
          </div>
        </div>

        <aside class="anime-cinema-sheet" aria-label="放映单">
          <AnimeEpisodeList
            :episodes="props.detail.episodes"
            :active-data="props.episode?.data"
            :surface="props.surface"
            @select="emit('selectEpisode', $event)"
          />
          <AnimeStreamPicker
            v-if="props.candidates.length"
            :candidates="props.candidates"
            :active-id="props.activeCandidateId"
            :failed-ids="props.failedIds"
            :surface="props.surface"
            @select="emit('selectCandidate', $event)"
          />
        </aside>
      </div>
    </template>
  </section>
</template>

<style scoped>
.anime-detail {
  display: flex;
  flex-direction: column;
  min-width: 0;
}
.anime-detail--management {
  gap: 16px;
}

/* ── 作品票根 ── */
.anime-work-ticket {
  display: grid;
  grid-template-columns: 76px minmax(0, 1fr);
  align-items: start;
  gap: 18px;
  min-width: 0;
}
.anime-detail-poster {
  position: relative;
  width: 76px;
  aspect-ratio: 2 / 3;
  overflow: hidden;
  border: 1px solid var(--atlas-line);
  background: var(--atlas-raised);
}
.anime-detail-poster :deep(img) {
  display: block;
  width: 100%;
  height: 100%;
  object-fit: contain;
}
.anime-detail-poster :deep(.mw-image-empty),
.anime-detail-poster :deep(.ca-image) {
  display: block;
  width: 100%;
  height: 100%;
}
.anime-detail-poster-image :deep(img) {
  object-fit: contain;
}
.anime-detail-poster-empty {
  display: grid;
  place-items: center;
  width: 100%;
  height: 100%;
  color: var(--atlas-faint);
}
.anime-work-ticket-copy {
  display: flex;
  flex-direction: column;
  min-width: 0;
}
.anime-work-ticket-head {
  display: flex;
  flex-wrap: wrap;
  align-items: baseline;
  gap: 4px 12px;
  min-width: 0;
}
.anime-detail-title {
  margin: 0;
  color: var(--atlas-text);
  font-size: 22px;
  font-weight: 600;
  line-height: 1.35;
  letter-spacing: -0.01em;
  overflow-wrap: anywhere;
}
.anime-detail-meta {
  margin: 0;
  color: var(--atlas-muted);
  font-size: 11.5px;
  line-height: 1.6;
  font-variant-numeric: tabular-nums;
}
.anime-detail-favorite {
  display: inline-flex;
  align-items: center;
  gap: 5px;
  min-height: 32px;
  padding: 0 9px;
  border: 1px solid var(--atlas-line);
  border-radius: var(--atlas-radius-control);
  background: transparent;
  color: var(--atlas-muted);
  font: inherit;
  font-size: 11.5px;
  line-height: 1;
  cursor: pointer;
}
.anime-detail-favorite:hover:not(:disabled) {
  border-color: var(--atlas-control-border-hover);
  color: var(--atlas-text);
}
.anime-detail-favorite.is-active {
  border-color: var(--atlas-accent);
  color: var(--atlas-accent);
}
.anime-detail-favorite.is-active :deep(svg) {
  fill: currentColor;
}
.anime-detail-favorite:disabled {
  cursor: wait;
  opacity: 0.55;
}
.anime-detail-favorite:focus-visible {
  outline: 2px solid var(--atlas-control-focus);
  outline-offset: 2px;
}
.anime-detail-new-episodes {
  color: var(--atlas-accent);
  font-size: 11px;
  font-weight: 500;
  letter-spacing: 0.04em;
  white-space: nowrap;
}
.anime-detail-source {
  display: flex;
  align-items: center;
  gap: 7px;
  margin: 6px 0 0;
  color: var(--atlas-muted);
  font-size: 10.5px;
  letter-spacing: 0.06em;
  line-height: 1.6;
}
.anime-detail-stamp,
.anime-reader-stamp {
  display: inline-grid;
  place-items: center;
  flex: none;
  width: 16px;
  height: 16px;
  border: 1px solid currentColor;
  font-family: var(--reader-display-font);
  font-size: 9px;
  line-height: 1;
}
.anime-detail-desc {
  display: -webkit-box;
  max-width: 78ch;
  margin: 9px 0 0;
  overflow: hidden;
  color: var(--atlas-muted);
  font-size: 12px;
  line-height: 1.75;
  white-space: pre-line;
  -webkit-box-orient: vertical;
  -webkit-line-clamp: 2;
}
.anime-detail-tags {
  display: flex;
  flex-wrap: wrap;
  gap: 6px;
  margin: 9px 0 0;
  padding: 0;
  list-style: none;
}
.anime-detail-tags li {
  padding: 2px 8px;
  border: 1px solid var(--atlas-line);
  border-radius: 2px;
  color: var(--atlas-muted);
  font-size: 10px;
  letter-spacing: 0.08em;
  line-height: 1.65;
}

/* ── 影厅排布 ── */
.anime-cinema-stage {
  display: grid;
  grid-template-columns: minmax(0, 1fr) minmax(280px, 320px);
  align-items: start;
  gap: 16px;
  min-width: 0;
  margin-top: 16px;
}
.anime-cinema-screen {
  min-width: 0;
}
.anime-cinema-sheet {
  min-width: 0;
  padding: 15px 15px 6px;
  border: 1px solid var(--atlas-line);
  border-radius: var(--atlas-radius-control);
  background: var(--atlas-surface);
}
.anime-player-placeholder {
  display: flex;
  flex-direction: column;
  align-items: center;
  justify-content: center;
  gap: 10px;
  width: 100%;
  aspect-ratio: 16 / 9;
  padding: 24px;
  border: 1px dashed var(--atlas-line);
  color: var(--atlas-muted);
  font-size: 12px;
  text-align: center;
}
.anime-player-placeholder p {
  margin: 0;
}

/* 管理端票根：深色排片台上的一条资料带，不做大卡片。 */
.anime-detail--management .anime-work-ticket {
  padding: 13px 14px;
  border: 1px solid var(--atlas-line);
  border-radius: var(--atlas-radius-control);
  background: var(--atlas-surface);
}
.anime-detail--management .anime-detail-title {
  font-size: 21px;
  font-weight: 700;
  letter-spacing: -0.02em;
}

/* ── 阅读端：纸白大厅与影厅 ── */
.anime-detail--reader {
  width: 100%;
  padding: 0 0 72px;
}
.anime-reader-back {
  display: flex;
  align-items: center;
  gap: 10px;
  min-height: 44px;
  margin-bottom: 4px;
  color: var(--atlas-muted);
  font-size: 11px;
  letter-spacing: 0.08em;
}
.anime-reader-back-button {
  display: inline-flex;
  align-items: center;
  gap: 5px;
  min-width: 44px;
  min-height: 44px;
  padding: 0 4px 0 0;
  border: 0;
  background: none;
  color: var(--atlas-muted);
  font: inherit;
  cursor: pointer;
}
.anime-reader-back-button:hover {
  color: var(--atlas-text);
}
.anime-reader-back-button:focus-visible {
  outline: 2px solid var(--atlas-control-focus);
  outline-offset: 2px;
}
.anime-reader-crumb {
  display: inline-flex;
  align-items: center;
  gap: 6px;
  min-width: 0;
  overflow: hidden;
  color: var(--atlas-faint);
  text-overflow: ellipsis;
  white-space: nowrap;
}
.anime-reader-crumb b {
  color: var(--atlas-muted);
  font-weight: 400;
}
.anime-detail--reader .anime-work-ticket {
  grid-template-columns: 78px minmax(0, 1fr);
  gap: 20px;
  padding-bottom: 16px;
  border-bottom: 1px solid var(--atlas-line);
}
.anime-detail--reader .anime-detail-poster {
  width: 78px;
  border-color: var(--atlas-text);
  background: var(--atlas-bg);
}
.anime-detail--reader .anime-detail-title {
  flex: 1 1 100%;
  font-family: var(--reader-display-font);
  font-size: clamp(28px, 3vw, 38px);
  font-weight: 400;
  line-height: 1.2;
  letter-spacing: 0.05em;
}
.anime-detail--reader .anime-detail-meta {
  color: var(--atlas-muted);
  font-size: 11.5px;
  letter-spacing: 0.08em;
}
.anime-detail--reader .anime-detail-favorite {
  min-height: 40px;
  padding: 0 12px;
  border-color: var(--atlas-text);
  border-radius: 0;
  color: var(--atlas-text);
  font-family: var(--reader-display-font);
  font-size: 12px;
  letter-spacing: 0.08em;
}
.anime-detail--reader .anime-detail-favorite.is-active {
  border-color: var(--atlas-text);
  color: var(--atlas-text);
}
.anime-detail--reader .anime-detail-source {
  margin-top: 10px;
  color: var(--atlas-muted);
  font-size: 11px;
  letter-spacing: 0.08em;
}
.anime-detail--reader .anime-detail-desc {
  margin-top: 11px;
  color: var(--atlas-muted);
  font-size: 12.5px;
  line-height: 1.9;
  letter-spacing: 0.03em;
  -webkit-line-clamp: 2;
}
.anime-detail--reader .anime-detail-tags {
  gap: 7px;
  margin-top: 9px;
}
.anime-detail--reader .anime-detail-tags li {
  border-color: var(--atlas-control-border);
  color: var(--atlas-muted);
  font-size: 10px;
  letter-spacing: 0.1em;
}
.anime-detail--reader .anime-cinema-stage {
  grid-template-columns: minmax(0, 1fr) minmax(300px, 340px);
  gap: clamp(22px, 3vw, 40px);
  margin-top: 16px;
}
.anime-detail--reader .anime-cinema-sheet {
  position: sticky;
  top: 24px;
  padding: 18px 18px 8px;
  border-color: var(--atlas-text);
  border-radius: 0;
  background: var(--atlas-bg);
}
.anime-detail--reader .anime-player-placeholder {
  border-color: var(--atlas-control-border);
  border-radius: 0;
  font-family: var(--reader-display-font);
  font-size: 15px;
  letter-spacing: 0.08em;
}
.anime-detail--reader .anime-reader-stamp {
  border-color: var(--atlas-text);
  color: var(--atlas-text);
}

@media (max-width: 1100px) {
  .anime-cinema-stage,
  .anime-detail--reader .anime-cinema-stage {
    grid-template-columns: minmax(0, 1fr);
  }
  .anime-detail--reader .anime-cinema-sheet {
    position: static;
  }
}
@media (max-width: 899px) {
  .anime-detail--reader {
    padding: 0 0 100px;
  }
  .anime-detail--reader .anime-work-ticket {
    grid-template-columns: 80px minmax(0, 1fr);
    gap: 14px;
    padding-bottom: 16px;
  }
  .anime-detail--reader .anime-detail-poster {
    width: 80px;
  }
  .anime-detail--reader .anime-detail-title {
    font-size: clamp(25px, 7vw, 32px);
    line-height: 1.25;
  }
  .anime-detail--reader .anime-detail-favorite {
    min-height: 44px;
  }
  .anime-detail--reader .anime-detail-source {
    flex-wrap: wrap;
    gap: 4px 6px;
    margin-top: 7px;
    font-size: 10.5px;
  }
  .anime-detail--reader .anime-detail-desc {
    margin-top: 10px;
    font-size: 11.5px;
    line-height: 1.75;
    -webkit-line-clamp: 2;
  }
  .anime-detail--reader .anime-detail-tags {
    margin-top: 8px;
    gap: 5px;
  }
  .anime-detail--reader .anime-detail-tags li {
    padding: 1px 6px;
    font-size: 10px;
  }
  .anime-detail--reader .anime-cinema-stage {
    gap: 20px;
    margin-top: 16px;
  }
  .anime-detail--reader .anime-cinema-sheet {
    padding: 16px 14px 6px;
  }
  .anime-detail--management .anime-work-ticket {
    grid-template-columns: 62px minmax(0, 1fr);
    padding: 10px 12px;
    gap: 12px;
  }
  .anime-detail--management .anime-detail-poster {
    width: 62px;
  }
  .anime-detail--management .anime-detail-title {
    font-size: 18px;
  }
}
@media (max-width: 599px) {
  .anime-detail--reader .anime-work-ticket {
    grid-template-columns: 70px minmax(0, 1fr);
    gap: 12px;
  }
  .anime-detail--reader .anime-detail-poster {
    width: 70px;
  }
  .anime-detail--reader .anime-detail-title {
    font-size: 25px;
  }
  .anime-reader-back {
    gap: 6px;
    margin-bottom: 6px;
    font-size: 10.5px;
  }
  .anime-detail--reader .anime-cinema-sheet {
    padding: 15px 12px 6px;
  }
}
@media (prefers-reduced-motion: reduce) {
  .anime-detail-title {
    scroll-behavior: auto;
  }
}
</style>
