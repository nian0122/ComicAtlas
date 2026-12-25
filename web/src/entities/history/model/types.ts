export type HistoryKind = 'local' | 'online' | 'anime'

export interface Progress {
  comicId: string
  chapterId: string
  mediaId: string
  pageNumber: number
  updatedAt: string
}

interface HistoryBase {
  kind: HistoryKind
  title: string
  coverUrl: string
  chapterTitle: string
  pageNumber: number
  updatedAt: string
  completed: boolean
}

export interface LocalHistoryVO extends HistoryBase, Progress {
  kind: 'local'
  contentUrl: string
}

export interface OnlineHistoryVO extends HistoryBase {
  kind: 'online'
  sourceId: string
  workKey: string
  chapterKey: string
}

/** 动漫观看记录：每作品只取最近更新的一集，点击后走工作区智能续播。 */
export interface AnimeHistoryVO extends HistoryBase {
  kind: 'anime'
  sourceId: string
  workKey: string
  workUrl: string
  episodeKey: string
  positionMs: number
  durationMs: number
}

export type HistoryEntry = LocalHistoryVO | OnlineHistoryVO | AnimeHistoryVO
export type HistoryVO = HistoryEntry & { key: string }

export interface HistoryPage {
  items: HistoryEntry[]
  total: number
  page: number
  pageSize: number
}
