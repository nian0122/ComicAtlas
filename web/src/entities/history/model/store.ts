import { defineStore } from 'pinia'
import { ref, computed } from 'vue'
import { historyApi } from '../api'
import type { HistoryEntry, HistoryVO } from './types'
import { getApiErrorMessage } from '@/shared/api/http'

type KeyedLocalHistory = Extract<HistoryVO, { kind: 'local' }>

export const HISTORY_PAGE_SIZE = 48

function withKey(item: HistoryEntry): HistoryVO {
  return item.kind === 'local'
    ? { ...item, key: `local:${item.comicId}` }
    : { ...item, key: `online:${item.sourceId}:${item.workKey}` }
}

export const useHistoryStore = defineStore('reading-history', () => {
  const list = ref<HistoryVO[]>([]),
    total = ref(0),
    page = ref(0),
    basePage = ref(1),
    loading = ref(false),
    loadingMore = ref(false),
    stale = ref(false),
    error = ref(''),
    loadMoreError = ref('')
  const hasMore = computed(() => list.value.length < total.value)
  let generation = 0
  async function fetchPage(target: number, append = false) {
    if (append && (loadingMore.value || loading.value || !hasMore.value)) return
    const current = ++generation
    if (append) loadingMore.value = true
    else loading.value = true
    error.value = ''
    loadMoreError.value = ''
    try {
      const data = await historyApi.page(target, HISTORY_PAGE_SIZE)
      if (current !== generation) return
      const items = data.items.map(withKey)
      list.value = append
        ? [...list.value, ...items.filter((item) => !list.value.some((old) => old.key === item.key))]
        : items
      total.value = data.total
      page.value = target
      if (!append) {
        basePage.value = target
        stale.value = false
      }
    } catch (reason) {
      if (current === generation) {
        if (append) loadMoreError.value = getApiErrorMessage(reason, '加载更多失败')
        else error.value = getApiErrorMessage(reason, '阅读历史加载失败')
      }
    } finally {
      if (current === generation) {
        loading.value = false
        loadingMore.value = false
      }
    }
  }

  /** 写操作成功后标记过期；历史页进入或停留时重读，避免沿用变更前的记录与顺序。 */
  function markStale() {
    if (list.value.length) stale.value = true
  }

  async function ensureFresh() {
    if (!list.value.length) {
      if (!loading.value) await fetchPage(1)
      return
    }
    if (stale.value && !loading.value && !loadingMore.value) await reloadLoaded()
  }

  /** 重读已加载分页并原位替换，保留页码与滚动所依赖的窗口大小。 */
  async function reloadLoaded() {
    if (loading.value || loadingMore.value) return
    const first = basePage.value
    const last = Math.max(first, page.value)
    const current = ++generation
    loading.value = true
    error.value = ''
    try {
      const pages = await Promise.all(
        Array.from({ length: last - first + 1 }, (_, offset) => historyApi.page(first + offset, HISTORY_PAGE_SIZE)),
      )
      if (current !== generation) return
      const latest = pages[pages.length - 1]!
      const seen = new Set<string>()
      const collected = pages
        .flatMap((data) => data.items)
        .map(withKey)
        .filter((item) => !seen.has(item.key) && (seen.add(item.key), true))
      list.value = collected
      total.value = latest.total
      stale.value = false
      basePage.value = first
      page.value = last
      if (!collected.length && latest.total > 0) {
        basePage.value = 1
        page.value = 0
        loading.value = false
        await fetchPage(1)
      }
    } catch (reason) {
      if (current === generation) error.value = getApiErrorMessage(reason, '阅读历史加载失败')
    } finally {
      if (current === generation) loading.value = false
    }
  }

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
