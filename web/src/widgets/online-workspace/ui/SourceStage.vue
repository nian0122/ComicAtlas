<script setup lang="ts">
import { vHorizontalScroll } from '@/shared/lib/horizontal-scroll'
import { useCompactViewport } from '@/shared/lib/use-compact-viewport'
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
import { ManagementActionMenu, ManagementCoverDensity, ManagementIcon } from '@/shared/ui/management'
import { workFavoriteInput } from '../model/use-work-favorite'
import { AppButton } from '@/shared/ui/button'
import { AppPagination } from '@/shared/ui/pagination'
import { AppSearch } from '@/shared/ui/search'
import { VirtualGrid } from '@/shared/ui/virtual-grid'
import type { OnlineSurface } from '../model/surface'
import { pageIntent } from '@/shared/lib/result-pages'
import { useSourceStage, type SourceStageFilters } from '../model/use-source-stage'
import OnlineIcon from './OnlineIcon.vue'
import OnlineState from './OnlineState.vue'
import { WorkCoverCard, READING_COVER_GRID } from '@/shared/ui/work-cover-card'
import SourceFilterDialog from './SourceFilterDialog.vue'
import SourceFilterPanel from './SourceFilterPanel.vue'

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
interface SourceStageSummary {
  count: number
  loading: boolean
  error: string
  /** 当前结果范围；应用栏用它区分“已加载 / 搜索 / 筛选结果”。 */
  scope: string
}
const emit = defineEmits<{
  back: []
  openWork: [item: OnlineMangaSummary]
  filtersChange: [filters: SourceStageFilters]
  summary: [summary: SourceStageSummary]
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
const filterMenuOpen = ref(false)
const filterMenu = ref<{ close: (restore?: boolean) => void }>()
const filterMenuWrap = ref<HTMLElement>()
const filterMenuMax = ref(640)
const appliedBar = ref<HTMLElement>()
const compact = useCompactViewport()
const searchRef = ref<InstanceType<typeof AppSearch>>()
const filterToggle = ref<HTMLButtonElement>()
const filterSheet = ref<HTMLElement>()
const reader = () => props.surface === 'reader'
/** 移动端弹窗改为工具条内联面板，和漫画库的筛选展开方式一致。 */
const inlineFilter = computed(() => reader() && compact.value)
const sentinel = ref<HTMLElement>()
const gridWrap = ref<HTMLElement>()
const filterbar = ref<HTMLElement>()
/** 管理端封面密度与漫画库一致：用可调列宽，而不是固定列数。 */
const tileSize = ref(138)
const gridWidth = ref(0)
let observer: IntersectionObserver | undefined
let layoutObserver: ResizeObserver | undefined
let gridObserver: ResizeObserver | undefined
let settleTimer: ReturnType<typeof setTimeout> | undefined

const initialLoading = computed(() => frameLoading.value && !sections.value.length && !searchView.value)
const resultCount = computed(() => items.value.length)
const filterButtonCount = computed(() => filterCount.value + (categoryId.value ? 1 : 0))
const tabsVisible = computed(() => !unsupported.value && !searchView.value && sections.value.length > 0)
const filterMenuStyle = computed(() => ({ '--source-filter-menu-max': `${filterMenuMax.value}px` }))
const coverColumns = computed(() => {
  const width = gridWidth.value
  if (!width) return 4
  return Math.max(2, Math.floor((width + 14) / (tileSize.value + 14)))
})
/** 来源不提供作者时不再保留空的作者行，页块高度随内容收紧。 */
const hasAnyAuthor = computed(() => items.value.some((item) => Boolean(item.author)))
const managementGridProps = computed(() => ({
  columns: coverColumns.value,
  compactColumns: coverColumns.value,
  phoneColumns: coverColumns.value,
  columnGap: 14,
  rowGap: 24,
  compactColumnGap: 10,
  compactRowGap: 20,
  extraRowHeight: hasAnyAuthor.value ? 56 : 44,
  compactExtraRowHeight: hasAnyAuthor.value ? 54 : 44,
}))
const stageScopeLabel = computed(() => {
  if (searching.value) return `搜索「${activeKeyword.value}」`
  if (filteredView.value) return '筛选结果'
  return ''
})
const stageSummary = computed<SourceStageSummary>(() => ({
  count: resultCount.value,
  loading: frameLoading.value || loading.value,
  error: frameError.value || resultError.value,
  scope: stageScopeLabel.value,
}))
watch(stageSummary, (value) => emit('summary', { ...value }), { immediate: true })

function identityMeta() {
  const extension = props.identity?.extensionName
  return [languageLabel(props.source.language), extension && extension !== props.source.name ? extension : '']
    .filter(Boolean)
    .join(' · ')
}

function submitSearch() {
  search()
}

function onSearchInput() {
  if (!keyword.value.trim() && activeKeyword.value) clearSearch()
}

/** 吸顶条上的搜索入口先把页面带回来源头；有词时直接提交，空词时聚焦搜索框。 */
function onSearchEntry() {
  if (inlineFilter.value) closeFilter(false)
  if (keyword.value.trim()) {
    submitSearch()
    return
  }
  focusSourceSearch()
}

/** 吸顶条上的搜索入口先把页面带回来源头，再把焦点交给搜索框。 */
function focusSourceSearch() {
  if (window.innerWidth < 900) window.scrollTo({ top: 0, behavior: 'auto' })
  requestAnimationFrame(() => searchRef.value?.focus())
}

function closeFilter(restoreFocus = true) {
  if (!filterOpen.value) return
  filterOpen.value = false
  if (restoreFocus) void nextTick(() => filterToggle.value?.focus())
}

/** 管理端筛选是工具条抽屉：应用或退出后把焦点还给触发按钮。 */
function closeFilterMenu(restoreFocus = true) {
  filterMenu.value?.close(restoreFocus)
}

/** 菜单高度按触发器实际底边收口，短视口也不把应用按钮推到视口外。 */
function fitFilterMenu() {
  const summary = filterMenuWrap.value?.querySelector<HTMLElement>('summary')
  if (!summary) return
  filterMenuMax.value = Math.max(220, window.innerHeight - summary.getBoundingClientRect().bottom - 12)
}

async function focusAppliedEntry() {
  await nextTick()
  const chip = appliedBar.value?.querySelector<HTMLButtonElement>('.source-chip')
  if (chip) {
    chip.focus()
    return
  }
  const trigger = filterMenuWrap.value?.querySelector<HTMLButtonElement>('summary')
  if (trigger) {
    trigger.focus()
    return
  }
  searchRef.value?.focus()
}

function removeCategoryAndFocus() {
  clearCategory()
  void focusAppliedEntry()
}

function removeFiltersAndFocus() {
  clearFilters()
  void focusAppliedEntry()
}

/** 展开内联筛选时按当前可视高度收口，面板不压到底部导航；不滚动页面，保留来源上下文。 */
function fitFilterSheet() {
  if (!inlineFilter.value || !filterOpen.value) return
  const sheet = filterSheet.value
  if (!sheet) return
  const nav = document.querySelector<HTMLElement>('.ca-bottom-nav')
  const navHeight = nav?.getBoundingClientRect().height ?? 0
  const available = window.innerHeight - sheet.getBoundingClientRect().top - navHeight - 8
  sheet.style.maxHeight = `${Math.max(160, Math.min(window.innerHeight * 0.58, available))}px`
}

function toggleFilter() {
  if (filterOpen.value) {
    filterOpen.value = false
    return
  }
  filterOpen.value = true
}

function onFilterEscape(event: KeyboardEvent) {
  if (event.key !== 'Escape' || !inlineFilter.value || !filterOpen.value) return
  event.preventDefault()
  closeFilter()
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
  const input = workFavoriteInput({
    sourceId: props.source.id,
    workKey: item.workKey,
    title: item.title,
    author: item.author,
    cover: item.cover,
    sourceName: props.source.name,
  })
  if (input) void favorites.toggle(input)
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

/** 列数跟随真实内容宽度：管理端封面密度调小后，同一视口自动多排一列。 */
function observeGridWidth() {
  gridObserver?.disconnect()
  gridObserver = undefined
  if (!gridWrap.value || typeof ResizeObserver === 'undefined') return
  gridObserver = new ResizeObserver((entries) => {
    const width = entries[0]?.contentRect.width ?? 0
    if (width > 0 && Math.abs(width - gridWidth.value) > 0.5) gridWidth.value = width
  })
  gridObserver.observe(gridWrap.value)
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
watch(gridWrap, observeGridWidth, { flush: 'post' })
watch([() => items.value.length, hasNext, loading, loadingMore, resultError], async () => {
  await nextTick()
  maybeLoadMore()
  scheduleSettleCheck()
})

/** 栏目页签遵循 tablist 约定：左右键移动，Home / End 到首末项。 */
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
  next?.focus()
  next?.click()
}

watch(filterMenuOpen, (open) => {
  if (open) {
    void nextTick(fitFilterMenu)
    window.addEventListener('resize', fitFilterMenu)
  } else {
    window.removeEventListener('resize', fitFilterMenu)
  }
})

watch([filterOpen, inlineFilter], ([open, inline]) => {
  const active = open && inline
  if (active) {
    document.addEventListener('keydown', onFilterEscape)
    window.addEventListener('resize', fitFilterSheet)
    void nextTick(fitFilterSheet)
  } else {
    document.removeEventListener('keydown', onFilterEscape)
    window.removeEventListener('resize', fitFilterSheet)
  }
})

// 搜索模式切换后内联面板的草稿不再对应可见结果；静默收起，不抢搜索框焦点。
watch(searchView, () => {
  if (inlineFilter.value) filterOpen.value = false
})

/** 分类选中时没有活动栏目，但页签仍需保留一个键盘入口。 */
function sectionTabindex(id: string) {
  if (!categoryId.value) return sectionId.value === id ? 0 : -1
  return sections.value[0]?.id === id ? 0 : -1
}

function chooseSection(id: string) {
  if (inlineFilter.value) filterOpen.value = false
  selectSection(id)
}

function clearCategory() {
  selectCategory(null)
}

function clearActiveFilters() {
  clearFilters()
}

onBeforeUnmount(() => {
  clearTimeout(settleTimer)
  observer?.disconnect()
  layoutObserver?.disconnect()
  gridObserver?.disconnect()
  document.removeEventListener('keydown', onFilterEscape)
  window.removeEventListener('resize', fitFilterSheet)
  window.removeEventListener('resize', fitFilterMenu)
})
</script>

<template>
  <section class="source-stage" :class="{ 'source-stage--reader': reader() }" data-testid="source-stage">
    <h2 v-if="!reader()" class="source-sr-only">{{ source.name }} · 书源浏览</h2>

    <header v-if="reader()" class="source-stage-head">
      <button class="source-back" data-testid="source-stage-back" @click="emit('back')">
        <OnlineIcon name="back" :size="15" />全部书源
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
          ref="searchRef"
          v-model="keyword"
          label="搜索在线作品"
          :placeholder="`在 ${source.name} 中搜索作品`"
          data-testid="source-search"
          @search="onSearchInput()"
          @submit="submitSearch()"
        />
        <AppButton variant="secondary" class="source-search-submit" :disabled="!keyword.trim()" @click="submitSearch()">
          搜索
        </AppButton>
      </div>
    </header>

    <!-- 管理端把书源当作工作台当前范围：栏目先出现，搜索收为次级入口，条件单独一行。 -->
    <div v-if="!reader()" ref="filterbar" class="source-workbench">
      <div v-if="!initialLoading && !frameError" class="source-workbench-tools">
        <div
          v-if="tabsVisible"
          class="source-sections source-sections--management"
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
            :tabindex="sectionTabindex(section.id)"
            :data-testid="`browse-section-${section.id}`"
            @click="chooseSection(section.id)"
          >
            {{ section.title }}
          </button>
        </div>
        <span v-else-if="searching" class="source-search-mode" data-testid="source-search-label">
          搜索「{{ activeKeyword }}」
        </span>
        <span v-if="filteredView" class="source-workbench-meta">
          <span data-testid="browse-active-label">{{ activeLabel }}</span>
          <button
            type="button"
            class="source-workbench-link"
            data-testid="source-filter-clear"
            @click="removeFiltersAndFocus()"
          >
            清除筛选
          </button>
        </span>
        <span class="source-workbench-spacer" aria-hidden="true"></span>
        <div class="source-workbench-search">
          <AppSearch
            ref="searchRef"
            v-model="keyword"
            label="搜索本书源"
            :placeholder="`在 ${source.name} 中搜索作品`"
            data-testid="source-search"
            @search="onSearchInput()"
            @submit="submitSearch()"
          />
        </div>
        <AppButton variant="secondary" class="source-search-submit" :disabled="!keyword.trim()" @click="submitSearch()"
          >搜索</AppButton
        >
        <div
          v-if="hasFilters || (hasCategories && !searchView)"
          ref="filterMenuWrap"
          class="source-filter-menu-wrap"
          :style="filterMenuStyle"
        >
          <ManagementActionMenu
            ref="filterMenu"
            class="source-filter-menu"
            :label="filterButtonCount ? `筛选 · ${filterButtonCount}` : '筛选'"
            :aria-label="filterButtonCount ? `筛选，已应用 ${filterButtonCount} 项条件` : '筛选'"
            trigger-test-id="browse-filter"
            @open-change="filterMenuOpen = $event"
          >
            <div class="source-filter-menu-body" data-menu-keep-open role="group" aria-label="来源筛选条件">
              <SourceFilterPanel
                :groups="groupedCategories"
                :selected="categoryId"
                :filters="filterDescriptors"
                :applied="appliedFilters"
                :loading="filterLoading"
                :error="filterError"
                :surface="surface"
                :active="filterMenuOpen"
                variant="inline"
                @close="closeFilterMenu()"
                @apply="applyDialog"
              />
            </div>
          </ManagementActionMenu>
        </div>
        <div class="source-workbench-display">
          <ManagementCoverDensity
            class="source-density"
            :model-value="tileSize"
            label="封面"
            @update:model-value="tileSize = $event"
          />
        </div>
      </div>
    </div>

    <div
      v-if="!reader() && !initialLoading && !frameError && (categoryId || filteredView)"
      ref="appliedBar"
      class="source-workbench-applied source-workbench-applied--outside"
      role="group"
      aria-label="已应用筛选条件"
    >
      <button
        v-if="categoryId"
        type="button"
        class="source-chip"
        data-testid="browse-active-category"
        :aria-label="`移除筛选：分类：${activeCategoryTitle}`"
        :title="`移除筛选：分类：${activeCategoryTitle}`"
        @click="removeCategoryAndFocus()"
      >
        分类：{{ activeCategoryTitle }}
        <ManagementIcon name="close" :size="12" />
      </button>
      <button
        v-if="filteredView"
        type="button"
        class="source-chip"
        data-testid="source-active-filters"
        :aria-label="`移除筛选：筛选 ${filterCount} 项`"
        :title="`移除筛选：筛选 ${filterCount} 项`"
        @click="removeFiltersAndFocus()"
      >
        筛选 {{ filterCount }} 项
        <ManagementIcon name="close" :size="12" />
      </button>
    </div>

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
        v-if="reader() && (!unsupported || searchView || hasFilters)"
        ref="filterbar"
        class="source-filterbar source-filterbar--reader"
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
            :tabindex="sectionTabindex(section.id)"
            :data-testid="`browse-section-${section.id}`"
            @click="chooseSection(section.id)"
          >
            {{ section.title }}
          </button>
        </div>
        <span v-else-if="searching" class="source-search-mode" data-testid="source-search-label">
          搜索「{{ activeKeyword }}」
        </span>
        <div class="source-filterbar-tools">
          <button
            type="button"
            class="source-search-entry"
            aria-label="搜索在线作品"
            data-testid="source-search-entry"
            @click="onSearchEntry()"
          >
            <OnlineIcon name="search" :size="18" />
          </button>
          <button
            v-if="hasFilters || (hasCategories && !searchView)"
            ref="filterToggle"
            type="button"
            class="source-filter-trigger"
            :aria-expanded="filterOpen"
            :aria-controls="inlineFilter ? 'source-filter-sheet' : undefined"
            :aria-haspopup="inlineFilter ? undefined : 'dialog'"
            :aria-label="filterButtonCount ? `筛选，已应用 ${filterButtonCount} 项` : '筛选'"
            data-testid="browse-filter"
            @click="toggleFilter()"
          >
            <OnlineIcon name="filter" :size="16" />
            <span class="source-filter-word">筛选</span>
            <span v-if="filterButtonCount" class="source-filter-count">{{ filterButtonCount }}</span>
            <OnlineIcon name="down" :size="14" class="source-filter-chevron" />
          </button>
          <button
            v-if="filterCount > 0"
            type="button"
            class="source-filter-clear-bar"
            data-testid="source-filter-clear-bar"
            aria-label="清除筛选"
            @click="clearActiveFilters()"
          >
            清除
          </button>
        </div>
        <span class="source-filter-meta">
          <span>已加载 {{ resultCount }} 部</span>
        </span>
        <div
          v-if="inlineFilter && filterOpen"
          id="source-filter-sheet"
          ref="filterSheet"
          class="source-filter-sheet"
          data-testid="source-filter-sheet"
          role="region"
          aria-label="来源筛选"
        >
          <SourceFilterPanel
            :groups="groupedCategories"
            :selected="categoryId"
            :filters="filterDescriptors"
            :applied="appliedFilters"
            :loading="filterLoading"
            :error="filterError"
            :surface="surface"
            variant="inline"
            @close="closeFilter()"
            @apply="applyDialog"
          />
        </div>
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
              v-bind="reader() ? READING_COVER_GRID : managementGridProps"
            >
              <template #default="{ item }">
                <WorkCoverCard
                  :item="item"
                  :cover="onlineCoverUrl(source.id, item.cover)"
                  :test-id="`online-work-${item.workKey}`"
                  :metadata="item.author ? [item.author] : []"
                  :open-label="item.author ? `打开《${item.title}》，${item.author}` : `打开《${item.title}》`"
                  :favorite="favorites.isFavorite(source.id, item.workKey)"
                  favorite-icon="bookmark"
                  :pending="favorites.isPending(source.id, item.workKey)"
                  :surface="surface"
                  :cover-ratio="reader() ? '2:3' : '3:4'"
                  :cover-fit="reader() ? 'cover' : 'contain'"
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
        <p
          v-if="items.length && !hasNext && !loading && !loadingMore && !resultError"
          class="source-end"
          data-testid="source-end"
        >
          已经到底
        </p>
        <p v-if="loadMoreError && !reader()" class="mw-error" role="alert">
          {{ loadMoreError }}<button class="mw-button" @click="loadMore()">重试加载</button>
        </p>
        <p v-else-if="loadMoreError" class="source-load-more-error" role="alert">
          {{ loadMoreError }}<AppButton variant="text" @click="loadMore()">重试加载</AppButton>
        </p>
      </template>
    </template>

    <SourceFilterDialog
      v-if="reader() && !inlineFilter"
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
/* 管理端把书源身份交给应用栏，页内只保留与漫画管理同构的整理工具条。 */
.source-sr-only {
  position: absolute;
  width: 1px;
  height: 1px;
  padding: 0;
  margin: -1px;
  overflow: hidden;
  clip: rect(0, 0, 0, 0);
  white-space: nowrap;
  border: 0;
}
.source-workbench {
  position: sticky;
  top: var(--mw-appbar-height);
  z-index: 4;
  margin: 0 0 6px;
  padding: 10px 0;
  background: var(--mw-canvas);
  border-bottom: 1px solid var(--atlas-line);
}
.source-workbench-applied {
  display: flex;
  flex-wrap: wrap;
  align-items: center;
  gap: 8px;
  padding-top: 10px;
}
.source-workbench-applied--outside {
  padding-top: 8px;
  padding-bottom: 4px;
}
.source-workbench-tools {
  display: flex;
  flex-wrap: wrap;
  align-items: center;
  gap: 10px 12px;
  min-height: 34px;
}
.source-workbench-search {
  flex: 0 1 300px;
  min-width: 180px;
  max-width: 340px;
  --atlas-control-size: 34px;
}
.source-workbench-search :deep(.atlas-search) {
  flex: 1;
}
.source-search-submit {
  height: 34px;
  min-height: 34px;
  padding: 0 10px;
}
.source-workbench .source-filter-menu :deep(summary) {
  height: 34px;
  min-height: 34px;
  padding-block: 0;
}
.source-workbench .source-sections--management {
  display: flex;
  flex-wrap: wrap;
  gap: 0 26px;
  padding: 0;
  border: 0;
  border-radius: 0;
  background: none;
}
.source-workbench .source-sections--management .source-section {
  position: relative;
  min-height: 34px;
  padding: 0 0 10px;
  border: 0;
  border-radius: 0;
  background: none;
  color: var(--atlas-muted);
  font-size: 13px;
}
.source-workbench .source-sections--management .source-section:hover {
  color: var(--atlas-text);
}
.source-workbench .source-sections--management .source-section.is-active {
  border: 0;
  background: none;
  color: var(--atlas-text);
  font-weight: 600;
}
.source-workbench .source-sections--management .source-section.is-active::after {
  position: absolute;
  right: 0;
  bottom: -1px;
  left: 0;
  height: 2px;
  background: var(--atlas-accent);
  content: '';
}
.source-workbench-spacer {
  flex: 1 1 auto;
}
.source-workbench-meta {
  display: inline-flex;
  flex-wrap: wrap;
  align-items: center;
  gap: 10px;
  color: var(--atlas-faint);
  font-size: 11px;
  font-variant-numeric: tabular-nums;
}
.source-workbench-meta [data-testid='browse-active-label'] {
  color: var(--atlas-muted);
}
.source-workbench-link {
  min-height: 34px;
  padding: 0 2px;
  border: 0;
  background: none;
  color: var(--atlas-muted);
  font: inherit;
  font-size: 12px;
  cursor: pointer;
}
.source-workbench-link:hover {
  color: var(--atlas-text);
}
.source-workbench-link:focus-visible {
  outline: 2px solid var(--atlas-control-focus);
  outline-offset: 2px;
  border-radius: 4px;
}
.source-workbench-display {
  display: flex;
  align-items: center;
  gap: 12px;
  padding-left: 14px;
  border-left: 1px solid var(--atlas-line);
}
.source-density {
  margin-left: 0;
}
.source-filter-menu :deep(.mw-action-menu-content) {
  width: min(520px, calc(100vw - 48px));
  max-block-size: min(640px, var(--source-filter-menu-max, 640px));
  overflow-y: auto;
}
.source-filter-menu :deep(.filter-panel--inline) {
  padding: 10px 8px 0;
}
.source-filter-menu :deep(.filter-panel--inline .filter-actions) {
  bottom: 0;
  margin: 12px -8px 0;
  padding: 12px 8px;
  background: var(--atlas-popup-fill);
}
@media (max-width: 1180px) {
  .source-workbench-search {
    flex-basis: 240px;
  }
}
@media (max-width: 760px) {
  .source-workbench {
    position: static;
  }
  .source-workbench-search {
    flex: 1 1 180px;
    min-width: 0;
    max-width: none;
  }
  .source-workbench-meta {
    width: 100%;
    margin-left: 0;
  }
  .source-workbench-display {
    margin-left: auto;
    padding-left: 0;
    border-left: 0;
  }
  .source-filter-menu :deep(.mw-action-menu-content) {
    width: auto;
    max-block-size: 70dvh;
  }
}
@media (pointer: coarse) {
  .source-workbench-link,
  .source-chip,
  .source-workbench .source-sections--management .source-section {
    min-height: 44px;
  }
  .source-filter-menu :deep(.filter-option) {
    min-height: 44px;
  }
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
.source-filterbar-tools {
  display: flex;
  flex: none;
  align-items: center;
  gap: 2px;
}
.source-search-entry {
  display: inline-flex;
  align-items: center;
  justify-content: center;
  width: 44px;
  height: 44px;
  padding: 0;
  border: 0;
  background: none;
  color: var(--atlas-muted);
  cursor: pointer;
}
.source-search-entry:hover {
  color: var(--atlas-text);
}
.source-search-entry:focus-visible {
  outline: 2px solid var(--atlas-control-focus);
  outline-offset: 2px;
  border-radius: 4px;
}
.source-filter-trigger {
  display: inline-flex;
  align-items: center;
  gap: 6px;
  min-height: 44px;
  padding: 0 8px;
  border: 0;
  border-radius: 0;
  background: none;
  color: var(--atlas-text);
  font: inherit;
  font-size: 12px;
  cursor: pointer;
}
.source-filter-trigger:focus-visible {
  outline: 2px solid var(--atlas-control-focus);
  outline-offset: 2px;
}
.source-filter-chevron {
  display: inline-block;
  transition: transform 140ms ease;
}
.source-filter-clear-bar {
  display: inline-flex;
  align-items: center;
  justify-content: center;
  height: 44px;
  padding: 0 8px;
  border: 0;
  background: none;
  color: var(--atlas-muted);
  font: inherit;
  font-size: 12px;
  cursor: pointer;
}
.source-filter-clear-bar:hover {
  color: var(--atlas-text);
}
.source-filter-clear-bar:focus-visible {
  outline: 2px solid var(--atlas-control-focus);
  outline-offset: 2px;
  border-radius: 4px;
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
  min-height: 34px;
  padding: 0 10px;
  border: 1px solid var(--atlas-line);
  border-radius: 6px;
  background: var(--atlas-surface);
  color: var(--atlas-muted);
  font: inherit;
  font-size: 12px;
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
.source-loading-more,
.source-end {
  padding: 22px 0 8px;
  color: var(--atlas-faint);
  font-size: 11px;
  text-align: center;
}
.source-end {
  padding-top: 18px;
  font-variant-numeric: tabular-nums;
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
.source-stage--reader .source-filter-count {
  min-width: 18px;
  height: 18px;
  padding: 0 5px;
  border-radius: 999px;
  background: var(--atlas-text);
  color: var(--atlas-bg);
  font-size: 10px;
}
.source-stage--reader .source-filterbar-tools {
  order: 2;
  margin-left: 0;
}
/* 桌面把「已加载」放在工具栏之前，整组靠右；手机隐藏这一项，工具条单独收右。 */
.source-stage--reader .source-filter-meta {
  order: 1;
  margin-left: auto;
}
.source-filterbar--reader .source-filter-meta {
  color: var(--atlas-faint);
  font-size: 10.5px;
}
.source-stage--reader .source-search-submit {
  display: none;
}
.source-stage--reader .source-filter-trigger[aria-expanded='true'] .source-filter-chevron {
  transform: rotate(180deg);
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
  /* 900px 仍是桌面单行：来源页把「已加载」留在工具栏前，不占整行。 */
  .source-stage--reader .source-filter-meta {
    width: auto;
    margin-left: auto;
  }
}
/* 手机只留一条工具条：栏目、搜索入口与筛选同排，已加载数量与分类 chip 不占第二行。 */
@media (max-width: 899px) {
  .source-stage--reader .source-sections--reader {
    flex: 1 1 auto;
  }
  .source-stage--reader .source-filterbar-tools {
    margin-left: auto;
  }
  .source-stage--reader .source-filter-meta {
    display: none;
  }
  .source-filter-sheet {
    order: 3;
    flex: 0 0 100%;
    width: 100%;
    max-height: 58dvh;
    overflow-y: auto;
    overscroll-behavior: contain;
    border-top: 1px solid var(--atlas-line);
    background: var(--atlas-bg);
  }
}
@media (max-width: 359px) {
  .source-stage--reader .source-filter-trigger,
  .source-stage--reader .source-filter-clear-bar {
    padding: 0 4px;
  }
  .source-stage--reader .source-filter-word {
    display: none;
  }
}
@media (prefers-reduced-motion: reduce) {
  .source-stage--reader .source-filter-chevron {
    transition: none;
  }
}
</style>
