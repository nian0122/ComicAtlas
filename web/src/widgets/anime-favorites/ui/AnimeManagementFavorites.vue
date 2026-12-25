<script setup lang="ts">
import { computed, ref, watch } from 'vue'
import { useAnimeFavoriteStore, type AnimeFavoriteView } from '@/entities/anime'
import { ManagementIcon } from '@/shared/ui/management'
import { ManagementPagedFeed } from '@/shared/ui/pagination'
import { AppSearch } from '@/shared/ui/search'
import { AppSelect, type AppSelectOption } from '@/shared/ui/select'
import { WorkCoverCard } from '@/shared/ui/work-cover-card'

type AnimeFavoriteSort = 'recent' | 'title'

const emit = defineEmits<{ open: [favorite: AnimeFavoriteView]; browse: [] }>()
const PAGE_SIZE = 48
const store = useAnimeFavoriteStore()
const keyword = ref('')
const sort = ref<AnimeFavoriteSort>('recent')
const updatedOnly = ref(false)
const page = ref(1)
const sortOptions: AppSelectOption[] = [
  { value: 'recent', label: '最近收藏' },
  { value: 'title', label: '标题' },
]
const collator = new Intl.Collator('zh-Hans-CN', { numeric: true, sensitivity: 'base' })
const updatedCount = computed(() => store.items.filter((item) => item.newEpisodes > 0).length)
const cards = computed(() => {
  const text = keyword.value.trim().toLowerCase()
  const filtered = store.items.filter((item) => {
    if (updatedOnly.value && item.newEpisodes <= 0) return false
    if (!text) return true
    return (
      item.title.toLowerCase().includes(text) ||
      item.sourceName.toLowerCase().includes(text) ||
      item.sourceId.toLowerCase().includes(text)
    )
  })
  const sorted =
    sort.value === 'title'
      ? [...filtered].sort((left, right) => collator.compare(left.title, right.title))
      : [...filtered].sort((left, right) => Date.parse(right.createdAt) - Date.parse(left.createdAt))
  return sorted.map((item) => {
    const sourceLabel = item.sourceAvailable ? item.sourceName || item.sourceId : '来源不可用'
    return {
      key: `${item.sourceId}:${item.workKey || item.url}`,
      item,
      sourceLabel,
      metadata: [sourceLabel, ...(item.lastError ? [`最近检查：${item.lastError}`] : [])],
      badges: item.newEpisodes > 0 ? [{ text: `新剧集 ${item.newEpisodes}`, tone: 'accent' as const }] : [],
    }
  })
})
const pageCount = computed(() => Math.max(1, Math.ceil(cards.value.length / PAGE_SIZE)))
const pagedCards = computed(() => cards.value.slice((page.value - 1) * PAGE_SIZE, page.value * PAGE_SIZE))

