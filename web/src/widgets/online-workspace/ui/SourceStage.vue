<script setup lang="ts">
import { vHorizontalScroll } from '@/shared/lib/horizontal-scroll'
import { computed, nextTick, onBeforeUnmount, ref, watch } from 'vue'
import {
  languageLabel,
  onlineCoverUrl,
  type OnlineFilterChange,
  type OnlineMangaSummary,
  type OnlineSource,
  type SourceIdentity,
} from '@/entities/online-source'
import { useOnlineFavorites } from '@/entities/online-favorite'
import { IdentityTile } from '@/shared/ui/identity-tile'
import { ManagementIcon } from '@/shared/ui/management'
import { AppButton } from '@/shared/ui/button'
import { AppPagination } from '@/shared/ui/pagination'
import { AppSearch } from '@/shared/ui/search'
import { VirtualGrid } from '@/shared/ui/virtual-grid'
import type { OnlineSurface } from '../model/surface'
import { pageIntent } from '../model/result-pages'
import { useSourceStage, type SourceStageFilters } from '../model/use-source-stage'
import OnlineIcon from './OnlineIcon.vue'
import OnlineState from './OnlineState.vue'
import { WorkCoverCard, READING_COVER_GRID } from '@/shared/ui/work-cover-card'
import SourceFilterDialog from './SourceFilterDialog.vue'

const props = defineProps<{
  source: OnlineSource
  identity?: SourceIdentity
  initialSection?: string
  initialCategory?: string
  initialKeyword?: string
  initialFilters?: string
  /** URL 是否显式带了搜索/筛选参数；没有时允许恢复按来源记住的状态。 */
  stageExplicit?: boolean
  surface?: OnlineSurface
}>()
const emit = defineEmits<{
  back: []
  openWork: [item: OnlineMangaSummary]
  filtersChange: [filters: SourceStageFilters]
}>()

const favorites = useOnlineFavorites()
const initial = computed<SourceStageFilters>(() => ({
  section: props.initialSection ?? '',
  category: props.initialCategory ?? '',
  keyword: props.initialKeyword ?? '',
  filters: props.initialFilters ?? '',
}))
const explicitStage = computed(() => props.stageExplicit === true)
const sourceId = computed(() => props.source.id)
const {
  sections,
  groupedCategories,
  hasCategories,
  sectionId,
  categoryId,
  keyword,
  activeKeyword,
  activeCategoryTitle,
  searching,
  filteredView,
  searchView,
  filterCount,
  filterDescriptors,
  filterLoading,
  filterError,
  hasFilters,
  appliedFilters,
  items,
  resultBlocks,
  loadedPages,
  resultPages,
  hasNext,
  loading,
  loadingMore,
  resultError,
  loadMoreError,
  activeLabel,
  frameLoading,
  frameError,
  unsupported,
  search,
  clearSearch,
  applyFilters,
  clearFilters,
  selectSection,
  selectCategory,
  loadMore,
  retry,
  retryFrame,
} = useSourceStage(sourceId, initial, (filters) => emit('filtersChange', filters), explicitStage)

const filterOpen = ref(false)
const reader = () => props.surface === 'reader'
const sentinel = ref<HTMLElement>()
const gridWrap = ref<HTMLElement>()
const filterbar = ref<HTMLElement>()
let observer: IntersectionObserver | undefined
let layoutObserver: ResizeObserver | undefined
let settleTimer: ReturnType<typeof setTimeout> | undefined

const initialLoading = computed(() => frameLoading.value && !sections.value.length && !searchView.value)
const resultCount = computed(() => items.value.length)
const filterButtonCount = computed(() => filterCount.value + (categoryId.value ? 1 : 0))

function identityMeta() {
  const extension = props.identity?.extensionName
  return [
    languageLabel(props.source.language),
    extension && extension !== props.source.name ? extension : '',
    ...(reader() ? [] : [`v${props.source.version}`]),
  ]
    .filter(Boolean)
    .join(' · ')
}

function submitSearch() {
  search()
}

function onSearchInput() {
  if (!keyword.value.trim() && activeKeyword.value) clearSearch()
}

function applyCategory(categoryIdValue: string) {
  if (!categoryIdValue) {
    selectCategory(null)
    return
  }
  const category = groupedCategories.value.flatMap((group) => group.items).find((item) => item.id === categoryIdValue)
  if (category) selectCategory(category)
}

