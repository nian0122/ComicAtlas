<script setup lang="ts">
import { computed, nextTick, onBeforeUnmount, ref, watch } from 'vue'
import { useAnimeFavoriteStore, type AnimeHomeTab, type AnimeMediaSummary, type AnimeSource } from '@/entities/anime'
import { buildResultPageBlocks, pageIntent, resultPageCount } from '@/shared/lib/result-pages'
import { IdentityTile } from '@/shared/ui/identity-tile'
import { AppButton } from '@/shared/ui/button'
import { AppPagination } from '@/shared/ui/pagination'
import { AppSearch } from '@/shared/ui/search'
import { ReadingIcon } from '@/shared/ui/reading'
import { VirtualGrid } from '@/shared/ui/virtual-grid'
import { toAnimeDisplayWork, type AnimeDisplayWork } from '../model/display'
import { ANIME_MANAGEMENT_GRID, ANIME_READER_GRID } from '../model/grid'
import { animeSourceMeta } from '../model/source-display'
import type { AnimeSurface } from '../model/surface'
import AnimePosterCard from './AnimePosterCard.vue'
import AnimeState from './AnimeState.vue'

const props = withDefaults(
  defineProps<{
    surface?: AnimeSurface
    source: AnimeSource
    tabs: AnimeHomeTab[]
    activeSection: number
    homeItems: AnimeMediaSummary[]
    homePageStarts: number[]
    homeLoading: boolean
    homeError: string
    homeHasNext: boolean
    homeLoadingMore: boolean
    homeMoreError: string
    keyword: string
    activeKeyword: string
    searching: boolean
    searchError: string
    searchItems: AnimeMediaSummary[]
    searchPageStarts: number[]
    searchHasNext: boolean
    searchLoadingMore: boolean
    searchMoreError: string
  }>(),
  { surface: 'management' },
)
const emit = defineEmits<{
  back: []
  'update:keyword': [value: string]
  submitSearch: []
  searchSettled: []
  clearSearch: []
  retrySearch: []
  retryHome: []
  selectSection: [section: number]
  loadMoreHome: []
  loadMoreSearch: []
  openWork: [summary: AnimeMediaSummary]
}>()

const reader = computed(() => props.surface === 'reader')
const favorites = useAnimeFavoriteStore()
const resultsWrap = ref<HTMLElement>()
const filterbar = ref<HTMLElement>()
const sentinel = ref<HTMLElement>()
let observer: IntersectionObserver | undefined
let layoutObserver: ResizeObserver | undefined
let settleTimer: ReturnType<typeof setTimeout> | undefined
let pendingPage: number | null = null

watch(
  () => [props.activeSection, props.tabs] as const,
  () => {
    pendingPage = null
  },
)

const displayItems = computed<AnimeMediaSummary[]>(() => {
  if (props.activeKeyword) return props.searchItems
  return props.homeItems
})

const homeCount = computed(() => props.homeItems.length)
const hasNext = computed(() => (props.activeKeyword ? props.searchHasNext : props.homeHasNext))
const loadingMore = computed(() => (props.activeKeyword ? props.searchLoadingMore : props.homeLoadingMore))
const moreError = computed(() => (props.activeKeyword ? props.searchMoreError : props.homeMoreError))
const initialLoading = computed(() => (props.activeKeyword ? props.searching : props.homeLoading))
const initialError = computed(() => (props.activeKeyword ? props.searchError : props.homeError))

const resultBlocks = computed(() => {
  const starts = props.activeKeyword ? props.searchPageStarts : props.homePageStarts
  let offset = 0
  return buildResultPageBlocks(starts, displayItems.value).map((block) => {
    const works = block.items.map(toAnimeDisplayWork)
    const startIndex = offset
    offset += works.length
    return { key: block.key, page: block.page, works, startIndex }
  })
})
const loadedPages = computed(() => resultBlocks.value.length)
const resultPages = computed(() => resultPageCount(loadedPages.value, hasNext.value))
const showResults = computed(() => !initialLoading.value && !initialError.value && resultBlocks.value.length > 0)
const showMoreEnd = computed(() => showResults.value && !hasNext.value && !loadingMore.value && !moreError.value)

