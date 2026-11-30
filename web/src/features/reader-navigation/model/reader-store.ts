import { defineStore } from 'pinia'
import { ref, computed } from 'vue'
import type { MediaItemInfo } from '@/entities/media'
import { getApiErrorMessage } from '@/shared/api/http'
import { localReaderProvider } from './local-provider'
import type { ReaderDataProvider, ReaderProgressValue } from './provider'
export const useReaderStore = defineStore('cinema-reader', () => {
  const chapterId = ref(''),
    comicId = ref(''),
    chapterTitle = ref(''),
    pages = ref<MediaItemInfo[]>([]),
    currentPage = ref(1),
    prevChapterId = ref<string | null>(null),
    nextChapterId = ref<string | null>(null),
    loading = ref(false),
    error = ref<string | null>(null),
    progressSaveError = ref<string | null>(null),
    progressLoadError = ref<string | null>(null),
    providerKind = ref<'local' | 'online'>('local'),
    supportsMarks = ref(true)
  const totalPages = computed(() => pages.value.length)
  let provider: ReaderDataProvider = localReaderProvider
  let generation = 0
  let prepared:
    | {
        id: string
        expires: number
        timer: ReturnType<typeof setTimeout>
        controller: AbortController
        result: ReturnType<ReaderDataProvider['loadChapter']>
      }
    | undefined
  function discardPreparedChapter() {
    clearTimeout(prepared?.timer)
    prepared?.controller.abort()
    prepared = undefined
  }
  /** 切换数据来源时丢弃预取，避免本地章节与在线章节互相复用。 */
  function setProvider(next: ReaderDataProvider) {
    if (next === provider) return
    discardPreparedChapter()
    provider = next
    providerKind.value = next.kind
    supportsMarks.value = next.supportsMarks
  }
  function prepareChapter(id: string) {
    if (prepared?.id === id && prepared.expires > Date.now()) return prepared.result
    discardPreparedChapter()
    const controller = new AbortController()
    const result = provider.loadChapter(id, AbortSignal.any([controller.signal, AbortSignal.timeout(5000)]))
    const expires = Date.now() + 60_000
    const timer = setTimeout(discardPreparedChapter, 60_000)
    prepared = { id, expires, timer, controller, result }
    return result
  }
  async function loadChapter(id: string) {
    const current = ++generation
    chapterId.value = id
    loading.value = true
    error.value = null
    pages.value = []
    comicId.value = ''
    currentPage.value = 1
    progressSaveError.value = null
    progressLoadError.value = null
    prevChapterId.value = null
    nextChapterId.value = null
    const preparation = prepared?.id === id && prepared.expires > Date.now() ? prepared.result : undefined
    if (preparation) {
      clearTimeout(prepared?.timer)
      prepared = undefined
    } else discardPreparedChapter()
    try {
      let data = preparation ? await preparation.catch(() => undefined) : undefined
      if (current !== generation) return
      data ??= await provider.loadChapter(id)
      if (current !== generation) return
      comicId.value = data.comicId
      chapterTitle.value = data.chapter.title
      pages.value = data.items
      prevChapterId.value = data.previousChapterId
      nextChapterId.value = data.nextChapterId
    } catch (reason) {
      if (current === generation) error.value = getApiErrorMessage(reason, '章节加载失败')
    } finally {
      if (current === generation) loading.value = false
    }
  }
  async function restoreProgress() {
    const current = generation
    progressLoadError.value = null
    try {
      const data = await provider.loadProgress(chapterId.value, comicId.value)
      if (current !== generation || !data) return
      if (data.chapterId !== chapterId.value) return
      if (data.mediaId) {
        if (!goToMedia(data.mediaId)) progressLoadError.value = '记录中的媒体不在当前章节，未覆盖原阅读位置'
        return
      }
      // 在线进度以页码保存；越界时保持首张，由界面提示可重试。
      goToPage(data.pageNumber)
    } catch (reason) {
      if (current === generation) progressLoadError.value = getApiErrorMessage(reason, '阅读位置加载失败')
    }
  }
  /** 完读锚点固定保存末章末页，回翻只改变当前视口，不移动续读书签。 */
  function progressValue(anchor?: Pick<ReaderProgressValue, 'chapterId' | 'mediaId'>): ReaderProgressValue | null {
    const index = anchor ? pages.value.findIndex((media) => media.id === anchor.mediaId) : -1
    const pageIndex = index >= 0 ? index : currentPage.value - 1
    const media = pages.value[pageIndex]
    if (!media) return null
    return {
      comicId: comicId.value,
      chapterId: anchor?.chapterId ?? chapterId.value,
      mediaId: anchor?.mediaId ?? media.id,
      pageNumber: pageIndex + 1,
    }
  }
  async function saveProgress(anchor?: Pick<ReaderProgressValue, 'chapterId' | 'mediaId'>) {
    const value = progressValue(anchor)
    if (!value) throw new Error('没有可保存的阅读位置')
    await provider.saveProgress(value)
  }
  function saveProgressKeepalive(anchor?: Pick<ReaderProgressValue, 'chapterId' | 'mediaId'>) {
    const value = progressValue(anchor)
    if (value) provider.saveProgressKeepalive(value)
  }
  function goToPage(page: number) {
    if (Number.isInteger(page) && page >= 1 && page <= pages.value.length) currentPage.value = page
  }
  function goToMedia(id: string) {
    const index = pages.value.findIndex((media) => media.id === id)
    if (index < 0) return false
    currentPage.value = index + 1
    return true
  }
  return {
    chapterId,
    comicId,
    chapterTitle,
    pages,
    currentPage,
    prevChapterId,
    nextChapterId,
    loading,
    error,
    progressSaveError,
    progressLoadError,
    providerKind,
    supportsMarks,
    totalPages,
    setProvider,
    loadChapter,
    prepareChapter,
    discardPreparedChapter,
    restoreProgress,
    saveProgress,
    saveProgressKeepalive,
    goToPage,
    goToMedia,
  }
})
