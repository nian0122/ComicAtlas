import { computed, getCurrentInstance, onBeforeUnmount, ref, type Ref } from 'vue'
import {
  onlineSourceApi,
  type OnlineChapter,
  type OnlineMangaSummary,
  type OnlineWorkBinding,
} from '@/entities/online-source'
import { comicApi, type ComicListVO } from '@/entities/comic'
import { taskApi, type Task, type TaskStatus } from '@/entities/task'
import { getApiErrorMessage } from '@/shared/api/http'
import { randomUUID } from '@/shared/lib/uuid'

export interface WorkDownloadsDeps {
  workSourceId: Ref<string>
  selectedWork: Ref<OnlineMangaSummary | null>
  chapters: Ref<OnlineChapter[]>
  chapterImports: Ref<Record<string, string | null>>
  pendingImports: Ref<Set<string>>
  selectedChapters: Ref<string[]>
  downloads: boolean
  refreshImports?: () => void
}

export interface DownloadTaskState {
  status: TaskStatus
  completedCount: number
  totalCount: number | null
  errorCode: string | null
  failureMessage: string | null
}

/** 在线作品下载：导入目标绑定、目标选择与按阅读顺序提交下载任务。 */
export function useWorkDownloads(deps: WorkDownloadsDeps) {
  const binding = ref<OnlineWorkBinding | null>(null)
  const bindingError = ref('')
  const pendingTarget = ref<OnlineWorkBinding | null>(null)
  const targetPickerOpen = ref(false)
  const targetMode = ref<'new' | 'existing'>('new')
  const targetKeyword = ref('')
  const targetResults = ref<ComicListVO[]>([])
  const targetSelected = ref<ComicListVO | null>(null)
  const targetSearching = ref(false)
  const targetError = ref('')
  const pendingKeys = ref<string[]>([])
  const downloading = ref(false)
  const downloadProgress = ref({ done: 0, total: 0 })
  const downloadNotice = ref('')
  const downloadError = ref('')
  const submittedTaskId = ref('')
  const taskByChapter = ref<Record<string, string>>({})
  const taskStates = ref<Record<string, DownloadTaskState>>({})
  const pendingBatch = ref<{ keys: string[]; targetComicId: string; targetTitle: string } | null>(null)
  const batchConfirmOpen = computed(() => Boolean(pendingBatch.value))
  const batchConfirmCount = computed(() => pendingBatch.value?.keys.length ?? 0)
  const batchConfirmTarget = computed(() => pendingBatch.value?.targetTitle ?? '')
  let pollTimer: ReturnType<typeof setInterval> | undefined
  let polling = false
  let generation = 0

  const activeBinding = computed(() => binding.value ?? pendingTarget.value)
  const undownloadedChapters = computed(() =>
    deps.chapters.value.filter(
      (chapter) =>
        !deps.chapterImports.value[chapter.key] &&
        !deps.pendingImports.value.has(chapter.key) &&
        !taskStates.value[chapter.key],
    ),
  )
  const downloadQueue = computed(() =>
    deps.chapters.value
      .filter((chapter) => taskStates.value[chapter.key])
      .map((chapter) => ({ chapterKey: chapter.key, title: chapter.title, state: taskStates.value[chapter.key]! })),
  )

  function chapterTitle(chapterKey: string) {
    return deps.chapters.value.find((chapter) => chapter.key === chapterKey)?.title || chapterKey
  }

  function clearPending(chapterKey: string) {
    const next = new Set(deps.pendingImports.value)
    next.delete(chapterKey)
    deps.pendingImports.value = next
  }

  function markPending(chapterKey: string) {
    const next = new Set(deps.pendingImports.value)
    next.add(chapterKey)
    deps.pendingImports.value = next
  }

  function removeTask(chapterKey: string) {
    const nextTasks = { ...taskByChapter.value }
    delete nextTasks[chapterKey]
    taskByChapter.value = nextTasks
    const nextStates = { ...taskStates.value }
    delete nextStates[chapterKey]
    taskStates.value = nextStates
  }

  function stopPolling() {
    if (pollTimer !== undefined) {
      clearInterval(pollTimer)
      pollTimer = undefined
    }
    polling = false
  }

  function startPolling() {
    if (pollTimer !== undefined) return
    pollTimer = setInterval(() => {
      void pollTasks()
    }, 1500)
    void pollTasks()
  }

  const activeStatuses: TaskStatus[] = ['queued', 'running', 'cancelling']

  function hasActiveTasks(): boolean {
    return Object.keys(taskByChapter.value).some((chapterKey) => {
      const status = taskStates.value[chapterKey]?.status
      return status !== undefined && activeStatuses.includes(status)
    })
  }

  async function fetchActiveTasks(): Promise<Task[]> {
    const tasks: Task[] = []
    const keyword = deps.selectedWork.value?.workKey ?? ''
    for (const status of activeStatuses) {
      let page = 1
      while (page <= 3) {
        const result = await taskApi.list({
          type: 'online_download',
          status,
          page,
          pageSize: 100,
          oldest: true,
          keyword,
        })
        tasks.push(...result.items)
        if (result.items.length < 100 || page * 100 >= result.total) break
        page += 1
      }
    }
    return tasks
  }

  async function pollTasks() {
    if (polling || (typeof document !== 'undefined' && document.hidden)) return
    const entries = Object.entries(taskByChapter.value)
    if (!entries.length) {
      stopPolling()
      return
    }
    const chapterByTask = new Map(entries.map(([chapterKey, taskId]) => [taskId, chapterKey]))
    const current = generation
    polling = true
    try {
      const items = await fetchActiveTasks()
      if (current !== generation) return
      let refreshed = false
      for (const task of items) {
        const chapterKey = chapterByTask.get(task.id)
        if (!chapterKey) continue
        if (task.status === 'succeeded') {
          removeTask(chapterKey)
          clearPending(chapterKey)
          refreshed = true
          continue
        }
        if (task.status === 'failed' || task.status === 'cancelled') clearPending(chapterKey)
        taskStates.value = {
          ...taskStates.value,
          [chapterKey]: {
            status: task.status,
            completedCount: task.completedCount,
            totalCount: task.totalCount,
            errorCode: task.errorCode,
            failureMessage: task.failure?.message ?? null,
          },
        }
        if (task.status === 'failed') {
          downloadError.value = `${chapterTitle(chapterKey)} 下载失败${task.failure?.message ? `：${task.failure.message}` : ''}`
        }
      }
      if (refreshed) deps.refreshImports?.()
      if (!hasActiveTasks()) stopPolling()
    } catch {
      // 轮询失败时保留现有状态，等待下一次刷新。
    } finally {
      polling = false
    }
  }

  async function pauseTask(chapterKey: string) {
    const taskId = taskByChapter.value[chapterKey]
    if (!taskId) return
    try {
      await taskApi.cancel(taskId)
      await pollTasks()
    } catch (error) {
      downloadError.value = getApiErrorMessage(error, `${chapterTitle(chapterKey)} 暂停失败`)
    }
  }

  async function resumeTask(chapterKey: string) {
    const taskId = taskByChapter.value[chapterKey]
    if (!taskId) return
    try {
      await taskApi.retry(taskId)
      const current = taskStates.value[chapterKey]
      taskStates.value = {
        ...taskStates.value,
        [chapterKey]: {
          status: 'queued',
          completedCount: 0,
          totalCount: current?.totalCount ?? null,
          errorCode: null,
          failureMessage: null,
        },
      }
      markPending(chapterKey)
      startPolling()
    } catch (error) {
      downloadError.value = getApiErrorMessage(error, `${chapterTitle(chapterKey)} 继续失败`)
    }
  }

  function reset() {
    generation += 1
    stopPolling()
    pendingBatch.value = null
    binding.value = null
    bindingError.value = ''
    pendingTarget.value = null
    pendingKeys.value = []
    closeTargetPicker()
    downloading.value = false
    downloadProgress.value = { done: 0, total: 0 }
    downloadNotice.value = ''
    downloadError.value = ''
    submittedTaskId.value = ''
    taskByChapter.value = {}
    taskStates.value = {}
  }

  async function loadBinding(sourceId: string, workKey: string) {
    binding.value = null
    bindingError.value = ''
    try {
      const value = await onlineSourceApi.binding(sourceId, workKey)
      if (deps.workSourceId.value !== sourceId || deps.selectedWork.value?.workKey !== workKey) return
      binding.value = value
    } catch (error) {
      if (deps.workSourceId.value !== sourceId || deps.selectedWork.value?.workKey !== workKey) return
      bindingError.value = getApiErrorMessage(error, '读取导入目标失败，可重新打开作品重试')
    }
  }

  function openTargetPicker(keys: string[]) {
    if (!deps.selectedWork.value || !keys.length) return
    pendingKeys.value = keys
    targetPickerOpen.value = true
    targetMode.value = 'new'
    targetKeyword.value = ''
    targetResults.value = []
    targetSelected.value = null
    targetError.value = ''
  }

  function closeTargetPicker() {
    targetPickerOpen.value = false
    targetResults.value = []
    targetSelected.value = null
    targetError.value = ''
    pendingKeys.value = []
  }

  function chooseTargetMode(mode: 'new' | 'existing') {
    targetMode.value = mode
    targetError.value = ''
  }

  async function searchTargets() {
    const keyword = targetKeyword.value.trim()
    if (!keyword || targetSearching.value) return
    targetSearching.value = true
    targetError.value = ''
    targetResults.value = []
    targetSelected.value = null
    try {
      const page = await comicApi.list({ keyword, page: 1, pageSize: 10 })
      targetResults.value = page.items
      if (!page.items.length) targetError.value = '没有匹配的本地作品'
    } catch (error) {
      targetError.value = getApiErrorMessage(error, '本地作品搜索失败')
    } finally {
      targetSearching.value = false
    }
  }

  function selectTarget(comic: ComicListVO) {
    targetSelected.value = comic
    targetError.value = ''
  }

  async function confirmTarget() {
    if (targetMode.value === 'existing') {
      if (!targetSelected.value) {
        targetError.value = '请先选择要追加的本地作品'
        return
      }
      pendingTarget.value = { comicId: targetSelected.value.id, title: targetSelected.value.title }
    } else {
      pendingTarget.value = null
    }
    targetPickerOpen.value = false
    const keys = pendingKeys.value
    await submitDownloads(keys, activeBinding.value?.comicId)
  }

  function downloadChapter(chapterKey: string) {
    if (!deps.downloads) return
    if (downloading.value || deps.chapterImports.value[chapterKey] || deps.pendingImports.value.has(chapterKey)) return
    if (!activeBinding.value) {
      openTargetPicker([chapterKey])
      return
    }
    void submitDownloads([chapterKey], activeBinding.value.comicId)
  }

  /** 已绑定作品批量下载前先确认目标与章节数；未绑定仍走目标选择。 */
  function requestBatchDownload(keys: string[]) {
    const binding = activeBinding.value
    if (!deps.downloads || !keys.length || downloading.value) return
    if (!binding) {
      openTargetPicker(keys)
      return
    }
    pendingBatch.value = {
      keys: [...keys],
      targetComicId: binding.comicId,
      targetTitle: binding.title || '已绑定作品',
    }
  }

  async function downloadSelected() {
    if (!deps.downloads || downloading.value) return
    const keys = deps.selectedChapters.value.filter(
      (key) => !deps.chapterImports.value[key] && !deps.pendingImports.value.has(key) && !taskStates.value[key],
    )
    if (!keys.length) return
    requestBatchDownload(keys)
  }

  async function downloadUndownloaded() {
    if (!deps.downloads || downloading.value) return
    const keys = undownloadedChapters.value.map((chapter) => chapter.key)
    if (!keys.length) return
    requestBatchDownload(keys)
  }

  async function confirmPendingBatch() {
    const batch = pendingBatch.value
    pendingBatch.value = null
    if (!batch) return
    await submitDownloads(batch.keys, batch.targetComicId)
  }

  function cancelPendingBatch() {
    pendingBatch.value = null
  }

  /** 按章节列表顺序提交，任务引擎按创建顺序执行，保持批内阅读顺序。 */
  async function submitDownloads(keys: string[], targetComicId?: string) {
    const work = deps.selectedWork.value
    if (!work || !keys.length || downloading.value) return
    downloading.value = true
    downloadError.value = ''
    downloadNotice.value = ''
    submittedTaskId.value = ''
    const tasks: string[] = []
    const failures: string[] = []
    let imported = 0
    const order = new Map(deps.chapters.value.map((chapter, index) => [chapter.key, index]))
    const chapterKeys = [...keys].sort((left, right) => (order.get(left) ?? 0) - (order.get(right) ?? 0))
    downloadProgress.value = { done: 0, total: chapterKeys.length }
    const submitted: string[] = []
    try {
      for (const chapterKey of chapterKeys) {
        try {
          const result = await onlineSourceApi.download(
            deps.workSourceId.value,
            work.workKey,
            chapterKey,
            randomUUID(),
            targetComicId,
          )
          if (result.chapterId) {
            deps.chapterImports.value = { ...deps.chapterImports.value, [chapterKey]: result.chapterId }
            imported += 1
          } else if (result.taskId) {
            tasks.push(result.taskId)
            taskByChapter.value = { ...taskByChapter.value, [chapterKey]: result.taskId }
            taskStates.value = {
              ...taskStates.value,
              [chapterKey]: {
                status: 'queued',
                completedCount: 0,
                totalCount: null,
                errorCode: null,
                failureMessage: null,
              },
            }
            markPending(chapterKey)
          }
          submitted.push(chapterKey)
        } catch (error) {
          failures.push(getApiErrorMessage(error, `${chapterTitle(chapterKey)} 保存失败`))
        } finally {
          downloadProgress.value = { ...downloadProgress.value, done: downloadProgress.value.done + 1 }
        }
      }
      if (submitted.length) {
        deps.selectedChapters.value = deps.selectedChapters.value.filter((key) => !submitted.includes(key))
      }
      const parts: string[] = []
      if (imported) parts.push(`已保存 ${imported} 章`)
      if (tasks.length) parts.push(`已提交 ${tasks.length} 个下载任务`)
      if (failures.length) parts.push(`${failures.length} 章提交失败`)
      downloadNotice.value = parts.join('，')
      downloadError.value = failures.join('；')
      submittedTaskId.value = tasks[0] ?? ''
      if (tasks.length) startPolling()
    } finally {
      downloading.value = false
      pendingKeys.value = []
    }
  }

  if (getCurrentInstance()) onBeforeUnmount(stopPolling)

  return {
    binding,
    bindingError,
    activeBinding,
    pendingBatch,
    batchConfirmOpen,
    batchConfirmCount,
    batchConfirmTarget,
    confirmPendingBatch,
    cancelPendingBatch,
    pendingTarget,
    targetPickerOpen,
    targetMode,
    targetKeyword,
    targetResults,
    targetSelected,
    targetSearching,
    targetError,
    downloading,
    downloadProgress,
    downloadNotice,
    downloadError,
    submittedTaskId,
    taskByChapter,
    taskStates,
    downloadQueue,
    undownloadedChapters,
    pauseTask,
    resumeTask,
    reset,
    loadBinding,
    openTargetPicker,
    closeTargetPicker,
    chooseTargetMode,
    searchTargets,
    selectTarget,
    confirmTarget,
    downloadChapter,
    downloadSelected,
    downloadUndownloaded,
  }
}
