<script setup lang="ts">
import { computed, ref, watch } from 'vue'
import type { OnlineFavorite } from '@/entities/online-favorite'
import { onlineCoverUrl } from '@/entities/online-source'
import { ManagementIcon } from '@/shared/ui/management'
import { ManagementPagedFeed } from '@/shared/ui/pagination'
import { AppSearch } from '@/shared/ui/search'
import { AppSelect, type AppSelectOption } from '@/shared/ui/select'
import { VirtualGrid } from '@/shared/ui/virtual-grid'
import type { OnlineSurface } from '../model/surface'
import { filterFavorites, type FavoriteSort } from '../model/favorites-filter'
import { favoriteBindingLabel, favoriteCheckLabel, favoriteReaderMeta } from '../model/favorite-status'
import { useFavoriteCheck } from '../model/use-favorite-check'
import OnlineState from './OnlineState.vue'
import { WorkCoverCard, ONLINE_FAVORITES_COVER_GRID } from '@/shared/ui/work-cover-card'

const props = defineProps<{
  items: OnlineFavorite[]
  loading: boolean
  loaded: boolean
  error: string
  surface?: OnlineSurface
  heading?: boolean
}>()
const emit = defineEmits<{
  open: [favorite: OnlineFavorite]
  remove: [favorite: OnlineFavorite]
  retry: []
  browse: []
  reloadFavorites: []
}>()

const PAGE_SIZE = 48
const keyword = ref('')
const sort = ref<FavoriteSort>('recent')
const sortOptions: AppSelectOption[] = [
  { value: 'recent', label: '最近收藏' },
  { value: 'title', label: '标题' },
]
const page = ref(1)
const notice = ref('')
const reader = () => props.surface === 'reader'
const updatesOnly = ref(false)
const updatedItems = computed(() => props.items.filter((item) => item.newChapters > 0))
const visible = computed(() =>
  filterFavorites(updatesOnly.value ? updatedItems.value : props.items, keyword.value, sort.value),
)
const cards = computed(() =>
  visible.value.map((item) => ({
    key: `${item.sourceId}:${item.workKey}`,
    item,
    sourceLabel: item.sourceAvailable ? item.sourceName || item.sourceId : '来源不可用',
    readerMeta: favoriteReaderMeta(item),
    managementMetadata: [
      ...(item.author ? [item.author] : []),
      item.sourceAvailable ? item.sourceName || item.sourceId : '来源不可用',
      `${favoriteBindingLabel(item)} · ${favoriteCheckLabel(item)}`,
    ],
    badges: [
      ...(item.newChapters ? [{ text: `新章节 ${item.newChapters}`, tone: 'accent' as const }] : []),
      ...(item.autoDownload ? [{ text: '自动下载', tone: 'muted' as const }] : []),
    ],
  })),
)
const pageCount = computed(() => Math.max(1, Math.ceil(cards.value.length / PAGE_SIZE)))
const pagedCards = computed(() => cards.value.slice((page.value - 1) * PAGE_SIZE, page.value * PAGE_SIZE))
const { checking, notice: checkNotice, check } = useFavoriteCheck(() => emit('reloadFavorites'))

watch([keyword, sort, updatesOnly], () => {
  page.value = 1
})
watch(
  () => cards.value.length,
  (length) => {
    const pages = Math.max(1, Math.ceil(length / PAGE_SIZE))
    if (page.value > pages) page.value = pages
  },
)

function clearFilters() {
  keyword.value = ''
  updatesOnly.value = false
}

function changePage(target: number) {
  if (target < 1 || target > pageCount.value) return
  page.value = target
  window.scrollTo({ top: 0, behavior: 'auto' })
}

function open(favorite: OnlineFavorite) {
  if (!favorite.sourceAvailable) {
    notice.value = '来源不可用，无法打开这个收藏'
    return
  }
  notice.value = ''
  emit('open', favorite)
}

function remove(favorite: OnlineFavorite) {
  emit('remove', favorite)
}
</script>

