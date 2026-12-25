<script setup lang="ts">
import { computed, ref } from 'vue'
import { useAnimeFavoriteStore, type AnimeFavoriteView } from '@/entities/anime'
import { AppButton } from '@/shared/ui/button'
import { AppSearch } from '@/shared/ui/search'
import { AppSelect, type AppSelectOption } from '@/shared/ui/select'
import { ReadingState } from '@/shared/ui/reading'
import { VirtualGrid } from '@/shared/ui/virtual-grid'
import { ONLINE_FAVORITES_COVER_GRID, WorkCoverCard } from '@/shared/ui/work-cover-card'

type AnimeFavoriteSort = 'recent' | 'title'

const emit = defineEmits<{ open: [favorite: AnimeFavoriteView]; browse: [] }>()

const store = useAnimeFavoriteStore()
const keyword = ref('')
const sort = ref<AnimeFavoriteSort>('recent')
const sortOptions: AppSelectOption[] = [
  { value: 'recent', label: '最近收藏' },
  { value: 'title', label: '标题' },
]
const collator = new Intl.Collator('zh-Hans-CN', { numeric: true, sensitivity: 'base' })
const cards = computed(() => {
  const text = keyword.value.trim().toLowerCase()
  const filtered = store.items.filter((item) => {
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
  return sorted.map((item) => ({
    key: `${item.sourceId}:${item.workKey || item.url}`,
    item,
    sourceLabel: item.sourceAvailable ? item.sourceName || item.sourceId : '来源不可用',
    metadata: item.newEpisodes > 0 ? [`新剧集 ${item.newEpisodes}`] : [],
  }))
})
function open(item: AnimeFavoriteView) {
  if (!item.sourceAvailable) return
  emit('open', item)
}
function remove(item: AnimeFavoriteView) {
  void store.remove(item)
}
</script>

<template>
  <section class="anime-favorites-panel" aria-label="动漫收藏" data-testid="anime-favorites-panel">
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
        class="anime-favorites-sort"
        label="动漫收藏排序"
        variant="inline"
        @update:model-value="sort = $event as AnimeFavoriteSort"
      />
    </div>

    <p
      v-if="store.message"
      class="anime-favorites-message"
      :class="{ 'is-error': store.messageError }"
      :role="store.messageError ? 'alert' : 'status'"
      data-testid="anime-favorites-message"
    >
      {{ store.message }}
    </p>

    <ReadingState v-if="store.loading && !store.loaded" loading :columns="5" />
    <div v-else-if="store.error" class="ca-inline-error" role="alert">
      {{ store.error }}<AppButton variant="text" @click="store.load()">重试</AppButton>
    </div>
    <div v-else-if="store.loaded && !store.items.length" data-testid="anime-favorites-empty">
      <ReadingState
        title="还没有动漫收藏"
        message="在动漫馆打开作品，点心形收藏；追番发现的新剧集也会出现在这里。"
        action="去动漫馆"
        @action="emit('browse')"
      />
    </div>
    <div v-else-if="!cards.length" data-testid="anime-favorites-search-empty">
      <ReadingState title="没有找到相关动漫收藏" action="清除搜索" @action="keyword = ''" />
    </div>
    <VirtualGrid
      v-else
      :items="cards"
      item-key="key"
      v-bind="ONLINE_FAVORITES_COVER_GRID"
      data-testid="anime-favorites-grid"
    >
      <template #default="{ item }">
        <WorkCoverCard
          :item="{ title: item.item.title, cover: item.item.posterUrl || '' }"
          :label="item.sourceLabel"
          :stamp="item.item.sourceAvailable ? item.sourceLabel.slice(0, 1) : ''"
          :favorite="true"
          favorite-icon="heart"
          :pending="store.isPending(item.item.sourceId, item.item.url)"
          :surface="'reader'"
          source-wrap
          :metadata="item.metadata"
          :disabled="!item.item.sourceAvailable"
          :open-label="`打开《${item.item.title}》，${item.sourceLabel}`"
          :test-id="`anime-favorites-item-${item.item.workKey || item.item.sourceId}`"
          @open="open(item.item)"
          @toggle-favorite="remove(item.item)"
        />
      </template>
    </VirtualGrid>
  </section>
</template>

<style scoped>
.anime-favorites-panel {
  min-width: 0;
}
.anime-favorites-tools {
  display: flex;
  align-items: center;
  gap: 12px;
  margin: 14px 0 20px;
}
.anime-favorites-tools :deep(.atlas-search) {
  flex: 1 1 auto;
  min-width: 0;
}
.anime-favorites-tools :deep(.anime-favorites-sort) {
  flex: none;
  min-height: 44px;
  letter-spacing: 0.12em;
}
.anime-favorites-message {
  margin: 0 0 12px;
  color: var(--atlas-success);
  font-size: 12px;
}
.anime-favorites-message.is-error {
  color: var(--atlas-error);
}
</style>
