<script setup lang="ts">
import { ref, computed, watch, onMounted, onBeforeUnmount } from 'vue'
import { vHorizontalScroll } from '@/shared/lib/horizontal-scroll'
import { useRoute, useRouter } from 'vue-router'
import { comicApi, type ComicListVO, type Term } from '@/entities/comic'
import type { HistoryEntry } from '@/entities/history'
import { storeToRefs } from 'pinia'
import { useLibraryPage } from '../model/library-state'
import { AppButton } from '@/shared/ui/button'
import { PagedList } from '@/shared/ui/pagination'
import { AppSearch } from '@/shared/ui/search'
import { AppSelect, type AppSelectOption } from '@/shared/ui/select'
import { ReadingIcon, ReadingState, ReadingToolbar } from '@/shared/ui/reading'
import { VirtualGrid } from '@/shared/ui/virtual-grid'
import { WorkCoverCard, LIBRARY_COVER_GRID } from '@/shared/ui/work-cover-card'
import { forgetScrollPosition } from '@/shared/lib/scroll-restore'
import LibraryFilterPanel from './LibraryFilterPanel.vue'
const route = useRoute(),
  router = useRouter(),
  store = useLibraryPage(),
  categories = ref<Term[]>([]),
  tags = ref<Term[]>([]),
  filterError = ref(''),
  loadMoreError = ref(''),
  filtersOpen = ref(false)
const { status, recent, recentError } = storeToRefs(store)
let debounce: ReturnType<typeof setTimeout> | undefined
const sortOptions: AppSelectOption[] = [
  { value: 'createdAt', label: '最近入库' },
  { value: 'lastReadTime', label: '最近阅读' },
  { value: 'title', label: '标题' },
]
const basePage = ref(1)
const loadedPage = ref(1)
const pageSize = computed(() => Math.max(1, Number(store.query.pageSize) || 48))
const pages = computed(() =>
  store.total === null ? 0 : Math.max(1, Math.ceil(store.total / Math.max(1, pageSize.value))),
)
const selectedTags = computed(() =>
  (store.query.tagId ?? []).map((id) => ({ id, name: tags.value.find((item) => item.id === id)?.name || '所选标签' })),
)
const categoryName = computed(
  () => categories.value.find((item) => item.id === store.query.categoryId)?.name || '所选分类',
)
const filterCount = computed(() => Number(!!store.query.categoryId) + selectedTags.value.length)
const hasQuery = computed(() => !!store.query.keyword || status.value !== '全部' || filterCount.value > 0)
/** 页码前置，窄标签也不会把阅读位置截掉；与阅读历史的第二行保持同一顺序。 */
const itemMeta = (item: HistoryEntry) =>
  [item.pageNumber ? `第 ${item.pageNumber} 页` : '', item.chapterTitle].filter(Boolean).join(' · ')
/** 封面链接的可访问名要带上可见元信息，读屏才知道作者、分类与阅读位置。 */
const coverLabel = (title: string, meta: string) => (meta ? `查看《${title}》，${meta}` : `查看《${title}》`)
/** 最近阅读已经提供了「读到哪一页」；把书签放回书架，筛选维度才在条目上可见。 */
const recentState = computed(() => {
  const state = new Map<string, { slip: string; label: string }>()
  for (const item of recent.value) {
    if (item.kind !== 'local') continue
    const entry = item.completed
      ? { slip: '完', label: '已读完' }
      : item.pageNumber
        ? { slip: `${item.pageNumber}页`, label: `上次读到第 ${item.pageNumber} 页` }
        : null
    if (entry) state.set(item.comicId, entry)
  }
  return state
})
/** 「未读」不挂书签；「已读完」筛选下的条目都由服务端保证读完。 */
function itemState(item: ComicListVO) {
  if (status.value === '未读') return null
  if (status.value === '已读完') return { slip: '完', label: '已读完' }
  return recentState.value.get(item.id) ?? null
}
function gridLabel(item: ComicListVO) {
  const state = itemState(item)
  return coverLabel(
    item.title,
    [item.author, item.categoryName, state?.label].filter((text): text is string => !!text).join(' · '),
  )
}
const featured = computed(() =>
  recent.value.filter((item): item is Extract<HistoryEntry, { kind: 'local' }> => item.kind === 'local'),
)
const recentActionLabel = (item: Extract<HistoryEntry, { kind: 'local' }>) => (item.completed ? '再看一次' : '继续阅读')
const recentSlip = (item: Extract<HistoryEntry, { kind: 'local' }>) =>
  item.completed ? '完' : item.pageNumber ? `${item.pageNumber}页` : ''
