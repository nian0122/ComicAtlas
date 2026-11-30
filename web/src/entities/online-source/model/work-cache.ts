import type { OnlineMangaSummary } from './types'

const WORK_CACHE_KEY = 'comicatlas.online.works.v1'
const WORK_CACHE_LIMIT = 40

function readWorkCache(): Record<string, OnlineMangaSummary> {
  if (typeof sessionStorage === 'undefined') return {}
  try {
    return JSON.parse(sessionStorage.getItem(WORK_CACHE_KEY) ?? '{}') as Record<string, OnlineMangaSummary>
  } catch {
    return {}
  }
}

export function readWorkSummary(sourceId: string, workKey: string): OnlineMangaSummary | undefined {
  return readWorkCache()[`${sourceId}:${workKey}`]
}

/** 记住打开过的作品摘要，返回列表或刷新后仍能显示封面与标题。 */
export function rememberWork(sourceId: string, item: OnlineMangaSummary) {
  if (typeof sessionStorage === 'undefined') return
  try {
    const cache = readWorkCache()
    delete cache[`${sourceId}:${item.workKey}`]
    cache[`${sourceId}:${item.workKey}`] = item
    const trimmed = Object.fromEntries(Object.entries(cache).slice(-WORK_CACHE_LIMIT))
    sessionStorage.setItem(WORK_CACHE_KEY, JSON.stringify(trimmed))
  } catch {
    // 会话存储不可用时只影响返回后的封面，不阻塞打开作品。
  }
}