<template>
  <section class="favorites-view" aria-label="在线收藏">
    <header class="favorites-head" :class="{ 'favorites-head--reader': reader() }">
      <div v-if="!reader() && heading !== false" class="favorites-title">
        <h2>在线收藏</h2>
        <span>{{ items.length }} 部</span>
      </div>
      <div v-if="items.length" class="favorites-tools">
        <AppSearch
          v-model="keyword"
          label="搜索收藏"
          :placeholder="reader() ? '搜索在线收藏' : '搜索收藏的标题或作者'"
          data-testid="favorites-search"
        />
        <AppSelect
          :model-value="sort"
          :options="sortOptions"
          :class="reader() ? 'favorites-sort-select' : 'favorites-sort-control'"
          :variant="reader() ? 'inline' : 'default'"
          label="收藏排序"
          @update:model-value="sort = $event as FavoriteSort"
        />
        <label v-if="!reader() && items.length" class="favorites-updates">
          <input v-model="updatesOnly" type="checkbox" />有新章节（{{ updatedItems.length }}）
        </label>
        <button
          v-if="!reader()"
          class="mw-button favorites-check"
          type="button"
          :disabled="checking"
          data-testid="favorites-check"
          @click="check()"
        >
          {{ checking ? '检查中…' : '立即检查' }}
        </button>
      </div>
    </header>

    <p v-if="notice" class="favorites-notice" role="status">{{ notice }}</p>
    <p v-if="checkNotice" class="favorites-notice" role="status">{{ checkNotice }}</p>

    <OnlineState v-if="loading && !loaded" :surface="surface" loading>正在读取收藏…</OnlineState>

    <template v-else-if="error">
      <OnlineState v-if="reader()" :surface="surface" error :title="error" action="重试" @action="emit('retry')" />
      <div v-else class="mw-error" role="alert">
        {{ error }}<button class="mw-button" @click="emit('retry')">重试</button>
      </div>
    </template>

    <template v-else-if="loaded && !items.length">
      <OnlineState
        v-if="reader()"
        :surface="surface"
        icon="heart"
        title="还没有在线收藏"
        message="浏览书源时点封面右上角的书签，作品会留在这里。"
        action="去浏览书源"
        action-test-id="online-favorites-browse"
        test-id="online-favorites-empty"
        @action="emit('browse')"
      />
      <div v-else class="mw-empty favorites-empty" data-testid="online-favorites-empty">
        <ManagementIcon name="heart" :size="22" />
        <h2>还没有在线收藏</h2>
        <p>浏览书源时点封面右上角的书签，作品会出现在这里。</p>
        <button class="mw-button mw-button-primary" data-testid="online-favorites-browse" @click="emit('browse')">
          去浏览书源
        </button>
      </div>
    </template>

    <template v-else-if="!visible.length">
      <OnlineState v-if="reader()" :surface="surface" title="没有匹配的收藏" action="清空搜索" @action="keyword = ''" />
      <div v-else class="mw-empty favorites-empty">
        <ManagementIcon name="search" :size="22" />
        <h2>没有匹配的在线收藏</h2>
        <p>{{ updatesOnly ? '可查看全部收藏，或调整搜索词。' : '试试其他标题或作者关键词。' }}</p>
        <button class="mw-button" @click="clearFilters">清除筛选</button>
      </div>
    </template>

    <template v-else>
      <VirtualGrid
        v-if="reader()"
        class="favorites-grid"
        :items="cards"
        item-key="key"
        v-bind="ONLINE_FAVORITES_COVER_GRID"
        data-testid="online-favorites-grid"
      >
        <template #default="{ item }">
          <WorkCoverCard
            :item="item.item"
            :cover="onlineCoverUrl(item.item.sourceId, item.item.cover)"
            :label="reader() && item.item.sourceAvailable ? item.sourceLabel : ''"
            :stamp="item.item.sourceAvailable ? item.sourceLabel.slice(0, 1) : ''"
            :favorite="true"
            favorite-icon="bookmark"
            :surface="surface"
            source-wrap
            :metadata="reader() ? item.readerMeta : item.managementMetadata"
            :badges="item.badges"
            :cover-ratio="reader() ? '2:3' : '3:4'"
            :cover-fit="reader() ? 'cover' : 'contain'"
            :action-label="''"
            :disabled="!item.item.sourceAvailable"
            :open-label="`打开《${item.item.title}》，${item.sourceLabel}${item.readerMeta.length ? `，${item.readerMeta.join('，')}` : ''}`"
            :test-id="`online-favorites-item-${item.item.workKey}`"
            @open="open(item.item)"
            @toggle-favorite="remove(item.item)"
          />
        </template>
      </VirtualGrid>
      <ManagementPagedFeed
        v-else
        :items="pagedCards"
        :page="page"
        :total="cards.length"
        :page-size="48"
        :infinite="false"
        :loading="loading"
        label="在线收藏分页"
        @page-change="changePage"
      >
        <template #default="{ items: pageCards }">
          <div class="mw-file-collection mw-file-grid" data-testid="online-favorites-grid">
            <WorkCoverCard
              v-for="item in pageCards"
              :key="item.key"
              :item="item.item"
              :cover="onlineCoverUrl(item.item.sourceId, item.item.cover)"
              :label="reader() ? item.sourceLabel : ''"
              :stamp="item.sourceLabel.slice(0, 1)"
              :favorite="true"
              favorite-icon="bookmark"
              :surface="surface"
              :metadata="reader() ? item.readerMeta : item.managementMetadata"
              :badges="item.badges"
              :cover-ratio="reader() ? '2:3' : '3:4'"
              :cover-fit="reader() ? 'cover' : 'contain'"
              :test-id="`online-favorites-item-${item.item.workKey}`"
              @open="open(item.item)"
              @toggle-favorite="remove(item.item)"
            />
          </div>
        </template>
      </ManagementPagedFeed>
    </template>
  </section>