const resultMeta = computed(() => {
  if (props.activeKeyword) {
    if (props.searching) return '搜索中…'
    if (props.searchError) return ''
    return `已加载 ${props.searchItems.length} 部`
  }
  if (props.homeLoading) return '读取中…'
  if (props.homeError) return ''
  return `已加载 ${homeCount.value} 部`
})
const resultsTestId = computed(() => (props.activeKeyword ? 'anime-search-results' : 'anime-home-results'))
const gridLayout = computed(() => (reader.value ? ANIME_READER_GRID : ANIME_MANAGEMENT_GRID))

function chooseSection(section: number) {
  if (!props.tabs.some((tab) => tab.index === section)) return
  pendingPage = null
  emit('selectSection', section)
}

function onSectionKey(event: KeyboardEvent) {
  if (!['ArrowLeft', 'ArrowRight', 'Home', 'End'].includes(event.key)) return
  const tabs = [...(event.currentTarget as HTMLElement).querySelectorAll<HTMLElement>('[role="tab"]')]
  const index = tabs.indexOf(document.activeElement as HTMLElement)
  if (index < 0) return
  event.preventDefault()
  const nextIndex =
    event.key === 'Home'
      ? 0
      : event.key === 'End'
        ? tabs.length - 1
        : (index + (event.key === 'ArrowRight' ? 1 : -1) + tabs.length) % tabs.length
  const next = tabs[nextIndex]
  if (!next) return
  next.focus()
  next.click()
}

function onSearchInput(value: string) {
  emit('update:keyword', value)
}

function openDisplayWork(item: AnimeDisplayWork) {
  emit('openWork', item.summary)
}

function toggleFavorite(item: AnimeDisplayWork) {
  void favorites.toggle({
    sourceId: props.source.id,
    url: item.url,
    title: item.title,
    posterUrl: item.cover || undefined,
    type: item.type || undefined,
    sourceName: props.source.name,
  })
}

async function focusSearch() {
  await nextTick()
  document.querySelector<HTMLInputElement>('[data-testid="anime-search-input"]')?.focus()
}

function clearSearch() {
  pendingPage = null
  emit('clearSearch')
  void focusSearch()
}

function requestMore() {
  if (props.activeKeyword) emit('loadMoreSearch')
  else emit('loadMoreHome')
}

function retryMore() {
  pendingPage = null
  requestMore()
}

function stickyOffset() {
  const bar = filterbar.value
  if (!bar) return 0
  const style = getComputedStyle(bar)
  if (style.position !== 'sticky') return 0
  const top = Number.parseFloat(style.top) || 0
  return top + bar.getBoundingClientRect().height
}

function scrollToPage(target: number) {
  const element = resultsWrap.value?.querySelector<HTMLElement>(`[data-anime-page="${target}"]`)
  if (!element) return
  const reduced = window.matchMedia('(prefers-reduced-motion: reduce)').matches
  const top = element.getBoundingClientRect().top + window.scrollY - stickyOffset()
  window.scrollTo({ top: Math.max(0, top), behavior: reduced ? 'auto' : 'smooth' })
}

function goToPage(target: number) {
  const intent = pageIntent(target, loadedPages.value, hasNext.value)
  if (intent === 'none') return
  if (intent === 'scroll') {
    pendingPage = null
    scrollToPage(target)
    return
  }
  pendingPage = target
  requestMore()
}

function maybeLoadMore() {
  const element = sentinel.value
  if (!element) return
  // 打开作品或切换来源后列表只隐藏不卸载；隐藏期间不再追加页。
  if (!resultsWrap.value || resultsWrap.value.offsetParent === null) return
  if (element.getBoundingClientRect().top > window.innerHeight + 600) return
  if (!showResults.value || !hasNext.value || initialLoading.value || loadingMore.value || moreError.value) return
  requestMore()
}

function scheduleSettleCheck() {
  clearTimeout(settleTimer)
  settleTimer = setTimeout(() => maybeLoadMore(), 200)
}

function observeMore() {
  observer?.disconnect()
  observer = undefined
  layoutObserver?.disconnect()
  layoutObserver = undefined
  if (typeof IntersectionObserver !== 'undefined' && sentinel.value) {
    observer = new IntersectionObserver(
      (entries) => {
        if (entries.some((entry) => entry.isIntersecting)) maybeLoadMore()
      },
      { rootMargin: '600px 0px' },
    )
    observer.observe(sentinel.value)
  }
  if (typeof ResizeObserver !== 'undefined' && resultsWrap.value) {
    layoutObserver = new ResizeObserver(() => {
      maybeLoadMore()
      scheduleSettleCheck()
    })
    layoutObserver.observe(resultsWrap.value)
  }
}