/** 对话框同时可能带分类与来源筛选；真实来源只会命中其中一种能力。 */
function applyDialog(categoryIdValue: string, changes: OnlineFilterChange[]) {
  if (categoryIdValue !== categoryId.value) {
    applyCategory(categoryIdValue)
    return
  }
  applyFilters(changes)
}

function toggleFavorite(item: OnlineMangaSummary) {
  void favorites.toggle({
    sourceId: props.source.id,
    workKey: item.workKey,
    title: item.title || item.workKey,
    author: item.author,
    cover: item.cover,
    sourceName: props.source.name,
  })
}

function maybeLoadMore() {
  const element = sentinel.value
  if (!element) return
  // 打开作品后列表只隐藏不卸载；隐藏期间不再追加页。
  if (!gridWrap.value || gridWrap.value.offsetParent === null) return
  if (element.getBoundingClientRect().top > window.innerHeight + 600) return
  if (hasNext.value && !loading.value && !loadingMore.value && !resultError.value) loadMore()
}

function scheduleSettleCheck() {
  clearTimeout(settleTimer)
  settleTimer = setTimeout(() => maybeLoadMore(), 200)
}

/** 已加载页只做定位；来源接口没有总页数，下一页入口才发请求。 */
function stickyOffset() {
  const bar = filterbar.value
  if (!bar) return 0
  const style = getComputedStyle(bar)
  if (style.position !== 'sticky') return 0
  const top = Number.parseFloat(style.top) || 0
  return top + bar.getBoundingClientRect().height
}

function scrollToPage(target: number) {
  const element = gridWrap.value?.querySelector<HTMLElement>(`[data-source-page="${target}"]`)
  if (!element) return
  const reduced = window.matchMedia('(prefers-reduced-motion: reduce)').matches
  const top = element.getBoundingClientRect().top + window.scrollY - stickyOffset()
  window.scrollTo({ top: Math.max(0, top), behavior: reduced ? 'auto' : 'smooth' })
}

async function goToPage(target: number) {
  const intent = pageIntent(target, loadedPages.value, hasNext.value)
  if (intent === 'none') return
  if (intent === 'load') {
    const loaded = resultBlocks.value.length
    await loadMore()
    await nextTick()
    // 加载失败或来源返回空页时没有新页块，不把用户滚动到未加载的位置。
    if (resultBlocks.value.length === loaded) return
  }
  scrollToPage(target)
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
  if (typeof ResizeObserver !== 'undefined' && gridWrap.value) {
    layoutObserver = new ResizeObserver(() => {
      maybeLoadMore()
      scheduleSettleCheck()
    })
    layoutObserver.observe(gridWrap.value)
  }
}

watch(sentinel, observeMore, { flush: 'post' })
watch([() => items.value.length, hasNext, loading, loadingMore, resultError], async () => {
  await nextTick()
  maybeLoadMore()
  scheduleSettleCheck()
})

/** 栏目页签遵循 tablist 约定：左右键移动焦点并切换栏目。 */
function onSectionKey(event: KeyboardEvent) {
  if (event.key !== 'ArrowLeft' && event.key !== 'ArrowRight') return
  const tabs = [...(event.currentTarget as HTMLElement).querySelectorAll<HTMLElement>('[role="tab"]')]
  const index = tabs.indexOf(document.activeElement as HTMLElement)
  if (index < 0) return
  event.preventDefault()
  const next = tabs[(index + (event.key === 'ArrowRight' ? 1 : -1) + tabs.length) % tabs.length]
  next?.focus()
  next?.click()
}

onBeforeUnmount(() => {
  clearTimeout(settleTimer)
  observer?.disconnect()
  layoutObserver?.disconnect()
})
</script>