const recentSlipLabel = (item: Extract<HistoryEntry, { kind: 'local' }>) =>
  item.completed ? '已读完' : item.pageNumber ? `读到第 ${item.pageNumber} 页` : ''
/** 最近阅读架的文字动作直接续读；封面仍进详情，两种去处各自写清。 */
const readerTarget = (item: Extract<HistoryEntry, { kind: 'local' }>) =>
  `/reader/${encodeURIComponent(item.chapterId)}?media=${encodeURIComponent(item.mediaId)}`
/** 页码已在封面书签上；文字区只留章节，避免重复。 */
const recentShelfMeta = (item: Extract<HistoryEntry, { kind: 'local' }>) => item.chapterTitle

function applyQuery() {
  basePage.value = 1
  loadedPage.value = 1
  store.query.page = 1
  if (route.query.page !== undefined) {
    const nextQuery = { ...route.query }
    delete nextQuery.page
    void router.replace({ name: 'library', query: nextQuery })
  }
  void store.fetchPage()
}
watch(
  () =>
    [
      store.query.keyword,
      store.query.sort,
      store.query.categoryId,
      JSON.stringify(store.query.tagId),
      store.query.order,
      status.value,
    ] as const,
  (next, previous) => {
    clearTimeout(debounce)
    const keywordOnly = next[0] !== previous[0] && next.slice(1).every((value, index) => value === previous[index + 1])
    if (keywordOnly) debounce = setTimeout(applyQuery, 250)
    else applyQuery()
  },
)
function reset() {
  const changed =
    !!store.query.keyword || !!store.query.categoryId || selectedTags.value.length > 0 || status.value !== '全部'
  store.query.keyword = ''
  store.query.categoryId = ''
  store.query.tagId = []
  status.value = '全部'
  if (!changed) applyQuery()
}
function toggleTag(id: string) {
  const ids = store.query.tagId ?? []
  store.query.tagId = ids.includes(id) ? ids.filter((value) => value !== id) : [...ids, id]
}
/** 滚到长列表中部时，吸顶条上的搜索入口先把页面带回页头，再把焦点交给搜索框。 */
function focusSearch() {
  const input =
    document.querySelector<HTMLInputElement>('.ca-header-tools input[aria-label="搜索漫画"]') ??
    document.querySelector<HTMLInputElement>('#library-search input[aria-label="搜索漫画"]')
  if (window.innerWidth < 900) window.scrollTo({ top: 0, behavior: 'auto' })
  requestAnimationFrame(() => input?.focus())
}
function clearFilters() {
  store.query.categoryId = ''
  store.query.tagId = []
}
function goPage(target: number) {
  if (target < 1 || target > pages.value || target === basePage.value) return
  const query = { ...route.query }
  if (target > 1) query.page = String(target)
  else delete query.page
  // 顶部定位交给路由变化后的 watch；先清掉目标页的旧位置，避免恢复过期滚动。
  const next = { name: 'library' as const, query }
  forgetScrollPosition(router.resolve(next).fullPath)
  void router.push(next)
}
watch(
  () => route.query.page,
  (value) => {
    const target = Math.max(1, Number(Array.isArray(value) ? value[0] : value) || 1)
    if (target === basePage.value) return
    basePage.value = target
    loadedPage.value = target
    store.query.page = target
    void store.fetchPage()
    window.scrollTo({ top: 0, behavior: 'auto' })
  },
)
async function loadNext() {
  if (store.loading || store.error || loadMoreError.value || store.total === null) return
  if (!store.list.length || store.list.length >= store.total) return
  const next = loadedPage.value + 1
  if (next > pages.value) return
  loadMoreError.value = ''
  loadedPage.value = next
  store.query.page = next
  await store.fetchPage(true)
  if (store.error) {
    loadMoreError.value = store.error
    store.error = ''
    loadedPage.value = next - 1
    store.query.page = next - 1
  }
}
function retryMore() {
  loadMoreError.value = ''
  void loadNext()
}
async function loadFilters() {
  filterError.value = ''
  const results = await Promise.allSettled([comicApi.categories(), comicApi.tags()])
  if (results[0].status === 'fulfilled') categories.value = results[0].value.items
  if (results[1].status === 'fulfilled') tags.value = results[1].value.items
  if (results.some((result) => result.status === 'rejected')) filterError.value = '筛选词条加载失败'
}

