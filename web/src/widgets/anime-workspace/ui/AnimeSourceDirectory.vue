<script setup lang="ts">
import { computed } from 'vue'
import { RouterLink } from 'vue-router'
import type { AnimeSource } from '@/entities/anime'
import { IdentityTile } from '@/shared/ui/identity-tile'
import { ManagementIcon } from '@/shared/ui/management'
import { ReadingIcon } from '@/shared/ui/reading'
import { animeSourceMeta, directoryAnimeSources, groupAnimeSources } from '../model/source-display'
import type { AnimeSurface } from '../model/surface'
import AnimeState from './AnimeState.vue'

const props = withDefaults(
  defineProps<{
    surface?: AnimeSurface
    sources: AnimeSource[]
    lastSource: AnimeSource | null
    loading: boolean
    error: string
  }>(),
  { surface: 'management' },
)
const emit = defineEmits<{ open: [source: AnimeSource]; retry: [] }>()

const reader = computed(() => props.surface === 'reader')
const sortedSources = computed(() => directoryAnimeSources(props.sources))
const groups = computed(() => groupAnimeSources(props.sources))
</script>

<template>
  <div
    class="anime-source-directory"
    :class="{ 'anime-source-directory--reader': reader }"
    data-testid="anime-sources-directory"
  >
    <AnimeState
      v-if="props.loading && !sortedSources.length"
      :surface="props.surface"
      loading
      test-id="anime-sources-loading"
    >
      正在读取动漫来源…
    </AnimeState>
    <AnimeState
      v-else-if="props.error"
      :surface="props.surface"
      error
      :title="props.error"
      action="重新读取"
      test-id="anime-sources-error"
      @action="emit('retry')"
    />
    <AnimeState
      v-else-if="!sortedSources.length"
      :surface="props.surface"
      title="还没有可用的动漫来源"
      :message="reader ? '在动漫管理中安装并启用动漫插件后，会出现在这里。' : '请先在动漫管理中安装并启用动漫插件。'"
      test-id="anime-sources-empty"
    >
      <RouterLink v-if="reader" class="app-button app-button--secondary" to="/library">去漫画库</RouterLink>
      <RouterLink v-else class="mw-button mw-button-primary" to="/manage/anime" data-testid="anime-sources-link">
        前往动漫管理
      </RouterLink>
    </AnimeState>

    <template v-else>
      <header class="anime-directory-head">
        <div class="anime-directory-title">
          <h2>动漫来源</h2>
        </div>
        <span class="anime-directory-count">{{ sortedSources.length }} 个来源</span>
      </header>

      <div v-if="props.lastSource" class="anime-continue">
        <span class="anime-continue-label">上次使用</span>
        <button type="button" data-testid="anime-last-source" @click="emit('open', props.lastSource)">
          <IdentityTile :name="props.lastSource.name" :url="props.lastSource.iconUrl" :size="reader ? 22 : 24" />
          <span class="anime-continue-name">{{ props.lastSource.name }}</span>
          <ReadingIcon v-if="reader" name="next" :size="14" />
          <ManagementIcon v-else name="right" :size="14" />
        </button>
      </div>

      <ul v-if="reader" class="anime-directory-list">
        <li v-for="source in sortedSources" :key="source.id">
          <button
            type="button"
            class="anime-source-row"
            :class="{ 'is-unavailable': Boolean(source.error) }"
            :disabled="Boolean(source.error)"
            :data-testid="`anime-source-${source.id}`"
            @click="emit('open', source)"
          >
            <IdentityTile :name="source.name" :url="source.iconUrl" :size="36" />
            <span class="anime-source-copy">
              <b>{{ source.name }}</b>
              <small>{{ source.error || animeSourceMeta(source) }}</small>
            </span>
            <span class="anime-source-arrow" aria-hidden="true">
              <ReadingIcon name="next" :size="17" />
            </span>
          </button>
        </li>
      </ul>

      <div v-else class="anime-directory-groups">
        <section v-for="group in groups" :key="group.label" class="anime-source-group">
          <header class="anime-source-group-head">
            <h3>{{ group.label }}</h3>
            <span>{{ group.items.length }}</span>
          </header>
          <div class="anime-source-grid">
            <button
              v-for="source in group.items"
              :key="source.id"
              type="button"
              class="anime-source-tile"
              :class="{ 'is-unavailable': Boolean(source.error) }"
              :disabled="Boolean(source.error)"
              :data-testid="`anime-source-${source.id}`"
              @click="emit('open', source)"
            >
              <IdentityTile :name="source.name" :url="source.iconUrl" :size="40" />
              <span class="anime-source-tile-copy">
                <span class="anime-source-tile-name">{{ source.name }}</span>
                <span class="anime-source-tile-meta">{{ source.error || animeSourceMeta(source) }}</span>
              </span>
              <ManagementIcon name="right" :size="15" class="anime-source-tile-arrow" />
            </button>
          </div>
        </section>
      </div>

      <p v-if="!reader" class="anime-directory-manage">
        需要安装插件或调整来源？<RouterLink to="/manage/anime">去动漫管理</RouterLink>
      </p>
    </template>
  </div>
