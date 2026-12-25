<script setup lang="ts">
import { vHorizontalScroll } from '@/shared/lib/horizontal-scroll'
import { computed, nextTick, onBeforeUnmount, onMounted, reactive, watch, type ComponentPublicInstance } from 'vue'
import type { OnlineMangaSummary, OnlineSource, SourceIdentity } from '@/entities/online-source'
import { onlineCoverUrl } from '@/entities/online-source'
import { useOnlineFavorites } from '@/entities/online-favorite'
import { AppButton } from '@/shared/ui/button'
import { IdentityTile } from '@/shared/ui/identity-tile'
import { ManagementIcon } from '@/shared/ui/management'
import type { OnlineSurface } from '../model/surface'
import type { MultiSourceGroup } from '../model/use-multi-source-search'
import { workFavoriteInput } from '../model/use-work-favorite'
import OnlineIcon from './OnlineIcon.vue'
import OnlineState from './OnlineState.vue'
import { WorkCoverCard } from '@/shared/ui/work-cover-card'

const props = defineProps<{
  keyword: string
  scopeLabel: string
  groups: MultiSourceGroup[]
  searching: boolean
  sources: OnlineSource[]
  identities: Record<string, SourceIdentity>
  surface?: OnlineSurface
}>()
const emit = defineEmits<{
  back: []
  openWork: [sourceId: string, item: OnlineMangaSummary]
  openSource: [sourceId: string]
  retry: [sourceId: string]
}>()

const favorites = useOnlineFavorites()
const reader = () => props.surface === 'reader'
const total = computed(() => props.groups.reduce((sum, group) => sum + group.items.length, 0))
const sourceById = computed(() => new Map(props.sources.map((source) => [source.id, source])))
const empty = computed(() => !props.searching && props.groups.length > 0 && total.value === 0)

function sourceName(sourceId: string, fallback: string) {
  return sourceById.value.get(sourceId)?.name ?? fallback
}

function toggleFavorite(sourceId: string, item: OnlineMangaSummary) {
  const input = workFavoriteInput({
    sourceId,
    workKey: item.workKey,
    title: item.title,
    author: item.author,
    cover: item.cover,
    sourceName: sourceName(sourceId, sourceId),
  })
  if (input) void favorites.toggle(input)
}

/* 每个来源是一条横向书架：只在有溢出时出现翻页箭头，滚动与焦点都由浏览器处理。 */
const shelfEls = new Map<string, HTMLElement>()
const shelfEdges = reactive<Record<string, { left: boolean; right: boolean }>>({})

function bindShelf(sourceId: string, el: Element | ComponentPublicInstance | null) {
  if (el instanceof HTMLElement) {
    shelfEls.set(sourceId, el)
    syncShelf(sourceId)
    return
  }
  if (el === null) {
    shelfEls.delete(sourceId)
    delete shelfEdges[sourceId]
  }
}

function syncShelf(sourceId: string) {
  const el = shelfEls.get(sourceId)
  if (!el) return
  const left = el.scrollLeft > 1
  const right = el.scrollLeft + el.clientWidth < el.scrollWidth - 1
  const previous = shelfEdges[sourceId]
  if (previous?.left !== left || previous?.right !== right) shelfEdges[sourceId] = { left, right }
}

function syncShelves() {
  for (const sourceId of shelfEls.keys()) syncShelf(sourceId)
}

function scrollShelf(sourceId: string, direction: 1 | -1) {
  const el = shelfEls.get(sourceId)
  if (!el) return
  const reduced = window.matchMedia('(prefers-reduced-motion: reduce)').matches
  el.scrollBy({
    left: direction * Math.max(el.clientWidth * 0.82, 240),
    behavior: reduced ? 'auto' : 'smooth',
  })
}

watch(
  () => props.groups.map((group) => `${group.sourceId}:${group.items.length}:${group.loading}`).join('|'),
  async () => {
    await nextTick()
    syncShelves()
  },
)

