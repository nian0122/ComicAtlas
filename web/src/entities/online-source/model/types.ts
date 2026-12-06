import type { ContentWarning } from './content-warning'

export interface OnlineSource {
  id: string
  name: string
  version: string
  enabled: boolean
  language?: string
  /** 发现列表返回搜索分组；规则上传响应不携带。 */
  group?: string
}

export interface OnlineMangaSummary {
  workKey: string
  title: string
  author: string
  cover: string
}

export interface OnlineSearchPage {
  items: OnlineMangaSummary[]
  hasNext: boolean
}

export interface OnlineMangaDetail {
  workKey: string
  title: string
  author: string
  description: string
  status: string
  genres: string[]
}

export interface OnlineChapter {
  key: string
  title: string
  uploadedAt: string
}

export interface OnlineChapterImport {
  chapterKey: string
  chapterId: string
}

export interface OnlineChapterState {
  chapterKey: string
  read: boolean
  bookmarked: boolean
}

export interface OnlinePageItem {
  index: number
  width: number
  height: number
  url: string
}

export interface OnlineProgress {
  sourceId: string
  workKey: string
  chapterKey: string
  pageNumber: number
  updatedAt: string
}

export interface OnlineProgressSnapshot {
  title?: string
  cover?: string
  chapterTitle?: string
}

export interface OnlineImportStatus {
  chapterId: string | null
}

export interface OnlineSaveResult {
  taskId?: string
  chapterId?: string
}

/** 来源类型：JSON 规则、内置适配器或扩展来源，由后端判定。 */
export type OnlineRuleKind = 'rule' | 'builtin' | 'extension'

export interface OnlineRule {
  id: string
  name: string
  kind: OnlineRuleKind
  version: string
  enabled: boolean
  group: string
  sortOrder: number
  hidden: boolean
  updatedAt: string
  language?: string
  packageName?: string
  extensionName?: string
  /** 扩展包级内容分级；规则与内置来源没有该声明。 */
  contentWarning?: ContentWarning
  versionCode?: number
  hasUpdate?: boolean
}

export interface OnlineBrowseSection {
  id: string
  title: string
  order: number
}

export interface OnlineBrowseCategory {
  id: string
  title: string
  group: string
  count: number
}

/** 来源筛选控件类型；与 Mihon 扩展的 Filter 子类一一对应。 */
export type OnlineFilterKind = 'header' | 'separator' | 'select' | 'text' | 'checkbox' | 'tristate' | 'group' | 'sort'

export interface OnlineFilterSort {
  index: number
  ascending: boolean
}

/** 一个筛选控件的值；同一时刻只有一个字段有值。 */
export interface OnlineFilterState {
  select?: number
  text?: string
  checkBox?: boolean
  triState?: number
  sort?: OnlineFilterSort
}

/** 来源声明的筛选控件；分组通过 items 递归。 */
export interface OnlineSourceFilter {
  type: OnlineFilterKind
  name?: string
  values?: string[]
  state?: OnlineFilterState | null
  items?: OnlineSourceFilter[]
}

/** 一次筛选变更；positions 是从根到控件的下标路径。 */
export interface OnlineFilterChange {
  positions: number[]
  value: OnlineFilterState
}

export interface OnlineSearchRequest {
  keyword: string
  page: number
  pageSize: number
  filters?: OnlineFilterChange[]
}

export interface OnlineSourceMeta {
  id: string
  group: string
  sortOrder: number
  hidden: boolean
  updatedAt?: string
}

export interface OnlineRuleExportItem {
  id: string
  version: string
  payload: string
  enabled: boolean
}

export interface OnlineRuleImport {
  rules: (Pick<OnlineRuleExportItem, 'payload'> & Partial<Omit<OnlineRuleExportItem, 'payload'>>)[]
  meta: OnlineSourceMeta[]
}

export interface OnlineRuleExport {
  rules: OnlineRuleExportItem[]
  meta: OnlineSourceMeta[]
}

export interface MihonSource {
  id: string
  name: string
  language: string
  enabled: boolean
}

export type OnlineSourcePreferenceType = 'switch' | 'checkbox' | 'list' | 'text' | 'multiSelect' | 'info'
export type OnlineSourcePreferenceValue = boolean | string | string[]

/** 扩展声明的来源偏好；value/default 的类型由 type 决定。 */
export interface OnlineSourcePreference {
  type: OnlineSourcePreferenceType
  key: string
  title: string
  summary: string
  enabled: boolean
  visible: boolean
  value?: OnlineSourcePreferenceValue
  default?: OnlineSourcePreferenceValue
  entries?: string[]
  entryValues?: string[]
  dialogTitle?: string
  dialogMessage?: string
}

export interface OnlineSourcePreferences {
  items: OnlineSourcePreference[]
}

/** 登录 Cookie 导入结果；只包含域名与数量，不回传 Cookie 值。 */
export interface OnlineSourceLoginCookies {
  domain: string
  count: number
}

export interface MihonExtension {
  packageName: string
  name?: string
  iconUrl?: string
  versionName: string
  versionCode: number
  extensionApi?: string
  /** 扩展包级内容分级；目录不可读时缺省。 */
  contentWarning?: ContentWarning
  /** 扩展包所属仓库；目录不可读时按安装记录回退。 */
  repositoryId?: string
  repositoryName?: string
  installed?: boolean
  hasUpdate?: boolean
  sources: MihonSource[]
}

export interface MihonHostStatus {
  state: 'ready' | 'unavailable'
  error?: string
  protocol?: number
}

/** 一个扩展仓库的当前状态；指纹与已确认值不一致时 confirmed 为 false。 */
export interface MihonRepository {
  id: string
  url: string
  name?: string
  fingerprint: string
  confirmed: boolean
  error?: string
}

export interface MihonExtensionStatus {
  host: MihonHostStatus
  repositories: MihonRepository[]
  installed: MihonExtension[]
}

export interface MihonCatalog {
  repositories: MihonRepository[]
  extensions: MihonExtension[]
}

export interface OnlineWorkBinding {
  comicId: string
  title: string
}
