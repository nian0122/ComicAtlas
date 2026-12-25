import { defineStore } from 'pinia'
import { createPagedWindow } from '@/shared/lib/stale-paged-window'
import { historyApi } from '../api'
import type { HistoryEntry, HistoryVO } from './types'

type KeyedLocalHistory = Extract<HistoryVO, { kind: 'local' }>

export const HISTORY_PAGE_SIZE = 48

function withKey(item: HistoryEntry): HistoryVO {
  if (item.kind === 'local') return { ...item, key: `local:${item.comicId}` }
  if (item.kind === 'online') return { ...item, key: `online:${item.sourceId}:${item.workKey}` }
  return { ...item, key: `anime:${item.sourceId}:${item.workKey}` }
}

export const useHistoryStore = defineStore('reading-history', () => {
  const {
    items: list,
    total,
    page,
    basePage,
    loading,
    loadingMore,
    stale,
    error,
    loadMoreError,
    hasMore,
    fetchPage,
    markStale,
    ensureFresh,
    reloadLoaded,
  } = createPagedWindow<HistoryVO>({
    pageSize: HISTORY_PAGE_SIZE,
    keyOf: (item) => item.key,
    errorMessage: '阅读历史加载失败',
    appendErrorMessage: '加载更多失败',
    fetchPage: async (page, pageSize) => {
      const data = await historyApi.page(page, pageSize)
      return { items: data.items.map(withKey), total: data.total }
    },
  })

  async function recordProgress(comicId: string, chapterId: string, mediaId: string) {
    const saved = await historyApi.update(comicId, { chapterId, mediaId })
    const item = list.value.find((row): row is KeyedLocalHistory => row.kind === 'local' && row.comicId === comicId)
    if (item) {
      Object.assign(item, {
        chapterId: saved.chapterId,
        pageNumber: saved.pageNumber,
        mediaId: saved.mediaId,
        updatedAt: saved.updatedAt,
      })
      list.value = [item, ...list.value.filter((row) => row !== item)]
    }
    // 新记录、读完状态与顺序变化只有重新读取才能确认。
    markStale()
  }
  function recordProgressKeepalive(value: { comicId: string; chapterId: string; mediaId: string }) {
    void historyApi.update(value.comicId, { chapterId: value.chapterId, mediaId: value.mediaId }, true).catch(() => {})
  }
  return {
    list,
    total,
    page,
    basePage,
    loading,
    loadingMore,
    stale,
    error,
    loadMoreError,
    hasMore,
    fetchPage,
    markStale,
    ensureFresh,
    reloadLoaded,
    recordProgress,
    recordProgressKeepalive,
  }
})
