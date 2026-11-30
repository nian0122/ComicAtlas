import { computed, nextTick, onBeforeUnmount, ref, watch } from 'vue'
import { comicApi, type ComicDetailVO, type NodePreview, type Term } from '@/entities/comic'
import { readerApi, type ChapterResponse } from '@/entities/chapter'
import { storageApi, type StorageObject, type StorageQuery } from '@/entities/storage'
import type { FileRow } from '@/widgets/management-files'
import { useSelection } from '@/shared/lib/selection'
import { getApiErrorMessage } from '@/shared/api/http'
import { readLibraryFilters, writeLibraryFilters, type LibraryFilters } from './library-filters'
import {
  buildBreadcrumbs,
  buildLibraryQuery,
  buildRows,
  buildSourceRows,
  buildTree,
  LIBRARY_PAGE_SIZE,
  NODE_PAGE_SIZE,
} from './workspace-selectors'
import type { WorkspaceContext } from './workspace-context'

export interface LibraryScopeDeps {
  /** 分区加载分派留在组合根，这里只请求重读当前范围。 */
  reload: () => void
  scope: (comic?: string, catalog?: string, chapter?: string) => void
}

type LibraryBrowse = {
  records: StorageObject[]
  total: number | null
  page: number
  basePage: number
  focused: string
  scrollY: number
}

