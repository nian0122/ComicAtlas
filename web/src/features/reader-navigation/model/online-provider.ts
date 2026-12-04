import type { ChapterResponse } from '@/entities/chapter'
import { useHistoryStore } from '@/entities/history'
import {
  onlineSourceApi,
  readWorkSummary,
  type OnlineChapter,
  type OnlineMangaDetail,
  type OnlinePageItem,
} from '@/entities/online-source'
import type { ReaderDataProvider } from './provider'

/** 在线作品的最小引用；provider 只依赖来源与作品，不随章节重建。 */
export interface OnlineWorkRef {
  sourceId: string
  workKey: string
}

export interface OnlineReaderRef extends OnlineWorkRef {
  chapterKey: string
}

/** 在线书源数据来源：页面取同源地址，进度按来源作品键与章节键读写。 */
export function createOnlineReaderProvider(ref: OnlineWorkRef): ReaderDataProvider {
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
      // 在线阅读进度同样改变历史时间线与页码，返回历史时重新读取。
      useHistoryStore().markStale()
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

export interface OnlineReaderProviderCache {
  providerFor: (ref: OnlineWorkRef) => ReaderDataProvider
  reset: () => void
}

/**
 * 同一作品的 provider 缓存：换章只换章节数据，不重建 provider，
 * 使阅读器预取的章节列表、详情与页清单继续复用。
 */
export function createOnlineReaderProviders(): OnlineReaderProviderCache {
  let cached: { key: string; provider: ReaderDataProvider } | undefined
  return {
    providerFor(ref) {
      const key = `${ref.sourceId}\u0000${ref.workKey}`
      if (cached?.key !== key) {
        cached = { key, provider: createOnlineReaderProvider(ref) }
      }
      return cached.provider
    },
    reset() {
      cached = undefined
    },
  }
}
