<script setup lang="ts">
import { onMounted, watch } from 'vue'
import type { AnimeUpdateItem } from '@/entities/anime'
import { ManagementIcon, ManagementImage, formatDate } from '@/shared/ui/management'
import { ManagementPagedFeed } from '@/shared/ui/pagination'
import { groupAnimeUpdates, type AnimeUpdateGroup } from '../model/updates'
import { ANIME_UPDATES_PAGE_SIZE, useAnimeUpdates } from '../model/use-anime-updates'

const emit = defineEmits<{
  openWork: [update: AnimeUpdateItem]
  openEpisode: [update: AnimeUpdateItem]
  changed: []
  count: [total: number | null]
  loading: [loading: boolean]
}>()

const { items, page, total, loading, loaded, error, isPending, load, refresh, setPage, markSeen } = useAnimeUpdates()

defineExpose({ refresh, loading })

onMounted(() => {
  void load()
})

watch(
  [total, loading, loaded],
  () => {
    emit('count', loaded.value ? total.value : null)
    emit('loading', loading.value)
  },
  { immediate: true },
)

function formatUpdateTime(value: string) {
  const date = new Date(value)
  if (Number.isNaN(date.getTime())) return ''
  return formatDate(value)
}

function openWork(group: AnimeUpdateGroup) {
  const first = group.episodes[0]
  if (!first || !group.sourceAvailable) return
  emit('openWork', first)
}

function openEpisode(update: AnimeUpdateItem) {
  if (!update.sourceAvailable) return
  emit('openEpisode', update)
}

async function seen(group: AnimeUpdateGroup) {
  if (await markSeen(group)) emit('changed')
}
</script>

<template>
  <section class="anime-updates-view" aria-label="动漫更新">
    <header class="anime-updates-head">
      <div class="anime-updates-title">
        <h2>动漫更新</h2>
        <span>{{ total }} 集</span>
      </div>
      <button class="mw-button anime-updates-refresh" type="button" :disabled="loading" @click="refresh()">
        <ManagementIcon name="refresh" :size="14" />
        {{ loading ? '读取中…' : '刷新' }}
      </button>
    </header>

    <p v-if="error" class="anime-updates-error" role="alert" data-testid="anime-updates-error">
      {{ error }}
      <button class="mw-button" type="button" @click="refresh()">重试</button>
    </p>

    <div v-if="loading && !loaded" class="mw-loading" role="status" data-testid="anime-updates-loading">
      正在读取动漫更新动态…
    </div>

    <div v-else-if="loaded && !items.length" class="mw-empty anime-updates-empty" data-testid="anime-updates-empty">
      <ManagementIcon name="clock" :size="22" />
      <h2>还没有新剧集</h2>
      <p>收藏作品完成检查后，新发现的剧集会出现在这里。</p>
    </div>

    <template v-else-if="items.length">
      <ManagementPagedFeed
        :items="items"
        :page="page"
        :total="total"
        :page-size="ANIME_UPDATES_PAGE_SIZE"
        :infinite="false"
        :loading="loading"
        :disabled="loading"
        label="动漫更新分页"
        @page-change="setPage"
      >
        <template #default="{ items: pageItems }">
          <div class="anime-updates-list">
            <article
              v-for="group in groupAnimeUpdates(pageItems)"
              :key="group.key"
              class="anime-update-group"
              :data-testid="`anime-update-${group.workKey}`"
            >
              <button
                class="anime-update-cover"
                type="button"
                :disabled="!group.sourceAvailable"
                :aria-label="`打开作品《${group.title}》`"
                @click="openWork(group)"
              >
                <ManagementImage :src="group.posterUrl || null" :alt="group.title" />
              </button>
              <div class="anime-update-body">
                <header class="anime-update-head">
                  <div class="anime-update-heading">
                    <button
                      class="anime-update-work"
                      type="button"
                      :disabled="!group.sourceAvailable"
                      @click="openWork(group)"
                    >
                      {{ group.title }}
                    </button>
                    <p class="anime-update-meta">
                      {{ group.sourceAvailable ? group.sourceName || group.sourceId : '来源不可用' }}
                      · {{ group.episodes.length }} 集新剧集
                    </p>
                  </div>
                  <div class="anime-update-actions">
                    <button
                      class="mw-button anime-updates-seen"
                      type="button"
                      data-testid="anime-updates-seen"
                      :disabled="isPending(group.key)"
                      @click="seen(group)"
                    >
                      {{ isPending(group.key) ? '确认中…' : '全部已看' }}
                    </button>
                    <button class="mw-button" type="button" :disabled="!group.sourceAvailable" @click="openWork(group)">
                      打开作品
                    </button>
                  </div>
                </header>
                <ul class="anime-update-episodes">
                  <li v-for="episode in group.episodes" :key="episode.episodeKey">
                    <button
                      class="anime-update-episode"
                      type="button"
                      :disabled="!episode.sourceAvailable"
                      :data-testid="`anime-update-episode-${episode.episodeKey}`"
                      @click="openEpisode(episode)"
                    >
                      <span class="anime-update-episode-title">{{ episode.episodeTitle || '未命名剧集' }}</span>
                      <span class="anime-update-time">{{ formatUpdateTime(episode.firstSeenAt) }}</span>
                    </button>
                  </li>
                </ul>
              </div>
            </article>
          </div>
        </template>
      </ManagementPagedFeed>
    </template>
  </section>