function onSearchShortcut(event: KeyboardEvent) {
  if (event.key !== '/' || event.defaultPrevented || window.innerWidth < 900) return
  if (event.altKey || event.ctrlKey || event.metaKey || filtersOpen.value) return
  if (document.querySelector('dialog[open]')) return
  const target = event.target as HTMLElement | null
  if (target?.closest('input, textarea, select, [contenteditable="true"]')) return
  event.preventDefault()
  focusSearch()
}
onMounted(() => {
  const initialPage = Number(Array.isArray(route.query.page) ? route.query.page[0] : route.query.page)
  if (Number.isInteger(initialPage) && initialPage > 1) {
    basePage.value = initialPage
    loadedPage.value = initialPage
    store.query.page = initialPage
  }
  store.ensureLoaded()
  void loadFilters()
  void store.loadRecent()
  document.addEventListener('keydown', onSearchShortcut)
})
onBeforeUnmount(() => {
  clearTimeout(debounce)
  document.removeEventListener('keydown', onSearchShortcut)
  document.removeEventListener('keydown', onFilterEscape)
})
function onFilterEscape(event: KeyboardEvent) {
  if (event.key === 'Escape' && filtersOpen.value) filtersOpen.value = false
}
watch(filtersOpen, (open) => {
  if (open) document.addEventListener('keydown', onFilterEscape)
  else document.removeEventListener('keydown', onFilterEscape)
})
</script>
<template>
  <section class="lib" aria-label="漫画库">
    <h1 class="ca-sr-only">漫画库</h1>
    <aside class="lib-rail">
      <div id="library-search"></div>
      <LibraryFilterPanel
        class="lib-filter-rail"
        :categories="categories"
        :tags="tags"
        :category-id="store.query.categoryId ?? ''"
        :tag-ids="store.query.tagId ?? []"
        @update:category-id="store.query.categoryId = $event"
        @update:tag-ids="store.query.tagId = $event"
      />
      <a class="lib-rail-foot" href="/manage-entry">漫画管理 →</a>
    </aside>

    <div class="lib-main">
      <ReadingToolbar class="lib-topline">
        <template #summary>
          <p class="lib-count" aria-live="polite">
            <template v-if="store.loading">更新中…</template>
            <template v-else-if="store.total === null">数量暂不可用</template>
            <template v-else
              ><strong>{{ store.total.toLocaleString('zh-CN') }}</strong> 部作品<span v-if="store.error"
                >（上次结果）</span
              ></template
            >
          </p>
        </template>
        <template #search="{ compact }">
          <Teleport defer to="#library-search" :disabled="compact">
            <div class="lib-search-row">
              <AppSearch
                v-model="store.query.keyword"
                class="lib-search"
                label="搜索漫画"
                placeholder="搜索作品或作者"
              />
            </div>
          </Teleport>
        </template>
      </ReadingToolbar>

      <section v-if="featured.length" class="lib-recent" aria-label="最近阅读">
        <h2>最近阅读</h2>
        <div v-horizontal-scroll class="recent-shelf">
          <ol class="recent-books">
            <li v-for="item in featured" :key="item.comicId" class="recent-book">
              <WorkCoverCard
                surface="reader"
                :open-label="`查看《${item.title}》，${itemMeta(item)}`"
                :item="{ title: item.title, cover: item.coverUrl }"
                :metadata="[]"
                :subline="recentShelfMeta(item)"
                :slip="recentSlip(item)"
                :slip-label="recentSlipLabel(item)"
                :action-label="recentActionLabel(item)"
                :action-to="readerTarget(item)"
                inline-actions
                :to="`/comic/${item.comicId}`"
              />
            </li>
          </ol>
        </div>
      </section>

      <p v-if="recentError" class="ca-inline-error lib-recent-error" role="alert">
        {{ recentError }}<AppButton variant="text" @click="store.loadRecent">重试最近阅读</AppButton>
      </p>

      <RouterLink
        v-if="featured[0]"
        class="lib-continue"
        :to="readerTarget(featured[0])"
        :aria-label="`继续阅读《${featured[0].title}》，${itemMeta(featured[0])}`"
      >
        <img class="lib-continue-cover" :src="featured[0].coverUrl" alt="" />
        <span class="lib-continue-copy">
          <span class="lib-continue-label">继续阅读</span>
          <span class="lib-continue-title">{{ featured[0].title }}</span>
        </span>
        <span class="lib-continue-meta">{{ itemMeta(featured[0]) }}</span>
      </RouterLink>

      <div class="lib-bar-shell" :class="{ 'is-open': filtersOpen }">
        <div class="lib-bar">
          <div class="lib-tabs" role="group" aria-label="阅读状态">
            <button
              v-for="item in ['全部', '未读', '阅读中', '已读完']"
              :key="item"
              :aria-pressed="status === item"
              @click="status = item"
            >
              {{ item }}
            </button>
          </div>
          <div class="lib-bar-tools">
            <button
              type="button"
              class="lib-bar-icon"
              aria-label="搜索漫画"
              aria-keyshortcuts="/"
              title="搜索（/）"
              @click="focusSearch"
            >
              <ReadingIcon name="search" :size="18" />
            </button>
            <button
              v-if="categories.length || tags.length"
              type="button"
              class="lib-filter-toggle"
              aria-label="筛选"
              :aria-expanded="filtersOpen"
              aria-controls="library-filters-mobile"
              @click="filtersOpen = !filtersOpen"
            >
              <ReadingIcon name="filter" :size="16" />
              <span class="lib-filter-word">筛选</span>
              <span v-if="filterCount" class="lib-filter-count">{{ filterCount }}</span>
              <ReadingIcon class="lib-filter-chevron" name="down" :size="14" />
            </button>
          </div>
          <div class="lib-order lib-order-desktop">
            <AppSelect
              :model-value="store.query.sort ?? 'createdAt'"
              :options="sortOptions"
              label="漫画排序"
              variant="inline"
              @update:model-value="store.query.sort = $event as 'createdAt' | 'lastReadTime' | 'title'"
            />
            <button
              class="lib-order-toggle"
              :aria-label="store.query.order === 'asc' ? '当前正序，点击切换为倒序' : '当前倒序，点击切换为正序'"
              @click="store.query.order = store.query.order === 'asc' ? 'desc' : 'asc'"
            >
              <ReadingIcon :name="store.query.order === 'asc' ? 'arrow-up' : 'arrow-down'" :size="14" /><span
                >切换</span
              >
            </button>
          </div>
        </div>
        <div v-if="filtersOpen" id="library-filters-mobile" class="lib-filter-sheet">
          <LibraryFilterPanel
            :categories="categories"
            :tags="tags"
            :category-id="store.query.categoryId ?? ''"
            :tag-ids="store.query.tagId ?? []"
            @update:category-id="store.query.categoryId = $event"
            @update:tag-ids="store.query.tagId = $event"
          />
          <div class="lib-filter-sort">
            <span class="lib-filter-sort-label">排序</span>
            <AppSelect
              :model-value="store.query.sort ?? 'createdAt'"
              :options="sortOptions"
              label="漫画排序"
              variant="inline"
              @update:model-value="store.query.sort = $event as 'createdAt' | 'lastReadTime' | 'title'"
            />
            <button
              class="lib-order-toggle"
              :aria-label="store.query.order === 'asc' ? '当前正序，点击切换为倒序' : '当前倒序，点击切换为正序'"
              @click="store.query.order = store.query.order === 'asc' ? 'desc' : 'asc'"
            >
              <ReadingIcon :name="store.query.order === 'asc' ? 'arrow-up' : 'arrow-down'" :size="14" /><span
                >切换</span
              >
            </button>
            <AppButton variant="text" size="sm" class="lib-filter-clear" @click="clearFilters">清除筛选</AppButton>
          </div>
        </div>
      </div>

      <p v-if="filterError" class="ca-inline-error" role="alert">
        {{ filterError }}<AppButton variant="text" @click="loadFilters">重试加载筛选</AppButton>
      </p>
      <div v-if="store.error && store.list.length" class="ca-inline-error" role="alert">
        {{ store.error }}<AppButton variant="text" @click="store.fetchPage()">重试</AppButton>
      </div>
      <div v-if="filterCount" class="lib-active" role="group" aria-label="当前筛选">
        <AppButton
          v-if="store.query.categoryId"
          variant="text"
          size="sm"
          :aria-label="`移除分类筛选：${categoryName}`"
          @click="store.query.categoryId = ''"
          >分类：{{ categoryName }}</AppButton
        >
        <AppButton
          v-for="tag in selectedTags"
          :key="tag.id"
          variant="text"
          size="sm"
          :aria-label="`移除标签筛选：${tag.name}`"
          @click="toggleTag(tag.id)"
          >标签：{{ tag.name }}</AppButton
        >
        <AppButton variant="text" size="sm" @click="clearFilters">清除筛选</AppButton>
      </div>

      <ReadingState v-if="store.loading && !store.list.length" loading :columns="5" />
      <ReadingState
        v-else-if="store.error && !store.list.length"
        error
        :title="store.error"
        action="重新加载"
        @action="store.fetchPage()"
      />
      <PagedList
        v-else-if="store.list.length"
        :items="store.list"
        :page="basePage"
        :page-size="pageSize"
        :total="store.total ?? 0"
        :loading="store.loading"
        :loading-more="store.loading && store.list.length > 0"
        :append-error="loadMoreError"
        :disabled="store.loading"
        label="漫画库分页"
        @page-change="goPage"
        @load-more="loadNext"
        @retry="retryMore"
      >
        <template #default="{ items }">
          <VirtualGrid class="library-grid" :items="items" item-key="id" v-bind="LIBRARY_COVER_GRID">
            <template #default="{ item }">
              <WorkCoverCard
                surface="reader"
                :open-label="gridLabel(item)"
                :item="{ title: item.title, cover: item.coverUrl }"
                :metadata="item.author ? [item.author] : []"
                :slip="itemState(item)?.slip"
                :slip-label="itemState(item)?.label"
                :to="`/comic/${item.id}`"
              />
            </template>
          </VirtualGrid>
        </template>
      </PagedList>
      <ReadingState
        v-else
        :title="hasQuery ? '没有找到相关作品' : '漫画库暂无作品'"
        :action="hasQuery ? '清除搜索与筛选' : ''"
        @action="reset"
      >
        <div v-if="!hasQuery" class="ca-empty-actions">
          <a class="app-button app-button--primary is-manage-link" href="/manage-entry">前往漫画管理</a>
          <AppButton class="is-refresh" @click="store.fetchPage()">刷新漫画库</AppButton>
        </div>
      </ReadingState>
    </div>
  </section>