watch([sentinel, resultsWrap], observeMore, { flush: 'post' })
watch(resultBlocks, async (blocks) => {
  if (pendingPage === null) return
  const target = pendingPage
  if (!blocks.some((block) => block.page === target)) return
  pendingPage = null
  await nextTick()
  scrollToPage(target)
})
watch(moreError, (error) => {
  if (error) pendingPage = null
})
watch([resultBlocks, hasNext, initialLoading, loadingMore, moreError], async () => {
  await nextTick()
  maybeLoadMore()
  scheduleSettleCheck()
})

onBeforeUnmount(() => {
  observer?.disconnect()
  layoutObserver?.disconnect()
  clearTimeout(settleTimer)
})
</script>

<template>
  <section class="anime-browse" :class="{ 'anime-browse--reader': reader }" data-testid="anime-browse">
    <header v-if="reader" class="anime-source-head">
      <button type="button" class="anime-source-back" data-testid="anime-source-back" @click="emit('back')">
        <ReadingIcon name="back" :size="15" />全部来源
      </button>
      <div class="anime-source-identity">
        <IdentityTile :name="props.source.name" :url="props.source.iconUrl" :size="36" />
        <div class="anime-source-identity-copy">
          <h2>{{ props.source.name }}</h2>
          <p>{{ animeSourceMeta(props.source) }}</p>
        </div>
      </div>
      <div class="anime-source-search">
        <AppSearch
          :model-value="props.keyword"
          label="搜索动漫作品"
          :placeholder="`在 ${props.source.name} 中搜索作品`"
          test-id="anime-search-input"
          :disabled="props.searching"
          @update:model-value="onSearchInput"
          @search="emit('searchSettled')"
          @submit="emit('submitSearch')"
        />
        <AppButton
          variant="secondary"
          class="anime-search-submit"
          data-testid="anime-search-submit"
          :disabled="!props.keyword.trim() || props.searching"
          @click="emit('submitSearch')"
        >
          搜索
        </AppButton>
      </div>
    </header>

    <div ref="filterbar" class="anime-filterbar" :class="{ 'anime-filterbar--reader': reader }">
      <div
        v-if="!props.activeKeyword && props.tabs.length"
        class="anime-sections"
        :class="{ 'anime-sections--reader': reader }"
        role="tablist"
        aria-label="动漫首页分区"
        @keydown="onSectionKey"
      >
        <button
          v-for="tab in props.tabs"
          :key="tab.index"
          type="button"
          class="anime-section"
          :class="{ 'is-active': tab.index === props.activeSection }"
          role="tab"
          :aria-selected="tab.index === props.activeSection"
          :tabindex="tab.index === props.activeSection ? 0 : -1"
          :data-testid="`anime-home-section-${tab.index}`"
          @click="chooseSection(tab.index)"
        >
          {{ tab.name.trim() || '推荐' }}
        </button>
      </div>
      <span v-else-if="props.activeKeyword" class="anime-search-mode">
        <span class="anime-search-mode-label">搜索</span>
        <b>「{{ props.activeKeyword }}」</b>
      </span>

      <div v-if="!reader" class="anime-toolbar-tools">
        <div class="anime-toolbar-search">
          <AppSearch
            :model-value="props.keyword"
            label="搜索动漫作品"
            :placeholder="`在 ${props.source.name} 中搜索作品`"
            test-id="anime-search-input"
            :disabled="props.searching"
            @update:model-value="onSearchInput"
            @search="emit('searchSettled')"
            @submit="emit('submitSearch')"
          />
        </div>
        <AppButton
          variant="secondary"
          class="anime-search-submit"
          data-testid="anime-search-submit"
          :disabled="!props.keyword.trim() || props.searching"
          @click="emit('submitSearch')"
        >
          {{ props.searching ? '正在搜索…' : '搜索' }}
        </AppButton>
        <button
          v-if="props.activeKeyword"
          type="button"
          class="anime-filter-link"
          data-testid="anime-search-reset"
          @click="clearSearch()"
        >
          清除搜索
        </button>
      </div>

      <template v-if="reader">
        <button
          v-if="props.activeKeyword"
          type="button"
          class="anime-filter-link"
          data-testid="anime-search-reset"
          @click="clearSearch()"
        >
          清除搜索
        </button>
        <span class="anime-filter-meta">{{ resultMeta }}</span>
      </template>
    </div>

    <template v-if="props.activeKeyword">
      <AnimeState
        v-if="props.searching && !props.searchItems.length"
        :surface="props.surface"
        loading
        test-id="anime-search-loading"
      >
        正在搜索动漫…
      </AnimeState>
      <AnimeState
        v-else-if="props.searchError"
        :surface="props.surface"
        error
        title="搜索失败"
        :message="props.searchError"
        action="重试"
        test-id="anime-search-error"
        @action="emit('retrySearch')"
      />
      <AnimeState
        v-else-if="!props.searchItems.length"
        :surface="props.surface"
        icon="search"
        title="没有找到相关动漫"
        message="试试其他关键词，或清除搜索回到来源首页。"
        action="清除搜索"
        test-id="anime-search-empty"
        @action="clearSearch()"
      />
    </template>
    <template v-else>
      <AnimeState
        v-if="props.homeLoading && !props.homeItems.length"
        :surface="props.surface"
        loading
        test-id="anime-home-loading"
      >
        正在读取动漫首页…
      </AnimeState>
      <AnimeState
        v-else-if="props.homeError"
        :surface="props.surface"
        error
        title="首页加载失败"
        :message="props.homeError"
        action="重试"
        test-id="anime-home-error"
        @action="emit('retryHome')"
      />
      <AnimeState
        v-else-if="!props.tabs.length"
        :surface="props.surface"
        icon="video"
        title="这个来源暂时没有可浏览的内容"
        message="试试搜索喜欢的作品，或返回来源目录换一个来源。"
        test-id="anime-home-empty"
      />
      <AnimeState
        v-else-if="!props.homeItems.length"
        :surface="props.surface"
        icon="video"
        title="这个分区暂无内容"
        message="换一个分区，或直接搜索作品。"
        test-id="anime-home-section-empty"
      />
    </template>

    <div v-if="showResults" ref="resultsWrap" class="anime-results" :data-testid="resultsTestId">
      <section v-for="block in resultBlocks" :key="block.key" class="anime-results-page" :data-anime-page="block.page">
        <VirtualGrid :items="block.works" item-key="url" class="anime-results-grid" v-bind="gridLayout">
          <template #default="{ item, index }">
            <AnimePosterCard
              :work="item"
              :surface="props.surface"
              :ratio="reader ? '2:3' : '3:4'"
              :test-id="`anime-work-${block.startIndex + index}`"
              :favorite="favorites.isFavoriteUrl(props.source.id, item.summary.url)"
              :favorite-pending="favorites.isPending(props.source.id, item.summary.url)"
              @open="openDisplayWork"
              @toggle-favorite="toggleFavorite"
            />
          </template>
        </VirtualGrid>
        <footer v-if="resultPages > 1" class="anime-results-pager">
          <AppPagination
            :page="block.page"
            :pages="resultPages"
            :disabled="initialLoading || loadingMore"
            label="在线作品分页"
            @change="goToPage"
          />
        </footer>
      </section>
    </div>

    <div ref="sentinel" class="anime-sentinel" data-testid="anime-browse-sentinel" aria-hidden="true"></div>
    <div v-if="showResults && loadingMore" class="anime-loading-more" role="status" data-testid="anime-loading-more">
      正在加载更多…
    </div>
    <p v-if="showMoreEnd" class="anime-end" data-testid="anime-end">已经到底</p>
    <p v-if="showResults && moreError" class="anime-more-error" role="alert" data-testid="anime-load-more-error">
      <span>{{ moreError }}</span>
      <AppButton variant="text" data-testid="anime-load-more-retry" @click="retryMore">重试加载</AppButton>
    </p>
  </section>
