import { computed, nextTick, onBeforeUnmount, onMounted, ref, watch } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import {
  filterBySourceGroup,
  readWorkSummary,
  rememberWork,
  sourceGroupName,
  sourceGroupOptions,
  useOnlineSources,
  useSourceIdentities,
  type OnlineMangaSummary,
  type OnlineSource,
  type SourceIdentity,
} from '@/entities/online-source'
import { useOnlineFavorites, type OnlineFavorite } from '@/entities/online-favorite'
import { useScopedBack } from '@/shared/lib/history-back'
import { forgetScrollPosition, readScrollPosition, scrollToOffset } from '@/shared/lib/scroll-restore'
import { onlineSurfaceConfig, type OnlineSurface } from './surface'
import { buildOnlineQuery, readOnlineQuery, type OnlineQueryState } from './query'
import { useMultiSourceSearch } from './use-multi-source-search'

export function useOnlineWorkspace(surface: OnlineSurface, options: { active?: () => boolean } = {}) {
  const route = useRoute()
  const router = useRouter()
  const config = onlineSurfaceConfig(surface)
  /** 在线页切到动漫时漫画工作区只隐藏不卸载；隐藏期间不得改写路由或发起后台搜索。 */
  const isActive = options.active ?? (() => true)
  // 来源身份来自扩展管理接口，只有管理入口有权访问；阅读面回退到字母图标，不发管理请求。
  const canLoadIdentities = surface === 'management'
  const backToWorkspace = useScopedBack(config.backPrefix)
  const state = computed(() => readOnlineQuery(route.query))
  /**
   * 源页 URL 是否显式带了搜索/筛选参数：没有时才恢复本地按来源记住的状态。
   * q 同时用于全源搜索，从全源结果进入来源时 q 存在，仍以 URL 为准。
   */
  const stageExplicit = computed(() =>
    ['section', 'category', 'q', 'filters'].some((key) => route.query[key] !== undefined),
  )

  const {
    sources,
    loading: sourcesLoading,
    error: sourcesError,
    lastSource,
    load: loadSources,
    remember,
  } = useOnlineSources()
  const { identities, load: loadIdentities } = useSourceIdentities()
  const favorites = useOnlineFavorites()
  const { groups, searching, searchAll, reload, retry, reset } = useMultiSourceSearch()

  const sourceGroups = computed(() => sourceGroupOptions(sources.value))
  const activeGroup = computed(() =>
    state.value.group && sourceGroups.value.some((group) => group.name === state.value.group) ? state.value.group : '',
  )
  const scopedSources = computed(() => filterBySourceGroup(sources.value, activeGroup.value))
  /**
   * 列表仍然使用进入作品前的来源；作品的 source 只属于作品页。
   * 否则从全源结果打开作品时，隐藏的列表会被切换成该来源的 SourceStage 并重新求源。
   */
  const listSourceId = ref('')
  watch(
    () => [state.value.work, state.value.source] as const,
    ([work, source]) => {
      if (work) return
      listSourceId.value = source
    },
    { immediate: true },
  )
  const activeSource = computed(() => sources.value.find((source) => source.id === listSourceId.value) ?? null)
  const activeIdentity = computed<SourceIdentity | undefined>(() =>
    activeSource.value ? identities.value[activeSource.value.id] : undefined,
  )
  const workSource = computed(() => sources.value.find((source) => source.id === state.value.source) ?? null)
  const workIdentity = computed<SourceIdentity | undefined>(() =>
    workSource.value ? identities.value[workSource.value.id] : undefined,
  )
  const sourceMissing = computed(
    () => Boolean(listSourceId.value) && !sourcesLoading.value && !activeSource.value && !sourcesError.value,
  )
  const workSourceMissing = computed(
    () =>
      Boolean(state.value.work && state.value.source) &&
      !sourcesLoading.value &&
      !workSource.value &&
      !sourcesError.value,
  )

  const inspectedFavorite = computed<OnlineFavorite | undefined>(() =>
    favorites.items.find((item) => item.sourceId === state.value.source && item.workKey === state.value.work),
  )
  const inspectedWork = computed<OnlineMangaSummary | null>(() => {
    if (!state.value.work) return null
    const cached = readWorkSummary(state.value.source, state.value.work)
    if (cached) return cached
    const favorite = inspectedFavorite.value
    if (favorite)
      return {
        workKey: favorite.workKey,
        title: favorite.title,
        author: favorite.author,
        cover: favorite.cover,
      }
    return { workKey: state.value.work, title: '', author: '', cover: '' }
  })
  const inspectedSourceName = computed(
    () => workSource.value?.name ?? inspectedFavorite.value?.sourceName ?? state.value.source,
  )

  // 深链只有收藏快照可当作品摘要；先落缓存，取消收藏后封面与标题不会跟着消失。
  watch(
    () => inspectedFavorite.value,
    (favorite) => {
      if (!favorite) return
      rememberWork(favorite.sourceId, {
        workKey: favorite.workKey,
        title: favorite.title,
        author: favorite.author,
        cover: favorite.cover,
      })
    },
    { immediate: true },
  )

  const favoriteNotice = computed(() => favorites.message)
  const refreshing = sourcesLoading
  const refreshable = computed(() => !state.value.source && !state.value.work)
  let noticeTimer: ReturnType<typeof setTimeout> | undefined
  let refreshingList = false

  /**
   * 打开作品时列表只隐藏；进过阅读器再回来时列表会重新挂载，路由的一次性恢复可能落在尚未展开的布局上。
   * 关闭作品后按离开时的记录重新落点，直到虚拟网格实测高度足够且位置稳定。
   */
  watch(
    () => state.value.work,
    async (work, previous) => {
      // 只有回到在线列表本身才恢复；进阅读器或切到其它页面由各自的路由定位。
      if (surface !== 'reader' || work || !previous || route.name !== config.routeName) return
      const top = readScrollPosition(route.fullPath)
      await nextTick()
      void scrollToOffset(top)
    },
  )

  /** 打开来源、作品或切换筛选后从顶部开始；先清掉目标地址的旧位置，避免路由恢复过期位置。 */
  function navigate(query: OnlineQueryState, mode: 'push' | 'replace' = 'push') {
    const target = { name: config.routeName, query: buildOnlineQuery(query) }
    if (surface === 'reader') forgetScrollPosition(router.resolve(target).fullPath)
    void (mode === 'replace' ? router.replace(target) : router.push(target))
  }

  watch(
    () => favorites.message,
    () => {
      clearTimeout(noticeTimer)
      if (!favorites.message) return
      noticeTimer = setTimeout(() => favorites.clearMessage(), 4000)
    },
  )

  function updateGroup(group: string) {
    if (group === state.value.group) return
    navigate({ ...state.value, group, source: '', work: '', chapter: '', filters: '' }, 'replace')
  }

  function openSource(source: OnlineSource) {
    remember(source.id)
    navigate({ ...state.value, source: source.id, section: '', category: '', work: '', chapter: '', filters: '' })
  }

  function openSourceById(sourceId: string) {
    const source = sources.value.find((item) => item.id === sourceId)
    if (source) openSource(source)
  }

  function updateFilters(filters: { section: string; category: string; keyword: string; filters: string }) {
    if (!state.value.source) return
    navigate(
      {
        source: state.value.source,
        section: filters.section,
        category: filters.category,
        group: state.value.group,
        q: filters.keyword,
        filters: filters.filters,
        work: '',
        chapter: '',
      },
      'replace',
    )
  }

  function returnToOnline(fallback: OnlineQueryState) {
    backToWorkspace(() => {
      void router.replace({ name: config.routeName, query: buildOnlineQuery(fallback) })
    })
  }

  function backToSources() {
    returnToOnline({ ...state.value, source: '', section: '', category: '', work: '', chapter: '', filters: '' })
  }

  function submitGlobalSearch(keyword: string) {
    navigate({ ...state.value, q: keyword, work: '', chapter: '', filters: '' })
  }

  function clearGlobalSearch() {
    navigate({ ...state.value, q: '', work: '', chapter: '' }, 'replace')
  }

  function retryGlobalSource(sourceId: string) {
    void retry(sourceId, state.value.q)
  }

  function openWork(sourceId: string, item: OnlineMangaSummary) {
    favorites.clearMessage()
    rememberWork(sourceId, item)
    navigate({ ...state.value, source: sourceId, work: item.workKey, chapter: '' })
  }

  function openFavorite(favorite: OnlineFavorite) {
    openWork(favorite.sourceId, {
      workKey: favorite.workKey,
      title: favorite.title,
      author: favorite.author,
      cover: favorite.cover,
    })
  }

  function closeWork() {
    returnToOnline({ ...state.value, work: '', chapter: '' })
  }

  /** 章节是作品页内的下一级范围；保留作品参数，只把当前章节写入 URL。 */
  function openChapterScope(chapterKey: string) {
    if (!state.value.work || !chapterKey) return
    navigate({ ...state.value, chapter: chapterKey })
  }

  function closeChapterScope() {
    if (!state.value.chapter) return
    navigate({ ...state.value, chapter: '' })
  }

  async function refresh() {
    refreshingList = true
    void favorites.load()
    if (canLoadIdentities) void loadIdentities()
    try {
      await loadSources()
      if (!state.value.source && state.value.q) {
        await reload(scopedSources.value, state.value.q)
      }
    } finally {
      refreshingList = false
    }
  }

  onMounted(async () => {
    void favorites.load()
    if (canLoadIdentities) void loadIdentities()
    await loadSources()
    if (state.value.source) remember(state.value.source)
  })

  watch([sources, sourcesLoading, sourcesError, () => isActive()], ([list, loading, error, active]) => {
    if (!active || loading || error || !state.value.group || !list.length) return
    if (!list.some((source) => sourceGroupName(source) === state.value.group)) {
      void router.replace({ name: config.routeName, query: buildOnlineQuery({ ...state.value, group: '' }) })
    }
  })

  watch(
    [() => state.value.work, () => state.value.source, () => isActive()] as const,
    ([work, source, active]) => {
      if (!active) return
      if (work && !source) {
        void router.replace({ name: config.routeName, query: buildOnlineQuery({ ...state.value, work: '' }) })
      }
    },
    { immediate: true },
  )

  watch(
    [() => state.value.source, () => state.value.q, scopedSources, sourcesLoading, () => isActive()],
    ([sourceId, keyword, list, loading, active]) => {
      if (refreshingList || loading || !active) return
      if (sourceId || !keyword) return
      void searchAll(list, keyword)
    },
    { immediate: true },
  )

  onBeforeUnmount(() => {
    clearTimeout(noticeTimer)
    reset()
  })

  return {
    config,
    state,
    stageExplicit,
    sources,
    sourcesLoading,
    sourcesError,
    lastSource,
    identities,
    favorites,
    groups,
    searching,
    sourceGroups,
    activeGroup,
    scopedSources,
    activeSource,
    activeIdentity,
    workSource,
    workIdentity,
    sourceMissing,
    workSourceMissing,
    inspectedWork,
    inspectedFavorite,
    inspectedSourceName,
    favoriteNotice,
    refreshing,
    refreshable,
    refresh,
    updateGroup,
    openSource,
    openSourceById,
    updateFilters,
    backToSources,
    submitGlobalSearch,
    clearGlobalSearch,
    retryGlobalSource,
    openWork,
    openFavorite,
    closeWork,
    openChapterScope,
    closeChapterScope,
  }
}