</template>
<style scoped>
.lib-active {
  display: flex;
  flex-wrap: wrap;
  align-items: center;
  gap: 6px;
  margin-top: 14px;
}
.lib-active .app-button {
  font-size: 11px;
  letter-spacing: 0.1em;
  color: var(--atlas-muted);
}
/* 手机没有最近阅读架；给最高频的续读一个紧凑入口，不让它只能从历史页绕。 */
.lib-continue {
  display: none;
}

.lib-bar-shell {
  position: sticky;
  top: 0;
  z-index: 6;
  background: var(--atlas-bg);
}
.lib-bar-tools {
  display: none;
  flex: none;
  align-items: center;
  gap: 2px;
  margin-left: auto;
}
.lib-bar-icon {
  display: inline-flex;
  align-items: center;
  justify-content: center;
  flex: none;
  width: 44px;
  height: 44px;
  padding: 0;
  color: var(--atlas-muted);
  background: none;
  border: 0;
  cursor: pointer;
}
.lib-bar-icon:hover {
  color: var(--atlas-text);
}
.lib-filter-toggle {
  display: none;
}
.lib-search-row {
  display: flex;
  align-items: center;
  gap: 10px;
  min-width: 0;
}
.lib-search-row .lib-search {
  flex: 1;
  min-width: 0;
}
.lib-filter-sheet {
  display: none;
}
.lib-filter-count {
  display: inline-grid;
  place-items: center;
  min-width: 18px;
  height: 18px;
  padding: 0 5px;
  color: var(--atlas-bg);
  background: var(--atlas-text);
  border-radius: 999px;
  font-size: 10px;
  line-height: 1;
  font-variant-numeric: tabular-nums;
}
.lib-filter-chevron {
  margin-left: auto;
  transition: transform 140ms ease;
}