</template>

<style scoped>
.anime-browse {
  min-width: 0;
}

/* 阅读端：沿用漫画书源页的同一行门楣、来源身份尺度与搜索位置。 */
.anime-source-head {
  display: flex;
  flex-wrap: wrap;
  align-items: center;
  gap: 14px 20px;
  padding-bottom: 16px;
  border-bottom: 1px solid var(--atlas-line);
}
.anime-source-back {
  display: inline-flex;
  flex: 0 0 auto;
  align-items: center;
  gap: 5px;
  height: 44px;
  padding: 0;
  border: 0;
  background: none;
  color: var(--atlas-muted);
  font: inherit;
  font-size: 11.5px;
  cursor: pointer;
}
.anime-source-back:hover {
  color: var(--atlas-text);
}
.anime-source-back:focus-visible {
  outline: 2px solid var(--atlas-control-focus);
  outline-offset: 2px;
}
.anime-source-identity {
  display: flex;
  flex: 0 0 auto;
  align-items: center;
  gap: 11px;
  min-width: 0;
}
.anime-source-identity-copy {
  min-width: 0;
}
.anime-source-identity-copy h2 {
  margin: 0;
  font-family: var(--reader-display-font);
  font-size: 22px;
  font-weight: 400;
  letter-spacing: 0.1em;
  line-height: 1.25;
  overflow-wrap: anywhere;
}
.anime-source-identity-copy p {
  margin: 2px 0 0;
  color: var(--atlas-faint);
  font-size: 10.5px;
  letter-spacing: 0.08em;
}
.anime-source-search {
  display: flex;
  flex: 1 1 320px;
  align-items: center;
  gap: 10px;
  justify-content: flex-end;
  min-width: 260px;
  max-width: 640px;
  margin-left: auto;
}
.anime-source-search :deep(.atlas-search) {
  flex: 1;
}
.anime-search-submit {
  height: 34px;
  min-height: 34px;
  padding: 0 12px;
}
.anime-browse--reader .anime-search-submit {
  display: none;
}

