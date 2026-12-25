import { defineStore } from 'pinia'
import { ref, computed } from 'vue'
import type { MediaItemInfo } from '@/entities/media'
import { getApiErrorMessage } from '@/shared/api/http'
import { createReaderChapterSource } from './chapter-source'
import { localReaderProvider } from './local-provider'
import type { ReaderDataProvider, ReaderProgressValue } from './provider'
import {
  buildStripItems,
  chapterFromResponse,
  type ReaderPosition,
  type ReaderSequenceChapter,
  type ReaderStripItem,
} from './reader-sequence'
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
    supportsMarks = ref(true),
    sequence = ref<ReaderSequenceChapter[]>([]),
    appendState = ref<'idle' | 'loading' | 'failed' | 'empty'>('idle')
  const totalPages = computed(() => pages.value.length)
  const activeMedia = computed(() => pages.value[currentPage.value - 1])
  const activePosition = computed<ReaderPosition | null>(() => {
    const media = activeMedia.value
    if (!media || !chapterId.value) return null
    return { chapterId: chapterId.value, page: currentPage.value, key: `page:${media.id}` }
  })
  const stripItems = computed<ReaderStripItem[]>(() => buildStripItems(sequence.value))
  const tailChapter = computed<ReaderSequenceChapter | undefined>(() => sequence.value.at(-1))
  let provider: ReaderDataProvider = localReaderProvider
  const chapterSource = createReaderChapterSource({
    loadChapter: (chapterIdToLoad) => provider.loadChapter(chapterIdToLoad),
  })
  let generation = 0
  let sequenceGeneration = 0
  let appending: Promise<void> | undefined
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
  function resetSequence() {
    sequence.value = []
    sequenceGeneration += 1
    appending = undefined
    appendState.value = 'idle'
  }
  /** 切换数据来源时丢弃预取，避免本地章节与在线章节互相复用。 */
  function setProvider(next: ReaderDataProvider) {
    if (next === provider) return
    discardPreparedChapter()
    provider = next
    providerKind.value = next.kind
    supportsMarks.value = next.supportsMarks
    chapterSource.clear()
    resetSequence()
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
    resetSequence()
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
      sequence.value = [chapterFromResponse(data)]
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
  function setActivePosition(chapterIdToSet: string, page: number) {
    const chapter = sequence.value.find((item) => item.id === chapterIdToSet)
    if (!chapter) return false
    const target = Math.max(1, Math.min(chapter.pages.length, page))
    if (chapterId.value === chapter.id && currentPage.value === target) return false
    chapterId.value = chapter.id
    chapterTitle.value = chapter.title
    pages.value = chapter.pages
    prevChapterId.value = chapter.previousChapterId
    nextChapterId.value = chapter.nextChapterId
    currentPage.value = target
    return true
  }
  async function ensureNextChapter(force = false) {
    if (appending) return
    if (!force && (appendState.value === 'failed' || appendState.value === 'empty')) return
    const tail = sequence.value.at(-1)
    if (!tail) return
    if (!tail.nextChapterId) {
      appendState.value = 'idle'
      return
    }
    const generationAtStart = sequenceGeneration
    appendState.value = 'loading'
    const pending = (async () => {
      try {
        const next = await chapterSource.resolveAdjacent(tail.nextChapterId!, 1, (chapter) => chapter.items.length > 0)
        if (generationAtStart !== sequenceGeneration) return
        if (!next) {
          appendState.value = 'empty'
          return
        }
        if (!sequence.value.some((chapter) => chapter.id === next.chapter.id)) {
          sequence.value = [...sequence.value, chapterFromResponse(next)]
        }
        appendState.value = 'idle'
      } catch {
        if (generationAtStart === sequenceGeneration) appendState.value = 'failed'
      }
    })()
    appending = pending
    try {
      await pending
    } finally {
      if (appending === pending) appending = undefined
    }
  }
  async function retryNextChapter() {
    appendState.value = 'idle'
    await ensureNextChapter(true)
  }
  async function resolveAdjacentChapter(direction: 1 | -1): Promise<string | null> {
    const index = sequence.value.findIndex((chapter) => chapter.id === chapterId.value)
    if (index < 0) return null
    const neighbor = sequence.value[index + direction]
    if (neighbor?.pages.length) return neighbor.id
    const active = sequence.value[index]!
    const startId = direction > 0 ? active.nextChapterId : active.previousChapterId
    if (!startId) return null
    try {
      const resolved = await chapterSource.resolveAdjacent(startId, direction, (chapter) => chapter.items.length > 0)
      return resolved?.chapter.id ?? null
    } catch {
      // 显式切章失败时沿用现有整章加载，让既有失败/空章节界面接管。
      return startId
    }
  }
  function collapseSequenceToActive() {
    const active = sequence.value.find((chapter) => chapter.id === chapterId.value)
    sequence.value = active ? [active] : []
    sequenceGeneration += 1
    appending = undefined
    appendState.value = 'idle'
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
    sequence,
    stripItems,
    tailChapter,
    activeMedia,
    activePosition,
    appendState,
    setProvider,
    loadChapter,
    prepareChapter,
    discardPreparedChapter,
    restoreProgress,
    saveProgress,
    saveProgressKeepalive,
    goToPage,
    goToMedia,
    setActivePosition,
    ensureNextChapter,
    retryNextChapter,
    resolveAdjacentChapter,
    collapseSequenceToActive,
  }
})
