export type HistoryKind = 'local' | 'online'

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

export type HistoryEntry = LocalHistoryVO | OnlineHistoryVO
export type HistoryVO = HistoryEntry & { key: string }

export interface HistoryPage {
  items: HistoryEntry[]
  total: number
  page: number
  pageSize: number
}
