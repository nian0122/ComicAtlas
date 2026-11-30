import type { ChapterResponse } from '@/entities/chapter'
import {
  onlineSourceApi,
  readWorkSummary,
  type OnlineChapter,
  type OnlineMangaDetail,
  type OnlinePageItem,
} from '@/entities/online-source'
import type { ReaderDataProvider } from './provider'

export interface OnlineReaderRef {
  sourceId: string
  workKey: string
  chapterKey: string
}

/** 在线书源数据来源：页面取同源地址，进度按来源作品键与章节键读写。 */
export function createOnlineReaderProvider(ref: OnlineReaderRef): ReaderDataProvider {
  let chapters: OnlineChapter[] | null = null
  let detail: OnlineMangaDetail | null = null

  async function ensureChapters() {
    chapters ??= await onlineSourceApi.chapters(ref.sourceId, ref.workKey)
    return chapters
  }

  function snapshot(chapterKey: string) {
    const summary = readWorkSummary(ref.sourceId, ref.workKey)
    return {
      title: detail?.title ?? summary?.title ?? '',
      cover: summary?.cover ?? '',
      chapterTitle: chapters?.find((chapter) => chapter.key === chapterKey)?.title ?? '',
    }
  }

  return {
    kind: 'online',
    supportsMarks: false,
    async loadChapter(chapterId, signal) {
      const list = await ensureChapters()
      const index = list.findIndex((chapter) => chapter.key === chapterId)
      if (index < 0) throw new Error('章节不在当前作品')
      const pages = (await onlineSourceApi.pages(ref.sourceId, ref.workKey, chapterId, signal)).items
      if (!pages.length) throw new Error('本章暂无可阅读内容')
      const response: ChapterResponse = {
        comicId: ref.workKey,
        chapter: { id: chapterId, title: list[index]!.title, globalOrder: index + 1 },
        items: pages.map((page: OnlinePageItem) => ({
          id: `${chapterId}:${page.index}`,
          pageNumber: page.index + 1,
          contentUrl: page.url,
          autoContentUrl: page.url,
          width: page.width > 0 ? page.width : null,
          height: page.height > 0 ? page.height : null,
          mediaType: 'image',
          fileName: `page-${page.index + 1}`,
          size: 0,
          hqState: 'available',
          storageState: 'available',
          previewUrl: null,
          lq: null,
        })),
        previousChapterId: index > 0 ? list[index - 1]!.key : null,
        nextChapterId: index + 1 < list.length ? list[index + 1]!.key : null,
      }
      return response
    },
    async loadProgress(chapterId) {
      const progress = await onlineSourceApi.progress(ref.sourceId, ref.workKey, chapterId)
      return progress ? { chapterId, mediaId: null, pageNumber: progress.pageNumber } : null
    },
    async saveProgress(value) {
      await onlineSourceApi.saveProgress(
        ref.sourceId,
        ref.workKey,
        value.chapterId,
        value.pageNumber,
        snapshot(value.chapterId),
      )
    },
    saveProgressKeepalive(value) {
      void onlineSourceApi
        .saveProgress(ref.sourceId, ref.workKey, value.chapterId, value.pageNumber, snapshot(value.chapterId), true)
        .catch(() => {})
    },
    async loadCatalog() {
      detail ??= await onlineSourceApi.detail(ref.sourceId, ref.workKey)
      const list = await ensureChapters()
      return {
        title: detail.title,
        chapters: list.map((chapter, index) => ({ id: chapter.key, title: chapter.title, globalOrder: index + 1 })),
      }
    },
  }
}
