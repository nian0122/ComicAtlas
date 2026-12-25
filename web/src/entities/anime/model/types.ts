/** 动漫宿主状态：后端只返回本地进程快照，不主动启动插件进程。 */
export type AnimeHostState = 'ready' | 'unavailable' | 'not_configured'

export interface AnimeHostStatus {
  state: AnimeHostState
  error?: string
}

export interface AnimeRepository {
  id: string
  url: string
  name: string
  iconUrl?: string
  addedAt: string
}

/** 目录中的仓库保留独立拉取错误，坏仓库不影响其余仓库。 */
export interface AnimeCatalogRepository {
  id: string
  url: string
  name?: string
  iconUrl?: string
  error?: string
}

export interface AnimePluginSource {
  id: string
  pluginId: string
  pluginName: string
  name: string
  language: string
  iconUrl: string
  error?: string
}

export interface AnimePlugin {
  id: string
  name: string
  version: string
  language: string
  iconUrl: string
  repositoryId: string
  repositoryName: string
  sources: AnimePluginSource[]
}

export interface AnimeManageStatus {
  host: AnimeHostStatus
  repositories: AnimeRepository[]
  plugins: AnimePlugin[]
}

export interface AnimeCatalogPlugin {
  id: string
  repositoryId: string
  name: string
  version: string
  language: string
  types: string[]
  iconUrl: string
  fileHash?: string
  installed: boolean
  hasUpdate: boolean
}

export interface AnimeCatalog {
  repositories: AnimeCatalogRepository[]
  plugins: AnimeCatalogPlugin[]
}

/** 可发现的动漫来源；失败插件的来源可携带安全错误文案。隐藏来源仍可解析与播放。 */
export interface AnimeSource {
  id: string
  pluginId: string
  pluginName: string
  name: string
  language: string
  iconUrl: string
  error?: string
  hidden: boolean
  group: string
  sortOrder: number
}

/** 管理端动漫来源视图：只读取本地来源设置，不访问网络也不启动宿主。 */
export interface AnimeManagedSource {
  id: string
  pluginId: string
  pluginName: string
  name: string
  language: string
  iconUrl: string
  error?: string
  enabled: boolean
  hidden: boolean
  group: string
  sortOrder: number
}

/** 单项来源设置补丁：至少包含一个字段，未提供的字段保持不变。 */
export interface AnimeSourcePatch {
  enabled?: boolean
  hidden?: boolean
  sortOrder?: number
}

export interface AnimeMediaSummary {
  name: string
  url: string
  posterUrl?: string
  type?: string
}

/** 插件声明的首页分区页签；下标只用于首页请求。 */
export interface AnimeHomeTab {
  index: number
  name: string
}

/** 首页按页签按页返回：只包含所选分区的当前页条目，hasNext 为该分区的分页信号。 */
export interface AnimeHomeResult {
  tabs: AnimeHomeTab[]
  items: AnimeMediaSummary[]
  page: number
  hasNext: boolean
}

export interface AnimeEpisode {
  name: string
  data: string
  episodeKey: string
  season?: number
  episode?: number
}

export interface AnimeMediaDetail {
  name: string
  url: string
  workKey: string
  posterUrl?: string
  description?: string
  year?: number
  tags: string[]
  type?: string
  episodes: AnimeEpisode[]
}

export interface AnimeLatestEpisode {
  key: string
  title: string
}

/** 动漫收藏视图：来源不可用时保留快照，只禁止打开。 */
export interface AnimeFavoriteView {
  sourceId: string
  workKey: string
  url: string
  title: string
  posterUrl?: string
  type?: string
  sourceName: string
  sourceAvailable: boolean
  newEpisodes: number
  lastCheckedAt?: string
  lastError?: string
  latestEpisode?: AnimeLatestEpisode
  createdAt: string
}

export interface AnimeFavoriteInput {
  sourceId: string
  url: string
  title: string
  posterUrl?: string
  type?: string
  sourceName: string
}

/** 管理端动漫更新动态条目：按首次发现倒序，同一作品同轮发现的剧集相邻。 */
export interface AnimeUpdateItem {
  sourceId: string
  workKey: string
  url: string
  title: string
  posterUrl?: string
  type?: string
  sourceName: string
  sourceAvailable: boolean
  episodeKey: string
  episodeTitle: string
  season?: number
  episode?: number
  ordinal?: number
  firstSeenAt: string
}

export interface AnimeUpdatesPage {
  items: AnimeUpdateItem[]
  total: number
  page: number
  pageSize: number
}

export interface AnimeProgressItem {
  episodeKey: string
  episodeTitle: string
  episodeOrdinal: number
  positionMs: number
  durationMs: number
  completed: boolean
  updatedAt: string
}

export interface AnimeProgressInput {
  sourceId: string
  url: string
  episodeKey: string
  episodeTitle?: string
  episodeOrdinal?: number
  positionMs: number
  durationMs: number
  ended?: boolean
}

export interface AnimeSearchResult {
  items: AnimeMediaSummary[]
  page: number
  pageSize: number
  hasNext: boolean
}

/** 线路候选只含可公开元数据，不携带上游地址与请求头。 */
export interface AnimeStreamCandidate {
  id: string
  source: string
  quality?: number
  type: string
  playable: boolean
  reason?: string
}

/** 字幕统一由后端代理并转换为 WebVTT。 */
export interface AnimePlaybackSubtitle {
  url: string
  lang?: string
  format: 'vtt'
}

export interface AnimePlaybackSession {
  playbackUrl: string
  protocol: 'hls' | 'file'
  subtitles: AnimePlaybackSubtitle[]
}