</template>

<style scoped>
.anime-updates-view {
  margin-top: 16px;
}
.anime-updates-head {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 16px;
  padding-bottom: 12px;
}
.anime-updates-title {
  display: flex;
  align-items: baseline;
  gap: 9px;
}
.anime-updates-title h2 {
  margin: 0;
  font-size: 17px;
  font-weight: 600;
}
.anime-updates-title span {
  color: var(--atlas-faint);
  font-size: 11px;
  font-variant-numeric: tabular-nums;
}
.anime-updates-refresh {
  display: inline-flex;
  align-items: center;
  gap: 6px;
}
.anime-updates-error {
  display: flex;
  align-items: center;
  gap: 10px;
  margin: 0 0 12px;
  color: var(--atlas-error);
  font-size: 12px;
}
.anime-updates-empty {
  margin-top: 28px;
}
.anime-updates-list {
  display: grid;
  gap: 12px;
}
.anime-update-group {
  display: grid;
  grid-template-columns: 64px minmax(0, 1fr);
  gap: 14px;
  padding: 14px;
  border: 1px solid var(--atlas-line);
  background: var(--atlas-surface);
}
.anime-update-cover {
  width: 64px;
  aspect-ratio: 2 / 3;
  padding: 0;
  overflow: hidden;
  border: 1px solid var(--atlas-line);
  background: var(--atlas-raised);
  cursor: pointer;
}
.anime-update-cover:disabled {
  cursor: default;
}
.anime-update-cover :deep(img),
.anime-update-cover :deep(.mw-image-empty) {
  width: 100%;
  height: 100%;
  object-fit: contain;
}
.anime-update-body {
  min-width: 0;
}
.anime-update-head {
  display: flex;
  align-items: flex-start;
  justify-content: space-between;
  gap: 12px;
}
.anime-update-heading {
  min-width: 0;
}
.anime-update-work {
  max-width: 100%;
  padding: 0;
  overflow: hidden;
  border: 0;
  background: transparent;
  color: var(--atlas-text);
  font: inherit;
  font-size: 14px;
  font-weight: 600;
  text-align: left;
  text-overflow: ellipsis;
  white-space: nowrap;
  cursor: pointer;
}
.anime-update-work:disabled {
  color: var(--atlas-muted);
  cursor: default;
}
.anime-update-meta {
  margin: 4px 0 0;
  color: var(--atlas-muted);
  font-size: 11px;
}
.anime-update-actions {
  display: flex;
  flex-shrink: 0;
  gap: 8px;
}
.anime-updates-seen {
  color: var(--atlas-muted);
}
.anime-update-episodes {
  display: grid;
  gap: 2px;
  margin: 10px 0 0;
  padding: 0;
  list-style: none;
}
.anime-update-episode {
  display: flex;
  align-items: center;
  width: 100%;
  gap: 10px;
  padding: 7px 0;
  border: 0;
  border-top: 1px solid var(--atlas-line);
  background: transparent;
  color: var(--atlas-text);
  font: inherit;
  font-size: 12px;
  text-align: left;
  cursor: pointer;
}
.anime-update-episode:disabled {
  color: var(--atlas-muted);
  cursor: default;
}
.anime-update-episode-title {
  min-width: 0;
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}
.anime-update-time {
  margin-left: auto;
  flex-shrink: 0;
  color: var(--atlas-faint);
  font-size: 10px;
  font-variant-numeric: tabular-nums;
}
@media (max-width: 760px) {
  .anime-update-head {
    flex-direction: column;
  }
  .anime-update-actions {
    flex-wrap: wrap;
  }
}
</style>
