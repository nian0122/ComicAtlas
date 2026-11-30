import { ref, watch, type Ref } from 'vue'
import type { ReaderQuality, useReaderStore } from '@/features/reader-navigation'
import { prefetchImages } from '@/shared/lib/prefetch-images'
import { readerPageSource } from '@/widgets/cinema-viewport'

type ReaderStore = ReturnType<typeof useReaderStore>

export type PreparedImage = { chapterId: string; source: string; url: string }

/** 下一章首图预取：只准备图片，失败时由正常加载流程接管。 */
export function useReaderPreload(store: ReaderStore, ready: Ref<boolean>, quality: Ref<ReaderQuality>) {
  const activeImage = ref<PreparedImage>()
  const previewImage = ref<string>()
  const preparingNext = ref(false)
  let nextImage: PreparedImage | undefined
  let nextImageTimer: ReturnType<typeof setTimeout> | undefined
  let preparation: AbortController | undefined
  let attemptedChapter: string | undefined

  function clearNextImage() {
    clearTimeout(nextImageTimer)
    if (nextImage) URL.revokeObjectURL(nextImage.url)
    nextImage = undefined
    previewImage.value = undefined
  }
  function stopPreparing() {
    preparation?.abort()
    preparation = undefined
    preparingNext.value = false
    attemptedChapter = undefined
    clearNextImage()
  }
  async function prepareNext() {
    const id = store.nextChapterId
    if (!ready.value || !id || attemptedChapter === id) return
    attemptedChapter = id
    const controller = new AbortController()
    preparation = controller
    preparingNext.value = true
    const signal = AbortSignal.any([controller.signal, AbortSignal.timeout(5000)])
    try {
      const chapter = await store.prepareChapter(id)
      const first = chapter.items[0]
      if (signal.aborted || first?.mediaType !== 'image') return
      const source = readerPageSource(first, quality.value)
      if (!source) return
      const response = await fetch(source, { signal, priority: 'low' })
      const maxBytes = 16 * 1024 * 1024
      if (!response.ok || Number(response.headers.get('Content-Length')) > maxBytes) {
        await response.body?.cancel()
        return
      }
      const image = await response.blob()
      if (signal.aborted || image.size > maxBytes) return
      const url = URL.createObjectURL(image)
      const preview = new Image()
      preview.src = url
      try {
        await preview.decode()
      } catch {
        URL.revokeObjectURL(url)
        return
      }
      if (signal.aborted) {
        URL.revokeObjectURL(url)
        return
      }
      nextImage = { chapterId: id, source, url }
      previewImage.value = url
      nextImageTimer = setTimeout(clearNextImage, 60_000)
      // 只预热下一章第 2、3 页的 HTTP 缓存，不再另存 blob。
      const targets = chapter.items
        .slice(1, 3)
        .filter((item) => item.mediaType === 'image')
        .map((item) => readerPageSource(item, quality.value))
        .filter((value) => Boolean(value))
      if (targets.length) void prefetchImages(targets, 2, signal).catch(() => undefined)
    } catch {
      // 后台准备失败时，用户打开章节后走正常加载流程。
    } finally {
      if (preparation === controller) {
        preparation = undefined
        preparingNext.value = false
      }
    }
  }
  watch(quality, () => {
    stopPreparing()
    previewImage.value = undefined
    if (activeImage.value) URL.revokeObjectURL(activeImage.value.url)
    activeImage.value = undefined
  })

  /** 进入章节时把已预取且章号匹配的图片提升为当前画面。 */
  function takePrepared(chapterId: string) {
    if (nextImage?.chapterId === chapterId) {
      activeImage.value = nextImage
      nextImage = undefined
    }
  }
  function releaseActiveIfDifferent(chapterId: string) {
    if (activeImage.value && activeImage.value.chapterId !== chapterId) {
      URL.revokeObjectURL(activeImage.value.url)
      activeImage.value = undefined
    }
  }
  function clearPreview() {
    previewImage.value = undefined
  }
  function dispose() {
    stopPreparing()
    if (activeImage.value) URL.revokeObjectURL(activeImage.value.url)
    activeImage.value = undefined
  }

  return {
    activeImage,
    previewImage,
    preparingNext,
    prepareNext,
    stopPreparing,
    takePrepared,
    releaseActiveIfDifferent,
    clearPreview,
    dispose,
  }
}