onMounted(() => {
  window.addEventListener('resize', syncShelves)
  void nextTick(syncShelves)
})
onBeforeUnmount(() => window.removeEventListener('resize', syncShelves))
</script>

<template>
  <section
    class="global-results"
    :class="{ 'global-results--reader': reader() }"
    data-testid="global-search-results"
    :aria-label="scopeLabel ? `${scopeLabel}书源搜索结果` : '全部书源搜索结果'"
  >
    <header class="global-results-head">
      <div>
        <h2>搜索「{{ keyword }}」</h2>
        <p>
          <span v-if="scopeLabel" class="global-results-scope">范围「{{ scopeLabel }}」 · </span
          >{{ groups.length }} 个来源 · 已加载 {{ total }} 部
        </p>
      </div>
      <AppButton variant="secondary" @click="emit('back')"><OnlineIcon name="back" :size="15" />返回书源</AppButton>
    </header>

    <OnlineState v-if="reader() && searching && !groups.length" :surface="surface" loading
      >正在搜索全部启用书源…</OnlineState
    >
    <p v-else-if="searching && !groups.length" class="mw-loading" role="status">正在搜索全部启用书源…</p>

    <OnlineState
      v-else-if="reader() && empty"
      :surface="surface"
      title="没有找到相关作品"
      message="试试其他关键词，或换一个搜索范围。"
      action="返回书源"
      test-id="online-no-results"
      @action="emit('back')"
    />
    <div v-else-if="empty" class="mw-empty" data-testid="online-no-results">
      <ManagementIcon name="search" :size="22" />
      <h2>没有搜索到作品</h2>
      <p>试试其他关键词，或进入单个书源浏览分类。</p>
      <button class="mw-button" @click="emit('back')">返回书源</button>
    </div>

    <div v-else class="global-sources">
      <section
        v-for="group in groups"
        :key="group.sourceId"
        class="global-source"
        :data-testid="`multi-source-group-${group.sourceId}`"
      >
        <header class="global-source-head">
          <div class="global-source-lead">
            <button type="button" class="global-source-identity" @click="emit('openSource', group.sourceId)">
              <IdentityTile
                :name="sourceName(group.sourceId, group.sourceName)"
                :url="identities[group.sourceId]?.iconUrl"
                :size="reader() ? 28 : 26"
              />
              <span class="global-source-name">{{ group.sourceName }}</span>
            </button>
            <span v-if="group.error" :class="reader() ? 'online-inline-error' : 'mw-error'" role="alert">
              {{ group.error }}
              <AppButton v-if="reader()" variant="text" @click="emit('retry', group.sourceId)">重试</AppButton>
              <button v-else class="mw-button" @click="emit('retry', group.sourceId)">重试</button>
            </span>
            <span v-else-if="group.loading" :class="reader() ? 'online-muted' : 'mw-muted'">正在搜索…</span>
            <span v-else-if="group.items.length" class="global-source-count"
              >{{ group.items.length }}{{ group.hasNext ? '+' : '' }} 部</span
            >
          </div>
          <div v-if="group.items.length" class="global-source-actions">
            <AppButton
              variant="text"
              class="global-source-all"
              :size="reader() ? 'default' : 'sm'"
              @click="emit('openSource', group.sourceId)"
            >
              在源内查看全部<OnlineIcon name="right" :size="13" />
            </AppButton>
            <div
              v-if="shelfEdges[group.sourceId]?.left || shelfEdges[group.sourceId]?.right"
              class="global-shelf-nav"
              role="group"
              aria-label="横向滚动"
            >
              <AppButton
                variant="text"
                size="sm"
                icon-only
                :data-testid="`shelf-prev-${group.sourceId}`"
                :disabled="!shelfEdges[group.sourceId]?.left"
                aria-label="向左滚动"
                @click="scrollShelf(group.sourceId, -1)"
              >
                <OnlineIcon name="left" :size="16" />
              </AppButton>
              <AppButton
                variant="text"
                size="sm"
                icon-only
                :data-testid="`shelf-next-${group.sourceId}`"
                :disabled="!shelfEdges[group.sourceId]?.right"
                aria-label="向右滚动"
                @click="scrollShelf(group.sourceId, 1)"
              >
                <OnlineIcon name="right" :size="16" />
              </AppButton>
            </div>
          </div>
        </header>

        <div
          v-if="group.items.length"
          :ref="(el) => bindShelf(group.sourceId, el)"
          v-horizontal-scroll="reader()"
          class="global-shelf-track"
          :data-testid="`source-shelf-${group.sourceId}`"
          role="list"
          :aria-label="`${group.sourceName}搜索结果`"
          @scroll.passive="syncShelf(group.sourceId)"
        >
          <div v-for="item in group.items" :key="item.workKey" class="global-shelf-item" role="listitem">
            <WorkCoverCard
              :item="item"
              :cover="onlineCoverUrl(group.sourceId, item.cover)"
              :test-id="`online-work-${item.workKey}`"
              :label="surface === 'reader' ? sourceName(group.sourceId, group.sourceName) : ''"
              :stamp="sourceName(group.sourceId, group.sourceName).slice(0, 1)"
              :metadata="surface === 'reader' || !item.author ? [] : [item.author]"
              :favorite="favorites.isFavorite(group.sourceId, item.workKey)"
              favorite-icon="bookmark"
              :pending="favorites.isPending(group.sourceId, item.workKey)"
              :surface="surface"
              :cover-ratio="surface === 'reader' ? '2:3' : '3:4'"
              :cover-fit="surface === 'reader' ? 'cover' : 'contain'"
              @open="emit('openWork', group.sourceId, $event)"
              @toggle-favorite="toggleFavorite(group.sourceId, $event)"
            />
          </div>
        </div>
        <p v-else-if="!group.loading && !group.error" class="global-source-empty">没有匹配的作品</p>
      </section>
    </div>
  </section>
