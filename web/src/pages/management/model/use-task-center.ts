import { computed, nextTick, ref } from 'vue'
import { comicApi } from '@/entities/comic'
import { importScanApi } from '@/entities/import-scan'
import {
  taskApi,
  type Task,
  type TaskEvent,
  type TaskItem,
  type TaskSummary,
  type TaskStatus,
  type TaskArtifacts,
  type TaskType,
} from '@/entities/task'
import { analysisCommands } from '@/features/analyze-comic'
import { ApiError } from '@/shared/api/http'
import type { WorkspaceContext } from './workspace-context'

const resultTypes = new Set([
  'metadata_sync',
  'metadata_batch',
  'command_batch',
  'image_lq',
  'metadata_refresh',
  'media_upload',
  'video_transcode',
  'hq_release',
  'lifecycle_audit',
  'lifecycle',
])

export interface TaskCenterDeps {
  reload: (preserveContext?: boolean, groupPage?: { status: string; page: number }) => Promise<void>
}

/** 任务中心：分组列表、摘要、详情、时间线、逐项结果、产物与返回栈。 */
export function useTaskCenter(ctx: WorkspaceContext, deps: TaskCenterDeps) {
  const tasks = ref<Task[]>([]),
    summary = ref<TaskSummary | null>(null),
    globalSummary = ref<TaskSummary | null>(null),
    taskTotal = ref(0),
    taskListLoaded = ref(false),
    taskListFailed = ref(false),
    taskStatus = ref(''),
    taskType = ref<TaskType | ''>(''),
    taskKeyword = ref(''),
    taskOldest = ref(false)
  const taskStates: TaskStatus[] = ['running', 'queued', 'cancelling', 'failed', 'succeeded', 'cancelled']
  const taskGroupPages = ref<Record<string, number>>({}),
    taskGroupBasePages = ref<Record<string, number>>({}),
    taskGroupTotals = ref<Record<string, number>>({}),
    taskGroupLoadingMore = ref<Record<string, boolean>>({}),
    taskGroupAppendErrors = ref<Record<string, string>>({})
  const taskGroups = computed(() =>
    taskStates
      .filter((status) => !taskStatus.value || status === taskStatus.value)
      .map((status) => ({
        status,
        tasks: tasks.value.filter((task) => task.status === status),
        basePage: taskGroupBasePages.value[status] ?? 1,
        total: taskGroupTotals.value[status] ?? 0,
        loadingMore: taskGroupLoadingMore.value[status] ?? false,
        appendError: taskGroupAppendErrors.value[status] ?? '',
      })),
  )
  const nextEvent = ref<number | null>(null),
    itemPage = ref(1)
  let loadingEvents = false,
    loadingItems = false
  const selectedTask = ref<Task | null>(null),
    events = ref<TaskEvent[]>([]),
    items = ref<TaskItem[]>([]),
    itemTotal = ref(0),
    taskError = ref('')
  const taskArtifacts = ref<TaskArtifacts | null>(null),
    artifactsLoading = ref(false)
  const activeTasks = computed(() =>
    globalSummary.value ? globalSummary.value.running + globalSummary.value.queued + globalSummary.value.cancelling : 0,
  )
  function taskSnapshot() {
    return {
      task: selectedTask.value!,
      events: [...events.value],
      next: nextEvent.value,
      items: [...items.value],
      total: itemTotal.value,
      page: itemPage.value,
      artifacts: taskArtifacts.value,
      scrollX: window.scrollX,
      scrollY: window.scrollY,
      detailScroll: document.querySelector('.mw-task-detail')?.scrollTop ?? 0,
    }
  }
  const taskTrail = ref<{ state: ReturnType<typeof taskSnapshot>; trigger: string }[]>([])
  const importResultPages = ref<Record<string, number>>({})
  let pendingTaskRestore: { state: ReturnType<typeof taskSnapshot>; trigger: string } | null = null
  function restoreTask(state: ReturnType<typeof taskSnapshot>) {
    ++ctx.generation.task
    selectedTask.value = state.task
    events.value = state.events
    nextEvent.value = state.next
    items.value = state.items
    itemTotal.value = state.total
    itemPage.value = state.page
    taskArtifacts.value = state.artifacts
    artifactsLoading.value = false
  }
  async function focusTaskResult(trigger: string, state: ReturnType<typeof taskSnapshot>) {
    await nextTick()
    if (selectedTask.value?.id !== state.task.id) return
    const pane = document.querySelector<HTMLElement>('.mw-task-detail')
    if (pane) pane.scrollTop = state.detailScroll
    let target: HTMLButtonElement | null = null
    for (let attempt = 0; attempt < 8; attempt++) {
      target = document.querySelector<HTMLButtonElement>(`[data-task-relation="${CSS.escape(trigger)}"]`)
      if (target) break
      await new Promise<void>((resolve) => requestAnimationFrame(() => resolve()))
    }
    if (!target) {
      pendingTaskRestore = { trigger, state }
      return
    }
    pendingTaskRestore = null
    if (pane) pane.scrollTop = state.detailScroll
    target.focus({ preventScroll: true })
    window.scrollTo({ left: state.scrollX, top: state.scrollY, behavior: 'instant' })
  }
  function taskResultsReady() {
    if (pendingTaskRestore) void focusTaskResult(pendingTaskRestore.trigger, pendingTaskRestore.state)
  }
  function setImportPage(page: number) {
    if (selectedTask.value?.type === 'import_batch' && Number.isSafeInteger(page) && page > 0)
      importResultPages.value[selectedTask.value.id] = page
  }
  function relatedTask(id: string, position: number, relation: 'child' | 'covered') {
    if (selectedTask.value?.type !== 'command_batch') return
    const item = items.value.find((value) => value.position === position)
    if (!item || item[relation === 'child' ? 'childTaskId' : 'coveredTaskId'] !== id) return
    return enterRelatedTask(id, `${position}:${relation}`)
  }
  function relatedImportTask(id: string, reference: string) {
    const parent = selectedTask.value
    if (parent?.type !== 'import_batch' || !parent.targetId) return
    return enterRelatedTask(id, `import:${reference}`, async () => {
      const batch = await importScanApi.batch(parent.targetId!)
      if (
        batch.id !== parent.targetId ||
        batch.taskId !== parent.id ||
        !batch.items.some((item) => item.referenceId === reference && item.taskId === id)
      )
        throw new Error('导入子任务不属于当前批次，请刷新逐本结果后核对')
    })
  }
  async function enterRelatedTask(id: string, trigger: string, verify?: () => Promise<void>) {
    if (ctx.busy.value || !selectedTask.value || id === selectedTask.value.id) return
    const state = taskSnapshot(),
      generation = ctx.generation.task
    let focusOnError = false
    ctx.busy.value = true
    try {
      await verify?.()
      if (ctx.isDisposed() || generation !== ctx.generation.task) return
      const task = await taskApi.detail(id)
      if (ctx.isDisposed() || generation !== ctx.generation.task) return
      if (task.id !== id) throw new Error('任务响应与所选关联任务不一致')
      const loaded = await inspectTask(task)
      if (ctx.isDisposed() || ctx.generation.task !== generation + 1) return
      if (loaded) {
        taskTrail.value.push({ state, trigger })
        await nextTick()
        const heading = document.querySelector<HTMLElement>('.mw-task-detail h2')
        heading?.focus({ preventScroll: true })
        const pane = document.querySelector('.mw-task-detail')
        if (pane) pane.scrollTop = 0
        heading?.scrollIntoView({ block: 'nearest', behavior: 'instant' })
      } else {
        restoreTask(state)
        focusOnError = true
      }
    } catch (e) {
      if (!ctx.isDisposed() && generation === ctx.generation.task) {
        taskError.value = ctx.message(e)
        focusOnError = true
      }
    } finally {
      ctx.busy.value = false
      if (focusOnError && !ctx.isDisposed() && selectedTask.value?.id === state.task.id)
        await focusTaskResult(trigger, state)
    }
  }
  async function backTask() {
    if (ctx.busy.value) return
    const previous = taskTrail.value.pop()
    if (!previous) return
    restoreTask(previous.state)
    taskError.value = ''
    await focusTaskResult(previous.trigger, previous.state)
  }
  function closeTask() {
    ++ctx.generation.task
    taskTrail.value = []
    pendingTaskRestore = null
    selectedTask.value = null
  }
  async function selectTask(task: Task) {
    taskTrail.value = []
    pendingTaskRestore = null
    if (await inspectTask(task)) {
      await nextTick()
      const pane = document.querySelector('.mw-task-detail')
      if (pane) pane.scrollTop = 0
      const heading = pane?.querySelector<HTMLElement>('h2')
      heading?.focus({ preventScroll: true })
      heading?.scrollIntoView({ block: 'nearest', behavior: 'instant' })
    }
  }
  async function openImportedTask(id: string) {
    if (ctx.busy.value || !selectedTask.value || selectedTask.value.id !== id) return
    const generation = ctx.generation.task
    ctx.busy.value = true
    taskError.value = ''
    try {
      const task = await taskApi.detail(id)
      if (ctx.isDisposed() || generation !== ctx.generation.task) return
      if (
        task.id !== id ||
        !['directory_import', 'archive_import'].includes(task.type) ||
        task.status !== 'succeeded' ||
        !task.comicId
      )
        throw new Error('任务尚未提供已完成的导入作品，请刷新任务后核对')
      const comic = await comicApi.detail(task.comicId)
      if (ctx.isDisposed() || generation !== ctx.generation.task) return
      if (comic.id !== task.comicId) throw new Error('作品响应与导入任务的标识不一致')
      await ctx.router.push({ path: '/manage', query: { comic: comic.id } })
    } catch (e) {
      if (!ctx.isDisposed() && generation === ctx.generation.task)
        taskError.value =
          e instanceof ApiError && e.status === 404
            ? '导入作品当前无法访问，可能已被回收或移出。原任务结果保留。'
            : ctx.message(e)
    } finally {
      ctx.busy.value = false
    }
  }
  async function loadTasks(groupPage?: { status: string; page: number }) {
    const generation = ++ctx.generation.tasks
    taskListFailed.value = false
    try {
      const filters = { type: taskType.value, keyword: taskKeyword.value }
      const [allCounts, filteredCounts] = await Promise.all([
        taskApi.summary(),
        ctx.section.value === 'tasks' && (filters.type || filters.keyword)
          ? taskApi.summary(filters)
          : Promise.resolve(null),
      ])
      if (ctx.isDisposed() || generation !== ctx.generation.tasks) return
      globalSummary.value = allCounts
      summary.value = filteredCounts ?? allCounts
      if (ctx.section.value !== 'tasks') return
      const states = taskStatus.value ? taskStates.filter((status) => status === taskStatus.value) : taskStates
      const pages = await Promise.all(
        states.map(async (status) => {
          const requested = groupPage?.status === status ? groupPage.page : (taskGroupPages.value[status] ?? 1)
          const query = {
            ...filters,
            oldest: taskOldest.value,
            status,
            pageSize: 20,
          }
          let result = await taskApi.list({ ...query, page: requested })
          const page = Math.min(requested, Math.max(1, Math.ceil(result.total / 20)))
          if (page !== requested && result.total > 0) result = await taskApi.list({ ...query, page })
          return { result, page }
        }),
      )
      if (ctx.isDisposed() || generation !== ctx.generation.tasks) return
      tasks.value = pages.flatMap(({ result }) => result.items)
      states.forEach((status, index) => {
        taskGroupTotals.value[status] = pages[index]!.result.total
        taskGroupPages.value[status] = pages[index]!.page
        taskGroupBasePages.value[status] = pages[index]!.page
        taskGroupLoadingMore.value[status] = false
        taskGroupAppendErrors.value[status] = ''
      })
      taskTotal.value = pages.reduce((sum, { result }) => sum + result.total, 0)
      taskListLoaded.value = true
    } catch (e) {
      if (!ctx.isDisposed() && generation === ctx.generation.tasks && ctx.section.value === 'tasks')
        taskListFailed.value = true
      throw e
    }
  }
  async function taskGroupPage(status: string, page: number) {
    const previous = taskGroupPages.value[status] ?? 1
    const expectedGeneration = ctx.generation.scope + 1
    // 页码和该页数据在同一轮加载里提交；先改页码会短暂把上一页数据套到新页码，
    // 让页块组件在同一个 key 上重建视图并重复渲染任务行。
    await deps.reload(false, { status, page })
    if (ctx.generation.scope === expectedGeneration && taskListFailed.value) taskGroupPages.value[status] = previous
  }
  async function loadMoreTaskGroup(status: string) {
    if (ctx.section.value !== 'tasks' || ctx.loading.value || taskGroupLoadingMore.value[status]) return
    if (taskListFailed.value) return
    const current = taskGroupPages.value[status] ?? 1,
      total = taskGroupTotals.value[status] ?? 0
    if (!total || current * 20 >= total) return
    const generation = ctx.generation.tasks,
      next = current + 1
    taskGroupLoadingMore.value[status] = true
    taskGroupAppendErrors.value[status] = ''
    try {
      const result = await taskApi.list({
        type: taskType.value,
        keyword: taskKeyword.value,
        oldest: taskOldest.value,
        status,
        page: next,
        pageSize: 20,
      })
      if (ctx.isDisposed() || generation !== ctx.generation.tasks || ctx.section.value !== 'tasks') return
      tasks.value = [...tasks.value, ...result.items.filter((task) => !tasks.value.some((row) => row.id === task.id))]
      taskGroupTotals.value[status] = result.total
      taskGroupPages.value[status] = next
    } catch (e) {
      if (!ctx.isDisposed() && generation === ctx.generation.tasks) {
        taskGroupAppendErrors.value[status] = ctx.message(e)
      }
    } finally {
      if (generation === ctx.generation.tasks) taskGroupLoadingMore.value[status] = false
    }
  }
  function retryTaskGroup(status: string) {
    taskGroupAppendErrors.value[status] = ''
    void loadMoreTaskGroup(status)
  }
  function filterTasks(filters: { type: TaskType | ''; keyword: string; oldest: boolean; status: string }) {
    if (new TextEncoder().encode(filters.keyword).byteLength > 500) {
      taskError.value = '搜索内容最多 500 字节，请缩短后再搜索'
      return
    }
    taskType.value = filters.type
    taskKeyword.value = filters.keyword
    taskOldest.value = filters.oldest
    taskStatus.value = filters.status
    taskGroupPages.value = {}
    taskGroupTotals.value = {}
    tasks.value = []
    taskTotal.value = 0
    taskListLoaded.value = false
    taskListFailed.value = false
    selectedTask.value = null
    taskTrail.value = []
    ++ctx.generation.task
    taskError.value = ''
    void deps.reload()
  }
  async function inspectTask(task: Task) {
    const generation = ++ctx.generation.task
    selectedTask.value = task
    events.value = []
    nextEvent.value = null
    itemPage.value = 1
    items.value = []
    itemTotal.value = 0
    taskError.value = ''
    taskArtifacts.value = null
    artifactsLoading.value = task.type === 'archive_export'
    try {
      const [fresh, timeline, results, artifacts] = await Promise.all([
        taskApi.detail(task.id),
        taskApi.events(task.id),
        resultTypes.has(task.type) ? taskApi.items(task.id) : Promise.resolve({ items: [], total: 0 }),
        task.type === 'archive_export' ? taskApi.artifacts(task.id) : Promise.resolve(null),
      ])
      if (ctx.isDisposed() || generation !== ctx.generation.task) return
      selectedTask.value = fresh
      events.value = timeline.items
      nextEvent.value = timeline.nextAfter
      items.value = results.items
      itemTotal.value = results.total
      taskArtifacts.value = artifacts
      return true
    } catch (e) {
      if (generation === ctx.generation.task) taskError.value = ctx.message(e)
    } finally {
      if (generation === ctx.generation.task) artifactsLoading.value = false
    }
    return false
  }
  async function moreTaskEvents() {
    const task = selectedTask.value,
      cursor = nextEvent.value,
      generation = ctx.generation.task
    if (!task || cursor === null || loadingEvents) return
    loadingEvents = true
    try {
      const result = await taskApi.events(task.id, cursor)
      if (!ctx.isDisposed() && generation === ctx.generation.task) {
        events.value.push(...result.items)
        nextEvent.value = result.nextAfter
      }
    } catch (e) {
      if (generation === ctx.generation.task) taskError.value = ctx.message(e)
    } finally {
      loadingEvents = false
    }
  }
  async function moreTaskItems() {
    const task = selectedTask.value,
      generation = ctx.generation.task
    if (!task || items.value.length >= itemTotal.value || loadingItems) return
    loadingItems = true
    try {
      const result = await taskApi.items(task.id, itemPage.value + 1)
      if (!ctx.isDisposed() && generation === ctx.generation.task) {
        items.value.push(...result.items)
        itemPage.value++
        itemTotal.value = result.total
      }
    } catch (e) {
      if (generation === ctx.generation.task) taskError.value = ctx.message(e)
    } finally {
      loadingItems = false
    }
  }
  async function refreshSelectedTask() {
    const task = selectedTask.value,
      generation = ctx.generation.task
    if (!task) return
    const fresh = await taskApi.detail(task.id)
    if (ctx.isDisposed() || generation !== ctx.generation.task || task.id !== selectedTask.value?.id) return
    if (fresh.id !== task.id) throw new Error('任务响应与当前核对对象不一致')
    selectedTask.value = fresh
    if (task.type === 'archive_export') {
      const view = await taskApi.artifacts(task.id)
      if (!ctx.isDisposed() && generation === ctx.generation.task && selectedTask.value?.id === task.id)
        taskArtifacts.value = view
    }
    if (resultTypes.has(task.type) && !loadingItems) {
      loadingItems = true
      try {
        const results = await Promise.all(
          Array.from({ length: itemPage.value }, (_, index) => taskApi.items(task.id, index + 1)),
        )
        if (!ctx.isDisposed() && generation === ctx.generation.task && task.id === selectedTask.value?.id) {
          items.value = results.flatMap((result) => result.items)
          itemTotal.value = results[0]!.total
        }
      } finally {
        loadingItems = false
      }
    }
    if (nextEvent.value === null && !loadingEvents) {
      loadingEvents = true
      try {
        const result = await taskApi.events(task.id, events.value.at(-1)?.id ?? 0)
        if (!ctx.isDisposed() && generation === ctx.generation.task && task.id === selectedTask.value?.id) {
          events.value.push(...result.items)
          nextEvent.value = result.nextAfter
        }
      } finally {
        loadingEvents = false
      }
    }
    if (!ctx.isDisposed() && generation === ctx.generation.task) taskError.value = ''
  }
  function taskAction(id: string, action: 'cancel' | 'retry') {
    void ctx.run(async () => {
      const current = await taskApi.detail(id)
      const task =
        current.type === 'ai_analysis'
          ? await analysisCommands.action(id, action)
          : await (action === 'cancel' ? taskApi.cancel(id) : taskApi.retry(id))
      await loadTasks()
      await inspectTask(task)
    })
  }
  async function openTask(id: string) {
    await ctx.run(async () => {
      taskTrail.value = []
      taskStatus.value = ''
      taskType.value = ''
      taskKeyword.value = ''
      taskOldest.value = false
      taskGroupPages.value = {}
      await ctx.router.push('/manage/tasks')
      await inspectTask(await taskApi.detail(id))
    })
  }

  return {
    tasks,
    summary,
    globalSummary,
    taskTotal,
    taskListLoaded,
    taskListFailed,
    taskStatus,
    taskType,
    taskKeyword,
    taskOldest,
    taskGroupPages,
    taskGroups,
    activeTasks,
    nextEvent,
    selectedTask,
    events,
    items,
    itemTotal,
    taskError,
    taskArtifacts,
    artifactsLoading,
    taskTrail,
    importResultPages,
    setImportPage,
    relatedTask,
    relatedImportTask,
    taskResultsReady,
    backTask,
    closeTask,
    selectTask,
    openImportedTask,
    loadTasks,
    taskGroupPage,
    loadMoreTaskGroup,
    retryTaskGroup,
    filterTasks,
    inspectTask,
    moreTaskEvents,
    moreTaskItems,
    refreshSelectedTask,
    taskAction,
    openTask,
  }
}