</template>

<style scoped>
.anime-directory-head {
  display: flex;
  align-items: flex-end;
  justify-content: space-between;
  gap: 16px;
  padding-bottom: 12px;
  border-bottom: 1px solid var(--atlas-line);
}
.anime-directory-title {
  min-width: 0;
}
.anime-directory-title h2 {
  margin: 0;
  color: var(--atlas-text);
  font-size: 15px;
  font-weight: 600;
}
.anime-directory-count {
  flex: none;
  color: var(--atlas-faint);
  font-size: 11px;
  font-variant-numeric: tabular-nums;
}
.anime-continue {
  display: flex;
  flex-wrap: wrap;
  align-items: center;
  gap: 8px;
  margin-top: 12px;
  color: var(--atlas-faint);
  font-size: 11px;
}
.anime-continue-label {
  letter-spacing: 0.06em;
}
.anime-continue button {
  display: inline-flex;
  align-items: center;
  gap: 7px;
  min-height: 30px;
  padding: 0 10px 0 4px;
  border: 1px solid var(--atlas-line);
  border-radius: 6px;
  background: transparent;
  color: var(--atlas-muted);
  font: inherit;
  font-size: 12px;
  cursor: pointer;
}
.anime-continue-name {
  min-width: 0;
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}
.anime-continue button:hover {
  border-color: var(--atlas-control-border-hover);
  color: var(--atlas-text);
}
.anime-continue button:focus-visible {
  outline: 2px solid var(--atlas-control-focus);
  outline-offset: 2px;
}
.anime-directory-groups {
  display: grid;
  gap: 26px;
  margin-top: 20px;
}
.anime-source-group-head {
  display: flex;
  align-items: baseline;
  justify-content: space-between;
  gap: 12px;
  margin-bottom: 10px;
  padding-bottom: 7px;
  border-bottom: 1px solid var(--atlas-line);
}
.anime-source-group-head h3 {
  margin: 0;
  color: var(--atlas-muted);
  font-size: 11px;
  font-weight: 600;
  letter-spacing: 0.08em;
}
.anime-source-group-head span {
  color: var(--atlas-faint);
  font-size: 10px;
  font-variant-numeric: tabular-nums;
}
.anime-source-grid {
  display: grid;
  grid-template-columns: repeat(auto-fill, minmax(240px, 1fr));
  gap: 10px;
}
.anime-source-tile {
  display: flex;
  align-items: center;
  gap: 12px;
  min-width: 0;
  padding: 12px;
  border: 1px solid var(--atlas-line);
  border-radius: var(--atlas-radius-control);
  background: var(--atlas-surface);
  color: var(--atlas-text);
  font: inherit;
  text-align: left;
  cursor: pointer;
  transition:
    background-color 150ms ease,
    border-color 150ms ease;
}
.anime-source-tile:hover:not(:disabled) {
  border-color: var(--atlas-control-border-hover);
  background: var(--atlas-raised);
}
.anime-source-tile:focus-visible {
  outline: 2px solid var(--atlas-control-focus);
  outline-offset: 1px;
}
.anime-source-tile:disabled,
.anime-source-row:disabled {
  cursor: not-allowed;
  opacity: 0.6;
}
.anime-source-tile-copy {
  display: flex;
  flex: 1;
  flex-direction: column;
  gap: 3px;
  min-width: 0;
}
.anime-source-tile-name {
  overflow: hidden;
  font-size: 13px;
  font-weight: 600;
  line-height: 1.35;
  text-overflow: ellipsis;
  white-space: nowrap;
}
.anime-source-tile-meta {
  overflow: hidden;
  color: var(--atlas-faint);
  font-size: 11px;
  text-overflow: ellipsis;
  white-space: nowrap;
}
.anime-source-tile.is-unavailable .anime-source-tile-meta {
  color: var(--atlas-error);
  white-space: normal;
}
.anime-source-tile-arrow {
  flex: 0 0 auto;
  color: var(--atlas-faint);
}
.anime-directory-manage {
  margin: 22px 0 0;
  color: var(--atlas-faint);
  font-size: 11px;
}
.anime-directory-manage a {
  display: inline-flex;
  align-items: center;
  min-height: 44px;
  margin-left: 3px;
  color: var(--atlas-muted);
}
.anime-directory-manage a:hover {
  color: var(--atlas-text);
}