<template>
  <section class="source-stage" :class="{ 'source-stage--reader': reader() }" data-testid="source-stage">
    <header class="source-stage-head">
      <button class="source-back" data-testid="source-stage-back" @click="emit('back')">
        <OnlineIcon v-if="reader()" name="back" :size="15" />
        <ManagementIcon v-else name="back" :size="15" />全部书源
      </button>
      <div class="source-identity">
        <IdentityTile :name="source.name" :url="identity?.iconUrl" :size="36" />
        <div class="source-identity-copy">
          <h2>{{ source.name }}</h2>
          <p>{{ identityMeta() }}</p>
        </div>
      </div>
      <div class="source-search">
        <AppSearch
          v-model="keyword"
          label="搜索在线作品"
          :placeholder="`在 ${source.name} 中搜索作品`"
          data-testid="source-search"
          @search="onSearchInput()"
          @submit="submitSearch()"
        />
        <AppButton :variant="reader() ? 'secondary' : 'primary'" :disabled="!keyword.trim()" @click="submitSearch()">
          搜索
        </AppButton>
      </div>
    </header>

    <OnlineState v-if="reader() && initialLoading" :surface="surface" loading>正在读取栏目与分类…</OnlineState>
    <div v-else-if="initialLoading" class="mw-loading" role="status">正在读取栏目与分类…</div>

    <OnlineState
      v-else-if="reader() && frameError && !searchView"
      :surface="surface"
      error
      :title="frameError"
      action="重试"
      @action="retryFrame()"
    />
    <p v-else-if="frameError && !searchView" class="mw-error" role="alert">
      {{ frameError }}<button class="mw-button" @click="retryFrame()">重试</button>
    </p>

    <template v-else>
      <div
        v-if="!unsupported || searchView || hasFilters"
        ref="filterbar"
        class="source-filterbar"
        :class="{ 'source-filterbar--reader': reader() }"
      >
        <div
          v-if="!unsupported && !searchView && sections.length"
          v-horizontal-scroll="reader()"
          class="source-sections"
          :class="{ 'source-sections--reader': reader() }"
          role="tablist"
          aria-label="浏览栏目"
          @keydown="onSectionKey"
        >
          <button
            v-for="section in sections"
            :key="section.id"
            type="button"
            class="source-section"
            :class="{ 'is-active': !categoryId && sectionId === section.id }"
            role="tab"
            :aria-selected="!categoryId && sectionId === section.id"
            :tabindex="!categoryId && sectionId === section.id ? 0 : -1"
            :data-testid="`browse-section-${section.id}`"
            @click="selectSection(section.id)"
          >
            {{ section.title }}
          </button>
        </div>
        <span v-else-if="searching" class="source-search-mode" data-testid="source-search-label">
          搜索「{{ activeKeyword }}」
        </span>
        <AppButton
          v-if="hasFilters || (hasCategories && !searchView)"
          variant="secondary"
          class="source-filter-button"
          data-testid="browse-filter"
          @click="filterOpen = true"
        >
          <OnlineIcon v-if="reader()" name="filter" :size="14" />
          <ManagementIcon v-else name="filter" :size="14" />筛选<span
            v-if="filterButtonCount"
            class="source-filter-count"
            >{{ filterButtonCount }}</span
          >
        </AppButton>
        <button
          v-if="categoryId"
          type="button"
          class="source-chip"
          :class="{ 'source-chip--reader': reader() }"
          data-testid="browse-active-category"
          @click="selectCategory(null)"
        >
          分类：{{ activeCategoryTitle }}
          <OnlineIcon v-if="reader()" name="close" :size="12" />
          <ManagementIcon v-else name="close" :size="12" />
        </button>
        <button
          v-if="filteredView"
          type="button"
          class="source-chip"
          :class="{ 'source-chip--reader': reader() }"
          data-testid="source-active-filters"
          @click="clearFilters()"
        >
          筛选 {{ filterCount }} 项
          <OnlineIcon v-if="reader()" name="close" :size="12" />
          <ManagementIcon v-else name="close" :size="12" />
        </button>
        <span class="source-filter-meta">
          <span v-if="!reader()" data-testid="browse-active-label">{{
            activeLabel || (searchView ? '搜索结果' : '浏览结果')
          }}</span>
          <span>已加载 {{ resultCount }} 部</span>
          <AppButton
            v-if="searching && reader()"
            variant="text"
            class="source-clear-search"
            data-testid="source-search-clear"
            @click="clearSearch()"
          >
            清除搜索
          </AppButton>
          <AppButton
            v-else-if="filteredView && reader()"
            variant="text"
            class="source-clear-search"
            data-testid="source-filter-clear"
            @click="clearFilters()"
          >
            清除筛选
          </AppButton>
          <button
            v-else-if="searching"
            class="mw-button source-clear-search"
            data-testid="source-search-clear"
            @click="clearSearch()"
          >
            清除搜索
          </button>
          <button
            v-else-if="filteredView"
            class="mw-button source-clear-search"
            data-testid="source-filter-clear"
            @click="clearFilters()"
          >
            清除筛选
          </button>
        </span>
      </div>

      <OnlineState
        v-if="reader() && unsupported && !searchView"
        :surface="surface"
        title="该来源仅支持搜索"
        :message="`${source.name} 没有提供栏目或分类；使用上方的搜索框查找作品。`"
        test-id="browse-unsupported"
      />
      <div v-else-if="unsupported && !searchView" class="mw-empty source-search-only" data-testid="browse-unsupported">
        <ManagementIcon name="search" :size="22" />
        <h2>{{ source.name }} 仅支持搜索</h2>
        <p>该源没有提供栏目或分类；使用上方的搜索框查找作品。</p>
      </div>

      <template v-else>
        <OnlineState
          v-if="reader() && resultError"
          :surface="surface"
          error
          :title="resultError"
          action="重试"
          @action="retry()"
        />
        <p v-else-if="resultError" class="mw-error" role="alert">
          {{ resultError }}<button class="mw-button" @click="retry()">重试</button>
        </p>
        <OnlineState v-else-if="reader() && loading && !items.length" :surface="surface" loading>{{
          searchView ? '正在搜索…' : '正在读取作品…'
        }}</OnlineState>
        <div v-else-if="loading && !items.length" class="mw-loading" role="status">
          {{ searchView ? '正在搜索…' : '正在读取作品…' }}
        </div>
        <div v-else-if="items.length" ref="gridWrap" class="source-results-wrap">
          <section
            v-for="block in resultBlocks"
            :key="block.key"
            class="source-results-page"
            :data-source-page="block.page"
          >
            <VirtualGrid
              class="source-results-grid"
              :items="block.items"
              item-key="workKey"
              v-bind="reader() ? READING_COVER_GRID : { columns: 4, compactColumns: 2, extraRowHeight: 58 }"
            >
              <template #default="{ item }">
                <WorkCoverCard
                  :item="item"
                  :cover="onlineCoverUrl(source.id, item.cover)"
                  :test-id="`online-work-${item.workKey}`"
                  :metadata="[item.author || '未知作者']"
                  :open-label="`打开《${item.title}》，${item.author || '未知作者'}`"
                  :favorite="favorites.isFavorite(source.id, item.workKey)"
                  favorite-icon="bookmark"
                  :pending="favorites.isPending(source.id, item.workKey)"
                  :surface="surface"
                  @open="emit('openWork', $event)"
                  @toggle-favorite="toggleFavorite"
                />
              </template>
            </VirtualGrid>
            <footer v-if="resultPages > 1" class="source-results-pager">
              <AppPagination
                :page="block.page"
                :pages="resultPages"
                :disabled="loading || loadingMore"
                label="在线作品分页"
                @change="goToPage"
              />
            </footer>
          </section>
        </div>
        <OnlineState
          v-else-if="reader() && filteredView"
          :surface="surface"
          title="没有符合筛选的作品"
          message="调整或清除筛选后再试；也可以直接输入关键词搜索。"
          action="清除筛选"
          test-id="source-filter-empty"
          @action="clearFilters()"
        />
        <div v-else-if="filteredView" class="mw-empty" data-testid="source-filter-empty">
          <ManagementIcon name="filter" :size="22" />
          <h2>没有符合筛选的作品</h2>
          <p>调整或清除筛选后再试；也可以直接输入关键词搜索。</p>
          <button class="mw-button" @click="clearFilters()">清除筛选</button>
        </div>
        <OnlineState
          v-else-if="reader() && searching"
          :surface="surface"
          title="没有找到相关作品"
          message="试试其他关键词，或清除搜索回到栏目浏览。"
          action="清除搜索"
          test-id="source-search-empty"
          @action="clearSearch()"
        />
        <div v-else-if="searching" class="mw-empty" data-testid="source-search-empty">
          <ManagementIcon name="search" :size="22" />
          <h2>没有搜索到作品</h2>
          <p>试试其他关键词，或清除搜索回到栏目浏览。</p>
          <button class="mw-button" @click="clearSearch()">清除搜索</button>
        </div>
        <OnlineState
          v-else-if="reader()"
          :surface="surface"
          title="这个栏目还没有作品"
          message="换一个栏目或分类继续浏览。"
        />
        <div v-else class="mw-empty">
          <ManagementIcon name="grid" :size="22" />
          <h2>这个栏目还没有作品</h2>
          <p>换一个栏目或分类继续浏览。</p>
        </div>

        <div ref="sentinel" class="source-sentinel" data-testid="browse-sentinel" aria-hidden="true"></div>
        <div v-if="loadingMore" class="source-loading-more" role="status">正在加载更多…</div>
        <p v-if="loadMoreError && !reader()" class="mw-error" role="alert">
          {{ loadMoreError }}<button class="mw-button" @click="loadMore()">重试加载</button>
        </p>
        <p v-else-if="loadMoreError" class="source-load-more-error" role="alert">
          {{ loadMoreError }}<AppButton variant="text" @click="loadMore()">重试加载</AppButton>
        </p>
      </template>
    </template>

    <SourceFilterDialog
      :open="filterOpen"
      :surface="surface"
      :groups="groupedCategories"
      :selected="categoryId"
      :filters="filterDescriptors"
      :applied="appliedFilters"
      :loading="filterLoading"
      :error="filterError"
      @close="filterOpen = false"
      @apply="applyDialog"
    />
  </section>
