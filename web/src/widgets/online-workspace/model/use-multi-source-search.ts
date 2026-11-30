import { ref } from 'vue'
import { onlineSourceApi, type OnlineMangaSummary, type OnlineSource } from '@/entities/online-source'
import { getApiErrorMessage } from '@/shared/api/http'
import { createSessionCache } from '@/shared/lib/session-cache'

const PAGE_SIZE = 24
const CONCURRENCY = 4
const CACHE_TTL_MS = 5 * 60_000

export interface MultiSourceGroup {
  sourceId: string
  sourceName: string
  items: OnlineMangaSummary[]
  hasNext: boolean
  loading: boolean
  error: string
}

/** 返回全源结果时复用同一关键词与来源范围的分区，避免再次逐源请求。 */
const resultCache = createSessionCache<string, MultiSourceGroup[]>(CACHE_TTL_MS, 12)

function searchKey(sources: OnlineSource[], keyword: string) {
  return `${keyword}\u0000${sources.map((source) => source.id).join('\u0000')}`
}

function cloneGroups(groups: MultiSourceGroup[]): MultiSourceGroup[] {
  return groups.map((group) => ({ ...group, items: [...group.items] }))
}

/**
 * 落地页的全源分区搜索：每个启用源独立请求、分页、失败与取消。
 * 浏览器并发上限 4；切换关键词时按代次丢弃迟到响应。
 */
export function useMultiSourceSearch() {
  const groups = ref<MultiSourceGroup[]>([])
  const searching = ref(false)
  let generation = 0
  let activeKey = ''
  const controllers = new Map<string, AbortController>()

  function abortAll() {
    for (const controller of controllers.values()) controller.abort()
    controllers.clear()
  }

  function cacheGroups() {
    if (!activeKey || !groups.value.length) return
    resultCache.set(activeKey, cloneGroups(groups.value))
  }

  function reset() {
    generation += 1
    abortAll()
    groups.value = []
    searching.value = false
    activeKey = ''
  }

  async function fetchGroup(group: MultiSourceGroup, keyword: string) {
    const current = generation
    controllers.get(group.sourceId)?.abort()
    const controller = new AbortController()
    controllers.set(group.sourceId, controller)
    group.loading = true
    group.error = ''
    try {
      const data = await onlineSourceApi.search(
        group.sourceId,
        { keyword, page: 1, pageSize: PAGE_SIZE },
        controller.signal,
      )
      if (current !== generation) return
      group.items = data.items
      group.hasNext = data.hasNext
    } catch (error) {
      if (current !== generation || controller.signal.aborted) return
      group.error = getApiErrorMessage(error, '书源请求失败')
    } finally {
      if (current === generation) group.loading = false
    }
  }

  async function runPool(tasks: (() => Promise<void>)[]) {
    let index = 0
    const workers = Array.from({ length: Math.min(CONCURRENCY, tasks.length) }, async () => {
      while (index < tasks.length) {
        const task = tasks[index]
        index += 1
        if (task) await task()
      }
    })
    await Promise.all(workers)
  }

  async function searchAll(sources: OnlineSource[], keyword: string, options: { force?: boolean } = {}) {
    const trimmed = keyword.trim()
    if (!trimmed || !sources.length) return
    const key = searchKey(sources, trimmed)
    if (!options.force) {
      if (activeKey === key && searching.value) return
      const cached = resultCache.get(key)
      if (cached) {
        generation += 1
        abortAll()
        groups.value = cloneGroups(cached)
        searching.value = false
        activeKey = key
        return
      }
    }
    generation += 1
    abortAll()
    activeKey = key
    const current = generation
    groups.value = sources.map((source) => ({
      sourceId: source.id,
      sourceName: source.name,
      items: [],
      hasNext: false,
      loading: true,
      error: '',
    }))
    searching.value = true
    await runPool(groups.value.map((group) => async () => fetchGroup(group, trimmed)))
    if (current === generation) {
      searching.value = false
      cacheGroups()
    }
  }

  async function reload(sources: OnlineSource[], keyword: string) {
    const trimmed = keyword.trim()
    if (!trimmed || !sources.length) return
    resultCache.delete(searchKey(sources, trimmed))
    await searchAll(sources, keyword, { force: true })
  }

  async function retry(sourceId: string, keyword: string) {
    const group = groups.value.find((item) => item.sourceId === sourceId)
    if (!group) return
    await fetchGroup(group, keyword.trim())
    cacheGroups()
  }

  return { groups, searching, searchAll, reload, retry, reset }
}