.lib-order-toggle {
  display: inline-flex;
  align-items: center;
  justify-content: center;
  gap: 2px;
  flex: none;
  width: 44px;
  height: 44px;
  padding: 0;
  font-size: 11px;
  color: var(--atlas-muted);
  background: none;
  border: 0;
  cursor: pointer;
}
@media (max-width: 899px) {
  .lib-continue {
    display: flex;
    align-items: center;
    gap: 12px;
    min-height: 56px;
    padding: 7px 0;
    color: var(--atlas-text);
    text-decoration: none;
    border-bottom: 1px solid var(--atlas-line);
  }
  .lib-continue-cover {
    flex: none;
    width: 28px;
    height: 42px;
    object-fit: cover;
    border: 1px solid var(--atlas-line);
    border-radius: var(--atlas-radius-cover);
  }
  .lib-continue-copy {
    display: flex;
    flex-direction: column;
    gap: 1px;
    min-width: 0;
  }
  .lib-continue-label {
    color: var(--atlas-faint);
    font-size: 11px;
    letter-spacing: 0.1em;
  }
  .lib-continue-title {
    overflow: hidden;
    font-family: var(--reader-display-font);
    font-size: 13px;
    line-height: 1.4;
    text-overflow: ellipsis;
    white-space: nowrap;
  }
  .lib-continue-meta {
    flex: 1 1 auto;
    min-width: 0;
    margin-left: auto;
    overflow: hidden;
    color: var(--atlas-muted);
    font-size: 11px;
    font-variant-numeric: tabular-nums;
    text-align: right;
    text-overflow: ellipsis;
    white-space: nowrap;
  }
  .lib-filter-rail,
  .lib-order-desktop {
    display: none;
  }
  .lib-bar-tools {
    display: flex;
  }
  .lib-filter-toggle {
    display: flex;
    align-items: center;
    gap: 6px;
    flex: none;
    min-width: 44px;
    min-height: 44px;
    padding: 0 8px;
    color: var(--atlas-text);
    background: none;
    border: 0;
    font-family: var(--atlas-font);
    font-size: 12px;
    text-align: left;
    cursor: pointer;
  }
  .lib-filter-toggle[aria-expanded='true'] .lib-filter-chevron {
    transform: rotate(180deg);
  }
  .lib-filter-sheet {
    display: block;
    max-height: 58dvh;
    padding: 0 0 12px;
    overflow-y: auto;
    overscroll-behavior: contain;
    border-top: 1px solid var(--atlas-line);
  }
  .lib-filter-sheet .lib-rail-sec:first-child {
    margin-top: 0;
    padding-top: 10px;
    border-top: 0;
  }
  .lib-filter-sort {
    display: flex;
    flex-wrap: wrap;
    align-items: center;
    gap: 8px 12px;
    margin-top: 8px;
    padding-top: 10px;
    border-top: 1px solid var(--atlas-line);
  }
  .lib-filter-sort-label {
    color: var(--atlas-faint);
    font-size: 11px;
    letter-spacing: 0.12em;
  }
  .lib-filter-sort .app-select-trigger,
  .lib-filter-sort :deep(.app-select-trigger) {
    min-height: 44px;
    font-size: 12px;
  }
  .lib-filter-clear {
    margin-left: auto;
    min-height: 44px;
    color: var(--atlas-muted);
    font-size: 11px;
  }
}
@media (max-width: 359px) {
  .lib-bar {
    gap: 2px;
  }
  .lib-tabs {
    gap: 4px;
  }
  .lib-bar-tools {
    gap: 0;
  }
  .lib-filter-toggle {
    gap: 2px;
    padding: 0 4px;
  }
  .lib-filter-word {
    display: none;
  }
}
@media (prefers-reduced-motion: reduce) {
  .lib-filter-chevron {
    transition: none;
  }
}
@media (max-width: 899px) {
  .ca-empty-actions .is-manage-link {
    display: none;
  }
}
</style>

<style scoped>
.ca-empty-actions {
  display: flex;
  flex-wrap: wrap;
  justify-content: center;
  gap: 10px;
  margin-top: 6px;
}
.library-grid {
  display: block;
  margin-top: 24px;
}
@media (max-width: 899px) {
  .library-grid {
    margin-top: 22px;
  }
}
</style>