</template>

<style scoped>
.source-stage-head {
  display: flex;
  flex-wrap: wrap;
  align-items: center;
  gap: 14px 20px;
  padding-bottom: 16px;
  border-bottom: 1px solid var(--atlas-line);
}
.source-back {
  display: inline-flex;
  flex: 0 0 auto;
  align-items: center;
  gap: 5px;
  height: 26px;
  padding: 0;
  border: 0;
  background: none;
  color: var(--atlas-muted);
  font: inherit;
  font-size: 12px;
  cursor: pointer;
}
.source-back:hover {
  color: var(--atlas-text);
}
.source-back:focus-visible {
  outline: 2px solid var(--atlas-control-focus);
  outline-offset: 2px;
  border-radius: 4px;
}
.source-identity {
  display: flex;
  flex: 0 0 auto;
  align-items: center;
  gap: 11px;
  min-width: 0;
}
.source-identity-copy {
  min-width: 0;
}
.source-identity-copy h2 {
  margin: 0;
  font-size: 24px;
  font-weight: 700;
  letter-spacing: -0.02em;
  line-height: 1.25;
}
.source-identity-copy p {
  margin: 2px 0 0;
  color: var(--atlas-muted);
  font-size: 11px;
}
.source-search {
  display: flex;
  flex: 1 1 320px;
  align-items: center;
  gap: 10px;
  min-width: 260px;
  max-width: 560px;
  margin-left: auto;
}
.source-search :deep(.atlas-search) {
  flex: 1;
}
.source-filterbar {
  position: sticky;
  top: var(--mw-appbar-height);
  z-index: 6;
  display: flex;
  flex-wrap: wrap;
  align-items: center;
  gap: 10px;
  margin-top: 18px;
  padding: 10px 0;
  border-bottom: 1px solid var(--atlas-line);
  background: var(--mw-canvas);
}
.source-sections {
  display: inline-flex;
  gap: 3px;
  padding: 3px;
  border: 1px solid var(--atlas-control-border);
  border-radius: 8px;
  background: var(--atlas-control-fill);
}
.source-section {
  min-height: 30px;
  padding: 0 12px;
  border: 1px solid transparent;
  border-radius: 6px;
  background: transparent;
  color: var(--atlas-muted);
  font: inherit;
  font-size: 12px;
}
.source-section:hover {
  color: var(--atlas-text);
}
.source-section.is-active {
  border-color: var(--atlas-accent);
  background: var(--atlas-selected);
  color: var(--atlas-text);
}
.source-section:focus-visible {
  outline: 2px solid var(--atlas-control-focus);
  outline-offset: 2px;
}
.source-search-mode {
  font-size: 14px;
  font-weight: 600;
}
.source-filter-button {
  min-height: 34px;
  padding: 4px 11px;
  font-size: 12px;
}
.source-filter-count {
  display: inline-grid;
  place-items: center;
  min-width: 17px;
  height: 17px;
  border-radius: 4px;
  background: var(--atlas-accent-soft);
  color: var(--atlas-accent);
  font-size: 10px;
  font-variant-numeric: tabular-nums;
}
.source-chip {
  display: inline-flex;
  align-items: center;
  gap: 6px;
  min-height: 28px;
  padding: 0 8px;
  border: 1px solid var(--atlas-line);
  border-radius: 6px;
  background: var(--atlas-surface);
  color: var(--atlas-muted);
  font: inherit;
  font-size: 11px;
}
.source-chip:hover {
  border-color: var(--atlas-control-border-hover);
  color: var(--atlas-text);
}
.source-filter-meta {
  display: inline-flex;
  align-items: center;
  gap: 10px;
  margin-left: auto;
  color: var(--atlas-faint);
  font-size: 11px;
  font-variant-numeric: tabular-nums;
}
.source-clear-search {
  min-height: 44px;
  padding: 0 12px;
  font-size: 11px;
}
.source-results-grid {
  margin-top: 16px;
}
.source-results-pager {
  display: flex;
  justify-content: center;
  margin: 18px 0 26px;
}
.source-sentinel {
  height: 1px;
}
.source-loading-more {
  padding: 22px 0 8px;
  color: var(--atlas-muted);
  font-size: 12px;
  text-align: center;
}
.source-search-only {
  margin-top: 24px;
}
.source-stage--reader .source-back {
  height: 44px;
  color: var(--atlas-muted);
  font-size: 11.5px;
}
.source-stage--reader .source-identity-copy h2 {
  font-family: var(--reader-display-font);
  font-size: 22px;
  font-weight: 400;
  letter-spacing: 0.1em;
}
.source-stage--reader .source-identity-copy p {
  color: var(--atlas-faint);
  font-size: 10.5px;
  letter-spacing: 0.08em;
}
.source-stage--reader .source-search {
  max-width: 640px;
}
.source-filterbar--reader {
  position: sticky;
  top: 0;
  min-height: 60px;
  margin-top: 16px;
  padding: 0;
  border-top: 1px solid var(--atlas-line);
  background: var(--atlas-bg);
}
.source-sections--reader {
  display: flex;
  min-width: 0;
  max-width: 100%;
  overflow-x: auto;
  gap: 26px;
  height: 60px;
  padding: 0;
  border: 0;
  background: none;
  align-items: stretch;
}
.source-sections--reader .source-section {
  flex: none;
  white-space: nowrap;
  height: 60px;
  min-width: 44px;
  min-height: 44px;
  padding: 0 10px;
  border: 0;
  border-bottom: 2px solid transparent;
  border-radius: 0;
  background: none;
  color: var(--atlas-muted);
  font-family: var(--reader-display-font);
  font-size: 12.5px;
  letter-spacing: 0.1em;
}
.source-sections--reader .source-section.is-active {
  color: var(--atlas-text);
  border-bottom-color: var(--atlas-text);
  background: none;
}
.source-filterbar--reader .source-filter-button {
  min-height: 44px;
  padding: 0 14px;
  border: 1px solid var(--atlas-line);
  border-radius: 0;
  background: transparent;
  color: var(--atlas-muted);
  font-size: 11px;
}
.source-filterbar--reader .source-filter-count {
  min-width: 0;
  height: auto;
  padding: 0;
  background: none;
  color: var(--atlas-text);
  font-size: 10.5px;
}
.source-chip--reader {
  min-height: 44px;
  padding: 0;
  border: 0;
  border-radius: 0;
  background: none;
  color: var(--atlas-muted);
  font-size: 11px;
  gap: 3px;
}
.source-chip--reader:hover {
  border: 0;
  color: var(--atlas-text);
}
.source-filterbar--reader .source-filter-meta {
  color: var(--atlas-faint);
  font-size: 10.5px;
}
.source-filterbar--reader .source-clear-search {
  color: var(--atlas-muted);
  font-size: 11px;
}
.source-stage--reader .source-results-grid {
  margin-top: 26px;
}
.source-load-more-error {
  padding: 12px 0;
  color: var(--atlas-error);
  font-size: 11px;
}
@media (max-width: 900px) {
  .source-filterbar {
    position: static;
  }
  .source-stage--reader .source-filterbar {
    position: sticky;
    top: env(safe-area-inset-top);
  }
  .source-filter-meta {
    width: 100%;
    margin-left: 0;
  }
}
</style>
