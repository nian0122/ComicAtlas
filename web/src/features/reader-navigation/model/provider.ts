import type { ChapterResponse } from '@/entities/chapter'

/** 阅读进度值：本地以媒体锚点保存，在线以来源章节页码保存。 */
export interface ReaderProgressValue {
  comicId: string
  chapterId: string
  mediaId: string
  pageNumber: number
}

export interface ReaderProgressRecord {
  chapterId: string
  mediaId: string | null
  pageNumber: number
}

export interface ReaderCatalogChapter {
  id: string
  title: string
  globalOrder: number
}

export interface ReaderCatalog {
  title: string
  chapters: ReaderCatalogChapter[]
}

/** 阅读视图的数据来源；本地书库与在线书源各自实现，页面只依赖该契约。 */
export interface ReaderDataProvider {
  readonly kind: 'local' | 'online'
  readonly supportsMarks: boolean
  loadChapter(chapterId: string, signal?: AbortSignal): Promise<ChapterResponse>
  loadProgress(chapterId: string, comicId: string): Promise<ReaderProgressRecord | null>
  saveProgress(value: ReaderProgressValue): Promise<void>
  saveProgressKeepalive(value: ReaderProgressValue): void
  loadCatalog(comicId: string): Promise<ReaderCatalog | null>
}
