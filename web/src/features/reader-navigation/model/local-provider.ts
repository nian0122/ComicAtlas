import { readerApi } from '@/entities/chapter'
import { comicApi } from '@/entities/comic'
import { historyApi, useHistoryStore } from '@/entities/history'
import type { ReaderDataProvider } from './provider'

/** 本地书库数据来源：保持原有章节、历史与目录接口不变。 */
export const localReaderProvider: ReaderDataProvider = {
  kind: 'local',
  supportsMarks: true,
  loadChapter: (chapterId, signal) => readerApi.chapter(chapterId, signal),
  async loadProgress(_chapterId, comicId) {
    const data = await historyApi.get(comicId)
    return data ? { chapterId: data.chapterId, mediaId: data.mediaId ?? null, pageNumber: data.pageNumber } : null
  },
  async saveProgress(value) {
    await useHistoryStore().recordProgress(value.comicId, value.chapterId, value.mediaId)
  },
  saveProgressKeepalive(value) {
    useHistoryStore().recordProgressKeepalive({
      comicId: value.comicId,
      chapterId: value.chapterId,
      mediaId: value.mediaId,
    })
  },
  async loadCatalog(comicId) {
    const detail = await comicApi.detail(comicId)
    return {
      title: detail.title,
      chapters: detail.chapters.map((chapter) => ({
        id: chapter.id,
        title: chapter.title,
        globalOrder: chapter.globalOrder,
      })),
    }
  },
}