</template>

<style scoped>
.global-results {
  margin-top: 20px;
  min-width: 0;
}
.global-results-head {
  display: flex;
  align-items: flex-start;
  justify-content: space-between;
  gap: 18px;
  padding-bottom: 14px;
  border-bottom: 1px solid var(--atlas-line);
}
.global-results-head h2 {
  margin: 0 0 4px;
  font-size: 17px;
  font-weight: 600;
}
.global-results-head p {
  margin: 0;
  color: var(--atlas-muted);
  font-size: 12px;
}
.global-results-scope {
  color: var(--atlas-faint);
}
.global-sources {
  min-width: 0;
}
.global-source {
  margin-top: 24px;
  min-width: 0;
}
.global-source + .global-source {
  padding-top: 24px;
  border-top: 1px solid var(--atlas-line);
}
.global-source-head {
  display: flex;
  flex-wrap: wrap;
  align-items: center;
  justify-content: space-between;
  gap: 8px 16px;
  margin-bottom: 10px;
}
.global-source-lead {
  display: flex;
  flex-wrap: wrap;
  align-items: center;
  gap: 8px 10px;
  min-width: 0;
}
.global-source-identity {
  display: inline-flex;
  align-items: center;
  gap: 9px;
  max-width: 100%;
  padding: 0;
  border: 0;
  background: none;
  color: var(--atlas-text);
  font: inherit;
  font-size: 14px;
  font-weight: 600;
  cursor: pointer;
}
.global-source-name {
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}
.global-source-identity:hover {
  color: var(--atlas-accent);
}
.global-source-identity:focus-visible {
  outline: 2px solid var(--atlas-control-focus);
  outline-offset: 2px;
  border-radius: var(--atlas-radius-cover);
}
.global-source-head .mw-error {
  display: inline-flex;
  align-items: center;
  gap: 8px;
  margin: 0;
  font-size: 12px;
}
.global-source-count {
  color: var(--atlas-faint);
  font-size: 11px;
  font-variant-numeric: tabular-nums;
  white-space: nowrap;
}
.global-source-actions {
  display: flex;
  align-items: center;
  gap: 6px;
  margin-left: auto;
  flex: none;
}
.global-source-all {
  color: var(--atlas-muted);
  font-size: 11px;
}
.global-source-all:hover:not(:disabled) {
  color: var(--atlas-text);
}
.global-shelf-nav {
  display: inline-flex;
  align-items: center;
  gap: 2px;
  padding-left: 6px;
  border-left: 1px solid var(--atlas-line);
}
.global-shelf-track {
  --shelf-card-width: 168px;
  --shelf-gap: 14px;
  display: grid;
  grid-auto-flow: column;
  grid-auto-columns: var(--shelf-card-width);
  gap: var(--shelf-gap);
  max-width: 100%;
  padding: 4px 4px 10px;
  overflow-x: auto;
  overscroll-behavior-x: contain;
  scroll-snap-type: x proximity;
  scrollbar-width: thin;
  scrollbar-color: var(--atlas-scrollbar-thumb) transparent;
}
.global-shelf-track::-webkit-scrollbar {
  height: 8px;
}
.global-shelf-track::-webkit-scrollbar-thumb {
  border-radius: 999px;
  background-color: var(--atlas-scrollbar-thumb);
}
.global-shelf-track::-webkit-scrollbar-thumb:hover {
  background-color: var(--atlas-scrollbar-hover);
}
.global-shelf-item {
  min-width: 0;
  scroll-snap-align: start;
}
.global-source-empty {
  margin: 0;
  padding: 14px 0 4px;
  color: var(--atlas-faint);
  font-size: 12px;
}
.global-results--reader .global-results-head h2 {
  font-family: var(--reader-display-font);
  font-size: 20px;
  font-weight: 400;
  letter-spacing: 0.06em;
}
.global-results--reader .global-results-head p {
  color: var(--atlas-faint);
  font-size: 10.5px;
}
.global-results--reader .global-source {
  margin-top: 32px;
}
.global-results--reader .global-source + .global-source {
  padding-top: 28px;
}
.global-results--reader .global-source-identity {
  color: var(--atlas-text);
  font-family: var(--reader-display-font);
  font-size: 14px;
  font-weight: 400;
  letter-spacing: 0.08em;
}
.global-results--reader .global-source-identity:hover {
  color: var(--atlas-text);
  text-decoration: underline;
  text-underline-offset: 3px;
}
.global-results--reader .global-source-all {
  color: var(--atlas-muted);
  font-size: 10.5px;
  letter-spacing: 0.08em;
}
.global-results--reader .global-source-count {
  font-size: 10.5px;
}
.global-results--reader .global-shelf-track {
  --shelf-card-width: 176px;
  --shelf-gap: 20px;
  padding-bottom: 14px;
  scrollbar-color: var(--atlas-faint) transparent;
}
.global-results--reader .global-shelf-track::-webkit-scrollbar-thumb {
  background-color: var(--atlas-faint);
}
.global-results--reader .global-shelf-track::-webkit-scrollbar-thumb:hover {
  background-color: var(--atlas-muted);
}
.online-inline-error {
  color: var(--atlas-error);
  font-size: 11px;
}
.online-muted {
  color: var(--atlas-faint);
  font-size: 10.5px;
}
@media (max-width: 899px) {
  .global-source {
    margin-top: 22px;
  }
  .global-source-head {
    margin-bottom: 6px;
  }
  .global-shelf-track,
  .global-results--reader .global-shelf-track {
    --shelf-card-width: clamp(124px, 34vw, 148px);
    --shelf-gap: 14px;
  }
  .global-results--reader .global-source {
    margin-top: 26px;
  }
  /* 窄屏以横向手势为准，不让翻页箭头挤占组头。 */
  .global-shelf-nav {
    display: none;
  }
}
@media (hover: none) {
  .global-shelf-nav {
    display: none;
  }
}
</style>
