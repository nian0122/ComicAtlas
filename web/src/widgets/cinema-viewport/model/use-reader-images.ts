import { reactive, ref } from 'vue'
import type { MediaItemInfo } from '@/entities/media'
import type { ReaderQuality } from '@/features/reader-navigation'
import { prefetchImages } from '@/shared/lib/prefetch-images'
import { canUpgradeImage, highQualityImageUrl, readerPageSource } from './reader-image-source'

export interface ReaderImageRequest {
  source: string
  state: 'loading' | 'loaded' | 'failed'
}

/**
 * 阅读器图片缓存：按页索引保存当前 DOM 需要的地址，负责轻量/高清回退、
 * 当页高清升级和邻页预取的在途登记。可见窗口的计算留给各阶段组件。
 */
export function useReaderImages(options: {
  pages: () => MediaItemInfo[]
  quality: () => ReaderQuality
  preparedImage?: () => { source: string; url: string } | undefined
}) {
  const images = reactive(new Map<number, ReaderImageRequest>())
  /** 已结算的地址按页保留：虚拟列表复用视口时不必重新经历占位与解码。 */
  const settled = new Map<number, { source: string; state: ReaderImageRequest['state'] }>()
  const highQualityPages = reactive(new Set<string>())
  const preloadsInFlight = new Set<ReaderImageRequest>()
  const prefetched = new Set<number>()
  let prefetchController: AbortController | undefined
  let prefetchTimer: ReturnType<typeof setTimeout> | undefined
  const prefetchQueue: string[] = []
  const notice = ref('')
  let noticeTimer: ReturnType<typeof setTimeout> | undefined

  function start(index: number, background = false) {
    const page = options.pages()[index]
    if (!page || page.mediaType !== 'image' || images.has(index)) return false
    const source = readerPageSource(page, options.quality())
    const prepared = options.preparedImage?.()
    const resolved = prepared?.source === source ? prepared.url : source
    const remembered = settled.get(index)
    images.set(index, {
      source: resolved,
      state: remembered?.source === resolved ? remembered.state : 'loading',
    })
    const request = images.get(index)!
    if (background && source) preloadsInFlight.add(request)
    if (!source) request.state = 'failed'
    return Boolean(source)
  }

  function settle(index: number, source: string | undefined, loaded: boolean) {
    const request = images.get(index)
    if (!request || request.source !== source) return
    request.state = loaded ? 'loaded' : 'failed'
    settled.set(index, { source: request.source, state: request.state })
    preloadsInFlight.delete(request)
  }

  function isLoaded(index: number) {
    return images.get(index)?.state === 'loaded'
  }

  function prune(retained: (index: number) => boolean) {
    for (const [index, request] of images) {
      if (!retained(index)) {
        images.delete(index)
        preloadsInFlight.delete(request)
      }
    }
  }

  function overlaySource(page: MediaItemInfo) {
    if (options.quality() !== 'lq' || !highQualityPages.has(page.id)) return null
    return highQualityImageUrl(page)
  }

  function showNotice(message: string) {
    notice.value = message
    clearTimeout(noticeTimer)
    noticeTimer = setTimeout(() => (notice.value = ''), 1800)
  }

  function upgrade(page: MediaItemInfo, target?: Event | EventTarget | null) {
    if (page.mediaType !== 'image' || options.quality() !== 'lq' || highQualityPages.has(page.id)) return
    const element = target instanceof Event ? target.target : target
    if (element instanceof Element && element.closest('button,a,input,video')) return
    if (!canUpgradeImage(page)) {
      showNotice(highQualityImageUrl(page) ? '该页已是高清原件' : '该页没有高清原件，继续使用轻量图')
      return
    }
    highQualityPages.add(page.id)
    showNotice('正在加载此页高清')
  }

  function confirmHighQuality(page: MediaItemInfo) {
    if (highQualityPages.has(page.id)) showNotice('已切换此页高清')
  }

  function dropHighQuality(page: MediaItemInfo) {
    highQualityPages.delete(page.id)
    showNotice('高清加载失败，已回到轻量图')
  }

  /**
   * 从 fromIndex 起把窗口内尚未登记的图片页真正取进 HTTP 缓存。
   * 虚拟列表只渲染缓冲区内的页，离开缓冲区后即使登记了也不会发请求，这里补上。
   */
  function prefetch(fromIndex: number, ahead = 8, concurrency = 4) {
    prefetchController ??= new AbortController()
    const list = options.pages()
    const quality = options.quality()
    const start = Math.max(0, fromIndex)
    const end = Math.min(list.length, start + ahead)
    for (let index = start; index < end; index += 1) {
      const page = list[index]
      if (!page || page.mediaType !== 'image' || prefetched.has(index)) continue
      const source = readerPageSource(page, quality)
      if (!source) continue
      prefetched.add(index)
      prefetchQueue.push(source)
    }
    // 让当前可见页的 img 先发起请求，再在下一个宏任务补取前方窗口，避免预取抢占目标页。
    if (!prefetchQueue.length || prefetchTimer !== undefined) return
    prefetchTimer = setTimeout(() => {
      prefetchTimer = undefined
      const urls = prefetchQueue.splice(0)
      if (urls.length) void prefetchImages(urls, concurrency, prefetchController!.signal).catch(() => undefined)
    }, 0)
  }

  function clear() {
    images.clear()
    settled.clear()
    preloadsInFlight.clear()
    prefetchController?.abort()
    prefetchController = undefined
    if (prefetchTimer !== undefined) clearTimeout(prefetchTimer)
    prefetchTimer = undefined
    prefetchQueue.length = 0
    prefetched.clear()
  }

  function dispose() {
    clearTimeout(noticeTimer)
    clear()
  }

  return {
    images,
    highQualityPages,
    preloadsInFlight,
    notice,
    start,
    settle,
    isLoaded,
    prune,
    prefetch,
    overlaySource,
    upgrade,
    confirmHighQuality,
    dropHighQuality,
    clear,
    dispose,
  }
}
