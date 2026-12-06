import { onlineCoverUrl, onlineSourceApi, type OnlinePageItem } from '@/entities/online-source'
import { createSessionCache } from '@/shared/lib/session-cache'

/** 章节卡只取首张页面图作为代表；多图拼接在空白/透明页上会留下空洞。 */
const PREVIEW_COUNT = 1
/** 章节页请求走来源扩展，控制并发避免一次拖垮来源；进入视口的卡片会排队补图。 */
const MAX_CONCURRENT = 6
const CACHE_TTL_MS = 5 * 60_000

const previewCache = createSessionCache<string, string[]>(CACHE_TTL_MS, 300)
const inflight = new Map<string, Promise<string[]>>()
let active = 0
const waiting: (() => void)[] = []

/**
 * 页面接口给的是可读地址；远程地址继续走来源图片代理，
 * 同源页面地址与 data URL 保持原样。
 */
export function chapterPreviewUrls(sourceId: string, pages: OnlinePageItem[]): string[] {
  const urls: string[] = []
  for (const page of pages) {
    const url = onlineCoverUrl(sourceId, page.url)
    if (url && !urls.includes(url)) urls.push(url)
    if (urls.length >= PREVIEW_COUNT) break
  }
  return urls
}

function previewKey(sourceId: string, workKey: string, chapterKey: string) {
  return [sourceId, workKey, chapterKey].join('\u0000')
}

async function withSlot<T>(task: () => Promise<T>): Promise<T> {
  if (active >= MAX_CONCURRENT) {
    await new Promise<void>((resolve) => waiting.push(resolve))
  }
  active += 1
  try {
    return await task()
  } finally {
    active -= 1
    waiting.shift()?.()
  }
}

/**
 * 只为进入视口的章节卡取首张页面预览：最多 6 个并发，结果按来源/作品/章节缓存 5 分钟。
 * 失败不写缓存，卡片保留章节序号占位，下一次进入视口再试。
 */
export function loadChapterPreview(
  sourceId: string,
  workKey: string,
  chapterKey: string,
  signal?: AbortSignal,
): Promise<string[]> {
  if (!sourceId || !workKey || !chapterKey) return Promise.resolve([])
  const key = previewKey(sourceId, workKey, chapterKey)
  const cached = previewCache.get(key)
  if (cached) return Promise.resolve(cached)
  const running = inflight.get(key)
  if (running) return running

  const task = withSlot(async () => {
    if (signal?.aborted) return []
    try {
      const result = await onlineSourceApi.pages(sourceId, workKey, chapterKey, signal)
      const urls = chapterPreviewUrls(sourceId, result.items)
      previewCache.set(key, urls)
      return urls
    } catch {
      return []
    }
  }).finally(() => inflight.delete(key))
  inflight.set(key, task)
  return task
}
