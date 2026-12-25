import { computed, onBeforeUnmount, ref, watch, type Ref } from 'vue'
import {
  onlineSourceApi,
  type OnlineBrowseCategory,
  type OnlineBrowseSection,
  type OnlineFilterChange,
  type OnlineMangaSummary,
  type OnlineSourceFilter,
} from '@/entities/online-source'
import { ApiError, getApiErrorMessage } from '@/shared/api/http'
import { createSessionCache } from '@/shared/lib/session-cache'
import { activeFilterCount, decodeFilterChanges, encodeFilterChanges, sameFilterChanges } from './filters'
import { buildResultPageBlocks, resultPageCount } from '@/shared/lib/result-pages'
import { readSourceStageMemory, writeSourceStageMemory } from './source-memory'

const PAGE_SIZE = 24
const CACHE_TTL_MS = 5 * 60_000

interface SourceFrameCache {
  sections: OnlineBrowseSection[]
  categories: OnlineBrowseCategory[]
  filters: OnlineSourceFilter[]
  unsupported: boolean
}

interface SourceResultsCache {
  items: OnlineMangaSummary[]
  pageStarts: number[]
  page: number
  hasNext: boolean
}

/** 路由返回时复用来源栏目与结果，避免重新请求同一个书源。 */
const frameCache = createSessionCache<string, SourceFrameCache>(CACHE_TTL_MS, 12)
const resultsCache = createSessionCache<string, SourceResultsCache>(CACHE_TTL_MS, 60)

function resultKey(
  sourceId: string,
  mode: 'browse' | 'search',
  section: string,
  category: string,
  keyword: string,
  filters: string,
) {
  return [sourceId, mode, section, category, keyword, filters].join('\u0000')
}

export interface SourceStageFilters {
  section: string
  category: string
  keyword: string
  /** 已应用的来源筛选变化，JSON 文本；空表示没有筛选。 */
  filters: string
}

/**
 * 书源舞台：栏目/分类浏览、源内搜索与来源筛选共用一块结果区。
 * URL 是筛选状态在会话内的唯一来源；本地另按来源记住上次的搜索与筛选，
 * 仅在 URL 没有显式来源参数时恢复，恢复后立即写回 URL。
 * 筛选是搜索条件：带筛选但没有关键词时，用空关键词执行一次筛选搜索。
 */
interface ResultState {
  items: Ref<OnlineMangaSummary[]>
  /** 每次成功加载在 items 里的起始下标；页块按真实返回量切分。 */
  pageStarts: Ref<number[]>
  page: Ref<number>
  hasNext: Ref<boolean>
  loading: Ref<boolean>
  loadingMore: Ref<boolean>
  error: Ref<string>
  loadMoreError: Ref<string>
  generation: number
  controller?: AbortController
}

function createResultState(): ResultState {
  return {
    items: ref([]),
    pageStarts: ref([0]),
    page: ref(1),
    hasNext: ref(false),
    loading: ref(false),
    loadingMore: ref(false),
    error: ref(''),
    loadMoreError: ref(''),
    generation: 0,
  }
}