/* 吸顶排片条：左侧分区页签 / 搜索词，右侧数量；管理端再把搜索框放进来。 */
.anime-filterbar {
  position: sticky;
  top: var(--mw-appbar-height);
  z-index: 4;
  display: flex;
  flex-wrap: wrap;
  align-items: center;
  gap: 10px 16px;
  min-height: 56px;
  margin: 0 0 8px;
  padding: 10px 0;
  border-bottom: 1px solid var(--atlas-line);
  background: var(--mw-canvas);
}
.anime-filterbar--reader {
  position: sticky;
  top: 0;
  z-index: 6;
  min-height: 60px;
  margin-top: 16px;
  padding: 0;
  border-top: 1px solid var(--atlas-line);
  background: var(--atlas-bg);
}
.anime-sections {
  display: flex;
  flex-wrap: wrap;
  gap: 0 26px;
  min-width: 0;
  padding: 0;
}
.anime-section {
  position: relative;
  min-height: 34px;
  padding: 0 0 10px;
  border: 0;
  background: none;
  color: var(--atlas-muted);
  font: inherit;
  font-size: 13px;
  cursor: pointer;
  transition: color 140ms ease;
}
.anime-section:hover {
  color: var(--atlas-text);
}
.anime-section:focus-visible {
  outline: 2px solid var(--atlas-control-focus);
  outline-offset: 2px;
  border-radius: 2px;
}
.anime-section.is-active {
  color: var(--atlas-text);
  font-weight: 600;
}
.anime-section.is-active::after {
  position: absolute;
  right: 0;
  bottom: -1px;
  left: 0;
  height: 2px;
  background: var(--atlas-accent);
  content: '';
}
.anime-sections--reader {
  flex: 1 1 auto;
  flex-wrap: nowrap;
  max-width: 100%;
  min-height: 60px;
  overflow-x: auto;
  align-items: stretch;
  gap: 26px;
  scrollbar-width: none;
}
.anime-sections--reader::-webkit-scrollbar {
  display: none;
}
.anime-sections--reader .anime-section {
  flex: none;
  height: 60px;
  min-width: 44px;
  min-height: 44px;
  padding: 0 10px;
  border-bottom: 2px solid transparent;
  border-radius: 0;
  color: var(--atlas-muted);
  font-family: var(--reader-display-font);
  font-size: 12.5px;
  letter-spacing: 0.1em;
  white-space: nowrap;
}
.anime-sections--reader .anime-section:hover {
  color: var(--atlas-text);
}
.anime-sections--reader .anime-section.is-active {
  color: var(--atlas-text);
  font-weight: 400;
  border-bottom-color: var(--atlas-text);
  background: none;
}
.anime-sections--reader .anime-section.is-active::after {
  content: none;
}
.anime-search-mode {
  display: inline-flex;
  align-items: baseline;
  gap: 6px;
  min-width: 0;
  font-size: 14px;
  color: var(--atlas-text);
}
.anime-search-mode-label {
  flex: none;
  color: var(--atlas-muted);
  font-size: 11px;
  letter-spacing: 0.1em;
}
.anime-search-mode b {
  overflow: hidden;
  font-weight: 600;
  text-overflow: ellipsis;
  white-space: nowrap;
}
.anime-toolbar-tools {
  display: flex;
  flex: 1 1 auto;
  align-items: center;
  justify-content: flex-end;
  gap: 8px;
  min-width: 0;
}
.anime-toolbar-search {
  flex: 0 1 300px;
  min-width: 170px;
  max-width: 340px;
  --atlas-control-size: 34px;
}
.anime-toolbar-search :deep(.atlas-search) {
  flex: 1;
}
.anime-filter-link {
  display: inline-flex;
  align-items: center;
  min-height: 34px;
  padding: 0 4px;
  border: 0;
  background: none;
  color: var(--atlas-muted);
  font: inherit;
  font-size: 12px;
  cursor: pointer;
}
.anime-filter-link:hover {
  color: var(--atlas-text);
  text-decoration: underline;
  text-underline-offset: 4px;
}
.anime-filter-link:focus-visible {
  outline: 2px solid var(--atlas-control-focus);
  outline-offset: 2px;
}
.anime-filter-meta {
  margin-left: auto;
  color: var(--atlas-faint);
  font-size: 10.5px;
  letter-spacing: 0.06em;
  font-variant-numeric: tabular-nums;
  white-space: nowrap;
}

