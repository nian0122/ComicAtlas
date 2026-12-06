import { computed, getCurrentInstance, onBeforeUnmount, ref } from 'vue'
import {
  onlineSourceApi,
  type OnlineChapter,
  type OnlineChapterState,
  type OnlineMangaDetail,
  type OnlineMangaSummary,
} from '@/entities/online-source'
import { getApiErrorMessage } from '@/shared/api/http'
import { useWorkDownloads } from './use-work-downloads'

/** 一次批量下载/操作的选集上限，与管理端账本保持一致。 */
export const MAX_SELECTED_CHAPTERS = 100

/** 在线作品详情：详情、章节导入状态、已读与书签；下载与目标绑定由 useWorkDownloads 承担。 */
export function useWorkDetail(options: { downloads?: boolean } = {}) {
  const downloads = options.downloads ?? true
  const workSourceId = ref('')
  const selectedWork = ref<OnlineMangaSummary | null>(null)
  const detail = ref<OnlineMangaDetail | null>(null)
  const chapters = ref<OnlineChapter[]>([])
  const detailLoading = ref(false)
  const detailError = ref('')
  const selectedChapters = ref<string[]>([])
  /** 选择模式由模型持有，应用栏才能在同一次选择会话里切换主操作。 */
  const selectionMode = ref(false)
  /** 右侧详情面板当前检查的章节；空值表示面板显示作品资料。 */
  const inspectedChapterKey = ref('')
  const chapterImports = ref<Record<string, string | null>>({})
  const pendingImports = ref<Set<string>>(new Set())
  const chapterStates = ref<Record<string, OnlineChapterState>>({})
  const importLoading = ref<Record<string, boolean>>({})
  const importsLoading = ref(false)
  const importsLoaded = ref(false)
  const importsError = ref('')
  const statesLoading = ref(false)
  const statesError = ref('')
  const stateNotice = ref('')

  let detailGeneration = 0
  let detailController: AbortController | undefined

  const downloadsState = useWorkDownloads({
    workSourceId,
    selectedWork,
    chapters,
    chapterImports,
    pendingImports,
    selectedChapters,
    downloads,
    refreshImports: () => {
      if (selectedWork.value && workSourceId.value) {
        void loadImports(workSourceId.value, selectedWork.value.workKey, detailGeneration)
      }
    },
  })

  const genres = computed(() => detail.value?.genres ?? [])
  const downloadedCount = computed(
    () => chapters.value.filter((chapter) => Boolean(chapterImports.value[chapter.key])).length,
  )
  const readCount = computed(
    () => chapters.value.filter((chapter) => Boolean(chapterStates.value[chapter.key]?.read)).length,
  )
  const bookmarkedCount = computed(
    () => chapters.value.filter((chapter) => Boolean(chapterStates.value[chapter.key]?.bookmarked)).length,
  )
  const pendingMarkRead = ref<{ chapterKey: string; count: number } | null>(null)

  function closeWork() {
    detailGeneration += 1
    detailController?.abort()
    selectedWork.value = null
    workSourceId.value = ''
    selectedChapters.value = []
    selectionMode.value = false
    chapterImports.value = {}
    pendingImports.value = new Set()
    chapterStates.value = {}
    pendingMarkRead.value = null
    importLoading.value = {}
    importsLoading.value = false
    importsLoaded.value = false
    importsError.value = ''
    statesLoading.value = false
    statesError.value = ''
    stateNotice.value = ''
    downloadsState.reset()
    detail.value = null
    chapters.value = []
    detailLoading.value = false
    detailError.value = ''
    inspectedChapterKey.value = ''
  }

  function inspectChapter(chapterKey: string) {
    inspectedChapterKey.value = chapterKey
  }

  function clearInspection() {
    inspectedChapterKey.value = ''
  }

  async function loadImports(sourceId: string, workKey: string, generation: number) {
    importsLoading.value = true
    importsError.value = ''
    try {
      const result = await onlineSourceApi.imports(sourceId, workKey)
      if (generation !== detailGeneration) return
      const next: Record<string, string | null> = {}
      for (const item of result.items) next[item.chapterKey] = item.chapterId
      for (const chapter of chapters.value) {
        if (!(chapter.key in next)) next[chapter.key] = null
      }
      chapterImports.value = { ...chapterImports.value, ...next }
      importsLoaded.value = true
    } catch (error) {
      if (generation !== detailGeneration) return
      importsError.value = getApiErrorMessage(error, '章节状态读取失败')
    } finally {
      if (generation === detailGeneration) importsLoading.value = false
    }
  }

  async function openWork(sourceId: string, item: OnlineMangaSummary) {
    const generation = (detailGeneration += 1)
    detailController?.abort()
    const controller = new AbortController()
    detailController = controller
    // 刷新同一部作品时保留正在检查的章节；切换到另一部作品才收起检查器。
    if (workSourceId.value !== sourceId || selectedWork.value?.workKey !== item.workKey) {
      inspectedChapterKey.value = ''
      pendingMarkRead.value = null
    }
    workSourceId.value = sourceId
    selectedWork.value = item
    detail.value = null
    chapters.value = []
    selectedChapters.value = []
    selectionMode.value = false
    chapterImports.value = {}
    pendingImports.value = new Set()
    chapterStates.value = {}
    importLoading.value = {}
    importsLoading.value = false
    importsLoaded.value = false
    importsError.value = ''
    statesLoading.value = false
    statesError.value = ''
    stateNotice.value = ''
    detailError.value = ''
    detailLoading.value = true
    downloadsState.reset()
    void downloadsState.loadBinding(sourceId, item.workKey)
    const importsRequest = downloads ? onlineSourceApi.imports(sourceId, item.workKey, controller.signal) : null
    if (importsRequest) {
      importsLoading.value = true
      void importsRequest.catch(() => undefined)
    } else {
      importsLoaded.value = true
      importsLoading.value = false
    }
    void loadStates(sourceId, item.workKey, generation, controller.signal)
    try {
      const [nextDetail, nextChapters] = await Promise.all([
        onlineSourceApi.detail(sourceId, item.workKey, controller.signal),
        onlineSourceApi.chapters(sourceId, item.workKey, controller.signal),
      ])
      if (generation !== detailGeneration) return
      detail.value = nextDetail
      chapters.value = nextChapters
    } catch (error) {
      if (generation !== detailGeneration || controller.signal.aborted) return
      detailError.value = getApiErrorMessage(error, '作品详情读取失败')
    } finally {
      if (generation === detailGeneration) detailLoading.value = false
    }
    if (!importsRequest) return
    try {
      const result = await importsRequest
      if (generation !== detailGeneration) return
      const next: Record<string, string | null> = {}
      for (const chapter of chapters.value) next[chapter.key] = null
      for (const item of result.items) next[item.chapterKey] = item.chapterId
      chapterImports.value = { ...chapterImports.value, ...next }
      importsLoaded.value = true
    } catch (error) {
      if (generation !== detailGeneration || controller.signal.aborted) return
      importsError.value = getApiErrorMessage(error, '章节状态读取失败')
    } finally {
      if (generation === detailGeneration) importsLoading.value = false
    }
  }

  function retryDetail() {
    if (selectedWork.value && workSourceId.value) void openWork(workSourceId.value, selectedWork.value)
  }

  function applyChapterStates(items: OnlineChapterState[]) {
    const next: Record<string, OnlineChapterState> = {}
    for (const item of items) next[item.chapterKey] = item
    chapterStates.value = next
  }

  async function loadStates(sourceId: string, workKey: string, generation: number, signal?: AbortSignal) {
    statesLoading.value = true
    statesError.value = ''
    try {
      const result = await onlineSourceApi.states(sourceId, workKey, signal)
      if (generation !== detailGeneration) return
      applyChapterStates(result.items)
    } catch (error) {
      if (generation !== detailGeneration || signal?.aborted) return
      statesError.value = getApiErrorMessage(error, '已读与书签读取失败')
    } finally {
      if (generation === detailGeneration) statesLoading.value = false
    }
  }

  function retryStates() {
    if (selectedWork.value && workSourceId.value) {
      void loadStates(workSourceId.value, selectedWork.value.workKey, detailGeneration, detailController?.signal)
    }
  }

  function retryImports() {
    if (selectedWork.value && workSourceId.value) {
      return loadImports(workSourceId.value, selectedWork.value.workKey, detailGeneration)
    }
    return Promise.resolve()
  }

  function toggleChapter(key: string) {
    if (selectedChapters.value.includes(key)) {
      selectedChapters.value = selectedChapters.value.filter((current) => current !== key)
      return
    }
    if (selectedChapters.value.length >= MAX_SELECTED_CHAPTERS) {
      stateNotice.value = `一次最多选择 ${MAX_SELECTED_CHAPTERS} 章`
      return
    }
    selectedChapters.value = [...selectedChapters.value, key]
  }

  async function loadChapterStatus(chapterKey: string) {
    if (!downloads) return
    if (!selectedWork.value || chapterKey in chapterImports.value || importLoading.value[chapterKey]) return
    const sourceId = workSourceId.value
    const workKey = selectedWork.value.workKey
    importLoading.value = { ...importLoading.value, [chapterKey]: true }
    try {
      const status = await onlineSourceApi.importStatus(sourceId, workKey, chapterKey)
      chapterImports.value = { ...chapterImports.value, [chapterKey]: status.chapterId }
    } catch {
      chapterImports.value = { ...chapterImports.value, [chapterKey]: null }
    } finally {
      const pending = { ...importLoading.value }
      delete pending[chapterKey]
      importLoading.value = pending
    }
  }

  function chapterState(chapterKey: string): OnlineChapterState {
    return chapterStates.value[chapterKey] ?? { chapterKey, read: false, bookmarked: false }
  }

  async function toggleRead(chapterKey: string) {
    const previous = chapterStates.value
    const current = chapterState(chapterKey)
    const value = !current.read
    chapterStates.value = { ...previous, [chapterKey]: { ...current, read: value } }
    stateNotice.value = ''
    try {
      const saved = await onlineSourceApi.setRead(
        workSourceId.value,
        selectedWork.value?.workKey ?? '',
        chapterKey,
        value,
      )
      chapterStates.value = { ...chapterStates.value, [chapterKey]: saved }
      stateNotice.value = value ? '已标记为已读' : '已取消已读'
    } catch (error) {
      chapterStates.value = previous
      stateNotice.value = getApiErrorMessage(error, '已读状态更新失败')
    }
  }

  async function toggleBookmarked(chapterKey: string) {
    const previous = chapterStates.value
    const current = chapterState(chapterKey)
    const value = !current.bookmarked
    chapterStates.value = { ...previous, [chapterKey]: { ...current, bookmarked: value } }
    stateNotice.value = ''
    try {
      const saved = await onlineSourceApi.setBookmarked(
        workSourceId.value,
        selectedWork.value?.workKey ?? '',
        chapterKey,
        value,
      )
      chapterStates.value = { ...chapterStates.value, [chapterKey]: saved }
      stateNotice.value = value ? '已添加书签' : '已移除书签'
    } catch (error) {
      chapterStates.value = previous
      stateNotice.value = getApiErrorMessage(error, '书签更新失败')
    }
  }

  /** 批量已读前先确认范围；真正提交仍复用 markPreviousRead。 */
  function requestMarkPreviousRead(chapterKey: string) {
    if (!downloads) return
    const index = chapters.value.findIndex((chapter) => chapter.key === chapterKey)
    if (index < 0) return
    const count = chapters.value.slice(0, index).filter((chapter) => !chapterStates.value[chapter.key]?.read).length
    if (!count) {
      stateNotice.value = '之前的章节都已是已读'
      return
    }
    pendingMarkRead.value = { chapterKey, count }
  }

  async function confirmMarkPreviousRead() {
    const pending = pendingMarkRead.value
    pendingMarkRead.value = null
    if (pending) await markPreviousRead(pending.chapterKey)
  }

  function cancelMarkPreviousRead() {
    pendingMarkRead.value = null
  }

  async function markPreviousRead(chapterKey: string) {
    if (!downloads) return
    const work = selectedWork.value
    if (!work) return
    const index = chapters.value.findIndex((chapter) => chapter.key === chapterKey)
    if (index < 0) return
    const keys = chapters.value
      .slice(0, index)
      .filter((chapter) => !chapterStates.value[chapter.key]?.read)
      .map((chapter) => chapter.key)
    if (!keys.length) {
      stateNotice.value = '之前的章节都已是已读'
      return
    }
    const next = { ...chapterStates.value }
    for (const key of keys) next[key] = { ...chapterState(key), read: true }
    chapterStates.value = next
    stateNotice.value = ''
    try {
      // 后端单次批量上限 1000；长作品按顺序分块，避免一次请求被拒绝。
      for (let index = 0; index < keys.length; index += 1000) {
        const result = await onlineSourceApi.markRead(workSourceId.value, work.workKey, keys.slice(index, index + 1000))
        applyChapterStates(result.items)
      }
      stateNotice.value = `已标记 ${keys.length} 章为已读`
    } catch (error) {
      stateNotice.value = getApiErrorMessage(error, '批量标记已读失败')
    }
  }

  if (getCurrentInstance()) {
    onBeforeUnmount(() => {
      detailGeneration += 1
      detailController?.abort()
    })
  }

  return {
    workSourceId,
    selectedWork,
    detail,
    chapters,
    detailLoading,
    detailError,
    selectedChapters,
    selectionMode,
    inspectedChapterKey,
    chapterImports,
    pendingImports,
    chapterStates,
    importLoading,
    importsLoading,
    importsLoaded,
    importsError,
    statesLoading,
    statesError,
    stateNotice,
    downloadedCount,
    readCount,
    bookmarkedCount,
    genres,
    openWork,
    closeWork,
    retryDetail,
    retryImports,
    retryStates,
    toggleChapter,
    inspectChapter,
    clearInspection,
    loadChapterStatus,
    toggleRead,
    toggleBookmarked,
    pendingMarkRead,
    requestMarkPreviousRead,
    confirmMarkPreviousRead,
    cancelMarkPreviousRead,
    markPreviousRead,
    ...downloadsState,
  }
}

export type WorkDetailModel = ReturnType<typeof useWorkDetail>
