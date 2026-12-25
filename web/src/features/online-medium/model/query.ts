import type { LocationQueryRaw } from 'vue-router'

export type OnlineMedium = 'manga' | 'anime'
/** 路由 query 与测试传入的查询对象；解析时只接受可安全读取的字符串字段。 */
export type QueryRecord = Readonly<Record<string, unknown>>

export interface AnimeQueryState {
  source: string
  work: string
  /** animeEpisode 保存详情返回的 episodeKey，不再保存原始播放 data。 */
  episode: string
  keyword: string
}

export const ONLINE_MEDIUM_QUERY_KEY = 'medium'
export const ANIME_QUERY_KEYS = ['animeSource', 'animeWork', 'animeEpisode', 'animeKeyword'] as const

function text(value: unknown): string {
  return typeof value === 'string' ? value : ''
}

/** 复制现有 query，保留漫画的参数键（source/work/chapter/q...），不修改路由对象。 */
function copyQuery(query: QueryRecord): LocationQueryRaw {
  const next: LocationQueryRaw = {}
  for (const [key, value] of Object.entries(query)) {
    if (value === undefined || value === null) continue
    if (Array.isArray(value)) next[key] = value.filter((item): item is string => typeof item === 'string')
    else if (typeof value === 'string' || typeof value === 'number') next[key] = value
  }
  return next
}

function removeAnimeKeys(query: LocationQueryRaw) {
  for (const key of ANIME_QUERY_KEYS) delete query[key]
}

/** 默认漫画；只有显式 medium=anime 才进入动漫。 */
export function readOnlineMedium(query: QueryRecord): OnlineMedium {
  return query[ONLINE_MEDIUM_QUERY_KEY] === 'anime' ? 'anime' : 'manga'
}

export function readAnimeQuery(query: QueryRecord): AnimeQueryState {
  return {
    source: text(query.animeSource),
    work: text(query.animeWork),
    episode: text(query.animeEpisode),
    keyword: text(query.animeKeyword),
  }
}

/** 切换内容形态：切回漫画移除 medium 与全部动漫前缀参数，保持漫画原查询不变。 */
export function withOnlineMedium(existing: QueryRecord, medium: OnlineMedium): LocationQueryRaw {
  const next = copyQuery(existing)
  removeAnimeKeys(next)
  if (medium === 'anime') next[ONLINE_MEDIUM_QUERY_KEY] = 'anime'
  else delete next[ONLINE_MEDIUM_QUERY_KEY]
  return next
}

/** 写回动漫状态：空字段从 URL 移除，始终带上 medium=anime，其他查询参数原样保留。 */
export function withAnimeQuery(existing: QueryRecord, state: AnimeQueryState): LocationQueryRaw {
  const next = copyQuery(existing)
  removeAnimeKeys(next)
  next[ONLINE_MEDIUM_QUERY_KEY] = 'anime'
  if (state.source) next.animeSource = state.source
  if (state.work) next.animeWork = state.work
  if (state.episode) next.animeEpisode = state.episode
  if (state.keyword) next.animeKeyword = state.keyword
  return next
}

/**
 * 在线页是否处于详情态：漫画看 work，动漫只看 animeWork。
 * 切到动漫后保留的漫画 work 不能让阅读壳误隐藏页头，动漫详情返回列表后也必须退出详情态。
 */
export function isOnlineDetailQuery(query: QueryRecord): boolean {
  return readOnlineMedium(query) === 'anime' ? Boolean(query.animeWork) : Boolean(query.work)
}

export function animeQueryMatches(query: QueryRecord, state: AnimeQueryState): boolean {
  const current = readAnimeQuery(query)
  return (
    readOnlineMedium(query) === 'anime' &&
    current.source === state.source &&
    current.work === state.work &&
    current.episode === state.episode &&
    current.keyword === state.keyword
  )
}

/** 进入来源目录里的某个来源：从该来源首页开始，不携带上次搜索与作品。 */
export function withAnimeSource(existing: QueryRecord, sourceId: string): LocationQueryRaw {
  return withAnimeQuery(existing, { source: sourceId, work: '', episode: '', keyword: '' })
}

/** 打开作品：保留来源与搜索词，退出上一次剧集。 */
export function withAnimeWork(existing: QueryRecord, work: string): LocationQueryRaw {
  const state = readAnimeQuery(existing)
  return withAnimeQuery(existing, { ...state, work, episode: '' })
}

/** 选择剧集：写入剧集键，保留作品、来源与搜索词。 */
export function withAnimeEpisode(existing: QueryRecord, episodeKey: string): LocationQueryRaw {
  const state = readAnimeQuery(existing)
  return withAnimeQuery(existing, { ...state, episode: episodeKey })
}

/** 关闭作品回到来源舞台：清作品与剧集，保留来源与搜索词（搜索结果返回可恢复）。 */
export function closeAnimeWork(existing: QueryRecord): LocationQueryRaw {
  const state = readAnimeQuery(existing)
  return withAnimeQuery(existing, { ...state, work: '', episode: '' })
}

/** 返回动漫来源目录：清空全部动漫状态，保留 medium=anime 与其他查询参数。 */
export function leaveAnimeSource(existing: QueryRecord): LocationQueryRaw {
  return withAnimeQuery(existing, { source: '', work: '', episode: '', keyword: '' })
}

/** 提交搜索：写入去除首尾空格的 animeKeyword，并退出作品与剧集。 */
export function withAnimeSearch(existing: QueryRecord, keyword: string): LocationQueryRaw {
  const state = readAnimeQuery(existing)
  return withAnimeQuery(existing, { ...state, work: '', episode: '', keyword: keyword.trim() })
}

/** 清除搜索：保留当前来源，退出作品与剧集。 */
export function clearAnimeSearch(existing: QueryRecord): LocationQueryRaw {
  const state = readAnimeQuery(existing)
  return withAnimeQuery(existing, { ...state, work: '', episode: '', keyword: '' })
}