watch([keyword, sort, updatedOnly], () => {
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
  updatedOnly.value = false
}

function changePage(target: number) {
  if (target < 1 || target > pageCount.value) return
  page.value = target
  window.scrollTo({ top: 0, behavior: 'auto' })
}

function open(favorite: AnimeFavoriteView) {
  if (!favorite.sourceAvailable) return
  emit('open', favorite)
}

function remove(favorite: AnimeFavoriteView) {
  void store.remove(favorite)
}
</script>

<template>
  <section class="anime-management-favorites" aria-label="动漫收藏">
    <header class="anime-favorites-head">
      <div class="anime-favorites-title">
        <h2>动漫收藏</h2>
        <span>{{ store.items.length }} 部</span>
      </div>
      <div v-if="store.items.length" class="anime-favorites-tools">
        <AppSearch
          v-model="keyword"
          label="搜索动漫收藏"
          placeholder="搜索收藏的标题或来源"
          test-id="anime-favorites-search"
        />
        <AppSelect
          :model-value="sort"
          :options="sortOptions"
          class="anime-favorites-sort-control"
          label="动漫收藏排序"
          test-id="anime-favorites-sort"
          @update:model-value="sort = $event as AnimeFavoriteSort"
        />
        <label class="anime-favorites-updates">
          <input v-model="updatedOnly" type="checkbox" />有新剧集（{{ updatedCount }}）
        </label>
      </div>
    </header>

    <p
      v-if="store.message"
      class="anime-favorites-message"
      :class="{ 'is-error': store.messageError }"
      :role="store.messageError ? 'alert' : 'status'"
      data-testid="anime-favorites-message"
    >
      {{ store.message }}
    </p>

    <div v-if="store.loading && !store.loaded" class="mw-loading" role="status">正在读取动漫收藏…</div>
    <div v-else-if="store.error" class="mw-error" role="alert" data-testid="anime-favorites-error">
      {{ store.error }}<button class="mw-button" type="button" @click="store.load()">重试</button>
    </div>
    <div
      v-else-if="store.loaded && !store.items.length"
      class="mw-empty anime-favorites-empty"
      data-testid="anime-favorites-empty"
    >
      <ManagementIcon name="heart" :size="22" />
      <h2>还没有动漫收藏</h2>
      <p>在动漫在线打开作品并点击心形收藏，追番发现的新剧集也会出现在这里。</p>
      <button
        class="mw-button mw-button-primary"
        type="button"
        data-testid="anime-favorites-browse"
        @click="emit('browse')"
      >
        去动漫在线
      </button>
    </div>
    <div v-else-if="!cards.length" class="mw-empty anime-favorites-empty" data-testid="anime-favorites-filter-empty">
      <ManagementIcon name="search" :size="22" />
      <h2>没有匹配的动漫收藏</h2>
      <p>{{ updatedOnly ? '可查看全部收藏，或调整搜索词。' : '试试其他标题或来源关键词。' }}</p>
      <button class="mw-button" type="button" @click="clearFilters">清除筛选</button>
    </div>
    <ManagementPagedFeed
      v-else
      :items="pagedCards"
      :page="page"
      :total="cards.length"
      :page-size="PAGE_SIZE"
      :infinite="false"
      :loading="store.loading"
      label="动漫收藏分页"
      @page-change="changePage"
    >
      <template #default="{ items: pageCards }">
        <div class="mw-file-collection mw-file-grid" data-testid="anime-favorites-grid">
          <WorkCoverCard
            v-for="item in pageCards"
            :key="item.key"
            :item="{ title: item.item.title, cover: item.item.posterUrl || '' }"
            :label="item.sourceLabel"
            :stamp="item.sourceLabel.slice(0, 1)"
            :favorite="true"
            favorite-icon="heart"
            :pending="store.isPending(item.item.sourceId, item.item.url)"
            surface="management"
            :metadata="item.metadata"
            :badges="item.badges"
            cover-ratio="3:4"
            cover-fit="contain"
            :disabled="!item.item.sourceAvailable"
            :open-label="`打开《${item.item.title}》，${item.sourceLabel}`"
            :test-id="`anime-favorites-item-${item.item.workKey || item.item.sourceId}`"
            @open="open(item.item)"
            @toggle-favorite="remove(item.item)"
          />
        </div>
      </template>
    </ManagementPagedFeed>
  </section>
</template>

<style scoped>
.anime-management-favorites {
  margin-top: 16px;
}
.anime-favorites-head {
  display: flex;
  flex-wrap: wrap;
  align-items: flex-end;
  justify-content: space-between;
  gap: 14px 24px;
  padding-bottom: 14px;
}
.anime-favorites-title {
  display: flex;
  align-items: baseline;
  gap: 9px;
}
.anime-favorites-title h2 {
  margin: 0;
  font-size: 17px;
  font-weight: 600;
}
.anime-favorites-title span {
  color: var(--atlas-faint);
  font-size: 11px;
  font-variant-numeric: tabular-nums;
}
.anime-favorites-tools {
  display: flex;
  flex-wrap: wrap;
  align-items: center;
  gap: 10px;
  width: 100%;
}
.anime-favorites-tools :deep(.atlas-search) {
  width: 280px;
  max-width: 100%;
}
.anime-favorites-tools :deep(.anime-favorites-sort-control) {
  max-width: 190px;
}
.anime-favorites-updates {
  display: inline-flex;
  align-items: center;
  gap: 6px;
  min-height: 36px;
  color: var(--atlas-muted);
  font-size: 13px;
  cursor: pointer;
}
.anime-favorites-updates input {
  accent-color: var(--atlas-accent);
}
.anime-favorites-message {
  margin: 0 0 12px;
  color: var(--atlas-success);
  font-size: 12px;
}
.anime-favorites-message.is-error {
  color: var(--atlas-error);
}
.anime-favorites-empty {
  margin-top: 28px;
}
@media (max-width: 760px) {
  .anime-favorites-tools :deep(.atlas-search) {
    width: 100%;
  }
}
</style>
