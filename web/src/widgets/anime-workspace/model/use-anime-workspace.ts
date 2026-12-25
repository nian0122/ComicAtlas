import { computed, nextTick, onBeforeUnmount, onMounted, reactive, ref, watch } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import {
  animeApi,
  candidateLabel,
  chooseResumeEpisode,
  mergeAnimeHomeItems,
  mergeAnimeSearchItems,
  resumePositionForEpisode,
  startPlaybackFallback,
  type AnimeEpisode,
  type AnimeHomeTab,
  type AnimeMediaDetail,
  type AnimeMediaSummary,
  type AnimePlaybackSession,
  type AnimeProgressItem,
  type AnimeSource,
  type AnimeStreamCandidate,
  type PlaybackFailure,
} from '@/entities/anime'
import {
  clearAnimeSearch,
  closeAnimeWork,
  leaveAnimeSource,
  readAnimeQuery,
  withAnimeEpisode,
  withAnimeSearch,
  withAnimeSource,
  withAnimeWork,
} from '@/features/online-medium'
import { getApiErrorMessage } from '@/shared/api/http'
import { readScrollPosition, scrollToOffset } from '@/shared/lib/scroll-restore'
import {
  beginHomeTabLoad,
  beginHomeTabMore,
  cancelHomeTabMore,
  cancelHomeTabRequests,
  createHomeTabChannel,
  isCurrentHomeTabRequest,
  resetHomeTabChannel,
  type AnimeHomeTabChannel,
  type HomeTabRequest,
} from './home-tabs'
import { animeSourceMeta } from './source-display'
import { readLastAnimeSource, rememberLastAnimeSource } from './source-memory'

const EXHAUSTED_MESSAGE = '线路均不可用，请稍后重试'
/** 后端分页契约为 page 1..1000；到达边界后不再展示加载更多或请求 1001。 */
export const ANIME_MAX_PAGE = 1000

function canLoadNextPage(page: number, hasNext: boolean, added: number): boolean {
  return Boolean(hasNext) && added > 0 && page < ANIME_MAX_PAGE
}

/**
 * 动漫在线工作区状态：URL query（medium/animeSource/animeWork/animeEpisode/animeKeyword）是当前范围的唯一来源，
 * 刷新、深链与浏览器前进后退都走同一组加载逻辑；不写入收藏或历史。
 */
