import type { ChapterResponse } from '@/entities/chapter'
import type { MediaItemInfo } from '@/entities/media'

export interface ReaderSequenceChapter {
  id: string
  title: string
  globalOrder: number
  pages: MediaItemInfo[]
  previousChapterId: string | null
  nextChapterId: string | null
}

export interface ReaderPointer {
  chapterId: string
  page: number
}

export interface ReaderPosition extends ReaderPointer {
  key: string
}

export interface ReaderStripChapterItem {
  kind: 'chapter'
  key: string
  chapterId: string
  order: number
  title: string
  previousOrder: number | null
}

export interface ReaderStripPageItem {
  kind: 'page'
  key: string
  chapterId: string
  chapterPage: number
  page: MediaItemInfo
}

export type ReaderStripItem = ReaderStripChapterItem | ReaderStripPageItem

export function chapterFromResponse(response: ChapterResponse): ReaderSequenceChapter {
  return {
    id: response.chapter.id,
    title: response.chapter.title,
    globalOrder: response.chapter.globalOrder,
    pages: response.items,
    previousChapterId: response.previousChapterId,
    nextChapterId: response.nextChapterId,
  }
}

export function buildStripItems(chapters: readonly ReaderSequenceChapter[]): ReaderStripItem[] {
  const items: ReaderStripItem[] = []
  for (let index = 0; index < chapters.length; index += 1) {
    const chapter = chapters[index]!
    items.push({
      kind: 'chapter',
      key: `chapter:${chapter.id}`,
      chapterId: chapter.id,
      order: chapter.globalOrder,
      title: chapter.title,
      previousOrder: index > 0 ? chapters[index - 1]!.globalOrder : null,
    })
    chapter.pages.forEach((page, index) => {
      items.push({
        kind: 'page',
        key: `page:${page.id}`,
        chapterId: chapter.id,
        chapterPage: index + 1,
        page,
      })
    })
  }
  return items
}

export function pageItemIndexAt(items: readonly ReaderStripItem[], index: number): number {
  if (!items.length) return -1
  let cursor = Math.min(Math.max(index, 0), items.length - 1)
  while (cursor < items.length && items[cursor]!.kind !== 'page') cursor += 1
  if (cursor < items.length) return cursor
  cursor = items.length - 1
  while (cursor >= 0 && items[cursor]!.kind !== 'page') cursor -= 1
  return cursor
}

export function positionAtItem(items: readonly ReaderStripItem[], index: number): ReaderPosition | null {
  const itemIndex = pageItemIndexAt(items, index)
  const item = itemIndex >= 0 ? items[itemIndex] : undefined
  return item?.kind === 'page' ? { chapterId: item.chapterId, page: item.chapterPage, key: item.key } : null
}

export function itemIndexForPosition(items: readonly ReaderStripItem[], position: ReaderPointer): number {
  return items.findIndex(
    (item) => item.kind === 'page' && item.chapterId === position.chapterId && item.chapterPage === position.page,
  )
}