/* 阅读端：来源目录与漫画在线共用同一组目录行尺度，只保留动漫放映单的标题与串场文案。 */
.anime-source-directory--reader .anime-directory-head {
  align-items: baseline;
  gap: 12px;
  padding-bottom: 10px;
  border-bottom-color: var(--atlas-line);
}
.anime-source-directory--reader .anime-directory-title h2 {
  font-family: var(--reader-display-font);
  font-size: 15px;
  font-weight: 400;
  letter-spacing: 0.1em;
  line-height: 1.5;
}
.anime-source-directory--reader .anime-continue {
  margin-top: 14px;
  color: var(--atlas-faint);
}
.anime-source-directory--reader .anime-continue button {
  min-height: 44px;
  padding: 0 10px 0 4px;
  border: 1px solid var(--atlas-line);
  border-radius: 0;
  background: transparent;
  color: var(--atlas-muted);
  font: inherit;
  font-size: 11.5px;
}
.anime-source-directory--reader .anime-continue button:hover {
  border-color: var(--atlas-control-border-hover);
  color: var(--atlas-text);
  background: transparent;
}
.anime-directory-list {
  display: grid;
  grid-template-columns: repeat(3, minmax(0, 1fr));
  column-gap: 40px;
  margin: 0;
  padding: 0;
  list-style: none;
}
.anime-directory-list > li {
  min-width: 0;
}
.anime-source-row {
  display: flex;
  align-items: center;
  gap: 12px;
  width: 100%;
  height: 64px;
  padding: 0;
  border: 0;
  border-bottom: 1px solid var(--atlas-line);
  background: none;
  color: var(--atlas-text);
  font: inherit;
  text-align: left;
  cursor: pointer;
}
.anime-source-row:hover:not(:disabled) {
  background: var(--atlas-surface);
}
.anime-source-row:focus-visible {
  outline: 2px solid var(--atlas-control-focus);
  outline-offset: 2px;
}
.anime-source-copy {
  display: flex;
  flex: 1;
  flex-direction: column;
  gap: 3px;
  min-width: 0;
}
.anime-source-copy b {
  overflow: hidden;
  font-family: var(--reader-display-font);
  font-size: 15px;
  font-weight: 400;
  line-height: 1.5;
  letter-spacing: 0.08em;
  text-overflow: ellipsis;
  white-space: nowrap;
}
.anime-source-copy small {
  overflow: hidden;
  color: var(--atlas-faint);
  font-size: 11px;
  letter-spacing: 0.08em;
  text-overflow: ellipsis;
  white-space: nowrap;
}
.anime-source-row.is-unavailable .anime-source-copy small {
  color: var(--atlas-error);
  white-space: normal;
}
.anime-source-arrow {
  flex: none;
  color: var(--atlas-faint);
}
@media (max-width: 899px) {
  .anime-directory-list {
    grid-template-columns: 1fr;
  }
}
@media (max-width: 599px) {
  .anime-source-directory--reader .anime-directory-head {
    padding-bottom: 10px;
  }
}
@media (prefers-reduced-motion: reduce) {
  .anime-source-row,
  .anime-source-arrow,
  .anime-continue button,
  .anime-source-tile {
    transition: none;
  }
}
</style>