</template>

<style scoped>
.favorites-head {
  display: flex;
  flex-wrap: wrap;
  align-items: flex-end;
  justify-content: space-between;
  gap: 14px 24px;
  padding-bottom: 14px;
  border-bottom: 1px solid var(--atlas-line);
}
.favorites-head--reader {
  align-items: center;
  padding-bottom: 0;
  border-bottom: 0;
}
/* 管理端收藏的页签已经给出边界，工具栏不再重复一条整宽分隔线。 */
.favorites-head:not(.favorites-head--reader) {
  border-bottom: 0;
}
.favorites-title {
  display: flex;
  align-items: baseline;
  gap: 9px;
}
.favorites-title h2 {
  margin: 0;
  font-size: 17px;
  font-weight: 600;
}
.favorites-title span {
  color: var(--atlas-faint);
  font-size: 11px;
  font-variant-numeric: tabular-nums;
}
.favorites-tools {
  display: flex;
  flex-wrap: wrap;
  align-items: center;
  gap: 10px;
}
.favorites-tools :deep(.atlas-search) {
  width: 260px;
}
/* 阅读端工具条与「本地喜欢」共用一行：搜索吃满剩余宽度，排序贴右，不换行。 */
.favorites-head--reader .favorites-tools {
  flex-wrap: nowrap;
  gap: 12px;
  width: 100%;
  margin: 14px 0 20px;
}
.favorites-head:not(.favorites-head--reader) .favorites-tools {
  width: 100%;
}
.favorites-head--reader .favorites-tools :deep(.atlas-search) {
  flex: 1 1 auto;
  width: auto;
  min-width: 0;
}
.favorites-updates {
  display: inline-flex;
  align-items: center;
  gap: 6px;
  min-height: 36px;
  color: var(--atlas-muted);
  font-size: 13px;
  cursor: pointer;
}
.favorites-updates input {
  accent-color: var(--atlas-accent);
}
.favorites-check {
  margin-left: auto;
}
.favorites-head:not(.favorites-head--reader) .favorites-tools :deep(.favorites-sort-control) {
  max-width: 190px;
}
.favorites-head--reader .favorites-tools :deep(.favorites-sort-select) {
  flex: none;
  min-height: 44px;
  letter-spacing: 0.12em;
}
.favorites-notice {
  margin: 10px 0 0;
  color: var(--atlas-warning);
  font-size: 12px;
}
.favorites-empty {
  margin-top: 28px;
}
.favorites-grid {
  margin-top: 0;
}
@media (max-width: 760px) {
  .favorites-tools {
    width: 100%;
  }
}
</style>