/* 结果：全部作品直接进入虚拟网格，每个真实加载批次一个页块与页码入口。 */
.anime-results {
  min-width: 0;
}
.anime-browse--reader .anime-results {
  padding-top: 2px;
}
.anime-results-page {
  min-width: 0;
}
.anime-results-grid {
  padding-bottom: 4px;
}
.anime-results-pager {
  display: flex;
  justify-content: center;
  margin: 18px 0 26px;
}
.anime-sentinel {
  height: 1px;
}
.anime-loading-more,
.anime-end {
  padding: 22px 0 8px;
  color: var(--atlas-faint);
  font-size: 11px;
  text-align: center;
}
.anime-end {
  padding-top: 18px;
  font-variant-numeric: tabular-nums;
}
.anime-more-error {
  display: flex;
  flex-wrap: wrap;
  align-items: center;
  justify-content: center;
  gap: 4px 8px;
  max-width: 420px;
  margin: 0 auto;
  padding: 12px 0;
  color: var(--atlas-error);
  font-size: 11px;
  line-height: 1.6;
  text-align: center;
}
.anime-more-error span {
  overflow-wrap: anywhere;
}
@media (max-width: 899px) {
  .anime-source-head {
    padding-bottom: 14px;
  }
  .anime-source-search {
    flex: 1 1 100%;
    min-width: 0;
    max-width: none;
    margin-left: 0;
  }
  .anime-filterbar {
    position: static;
  }
  .anime-browse--reader .anime-filterbar {
    position: sticky;
    top: env(safe-area-inset-top);
  }
  .anime-filter-meta {
    display: none;
  }
  .anime-browse--reader .anime-filter-link {
    min-height: 44px;
    margin-left: auto;
    padding: 0 8px;
  }
  .anime-browse--reader .anime-search-mode {
    flex: 1;
    overflow: hidden;
  }
  .anime-browse:not(.anime-browse--reader) .anime-filterbar {
    gap: 8px;
  }
  .anime-browse:not(.anime-browse--reader) .anime-toolbar-tools {
    flex: 1 1 100%;
    justify-content: flex-start;
  }
  .anime-browse:not(.anime-browse--reader) .anime-toolbar-search {
    flex: 1 1 180px;
    min-width: 0;
    max-width: none;
  }
}
@media (max-width: 599px) {
  .anime-sections--reader {
    gap: 26px;
  }
}
@media (pointer: coarse) {
  .anime-section {
    min-height: 44px;
  }
}
@media (prefers-reduced-motion: reduce) {
  .anime-section {
    transition: none;
  }
}
</style>