/** 主库与目录/章节范围：取数、筛选、选择、焦点、详情面板与浏览位置恢复。 */
export function useLibraryScope(ctx: WorkspaceContext, deps: LibraryScopeDeps) {
  const records = ref<StorageObject[]>([])
  const detail = ref<ComicDetailVO | null>(null),
    chapter = ref<ChapterResponse | null>(null)
  const resourceStorage = ref<StorageObject | null>(null),
    resourceStorageLoading = ref(false),
    resourceStorageError = ref('')
  const focused = ref(''),
    mode = ref<'list' | 'grid'>('grid'),
    inspector = ref(localStorage.getItem('comicatlas.management.inspector') === 'open')
  const nodePage = ref(1),
    nodeLoadedPage = ref(1),
    nodePreviews = ref<Map<string, NodePreview>>(new Map())
  const selectionMode = ref(false),
    tileSize = ref(138),
    previewId = ref('')
  const orderDraft = ref<FileRow[] | null>(null),
    orderVersion = ref(0)
  const orderMode = computed(() => orderDraft.value !== null)
  watch(inspector, (value) => localStorage.setItem('comicatlas.management.inspector', value ? 'open' : 'closed'))
  const savedFilters = readLibraryFilters()
  const page = ref(1),
    libraryBasePage = ref(1),
    total = ref<number | null>(null),
    keyword = ref(savedFilters.keyword),
    category = ref(savedFilters.category),
    uncategorized = ref(savedFilters.uncategorized),
    tagIds = ref<string[]>([...savedFilters.tagIds]),
    tagMode = ref<'any' | 'all' | 'not'>(savedFilters.tagMode),
    untagged = ref(savedFilters.untagged),
    hq = ref<'' | 'has_hq' | 'no_hq'>(savedFilters.hq),
    lq = ref<'' | 'needs_lq' | 'ready'>(savedFilters.lq),
    attention = ref<NonNullable<StorageQuery['attention']> | ''>(savedFilters.attention),
    sort = ref<'title' | 'createdAt' | 'pages' | 'totalBytes' | 'hqBytes' | 'lqBytes'>(savedFilters.sort),
    sortOrder = ref<'asc' | 'desc'>(savedFilters.sortOrder)
  const libraryFilters = computed<LibraryFilters>(() => ({
    keyword: keyword.value,
    category: category.value,
    uncategorized: uncategorized.value,
    tagIds: tagIds.value,
    tagMode: tagMode.value,
    untagged: untagged.value,
    hq: hq.value,
    lq: lq.value,
    attention: attention.value,
    sort: sort.value,
    sortOrder: sortOrder.value,
  }))
  watch(libraryFilters, (value) => writeLibraryFilters(value))
  const categories = ref<Term[]>([]),
    tags = ref<Term[]>([])
  const loadingMore = ref(false),
    loadMoreError = ref('')

  const sourceRows = computed<FileRow[]>(() =>
    buildSourceRows({
      root: ctx.root.value,
      records: records.value,
      chapterId: ctx.chapterId.value,
      chapter: chapter.value,
      detail: detail.value,
      catalogId: ctx.catalogId.value,
      nodePreviews: nodePreviews.value,
    }),
  )
  const rows = computed<FileRow[]>(() =>
    buildRows({
      orderDraft: orderDraft.value,
      root: ctx.root.value,
      sourceRows: sourceRows.value,
      nodePage: nodePage.value,
      loadedPage: nodeLoadedPage.value,
    }),
  )
  const selection = useSelection(rows)
  const selected = selection.selected
  const scopeTotal = computed(() => sourceRows.value.length)
  const nodePageCount = computed(() => Math.max(1, Math.ceil(scopeTotal.value / NODE_PAGE_SIZE)))
  const canOrder = computed(() => !ctx.root.value && scopeTotal.value > 1)
  const canBatchTrash = computed(
    () =>
      !ctx.root.value &&
      selected.value.length > 0 &&
      sourceRows.value.filter((row) => selected.value.includes(row.id)).length === selected.value.length &&
      sourceRows.value
        .filter((row) => selected.value.includes(row.id))
        .every((row) => ['chapter', 'image', 'video'].includes(row.kind)),
  )
  const canBatchDeleteCatalogs = computed(
    () =>
      !ctx.root.value &&
      !orderMode.value &&
      !!detail.value &&
      selected.value.length > 0 &&
      sourceRows.value.filter((row) => selected.value.includes(row.id)).length === selected.value.length &&
      sourceRows.value.filter((row) => selected.value.includes(row.id)).every((row) => row.kind === 'catalog'),
  )
  const focusedRow = computed(() => rows.value.find((row) => row.id === focused.value) ?? null)
  const selectedMedia = computed(() => chapter.value?.items.find((media) => media.id === focused.value) ?? null)
  const breadcrumbs = computed(() => buildBreadcrumbs(detail.value, ctx.catalogId.value, ctx.chapterId.value))
  const tree = computed(() => buildTree(detail.value))

  async function loadCategoriesAndTags() {
    const [categoryResult, tagResult] = await Promise.all([comicApi.categories(), comicApi.tags()])
    categories.value = categoryResult.items
    tags.value = tagResult.items
    pruneLibraryFilters()
  }
  function pruneLibraryFilters() {
    const categoryIds = new Set(categories.value.map((term) => term.id)),
      knownTagIds = new Set(tags.value.map((term) => term.id))
    if (category.value && !categoryIds.has(category.value)) category.value = ''
    const validTags = tagIds.value.filter((id) => knownTagIds.has(id))
    if (validTags.length !== tagIds.value.length) tagIds.value = validTags
    if (!tagIds.value.length) tagMode.value = 'any'
  }
  async function loadResourceStorage(row: FileRow) {
    clearResourceStorage()
    if (row.kind !== 'comic' && row.kind !== 'chapter') return
    const generation = ++ctx.generation.storage
    resourceStorageLoading.value = true
    try {
      const usage = row.kind === 'comic' ? await storageApi.comic(row.id) : await storageApi.chapter(row.id)
      if (!ctx.isDisposed() && generation === ctx.generation.storage && focused.value === row.id)
        resourceStorage.value = usage
    } catch (e) {
      if (!ctx.isDisposed() && generation === ctx.generation.storage && focused.value === row.id)
        resourceStorageError.value = getApiErrorMessage(e, '存储状态暂时无法读取')
    } finally {
      if (generation === ctx.generation.storage) resourceStorageLoading.value = false
    }
  }
  function clearResourceStorage() {
    ++ctx.generation.storage
    resourceStorage.value = null
    resourceStorageError.value = ''
    resourceStorageLoading.value = false
  }
  function retryResourceStorage() {
    const row = focusedRow.value
    if (row) void loadResourceStorage(row)
  }
  async function focus(row: FileRow) {
    focused.value = row.id
    const generation = ++ctx.generation.focus
    if (inspector.value) void loadResourceStorage(row)
    else clearResourceStorage()
    if (row.kind === 'comic') {
      detail.value = null
      try {
        const value = await comicApi.detail(row.id)
        if (!ctx.isDisposed() && generation === ctx.generation.focus && ctx.root.value && focused.value === row.id)
          detail.value = value
      } catch (e) {
        if (generation === ctx.generation.focus) ctx.error.value = ctx.message(e)
      }
    }
  }
  let detailsTrigger = ''
  watch(inspector, (open) => {
    const row = focusedRow.value
    if (!open || !row || resourceStorage.value || resourceStorageLoading.value) return
    if (row.kind === 'comic' || row.kind === 'chapter') void loadResourceStorage(row)
  })
  function showDetails(row: FileRow) {
    if (ctx.busy.value) return
    detailsTrigger = row.id
    inspector.value = true
    void focus(row)
  }
  async function closeInspector() {
    inspector.value = false
    await nextTick()
    if (detailsTrigger)
      document
        .querySelector<HTMLButtonElement>(`[data-file-id="${CSS.escape(detailsTrigger)}"] .mw-file-details`)
        ?.focus({ preventScroll: true })
  }
  function open(row: FileRow) {
    if (ctx.busy.value) return
    if (row.kind === 'comic') deps.scope(row.id)
    else if (row.kind === 'catalog') deps.scope(ctx.comicId.value, row.id)
    else if (row.kind === 'chapter') deps.scope(ctx.comicId.value, ctx.catalogId.value, row.id)
    else {
      void focus(row)
      previewId.value = row.id
    }
  }
  function select(id: string, range = false) {
    selection.select(id, range)
    const row = rows.value.find((entry) => entry.id === id)
    if (row) void focus(row)
  }
  function selectAll() {
    selection.selectAll()
  }
  function libraryQuery(target: number) {
    return buildLibraryQuery(libraryFilters.value, target)
  }
  async function loadScopeLibrary(generation: number, keepLibraryContext: boolean, previousFocus: string) {
    if (ctx.root.value) {
      const requestedPage = page.value
      const result = await storageApi.comics(libraryQuery(requestedPage))
      if (ctx.isDisposed() || generation !== ctx.generation.scope) return
      records.value = result.items
      total.value = result.total
      libraryBasePage.value = requestedPage
      if (keepLibraryContext) {
        selection.retain(rows.value.map((row) => row.id))
      }
      const target = (keepLibraryContext && rows.value.find((row) => row.id === previousFocus)) || rows.value[0]
      if (target) {
        if (keepLibraryContext) await focus(target)
        else void focus(target)
      } else focused.value = ''
      return
    }
    const [comic, currentChapter] = await Promise.all([
      comicApi.detail(ctx.comicId.value),
      ctx.chapterId.value ? readerApi.chapter(ctx.chapterId.value) : Promise.resolve(null),
    ])
    if (ctx.isDisposed() || generation !== ctx.generation.scope) return
    if (currentChapter && currentChapter.comicId !== comic.id) throw new Error('章节不属于当前漫画')
    if (ctx.catalogId.value && !comic.catalogs.some((node) => node.id === ctx.catalogId.value))
      throw new Error('目录不存在，请返回漫画根目录')
    detail.value = comic
    chapter.value = currentChapter
    await loadNodePreviews(generation)
    if (ctx.isDisposed() || generation !== ctx.generation.scope) return
    if (keepLibraryContext) {
      selection.retain(rows.value.map((row) => row.id))
    }
    const target = (keepLibraryContext && rows.value.find((row) => row.id === previousFocus)) || rows.value[0]
    if (target) {
      if (keepLibraryContext || inspector.value) await focus(target)
      else focused.value = target.id
    } else focused.value = ''
  }
  async function loadMoreLibrary() {
    if (ctx.section.value !== 'library' || !ctx.root.value || ctx.loading.value || loadingMore.value || orderMode.value)
      return
    if (total.value === null || records.value.length >= total.value || page.value * LIBRARY_PAGE_SIZE >= total.value)
      return
    const generation = ctx.generation.scope,
      next = page.value + 1
    loadingMore.value = true
    loadMoreError.value = ''
    try {
      const result = await storageApi.comics(libraryQuery(next))
      if (ctx.isDisposed() || generation !== ctx.generation.scope) return
      records.value = [
        ...records.value,
        ...result.items.filter((item) => !records.value.some((row) => row.id === item.id)),
      ]
      total.value = result.total
      page.value = next
    } catch (e) {
      if (!ctx.isDisposed() && generation === ctx.generation.scope) loadMoreError.value = ctx.message(e)
    } finally {
      if (!ctx.isDisposed() && generation === ctx.generation.scope) loadingMore.value = false
    }
  }
  async function loadNodePreviews(generation: number) {
    if (ctx.root.value || ctx.chapterId.value || !ctx.comicId.value) return
    const nodes = rows.value
      .filter((row) => row.kind === 'catalog' || row.kind === 'chapter')
      .map((row) => ({ type: row.kind as 'catalog' | 'chapter', id: row.id }))
    if (!nodes.length) return
    const result = await comicApi.previews(ctx.comicId.value, nodes)
    if (!ctx.isDisposed() && generation === ctx.generation.scope)
      nodePreviews.value = new Map(result.items.map((item) => [item.type + ':' + item.id, item]))
  }
  async function changeNodePage(next: number) {
    if (orderMode.value || ctx.busy.value) return
    nodePage.value = next
    nodeLoadedPage.value = next
    selection.clear()
    focused.value = ''
    nodePreviews.value = new Map()
    const generation = ++ctx.generation.scope
    try {
      await loadNodePreviews(generation)
    } catch (e) {
      if (generation === ctx.generation.scope) ctx.error.value = ctx.message(e)
    }
  }
  async function loadMoreNode() {
    if (ctx.root.value || orderMode.value || ctx.busy.value || nodeLoadedPage.value >= nodePageCount.value) return
    nodeLoadedPage.value += 1
    const generation = ctx.generation.scope
    try {
      await loadNodePreviews(generation)
    } catch (e) {
      if (generation === ctx.generation.scope) ctx.error.value = ctx.message(e)
    }
  }
  let keywordTimer: ReturnType<typeof setTimeout> | undefined
  watch(keyword, (_value, _previous, onCleanup) => {
    clearTimeout(keywordTimer)
    if (!ctx.ready.value || ctx.section.value !== 'library' || !ctx.root.value) return
    keywordTimer = setTimeout(() => {
      if (ctx.section.value === 'library' && ctx.root.value && !selected.value.length && !orderMode.value) filters()
    }, 300)
    onCleanup(() => clearTimeout(keywordTimer))
  })
  function filters() {
    clearTimeout(keywordTimer)
    page.value = 1
    deps.reload()
  }
  let libraryBrowse: LibraryBrowse | null = null,
    restoreToken = 0
  const libraryRestore = ref<{ top: number; token: number } | null>(null)
  function requestRestore(top: number) {
    libraryRestore.value = { top, token: ++restoreToken }
  }
  function isLibraryRoot(fullPath: string) {
    const resolved = ctx.router.resolve(fullPath)
    return resolved.name === 'management' && !resolved.params.section && !resolved.query.comic
  }
  function captureLibraryBrowse() {
    // 路由更新后 comicId 已指向新范围，这里只按调用方确认的“离开主库”条件取当前列表。
    if (!ctx.ready.value || !records.value.length) return
    libraryBrowse = {
      records: [...records.value],
      total: total.value,
      page: page.value,
      basePage: libraryBasePage.value,
      focused: focused.value,
      scrollY: window.scrollY,
    }
  }
  async function restoreLibraryBrowse(context: LibraryBrowse) {
    libraryBrowse = null
    const generation = ++ctx.generation.scope
    ++ctx.generation.focus
    previewId.value = ''
    nodePreviews.value = new Map()
    ctx.loading.value = false
    loadingMore.value = false
    loadMoreError.value = ''
    ctx.scopeFailed.value = false
    ctx.error.value = ''
    selection.clear()
    focused.value = ''
    chapter.value = null
    detail.value = null
    clearResourceStorage()
    let nextRecords = context.records,
      nextTotal = context.total
    const focusedIndex = context.records.findIndex((row) => row.id === context.focused)
    const focusedPage = focusedIndex < 0 ? 0 : context.basePage + Math.floor(focusedIndex / LIBRARY_PAGE_SIZE)
    // 只重读焦点行所在页，并且先取回再渲染，避免定位完成后换数据把页面撑动。
    if (focusedPage >= context.basePage && focusedPage <= context.page) {
      try {
        const result = await storageApi.comics(libraryQuery(focusedPage))
        if (ctx.isDisposed() || generation !== ctx.generation.scope) return
        nextRecords = [...context.records]
        nextRecords.splice((focusedPage - context.basePage) * LIBRARY_PAGE_SIZE, LIBRARY_PAGE_SIZE, ...result.items)
        nextTotal = result.total
      } catch {
        // 重新读取失败时保留快照，刷新入口仍可用。
      }
    }
    records.value = nextRecords
    total.value = nextTotal
    page.value = context.page
    libraryBasePage.value = context.basePage
    await nextTick()
    if (ctx.isDisposed() || generation !== ctx.generation.scope) return
    const target = rows.value.find((row) => row.id === context.focused) ?? rows.value[0]
    if (target) {
      if (inspector.value) void focus(target)
      else focused.value = target.id
    } else focused.value = ''
    libraryRestore.value = { top: context.scrollY, token: ++restoreToken }
  }
  /** 路由进入主库时恢复上次浏览位置；没有快照返回 false，由调用方走常规加载。 */
  function restorePendingBrowse() {
    const browse = libraryBrowse
    if (!browse) return false
    void restoreLibraryBrowse(browse)
    return true
  }
  function libraryRestored(token: number) {
    if (libraryRestore.value?.token === token) libraryRestore.value = null
  }
  onBeforeUnmount(() => clearTimeout(keywordTimer))

  return {
    records,
    total,
    page,
    libraryBasePage,
    keyword,
    category,
    uncategorized,
    tagIds,
    tagMode,
    untagged,
    hq,
    lq,
    attention,
    sort,
    sortOrder,
    libraryFilters,
    categories,
    tags,
    detail,
    chapter,
    resourceStorage,
    resourceStorageLoading,
    resourceStorageError,
    nodePreviews,
    focused,
    focusedRow,
    selectedMedia,
    selection,
    selected,
    selectionMode,
    mode,
    tileSize,
    inspector,
    previewId,
    rows,
    sourceRows,
    scopeTotal,
    nodePage,
    nodeLoadedPage,
    nodePageCount,
    canOrder,
    canBatchTrash,
    canBatchDeleteCatalogs,
    loadingMore,
    loadMoreError,
    orderDraft,
    orderVersion,
    orderMode,
    libraryRestore,
    breadcrumbs,
    tree,
    loadCategoriesAndTags,
    loadScopeLibrary,
    loadMoreLibrary,
    loadMoreNode,
    changeNodePage,
    focus,
    showDetails,
    closeInspector,
    open,
    select,
    selectAll,
    filters,
    clearResourceStorage,
    retryResourceStorage,
    captureLibraryBrowse,
    restorePendingBrowse,
    isLibraryRoot,
    requestRestore,
    libraryRestored,
  }
}
