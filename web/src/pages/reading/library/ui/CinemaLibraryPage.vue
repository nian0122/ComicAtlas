<script setup lang="ts">
import { ref, computed, watch, onMounted, onBeforeUnmount } from 'vue'
import { vHorizontalScroll } from '@/shared/lib/horizontal-scroll'
import { useRoute, useRouter } from 'vue-router'
import { comicApi, type Term } from '@/entities/comic'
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
const route = useRoute(),
  router = useRouter(),
  store = useLibraryPage(),
  categories = ref<Term[]>([]),
  tags = ref<Term[]>([]),
  filterError = ref(''),
  loadMoreError = ref(''),
  filtersOpen = ref(false)
const { status, recent } = storeToRefs(store)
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
const featured = computed(() =>
  recent.value.filter(
    (item): item is Extract<HistoryEntry, { kind: 'local' }> => item.kind === 'local' && !item.completed,
  ),
)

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
})
onBeforeUnmount(() => {
  clearTimeout(debounce)
})
</script>
<template>
  <section class="lib" aria-label="漫画库">
    <aside class="lib-rail" :class="{ 'is-open': filtersOpen }">
      <div id="library-search"></div>
      <button
        v-if="categories.length || tags.length"
        type="button"
        class="lib-filter-toggle"
        :aria-expanded="filtersOpen"
        aria-controls="library-filters"
        @click="filtersOpen = !filtersOpen"
      >
        <ReadingIcon name="filter" :size="16" />
        <span>筛选</span>
        <span v-if="filterCount" class="lib-filter-count">{{ filterCount }}</span>
        <ReadingIcon class="lib-filter-chevron" name="down" :size="16" />
      </button>
      <div id="library-filters" class="lib-filters">
        <div v-if="categories.length" v-horizontal-scroll class="lib-rail-sec" role="group" aria-label="按分类筛选">
          <p class="lib-rail-h">分类</p>
          <button :aria-pressed="!store.query.categoryId" @click="store.query.categoryId = ''">全部</button>
          <button
            v-for="category in categories"
            :key="category.id"
            :aria-pressed="store.query.categoryId === category.id"
            @click="store.query.categoryId = category.id"
          >
            {{ category.name }}
          </button>
        </div>
        <div v-if="tags.length" v-horizontal-scroll class="lib-rail-sec" role="group" aria-label="按标签筛选">
          <p class="lib-rail-h">标签</p>
          <button :aria-pressed="!selectedTags.length" @click="store.query.tagId = []">全部</button>
          <button
            v-for="tag in tags"
            :key="tag.id"
            :aria-pressed="(store.query.tagId ?? []).includes(tag.id)"
            :disabled="selectedTags.length >= 100 && !(store.query.tagId ?? []).includes(tag.id)"
            @click="toggleTag(tag.id)"
          >
            {{ tag.name }}
          </button>
        </div>
      </div>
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
            <AppSearch v-model="store.query.keyword" class="lib-search" label="搜索漫画" placeholder="搜索作品或作者" />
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
                :open-label="coverLabel(item.title, itemMeta(item))"
                :item="{ title: item.title, cover: item.coverUrl }"
                :metadata="[itemMeta(item)]"
                :to="`/comic/${item.comicId}`"
              />
            </li>
          </ol>
        </div>
      </section>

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
        <div class="lib-order">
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
            {{ store.query.order === 'asc' ? '正序' : '倒序' }}
          </button>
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

      <ReadingState v-if="store.loading && !store.list.length" loading />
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
                :open-label="coverLabel(item.title, [item.author, item.categoryName].filter(Boolean).join(' · '))"
                :item="{ title: item.title, cover: item.coverUrl }"
                :metadata="[item.author, item.categoryName].filter((text): text is string => !!text)"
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

.lib-filter-toggle {
  display: none;
}
.lib-filters {
  display: block;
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
  flex: none;
  width: 44px;
  height: 44px;
  padding: 0;
  font-size: 12px;
  color: var(--atlas-muted);
  background: none;
  border: 0;
  cursor: pointer;
}
@media (max-width: 899px) {
  .lib-filter-toggle {
    display: flex;
    align-items: center;
    gap: 8px;
    width: 100%;
    min-height: 44px;
    padding: 0 10px;
    color: var(--atlas-text);
    background: none;
    border: 0;
    border-bottom: 1px solid var(--atlas-line);
    font-family: var(--atlas-font);
    font-size: 13px;
    text-align: left;
    cursor: pointer;
  }
  .lib-filter-toggle[aria-expanded='true'] .lib-filter-chevron {
    transform: rotate(180deg);
  }
  .lib-filters {
    display: none;
  }
  .lib-rail.is-open .lib-filters {
    display: block;
  }
  .lib-filters > .lib-rail-sec:first-child {
    padding-top: 8px;
    border-top: 0;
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