export function useSourceStage(
  sourceId: Ref<string>,
  initial: Ref<SourceStageFilters>,
  onChange: (filters: SourceStageFilters) => void,
  explicitStage: Ref<boolean>,
) {
  const sections = ref<OnlineBrowseSection[]>([])
  const categories = ref<OnlineBrowseCategory[]>([])
  const sectionId = ref('')
  const categoryId = ref('')
  const browseState = createResultState()

  const keyword = ref('')
  const activeKeyword = ref('')
  const appliedFilters = ref<OnlineFilterChange[]>([])
  const searchState = createResultState()

  const filterDescriptors = ref<OnlineSourceFilter[]>([])
  const filterLoading = ref(false)
  const filterError = ref('')

  const frameLoading = ref(false)
  const frameError = ref('')
  const unsupported = ref(false)
  const ready = ref(false)

  const searching = computed(() => Boolean(activeKeyword.value))
  const filterCount = computed(() => activeFilterCount(appliedFilters.value))
  const filtering = computed(() => filterCount.value > 0)
  /** 没有关键词、只有筛选时显示“筛选结果”。 */
  const filteredView = computed(() => filtering.value && !searching.value)
  const searchView = computed(() => searching.value || filtering.value)
  const items = computed(() => (searchView.value ? searchState.items.value : browseState.items.value))
  const hasNext = computed(() => (searchView.value ? searchState.hasNext.value : browseState.hasNext.value))
  const loading = computed(() => (searchView.value ? searchState.loading.value : browseState.loading.value))
  const loadingMore = computed(() => (searchView.value ? searchState.loadingMore.value : browseState.loadingMore.value))
  const resultError = computed(() => (searchView.value ? searchState.error.value : browseState.error.value))
  const loadMoreError = computed(() =>
    searchView.value ? searchState.loadMoreError.value : browseState.loadMoreError.value,
  )
  /** 单源结果按每次加载的真实条数切页块，页码入口不假设固定每页条数。 */
  const resultBlocks = computed(() =>
    buildResultPageBlocks((searchView.value ? searchState : browseState).pageStarts.value, items.value),
  )
  const loadedPages = computed(() =>
    searchView.value ? searchState.pageStarts.value.length : browseState.pageStarts.value.length,
  )
  const resultPages = computed(() => resultPageCount(loadedPages.value, hasNext.value))
  const activeCategoryTitle = computed(() => categories.value.find((item) => item.id === categoryId.value)?.title ?? '')
  const activeLabel = computed(() => {
    if (searching.value) return `搜索「${activeKeyword.value}」`
    if (filteredView.value) return '筛选结果'
    if (categoryId.value) return activeCategoryTitle.value || '分类'
    return sections.value.find((item) => item.id === sectionId.value)?.title ?? ''
  })
  const groupedCategories = computed(() => {
    const groups: { name: string; items: OnlineBrowseCategory[] }[] = []
    for (const category of categories.value) {
      const name = category.group || '分类'
      const existing = groups.find((group) => group.name === name)
      if (existing) existing.items.push(category)
      else groups.push({ name, items: [category] })
    }
    return groups
  })
  const hasCategories = computed(() => categories.value.length > 0)
  const hasFilters = computed(() => filterDescriptors.value.length > 0)

  function resetResults(state: ResultState) {
    state.generation += 1
    state.controller?.abort()
    state.items.value = []
    state.pageStarts.value = [0]
    state.page.value = 1
    state.hasNext.value = false
    state.error.value = ''
    state.loadMoreError.value = ''
    state.loading.value = false
    state.loadingMore.value = false
  }

  function resetBrowseResults() {
    resetResults(browseState)
  }

  function resetSearch() {
    resetResults(searchState)
    activeKeyword.value = ''
    keyword.value = ''
  }

  function currentResultKey(mode: 'browse' | 'search') {
    return resultKey(
      sourceId.value,
      mode,
      sectionId.value,
      categoryId.value,
      activeKeyword.value,
      encodeFilterChanges(appliedFilters.value),
    )
  }

  function storeResults(mode: 'browse' | 'search') {
    if (!sourceId.value) return
    const state = mode === 'browse' ? browseState : searchState
    resultsCache.set(currentResultKey(mode), {
      items: state.items.value.map((item) => ({ ...item })),
      pageStarts: [...state.pageStarts.value],
      page: state.page.value,
      hasNext: state.hasNext.value,
    })
  }

  function restoreResults(mode: 'browse' | 'search') {
    const cached = resultsCache.get(currentResultKey(mode))
    if (!cached) return false
    const state = mode === 'browse' ? browseState : searchState
    state.items.value = [...cached.items]
    state.pageStarts.value = [...cached.pageStarts]
    state.page.value = cached.page
    state.hasNext.value = cached.hasNext
    state.error.value = ''
    state.loadMoreError.value = ''
    state.loading.value = false
    state.loadingMore.value = false
    return true
  }

  function storeFrame(source: string) {
    frameCache.set(source, {
      sections: sections.value.map((item) => ({ ...item })),
      categories: categories.value.map((item) => ({ ...item })),
      filters: filterDescriptors.value.map((item) => ({ ...item })),
      unsupported: unsupported.value,
    })
  }

  async function fetchResults(mode: 'browse' | 'search', target: number, append: boolean) {
    if (!sourceId.value) return
    if (mode === 'browse' && !sectionId.value && !categoryId.value) return
    if (mode === 'search' && !activeKeyword.value && !filtering.value) return
    const state = mode === 'browse' ? browseState : searchState
    const current = (state.generation += 1)
    state.controller?.abort()
    const controller = new AbortController()
    state.controller = controller
    if (append) {
      state.loadMoreError.value = ''
      state.loadingMore.value = true
    } else {
      state.error.value = ''
      state.loading.value = true
    }
    try {
      const result =
        mode === 'browse'
          ? await onlineSourceApi.browse(
              sourceId.value,
              {
                section: sectionId.value || undefined,
                category: categoryId.value || undefined,
                page: target,
                pageSize: PAGE_SIZE,
              },
              controller.signal,
            )
          : await onlineSourceApi.search(
              sourceId.value,
              {
                keyword: activeKeyword.value,
                page: target,
                pageSize: PAGE_SIZE,
                ...(filtering.value ? { filters: appliedFilters.value } : {}),
              },
              controller.signal,
            )
      if (current !== state.generation) return
      const previousCount = state.items.value.length
      if (append) {
        // 空页不推进页起点；首屏为空时追加也不能重复写入 0，否则页块切分会退化为空白。
        if (result.items.length && previousCount > 0)
          state.pageStarts.value = [...state.pageStarts.value, previousCount]
        state.items.value = [...state.items.value, ...result.items]
      } else {
        state.items.value = result.items
        state.pageStarts.value = [0]
      }
      state.page.value = target
      state.hasNext.value = result.hasNext
      storeResults(mode)
    } catch (error) {
      if (current !== state.generation || controller.signal.aborted) return
      const message = getApiErrorMessage(error, '书源请求失败，请稍后重试')
      if (append) state.loadMoreError.value = message
      else state.error.value = message
    } finally {
      if (current === state.generation) {
        state.loading.value = false
        state.loadingMore.value = false
      }
    }
  }

  function fetchBrowse(target: number, append: boolean) {
    return fetchResults('browse', target, append)
  }

  function fetchSearch(target: number, append: boolean) {
    return fetchResults('search', target, append)
  }

  function fallbackSection(next: SourceStageFilters) {
    if (next.category) return ''
    if (next.section && sections.value.some((item) => item.id === next.section)) return next.section
    return sections.value[0]?.id ?? ''
  }

  async function loadInitialResults(force = false) {
    // URL 显式带了来源参数时以 URL 为准；否则恢复该来源上次的搜索与筛选。
    const remembered = explicitStage.value ? null : readSourceStageMemory(sourceId.value)
    const next = remembered ?? initial.value
    const nextKeyword = next.keyword.trim()
    sectionId.value = fallbackSection(next)
    categoryId.value = next.category && categories.value.some((item) => item.id === next.category) ? next.category : ''
    appliedFilters.value = decodeFilterChanges(next.filters)
    keyword.value = nextKeyword
    activeKeyword.value = nextKeyword
    // 把恢复结果写回 URL：刷新、前进后退与作品页继续沿用同一份筛选。
    if (remembered) emitChange()
    if (nextKeyword) {
      if (!force && restoreResults('search')) return
      await fetchSearch(1, false)
      return
    }
    if (filtering.value) {
      if (!force && restoreResults('search')) return
      await fetchSearch(1, false)
      return
    }
    if (!sectionId.value && !categoryId.value) return
    if (!force && restoreResults('browse')) return
    await fetchBrowse(1, false)
  }

  async function loadFrame(force = false) {
    if (!sourceId.value) return
    const source = sourceId.value
    frameLoading.value = true
    frameError.value = ''
    unsupported.value = false
    ready.value = false
    sections.value = []
    categories.value = []
    filterDescriptors.value = []
    filterError.value = ''
    resetBrowseResults()
    resetSearch()
    appliedFilters.value = []
    filterLoading.value = true

    if (!force) {
      const cached = frameCache.get(source)
      if (cached) {
        sections.value = [...cached.sections]
        categories.value = [...cached.categories]
        filterDescriptors.value = [...cached.filters]
        unsupported.value = cached.unsupported
        ready.value = true
        frameLoading.value = false
        filterLoading.value = false
        await loadInitialResults()
        return
      }
    }

    const pendingFilters = loadFilters(source)
    try {
      const [sectionList, categoryList] = await Promise.all([
        onlineSourceApi.sections(source),
        onlineSourceApi.categories(source),
      ])
      const filterList = await pendingFilters
      if (sourceId.value !== source) return
      sections.value = [...sectionList].sort((left, right) => left.order - right.order)
      categories.value = categoryList
      filterDescriptors.value = filterList
      ready.value = true
      storeFrame(source)
      await loadInitialResults(force)
    } catch (error) {
      if (sourceId.value !== source) return
      filterDescriptors.value = await pendingFilters
      if (error instanceof ApiError && error.status === 501) {
        unsupported.value = true
        ready.value = true
        storeFrame(source)
        await loadInitialResults(force)
        return
      }
      frameError.value = getApiErrorMessage(error, '书源浏览读取失败')
    } finally {
      filterLoading.value = false
      if (sourceId.value === source) frameLoading.value = false
    }
  }

  /** 筛选读取失败不应阻断浏览；501 表示来源本身没有筛选能力。 */
  async function loadFilters(source: string): Promise<OnlineSourceFilter[]> {
    try {
      const list = await onlineSourceApi.filters(source)
      return Array.isArray(list) ? list : []
    } catch (error) {
      if (error instanceof ApiError && error.status === 501) return []
      filterError.value = getApiErrorMessage(error, '来源筛选读取失败')
      return []
    }
  }

  function emitChange() {
    const filters: SourceStageFilters = {
      section: sectionId.value,
      category: categoryId.value,
      keyword: activeKeyword.value,
      filters: encodeFilterChanges(appliedFilters.value),
    }
    if (sourceId.value) writeSourceStageMemory(sourceId.value, filters)
    onChange(filters)
  }

  function search() {
    const value = keyword.value.trim()
    if (!value) return
    activeKeyword.value = value
    emitChange()
    void fetchSearch(1, false)
  }

  function clearSearch() {
    if (!activeKeyword.value) return
    resetSearch()
    emitChange()
    if (filtering.value) {
      void fetchSearch(1, false)
      return
    }
    if (!browseState.items.value.length && (sectionId.value || categoryId.value)) void fetchBrowse(1, false)
  }

  /** 应用来源筛选；带关键词时是筛选搜索，无关键词时用空关键词执行筛选搜索。 */
  function applyFilters(changes: OnlineFilterChange[]) {
    if (sameFilterChanges(appliedFilters.value, changes)) return
    const value = activeKeyword.value || keyword.value.trim()
    appliedFilters.value = changes
    resetSearch()
    if (value) {
      keyword.value = value
      activeKeyword.value = value
    }
    emitChange()
    if (value || filtering.value) {
      resetBrowseResults()
      void fetchSearch(1, false)
      return
    }
    if (sectionId.value || categoryId.value) void fetchBrowse(1, false)
  }

  function clearFilters() {
    if (!filtering.value) return
    const value = activeKeyword.value || keyword.value.trim()
    appliedFilters.value = []
    resetSearch()
    if (value) {
      keyword.value = value
      activeKeyword.value = value
    }
    emitChange()
    if (value) {
      void fetchSearch(1, false)
      return
    }
    if (sectionId.value || categoryId.value) void fetchBrowse(1, false)
  }

  function selectSection(id: string) {
    appliedFilters.value = []
    resetSearch()
    sectionId.value = id
    categoryId.value = ''
    resetBrowseResults()
    emitChange()
    void fetchBrowse(1, false)
  }

  function selectCategory(category: OnlineBrowseCategory | null) {
    appliedFilters.value = []
    resetSearch()
    if (category) {
      categoryId.value = category.id
      sectionId.value = ''
    } else {
      categoryId.value = ''
      sectionId.value = sections.value[0]?.id ?? ''
    }
    resetBrowseResults()
    emitChange()
    void fetchBrowse(1, false)
  }

  function loadMore() {
    if (loading.value || loadingMore.value || !hasNext.value) return Promise.resolve()
    return searchView.value
      ? fetchSearch(searchState.page.value + 1, true)
      : fetchBrowse(browseState.page.value + 1, true)
  }

  function retry() {
    resultsCache.delete(currentResultKey(searchView.value ? 'search' : 'browse'))
    if (searchView.value) void fetchSearch(1, false)
    else void fetchBrowse(1, false)
  }

  function retryFrame() {
    void loadFrame(true)
  }

  /** URL 变化（前进/后退、深链）驱动筛选；与内部一致时不重复请求。 */
  function syncExternal(next: SourceStageFilters) {
    if (!ready.value) return
    // 没有显式来源参数时，这里多半是其它查询变化；不能覆盖从本地恢复的筛选。
    if (!explicitStage.value) return
    const nextSection = fallbackSection(next)
    const nextCategory =
      next.category && categories.value.some((item) => item.id === next.category) ? next.category : ''
    const nextKeyword = next.keyword.trim()
    const nextFilters = decodeFilterChanges(next.filters)
    const filtersChanged = !sameFilterChanges(appliedFilters.value, nextFilters)
    if (
      nextSection === sectionId.value &&
      nextCategory === categoryId.value &&
      nextKeyword === activeKeyword.value &&
      !filtersChanged
    ) {
      return
    }
    sectionId.value = nextSection
    categoryId.value = nextCategory
    appliedFilters.value = nextFilters
    resetBrowseResults()
    resetSearch()
    if (nextKeyword) {
      keyword.value = nextKeyword
      activeKeyword.value = nextKeyword
      if (restoreResults('search')) return
      void fetchSearch(1, false)
      return
    }
    if (filtering.value) {
      if (restoreResults('search')) return
      void fetchSearch(1, false)
      return
    }
    if (sectionId.value || categoryId.value) {
      if (restoreResults('browse')) return
      void fetchBrowse(1, false)
    }
  }

  watch(
    sourceId,
    (id) => {
      if (id) void loadFrame()
    },
    { immediate: true },
  )

  watch(initial, (next) => syncExternal(next), { deep: true })

  onBeforeUnmount(() => {
    browseState.generation += 1
    searchState.generation += 1
    browseState.controller?.abort()
    searchState.controller?.abort()
  })

  return {
    sections,
    categories,
    groupedCategories,
    hasCategories,
    sectionId,
    categoryId,
    keyword,
    activeKeyword,
    activeCategoryTitle,
    searching,
    filtering,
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
  }
}