export function useAnimeWorkspace() {
  const route = useRoute()
  const router = useRouter()
  const queryState = computed(() => readAnimeQuery(route.query))

  const sources = ref<AnimeSource[]>([])
  const sourcesLoading = ref(false)
  const sourcesError = ref('')
  const lastSourceId = ref(readLastAnimeSource())

  /** 插件声明的首页页签元数据；每个页签的内容、分页、加载与错误状态按 section 独立保存。 */
  const tabs = ref<AnimeHomeTab[]>([])
  const activeSection = ref(0)
  const homeChannels = reactive<Record<number, AnimeHomeTabChannel>>({})

  const keyword = ref('')
  const searchItems = ref<AnimeMediaSummary[]>([])
  const searchPageStarts = ref<number[]>([])
  const searching = ref(false)
  const searchError = ref('')
  const searchPage = ref(1)
  const searchHasNext = ref(false)
  const searchLoadingMore = ref(false)
  const searchMoreError = ref('')

  const summaryCache = ref<Record<string, AnimeMediaSummary>>({})
  const detail = ref<AnimeMediaDetail | null>(null)
  const detailLoading = ref(false)
  const detailError = ref('')

  const episode = ref<AnimeEpisode | null>(null)
  /** 当前作品的全部已保存进度，详情返回后同时读取；自动续播与显式集键定位共用。 */
  const progressItems = ref<AnimeProgressItem[]>([])
  /** 当前剧集准备位置（毫秒）；仅由工作区选择剧集时更新，不随播放器进度回写。 */
  const resumePositionMs = ref(0)
  const streamsLoading = ref(false)
  const streamsError = ref('')
  const candidates = ref<AnimeStreamCandidate[]>([])
  const activeCandidateId = ref('')
  const session = ref<AnimePlaybackSession | null>(null)
  const playbackVersion = ref(0)
  const playbackLoading = ref(false)
  const playbackNotice = ref('')
  const playbackError = ref('')
  const failedIds = ref<string[]>([])
  const failureMessages = ref<PlaybackFailure[]>([])

  const availableSources = computed(() => sources.value.filter((source) => !source.error))
  const sourceId = computed(() => queryState.value.source)
  const workUrl = computed(() => queryState.value.work)
  const episodeData = computed(() => queryState.value.episode)
  const activeKeyword = computed(() => queryState.value.keyword)
  const selectedSource = computed(() => availableSources.value.find((source) => source.id === sourceId.value) ?? null)
  const lastSource = computed(
    () => availableSources.value.find((source) => source.id === lastSourceId.value && !source.hidden) ?? null,
  )
  const activeHomeChannel = computed(() => homeChannels[activeSection.value])
  const homeItems = computed(() => activeHomeChannel.value?.state.items ?? [])
  const homePageStarts = computed(() => activeHomeChannel.value?.state.pageStarts ?? [])
  const homeLoading = computed(() => activeHomeChannel.value?.state.loading ?? false)
  const homeError = computed(() => activeHomeChannel.value?.state.error ?? '')
  const homeHasNext = computed(() => activeHomeChannel.value?.state.hasNext ?? false)
  const homeLoadingMore = computed(() => activeHomeChannel.value?.state.loadingMore ?? false)
  const homeMoreError = computed(() => activeHomeChannel.value?.state.moreError ?? '')
  const sourceMissing = computed(
    () => Boolean(sourceId.value) && !sourcesLoading.value && !sourcesError.value && !selectedSource.value,
  )
  const sourceMissingMessage = computed(() => {
    const source = sources.value.find((item) => item.id === sourceId.value)
    return source?.error ? `${source.name} 暂不可用：${source.error}` : '来源可能已停用，或所属动漫插件已被卸载。'
  })
  const selectedSummary = computed(() => (workUrl.value ? (summaryCache.value[workUrl.value] ?? null) : null))
  const detailOpen = computed(() => Boolean(workUrl.value))
  const activeCandidate = computed(
    () => candidates.value.find((candidate) => candidate.id === activeCandidateId.value) ?? null,
  )
  const refreshing = computed(
    () =>
      sourcesLoading.value ||
      homeLoading.value ||
      detailLoading.value ||
      searching.value ||
      streamsLoading.value ||
      playbackLoading.value,
  )
  const sourceMeta = computed(() => (selectedSource.value ? animeSourceMeta(selectedSource.value) : ''))
  const workTitle = computed(() => detail.value?.name || selectedSummary.value?.name || '动漫作品')
  const workCover = computed(() => detail.value?.posterUrl || selectedSummary.value?.posterUrl || '')
  const workMeta = computed(() => {
    const parts: string[] = []
    if (detail.value?.year) parts.push(`${detail.value.year} 年`)
    if (detail.value?.type?.trim()) parts.push(detail.value.type.trim())
    if (detail.value?.episodes.length) parts.push(`${detail.value.episodes.length} 集`)
    if (selectedSource.value) parts.push(selectedSource.value.name)
    if (parts.length) return parts.join(' · ')
    return detailLoading.value ? '正在读取作品与剧集…' : ''
  })
  const homeItemCount = computed(() => homeItems.value.length)
  const stageCountLabel = computed(() => {
    if (activeKeyword.value) {
      if (searching.value) return '搜索中…'
      if (searchError.value) return '搜索失败'
      return `搜索「${activeKeyword.value}」· ${searchItems.value.length} 个结果`
    }
    if (homeLoading.value) return '读取中…'
    if (homeError.value) return '读取失败'
    return `已加载 ${homeItemCount.value} 部`
  })

  let alive = true
  let sourcesController: AbortController | undefined
  let searchController: AbortController | undefined
  let searchMoreController: AbortController | undefined
  let searchGen = 0
  let detailGen = 0
  let streamGen = 0
  let playGen = 0
  /** 当前舞台数据所属来源；返回目录后保留，重新进入同一来源可直接复用已加载首页/搜索结果。 */
  let dataSourceId = ''
  let searchLoadedKey = ''
  let detailKey = ''
  let streamKey = ''
  /** URL 无集键时由智能续播选出的剧集：写回 URL 后沿用同一次选择的位置，避免被旧进度覆盖。 */
  let pendingSelection: { sourceId: string; workUrl: string; episodeKey: string; positionMs: number } | null = null

  function ensureHomeChannel(section: number): AnimeHomeTabChannel {
    let channel = homeChannels[section]
    if (!channel) {
      homeChannels[section] = createHomeTabChannel()
      channel = homeChannels[section]!
    }
    return channel
  }

  /** 成功或失败回写前校验存活、来源、页签代次与控制器，避免过期响应污染当前状态。 */
  function isCurrentHomeRequest(
    source: string,
    section: number,
    channel: AnimeHomeTabChannel,
    request: HomeTabRequest,
    kind: 'load' | 'more',
  ): boolean {
    return (
      alive &&
      dataSourceId === source &&
      sourceId.value === source &&
      homeChannels[section] === channel &&
      isCurrentHomeTabRequest(channel, request, kind)
    )
  }

  function cancelAllHomeRequests() {
    for (const channel of Object.values(homeChannels)) cancelHomeTabRequests(channel)
  }

  /** 清空该来源全部页签缓存与在途请求，不修改活动页签下标，由调用方决定是否归零。 */
  function clearHomeCache() {
    for (const [key, channel] of Object.entries(homeChannels)) {
      resetHomeTabChannel(channel)
      delete homeChannels[Number(key)]
    }
    tabs.value = []
  }

  function resetPlaybackState() {
    streamGen += 1
    playGen += 1
    streamsLoading.value = false
    streamsError.value = ''
    episode.value = null
    candidates.value = []
    activeCandidateId.value = ''
    session.value = null
    playbackLoading.value = false
    playbackNotice.value = ''
    playbackError.value = ''
    failedIds.value = []
    failureMessages.value = []
    resumePositionMs.value = 0
    streamKey = ''
  }

  function cancelHomeMore() {
    const channel = homeChannels[activeSection.value]
    if (channel) cancelHomeTabMore(channel)
  }

  function cancelSearchMore() {
    searchMoreController?.abort()
    searchMoreController = undefined
    searchLoadingMore.value = false
  }

  function resetStageData(source: string) {
    clearHomeCache()
    activeSection.value = 0
    cancelSearchMore()
    searchController?.abort()
    searchController = undefined
    searchGen += 1
    dataSourceId = source
    searchLoadedKey = ''
    searchItems.value = []
    searchPageStarts.value = []
    searching.value = false
    searchError.value = ''
    searchPage.value = 1
    searchHasNext.value = false
    searchMoreError.value = ''
  }

  function resetDetailState() {
    detailGen += 1
    detail.value = null
    detailLoading.value = false
    detailError.value = ''
    detailKey = ''
    progressItems.value = []
    pendingSelection = null
    resetPlaybackState()
  }

  function navigate(nextQuery: ReturnType<typeof withAnimeSource>) {
    const target = router.resolve({ path: route.path, query: nextQuery, hash: route.hash })
    if (target.fullPath === route.fullPath) return false
    void router.push(target)
    return true
  }

  async function loadSources() {
    sourcesController?.abort()
    const controller = new AbortController()
    sourcesController = controller
    sourcesLoading.value = true
    sourcesError.value = ''
    try {
      const result = await animeApi.sources(controller.signal)
      if (!alive || controller.signal.aborted) return
      sources.value = result.items
    } catch (error) {
      if (!alive || controller.signal.aborted) return
      sourcesError.value = getApiErrorMessage(error, '动漫来源加载失败，请稍后重试')
    } finally {
      if (alive && sourcesController === controller) sourcesLoading.value = false
    }
  }

  function openSource(source: AnimeSource) {
    if (!source || source.error) return
    lastSourceId.value = source.id
    rememberLastAnimeSource(source.id)
    navigate(withAnimeSource(route.query, source.id))
  }

  function selectSource(id: string) {
    const source = availableSources.value.find((item) => item.id === id)
    if (source) openSource(source)
  }

  function backToSources() {
    navigate(leaveAnimeSource(route.query))
  }

  function openWork(summary: AnimeMediaSummary) {
    const source = sourceId.value
    if (!source || !summary.url) return
    summaryCache.value = { ...summaryCache.value, [summary.url]: summary }
    navigate(withAnimeWork(route.query, summary.url))
  }

  function backToList() {
    if (!workUrl.value) return
    navigate(closeAnimeWork(route.query))
  }

  function selectEpisode(nextEpisode: AnimeEpisode) {
    if (!sourceId.value || !detailOpen.value) return
    if (nextEpisode.episodeKey === episodeData.value) return
    pendingSelection = null
    navigate(withAnimeEpisode(route.query, nextEpisode.episodeKey))
  }

  /**
   * 入场即放映：作品没有指定剧集时，用智能续播选中的剧集替换当前作品记录，而不是新增一条历史；
   * 这样返回作品列表仍是一步，续播剧集与首条可播线路则自动进入准备状态。
   */
  function enterResumeEpisode(episodeKey: string) {
    if (!sourceId.value || !detailOpen.value || episodeData.value) return
    const target = router.resolve({
      path: route.path,
      query: withAnimeEpisode(route.query, episodeKey),
      hash: route.hash,
    })
    if (target.fullPath === route.fullPath) return
    void router.replace(target)
  }

  /** 加载指定页签第一页；只有通过来源、页签、代次与控制器校验的响应才能回写。 */
  async function loadHome(source: string, section = activeSection.value) {
    if (!alive || !source) return
    const channel = ensureHomeChannel(section)
    const request = beginHomeTabLoad(channel)
    try {
      const result = await animeApi.home(source, section, 1, request.controller.signal)
      if (!isCurrentHomeRequest(source, section, channel, request, 'load')) return
      tabs.value = result.tabs
      const state = channel.state
      const merged = mergeAnimeHomeItems([], result.items)
      state.items = merged.items
      state.pageStarts = merged.items.length ? [0] : []
      state.page = result.page
      state.loaded = true
      state.error = ''
      // 空页签视为已加载：后端即使仍报 hasNext，也因无新增条目或到达第 1000 页而停止。
      state.hasNext = canLoadNextPage(result.page, result.hasNext, merged.added)
    } catch (error) {
      if (!isCurrentHomeRequest(source, section, channel, request, 'load')) return
      const state = channel.state
      state.items = []
      state.pageStarts = []
      state.page = 1
      state.hasNext = false
      state.loaded = false
      state.moreError = ''
      state.error = getApiErrorMessage(error, '动漫首页加载失败，请稍后重试')
    } finally {
      if (isCurrentHomeRequest(source, section, channel, request, 'load')) {
        channel.loadController = undefined
        channel.state.loading = false
      }
    }
  }

  /** 切换页签：离开页签中止在途请求并保留其缓存/失败状态，未成功加载的页签进入时请求第一页。 */
  function selectSection(section: number) {
    if (section === activeSection.value) return
    if (!tabs.value.some((tab) => tab.index === section)) return
    const current = homeChannels[activeSection.value]
    if (current) cancelHomeTabRequests(current)
    activeSection.value = section
    const source = sourceId.value
    if (!source || activeKeyword.value || dataSourceId !== source) return
    const existing = homeChannels[section]
    if (existing?.state.loaded || existing?.state.loading) return
    void loadHome(source, section)
  }

  /** 追加当前页签的下一页；失败保留已加载条目与页码，可再次调用重试同一页。 */
  async function loadMoreHome() {
    const source = sourceId.value
    if (!alive || !source || activeKeyword.value || dataSourceId !== source) return
    const section = activeSection.value
    const channel = homeChannels[section]
    if (!channel || !channel.state.loaded) return
    const page = channel.state.page + 1
    if (page > ANIME_MAX_PAGE) {
      channel.state.hasNext = false
      return
    }
    const request = beginHomeTabMore(channel)
    if (!request) return
    try {
      const result = await animeApi.home(source, section, page, request.controller.signal)
      if (!isCurrentHomeRequest(source, section, channel, request, 'more') || activeKeyword.value) return
      const state = channel.state
      const merged = mergeAnimeHomeItems(state.items, result.items)
      if (merged.added > 0) {
        if (state.items.length === 0) state.pageStarts = [0]
        else state.pageStarts = [...state.pageStarts, state.items.length]
      }
      state.items = merged.items
      state.page = result.page
      state.hasNext = canLoadNextPage(result.page, result.hasNext, merged.added)
      state.moreError = ''
    } catch (error) {
      if (!isCurrentHomeRequest(source, section, channel, request, 'more') || activeKeyword.value) return
      channel.state.moreError = getApiErrorMessage(error, '加载更多动漫失败，请稍后重试')
    } finally {
      if (isCurrentHomeRequest(source, section, channel, request, 'more')) {
        channel.moreController = undefined
        channel.state.loadingMore = false
      }
    }
  }

  function retryHome() {
    const source = sourceId.value
    if (!source) return
    void loadHome(source, activeSection.value)
  }

  async function runSearch(source: string, text: string, force = false) {
    const key = `${source}\u0000${text}`
    if (!force && searchLoadedKey === key) return
    cancelSearchMore()
    searchController?.abort()
    const controller = new AbortController()
    searchController = controller
    const gen = ++searchGen
    // 只有通过代次与取消校验的成功响应才能标记为已加载，避免在途离开后历史返回误跳过请求。
    searchLoadedKey = ''
    searching.value = true
    searchError.value = ''
    searchItems.value = []
    searchPageStarts.value = []
    searchPage.value = 1
    searchHasNext.value = false
    searchMoreError.value = ''
    try {
      const result = await animeApi.search(source, text, 1, controller.signal)
      if (!alive || gen !== searchGen || controller.signal.aborted) return
      searchLoadedKey = key
      const merged = mergeAnimeSearchItems([], result.items)
      searchItems.value = merged.items
      searchPageStarts.value = merged.items.length ? [0] : []
      searchPage.value = result.page
      searchHasNext.value = canLoadNextPage(result.page, result.hasNext, merged.added)
    } catch (error) {
      if (!alive || gen !== searchGen || controller.signal.aborted) return
      searchHasNext.value = false
      searchPageStarts.value = []
      searchError.value = getApiErrorMessage(error, '动漫搜索失败，请稍后重试')
    } finally {
      if (alive && gen === searchGen) searching.value = false
    }
  }

  /** 加载当前搜索词的下一页；失败保留已加载结果与页码，可重试同一页。 */
  async function loadMoreSearch() {
    const source = sourceId.value
    const text = activeKeyword.value
    if (
      !alive ||
      !source ||
      !text ||
      searching.value ||
      searchLoadingMore.value ||
      !searchHasNext.value ||
      searchLoadedKey !== `${source}\u0000${text}`
    )
      return
    const page = searchPage.value + 1
    if (page > ANIME_MAX_PAGE) {
      searchHasNext.value = false
      return
    }
    const gen = searchGen
    searchMoreController?.abort()
    const controller = new AbortController()
    searchMoreController = controller
    searchLoadingMore.value = true
    searchMoreError.value = ''
    try {
      const result = await animeApi.search(source, text, page, controller.signal)
      if (
        !alive ||
        gen !== searchGen ||
        controller.signal.aborted ||
        sourceId.value !== source ||
        activeKeyword.value !== text
      )
        return
      const merged = mergeAnimeSearchItems(searchItems.value, result.items)
      if (merged.added > 0) {
        if (searchItems.value.length === 0) searchPageStarts.value = [0]
        else searchPageStarts.value = [...searchPageStarts.value, searchItems.value.length]
      }
      searchItems.value = merged.items
      searchPage.value = result.page
      searchHasNext.value = canLoadNextPage(result.page, result.hasNext, merged.added)
    } catch (error) {
      if (
        !alive ||
        gen !== searchGen ||
        controller.signal.aborted ||
        sourceId.value !== source ||
        activeKeyword.value !== text
      )
        return
      searchMoreError.value = getApiErrorMessage(error, '加载更多搜索结果失败，请稍后重试')
    } finally {
      if (searchMoreController === controller) {
        searchMoreController = undefined
        if (alive) searchLoadingMore.value = false
      }
    }
  }

  function submitSearch() {
    const source = sourceId.value
    if (!source) return
    const text = keyword.value.trim()
    if (!text) {
      clearSearch()
      return
    }
    if (!workUrl.value && text === activeKeyword.value) {
      retrySearch()
      return
    }
    navigate(withAnimeSearch(route.query, text))
  }

  function retrySearch() {
    const source = sourceId.value
    const text = activeKeyword.value
    if (!source || !text) return
    void runSearch(source, text, true)
  }

  /** 输入防抖事件只在关键词被清空时退出搜索，搜索仍由显式提交/回车触发。 */
  function onSearchSettled() {
    if (!keyword.value.trim() && activeKeyword.value) clearSearch()
  }

  function clearSearch() {
    keyword.value = ''
    if (!activeKeyword.value && !workUrl.value) return
    navigate(clearAnimeSearch(route.query))
  }

  async function fetchDetail(source: string, work: string, key: string) {
    const gen = ++detailGen
    detailLoading.value = true
    detailError.value = ''
    try {
      const result = await animeApi.detail(source, work)
      if (!alive || gen !== detailGen || detailKey !== key) return
      let items: AnimeProgressItem[] = []
      try {
        const progress = await animeApi.queryProgress(source, work)
        if (!alive || gen !== detailGen || detailKey !== key) return
        items = progress.items
      } catch {
        // 进度是续播增强；读取失败不阻塞详情展示，按无历史从头准备。
        items = []
      }
      progressItems.value = items
      detail.value = result
      summaryCache.value = {
        ...summaryCache.value,
        [result.url || work]: {
          name: result.name,
          url: result.url || work,
          posterUrl: result.posterUrl,
          type: result.type,
        },
      }
    } catch (error) {
      if (!alive || gen !== detailGen || detailKey !== key) return
      detailError.value = getApiErrorMessage(error, '动漫详情加载失败，请稍后重试')
    } finally {
      if (alive && gen === detailGen && detailKey === key) detailLoading.value = false
    }
  }

  function retryDetail() {
    const source = sourceId.value
    const work = workUrl.value
    if (!source || !work) return
    detail.value = null
    progressItems.value = []
    resetPlaybackState()
    detailKey = `${source}\u0000${work}`
    void fetchDetail(source, work, detailKey)
  }

  function recordFailure(failure: PlaybackFailure) {
    if (!failedIds.value.includes(failure.candidate.id)) failedIds.value = [...failedIds.value, failure.candidate.id]
    failureMessages.value = [...failureMessages.value, failure]
  }

  function failureNotice(current?: AnimeStreamCandidate) {
    const last = failureMessages.value.at(-1)
    if (!last) return ''
    const prefix = `线路「${candidateLabel(last.candidate)}」播放失败：${last.message}`
    return current ? `${prefix}，已切换至「${candidateLabel(current)}」` : prefix
  }

  async function startPlayback(startId?: string, expectedStream = streamGen) {
    if (!alive || expectedStream !== streamGen || !sourceId.value || !episode.value) return
    const gen = ++playGen
    playbackLoading.value = true
    playbackError.value = ''
    session.value = null
    const outcome = await startPlaybackFallback(candidates.value, {
      startId,
      failedIds: failedIds.value,
      requestPlayback: (candidateId) => animeApi.playback(candidateId),
      isStale: () => !alive || gen !== playGen || expectedStream !== streamGen,
    })
    if (outcome.status === 'stale') return
    playbackLoading.value = false
    for (const failure of outcome.failures) recordFailure(failure)
    if (outcome.status === 'playing') {
      activeCandidateId.value = outcome.candidate.id
      session.value = outcome.session
      playbackVersion.value += 1
      playbackError.value = ''
      playbackNotice.value = failureNotice(outcome.candidate)
      return
    }
    activeCandidateId.value = ''
    session.value = null
    playbackError.value = EXHAUSTED_MESSAGE
    playbackNotice.value = failureNotice()
  }

  async function loadEpisodeStreams(source: string, nextEpisode: AnimeEpisode, key: string) {
    streamGen += 1
    playGen += 1
    const gen = streamGen
    episode.value = nextEpisode
    candidates.value = []
    activeCandidateId.value = ''
    session.value = null
    playbackLoading.value = false
    playbackNotice.value = ''
    playbackError.value = ''
    failedIds.value = []
    failureMessages.value = []
    streamsError.value = ''
    streamsLoading.value = true
    try {
      const result = await animeApi.streams(source, nextEpisode.data)
      if (!alive || gen !== streamGen || streamKey !== key) return
      streamsLoading.value = false
      candidates.value = result.candidates
      if (!result.candidates.some((candidate) => candidate.playable)) {
        playbackError.value = EXHAUSTED_MESSAGE
        return
      }
      await startPlayback(undefined, gen)
    } catch (error) {
      if (!alive || gen !== streamGen || streamKey !== key) return
      streamsLoading.value = false
      streamsError.value = getApiErrorMessage(error, '播放线路加载失败，请稍后重试')
    }
  }

  function reloadEpisode() {
    const source = sourceId.value
    const current = episode.value
    if (!source || !current) return
    streamKey = `${source}\u0000${current.data}`
    void loadEpisodeStreams(source, current, streamKey)
  }

  function selectCandidate(candidate: AnimeStreamCandidate) {
    if (!candidate.playable || !episode.value) return
    failedIds.value = []
    failureMessages.value = []
    playbackNotice.value = ''
    playbackError.value = ''
    activeCandidateId.value = candidate.id
    void startPlayback(candidate.id)
  }

  /** 播放器媒体/HLS 挂载失败：记录失败线路并自动尝试下一条可播线路。 */
  function onPlayerError(message: string) {
    if (!alive) return
    const failed = activeCandidate.value
    if (!failed) return
    recordFailure({ candidate: failed, message: message || '视频播放失败，请重试' })
    session.value = null
    void startPlayback(failed.id)
  }

  function retryPlayback() {
    const currentEpisode = episode.value
    if (!currentEpisode) return
    if (streamsError.value || !candidates.value.some((candidate) => candidate.playable)) {
      reloadEpisode()
      return
    }
    failedIds.value = []
    failureMessages.value = []
    playbackNotice.value = ''
    playbackError.value = ''
    void startPlayback(activeCandidateId.value || undefined)
  }

  async function refresh() {
    cancelHomeMore()
    cancelSearchMore()
    await loadSources()
    if (!alive) return
    const source = sourceId.value
    if (!source || !selectedSource.value) return
    if (workUrl.value) {
      const work = workUrl.value
      detailKey = `${source}\u0000${work}`
      detail.value = null
      detailError.value = ''
      await fetchDetail(source, work, detailKey)
      if (alive && episode.value) {
        resumePositionMs.value = resumePositionForEpisode(progressItems.value, episode.value.episodeKey)
        reloadEpisode()
      }
      return
    }
    if (activeKeyword.value) {
      await runSearch(source, activeKeyword.value, true)
      return
    }
    // 手动刷新清空该来源全部页签缓存，只重载当前页签第一页。
    const section = activeSection.value
    clearHomeCache()
    activeSection.value = section
    await loadHome(source, section)
  }

  // 来源与搜索词驱动首页/搜索结果；切换来源清空缓存，离开来源时保留已加载数据供再次进入复用。
  watch(
    [sourceId, activeKeyword],
    ([source, searchKeyword]) => {
      if (!alive) return
      if (!source) {
        cancelSearchMore()
        cancelAllHomeRequests()
        searchController?.abort()
        searchController = undefined
        searchGen += 1
        // 离开来源会中止当前搜索并清空已加载标记：历史返回同 source+keyword 必须重新请求 page1。
        searchLoadedKey = ''
        searching.value = false
        searchError.value = ''
        searchItems.value = []
        searchPageStarts.value = []
        searchPage.value = 1
        searchHasNext.value = false
        searchMoreError.value = ''
        return
      }
      if (source !== dataSourceId) {
        resetStageData(source)
        resetDetailState()
      }
      if (searchKeyword) {
        cancelHomeMore()
        void runSearch(source, searchKeyword)
        return
      }
      cancelSearchMore()
      searchController?.abort()
      searchController = undefined
      searchGen += 1
      searchLoadedKey = ''
      searchItems.value = []
      searchPageStarts.value = []
      searching.value = false
      searchError.value = ''
      searchPage.value = 1
      searchHasNext.value = false
      searchMoreError.value = ''
      const channel = homeChannels[activeSection.value]
      if (!channel) void loadHome(source, activeSection.value)
      else if (!channel.state.loaded && !channel.state.loading && !channel.state.error)
        void loadHome(source, activeSection.value)
    },
    { immediate: true },
  )

  watch(
    activeKeyword,
    (value) => {
      keyword.value = value
    },
    { immediate: true },
  )

  // 作品 URL 驱动详情加载；关闭或切换来源时停止当前播放并清空详情。
  watch(
    [sourceId, workUrl],
    ([source, work]) => {
      if (!alive) return
      if (!source || !work) {
        if (detailKey || detail.value || detailLoading.value || detailError.value) {
          detailGen += 1
          detail.value = null
          detailLoading.value = false
          detailError.value = ''
          detailKey = ''
          resetPlaybackState()
        }
        return
      }
      const key = `${source}\u0000${work}`
      if (key === detailKey) return
      detail.value = null
      detailError.value = ''
      detailKey = key
      resetPlaybackState()
      void fetchDetail(source, work, key)
    },
    { immediate: true },
  )

  // 剧集 URL + 详情剧集表 + 进度驱动线路准备与续播定位；只准备会话，不自动 play。
  watch(
    [sourceId, detail, episodeData, progressItems],
    ([source, loadedDetail, nextEpisodeKey]) => {
      if (!alive) return
      if (!nextEpisodeKey) {
        if (source && loadedDetail?.episodes.length) {
          const choice = chooseResumeEpisode(loadedDetail, progressItems.value)
          if (choice) {
            pendingSelection = {
              sourceId: source,
              workUrl: workUrl.value,
              episodeKey: choice.episodeKey,
              positionMs: choice.positionMs,
            }
            enterResumeEpisode(choice.episodeKey)
          }
          return
        }
        if (streamKey || candidates.value.length || session.value || episode.value || streamsError.value) {
          resetPlaybackState()
        }
        return
      }
      if (!source) return
      if (!loadedDetail) return
      const index = loadedDetail.episodes.findIndex((item) => item.episodeKey === nextEpisodeKey)
      const nextEpisode = index >= 0 ? loadedDetail.episodes[index]! : null
      if (!nextEpisode) {
        resetPlaybackState()
        streamsError.value = '这个剧集暂不可用'
        return
      }
      const key = `${source}\u0000${nextEpisode.episodeKey}\u0000${nextEpisode.data}`
      if (streamKey === key) return
      const auto =
        pendingSelection &&
        pendingSelection.sourceId === source &&
        pendingSelection.workUrl === workUrl.value &&
        pendingSelection.episodeKey === nextEpisode.episodeKey
          ? pendingSelection
          : null
      pendingSelection = null
      resumePositionMs.value = auto
        ? auto.positionMs
        : resumePositionForEpisode(progressItems.value, nextEpisode.episodeKey)
      streamKey = key
      void loadEpisodeStreams(source, nextEpisode, key)
    },
    { immediate: true },
  )

  // 关闭作品回到来源舞台 / 返回来源目录时恢复离开前的滚动位置，列表内容因 v-show 保持已加载。
  watch([sourceId, workUrl], async ([source, work], [, previousWork]) => {
    if (work || !previousWork || !source) return
    const top = readScrollPosition(route.fullPath)
    await nextTick()
    if (alive && top > 0) void scrollToOffset(top)
  })
  watch(sourceId, async (source, previous) => {
    if (source || !previous) return
    const top = readScrollPosition(route.fullPath)
    await nextTick()
    if (alive && top > 0) void scrollToOffset(top)
  })

  watch(selectedSource, (source) => {
    if (!source) return
    lastSourceId.value = source.id
    rememberLastAnimeSource(source.id)
  })

  onMounted(() => {
    void loadSources()
  })

  onBeforeUnmount(() => {
    alive = false
    clearHomeCache()
    activeSection.value = 0
    cancelSearchMore()
    sourcesController?.abort()
    searchController?.abort()
    searchGen += 1
    detailGen += 1
    streamGen += 1
    playGen += 1
  })

  return {
    sources,
    sourcesLoading,
    sourcesError,
    availableSources,
    lastSource,
    loadSources,
    openSource,
    selectSource,
    backToSources,
    sourceId,
    selectedSource,
    sourceMissing,
    sourceMissingMessage,
    sourceMeta,
    stageCountLabel,
    queryState,
    refresh,
    refreshing,
    tabs,
    activeSection,
    selectSection,
    homeItems,
    homePageStarts,
    homeLoading,
    homeError,
    homeHasNext,
    homeLoadingMore,
    homeMoreError,
    loadHome,
    loadMoreHome,
    retryHome,
    keyword,
    activeKeyword,
    searching,
    searchError,
    searchItems,
    searchPageStarts,
    searchHasNext,
    searchLoadingMore,
    searchMoreError,
    loadMoreSearch,
    submitSearch,
    retrySearch,
    onSearchSettled,
    clearSearch,
    selectedSummary,
    detail,
    progressItems,
    resumePositionMs,
    detailLoading,
    detailError,
    detailOpen,
    workUrl,
    workTitle,
    workCover,
    workMeta,
    openWork,
    retryDetail,
    backToList,
    episode,
    episodeData,
    streamsLoading,
    streamsError,
    candidates,
    activeCandidateId,
    activeCandidate,
    session,
    playbackVersion,
    playbackLoading,
    playbackNotice,
    playbackError,
    failedIds,
    selectEpisode,
    selectCandidate,
    onPlayerError,
    retryPlayback,
  }
}

export type AnimeWorkspaceModel = ReturnType<typeof useAnimeWorkspace>
