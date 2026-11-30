export type FavoriteBinding = 'none' | 'active' | 'trashed'

export interface OnlineLatestChapter {
  key: string
  title: string
}

export interface OnlineFavorite {
  sourceId: string
  sourceName: string
  sourceAvailable: boolean
  workKey: string
  title: string
  author: string
  cover: string
  createdAt: string
  comicId: string
  binding: FavoriteBinding
  downloadedChapters: number
  newChapters: number
  autoDownload: boolean
  lastCheckedAt: string
  lastError: string
  latestChapter: OnlineLatestChapter | null
}

export interface OnlineFavoriteInput {
  sourceId: string
  workKey: string
  title: string
  author: string
  cover: string
  sourceName?: string
}

/** 收藏更新动态按章节返回；同一作品的新章节通常相邻。 */
export interface OnlineUpdate {
  sourceId: string
  sourceName: string
  sourceAvailable: boolean
  workKey: string
  workTitle: string
  author: string
  cover: string
  chapterKey: string
  chapterTitle: string
  firstSeenAt: string
  read: boolean
}

export interface OnlineUpdatePage {
  items: OnlineUpdate[]
  page: number
  pageSize: number
  total: number
}
