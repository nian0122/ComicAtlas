import { computed, nextTick, onBeforeUnmount, ref, watch } from 'vue'
import { onBeforeRouteUpdate } from 'vue-router'
import { storageApi, type Statistics } from '@/entities/storage'
import { taskApi, type Task } from '@/entities/task'
import { managementCommands as commands, type BatchPreview } from '@/features/manage-items'
import { buildScopeKey } from './workspace-selectors'
import { createWorkspaceContext } from './workspace-context'
import { useLibraryScope } from './use-library-scope'
import { useTaskCenter } from './use-task-center'
import { useTrash } from './use-trash'
import { useOrderMode } from './use-order-mode'
import { useBatchActions } from './use-batch-actions'
import { useManageDialogs } from './use-manage-dialogs'
import { ApiError } from '@/shared/api/http'
import { randomUUID } from '@/shared/lib/uuid'

export function useManagementWorkspace() {
  const ctx = createWorkspaceContext()
  const {
    route,
    router,
    section,
    comicId,
    catalogId,
    chapterId,
    root,
    loading,
    busy,
    ready,
    error,
    notice,
    dialogError,
    scopeFailed,
    message,
    run,
  } = ctx
  const library = useLibraryScope(ctx, {
    reload: () => {
      void loadScope()
    },
    scope: (comic, catalog, chapter) => scope(comic, catalog, chapter),
  })
  const {
    records,
    total,
    page,
    libraryBasePage,
    keyword,
    category,
    uncategorized,
    tagIds,
    tagMode,
    untagged,
    hq,
    lq,
    attention,
    sort,
    sortOrder,
    nodeSort,
    libraryFilters,
    categories,
    tags,
    detail,
    chapter,
    resourceStorage,
    resourceStorageLoading,
    resourceStorageError,
    nodePreviews,
    focused,
    focusedRow,
    selectedMedia,
    selection,
    selected,
    selectionMode,
    mode,
    tileSize,
    inspector,
    previewId,
    rows,
    sourceRows,
    scopeTotal,
    nodePage,
    nodeLoadedPage,
    nodePageCount,
    canOrder,
    canBatchTrash,
    canBatchDeleteCatalogs,
    loadingMore,
    loadMoreError,
    orderDraft,
    orderVersion,
    orderMode,
    libraryRestore,
    libraryRestored,
    breadcrumbs,
    tree,
    loadMoreLibrary,
    loadMoreNode,
    changeNodePage,
    focus,
    showDetails,
    closeInspector,
    open,
    select,
    selectAll,
    filters,
    clearResourceStorage,
    retryResourceStorage,
  } = library
  const taskCenter = useTaskCenter(ctx, { reload: loadScope })
  const {
    tasks,
    summary,
    activeTasks,
    taskGroups,
    taskTotal,
    taskListLoaded,
    taskListFailed,
    taskStatus,
    taskType,
    taskKeyword,
    taskOldest,
    taskGroupPages,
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
    taskAction,
    openTask,
  } = taskCenter
  const trashScope = useTrash(ctx, {
    reload: () => {
      void loadScope()
    },
  })
  const {
    trash,
    trashPage,
    trashBasePage,
    trashTotal,
    trashLoadingMore,
    trashLoadMoreError,
    trashKeyword,
    trashPending,
    trashPendingTotal,
    loadMoreTrash,
    goTrashPage,
  } = trashScope
  const writable = computed(() => ready.value && !busy.value && !loading.value && !error.value)
  const order = useOrderMode(ctx, {
    writable,
    canOrder,
    detail,
    chapterId,
    catalogId,
    rows,
    sourceRows,
    selected,
    focused,
    orderDraft,
    orderVersion,
    orderMode,
    reload: async () => {
      await loadScope()
    },
  })
  const batchWiring = {
    open: (_title: string) => {},
    resume: () => {},
    close: () => {},
  }
  const batchActions = useBatchActions(
    ctx,
    {
      writable,
      selected,
      chapterId,
      canBatchTrash,
      loadTasks,
      refresh: refreshCurrentScope,
    },
    {
      openBatchDialog: (title) => batchWiring.open(title),
      resumeBatch: () => batchWiring.resume(),
      closeDialog: () => batchWiring.close(),
    },
  )
  const dialogs = useManageDialogs(
    ctx,
    {
      detail,
      chapterId,
      catalogId,
      root,
      orderMode,
      rows,
      sourceRows,
      selected,
      focused,
      writable,
      canBatchDeleteCatalogs,
      focusedRow,
      resourceStorage,
      reload: async () => {
        await loadScope()
      },
    },
    batchActions,
  )
  batchWiring.open = (title) => dialogs.showDialog('batch', title)
  batchWiring.resume = () => dialogs.resumeBatch()
  batchWiring.close = () => dialogs.closeDialog()
  const {
    preview,
    previewItems,
    previewTotal,
    purgeAcknowledged,
    batchReceipt,
    submittedTask,
    submittedBatch,
    submittedActive,
    batch,
    batchTrash,
    batchSelectedTrash,
    morePreviewItems,
    accepted,
  } = batchActions
  const {
    dialog,
    dialogTitle,
    importKind,
    sourcePath,
    importTitle,
    edit,
    deletingCatalogs,
    reparentTo,
    catalogDeleteTargets,
    node,
    nodeError,
    nodeParents,
    moveTarget,
    moveRows,
    moveTargets,
    pendingResource,
    transcodeAcknowledged,
    exportForm,
    catalogPath,
    clearNodeError,
    showDeleteCatalog,
    showBatchDeleteCatalogs,
    showImport,
    showRefresh,
    showTranscode,
    showExport,
    showMove,
    showEdit,
    showNode,
    showTrash,
    resumeBatch,
    submit,
  } = dialogs
  const { beginOrder, cancelOrder, reorder, saveOrder, move } = order
  const statistics = ref<Statistics | null>(null)
  const termsError = ref('')
  const forbidden = ref(false)
  let polling = false
  async function refreshTerms() {
    termsError.value = ''
    try {
      await library.loadCategoriesAndTags()
    } catch (e) {
      termsError.value = message(e)
      return
    }
    await loadScope()
  }
  const heading = computed(() =>
    section.value === 'tasks'
      ? '任务中心'
      : section.value === 'trash'
        ? '回收站'
        : section.value === 'system'
          ? '设置'
          : section.value === 'storage'
            ? '存储统计'
            : chapter.value?.chapter.title ||
              detail.value?.catalogs.find((c) => c.id === catalogId.value)?.title ||
              (comicId.value ? detail.value?.title : '漫画管理'),
  )
  function navigate(value: string) {
    if (busy.value || orderMode.value) {
      if (orderMode.value) notice.value = '请先保存或取消当前顺序调整'
      return
    }
    dialog.value = ''
    error.value = ''
    void router.push(value === 'library' ? '/manage' : `/manage/${value}`)
  }
  function scope(comic = '', catalog = '', chapter = '') {
    if (busy.value || orderMode.value) {
      if (orderMode.value) notice.value = '请先保存或取消当前顺序调整'
      return
    }
    void router.push({
      path: '/manage',
      query: { ...(comic ? { comic } : {}), ...(catalog ? { catalog } : {}), ...(chapter ? { chapter } : {}) },
    })
  }
  async function refreshStatistics() {
    statistics.value = await storageApi.statistics()
  }
  async function loadScope(preserveContext = false, groupPage?: { status: string; page: number }) {
    if (orderMode.value) {
      notice.value = '请先保存或取消当前顺序调整'
      return
    }
    const keepLibraryContext = preserveContext && section.value === 'library'
    const previousFocus = focused.value
    previewId.value = ''
    nodePreviews.value = new Map()
    const generation = ++ctx.generation.scope
    ++ctx.generation.focus
    if (section.value !== 'trash') {
      trashPending.value = null
      ++ctx.generation.trashPending
    }
    loading.value = true
    scopeFailed.value = false
    forbidden.value = false
    error.value = ''
    if (!keepLibraryContext) {
      selection.clear()
      focused.value = ''
    }
    chapter.value = null
    detail.value = null
    clearResourceStorage()
    try {
      if (section.value === 'library') {
        await library.loadScopeLibrary(generation, keepLibraryContext, previousFocus)
      } else if (section.value === 'tasks') {
        await loadTasks(groupPage)
        try {
          await taskCenter.refreshSelectedTask()
        } catch (e) {
          if (!ctx.isDisposed() && generation === ctx.generation.scope) taskError.value = message(e)
        }
      } else if (section.value === 'system') return
      else if (section.value === 'trash') {
        await trashScope.loadTrash(generation)
      } else await refreshStatistics()
    } catch (e) {
      if (generation === ctx.generation.scope && !ctx.isDisposed()) {
        scopeFailed.value = true
        forbidden.value = e instanceof ApiError && e.status === 403
        error.value = forbidden.value
          ? '此地址仅开放阅读接口，无法管理资料。管理端仅在本机回环地址开放，请使用本机管理入口。'
          : message(e)
      }
    } finally {
      if (generation === ctx.generation.scope && !ctx.isDisposed()) loading.value = false
    }
  }
  function refreshContextKey() {
    return buildScopeKey({
      section: section.value,
      comicId: comicId.value,
      chapterId: chapterId.value,
      catalogId: catalogId.value,
      page: page.value,
      nodePage: nodePage.value,
      filters: libraryFilters.value,
      taskType: taskType.value,
      taskStatus: taskStatus.value,
      taskKeyword: taskKeyword.value,
      taskOldest: taskOldest.value,
      taskGroupPages: taskGroupPages.value,
      selectedTaskId: selectedTask.value?.id ?? '',
      trashPage: trashPage.value,
      trashKeyword: trashKeyword.value,
    })
  }
  async function refreshCurrentScope() {
    const context = refreshContextKey()
    const expectedGeneration = ctx.generation.scope + 1
    const top = window.scrollY
    await loadScope(true)
    await nextTick()
    if (ctx.isDisposed() || ctx.generation.scope !== expectedGeneration || context !== refreshContextKey()) return false
    // 定位交给共享页块组件，和返回主库使用同一套落点规则。
    if (section.value === 'library') library.requestRestore(top)
    return !scopeFailed.value && !error.value
  }
  function refreshStorage() {
    void run(async () => {
      await accepted(await commands.refreshStorage(randomUUID()))
    })
  }
  function showStorageObservation() {
    notice.value = '这里展示最近一次成功的媒体卷扫描，请核对观测所属任务；历史扫描任务不提供独立占用快照。'
    return router.push('/manage/storage')
  }
  onBeforeRouteUpdate(() => {
    if (orderMode.value) {
      notice.value = '请先保存或取消当前顺序调整'
      return false
    }
  })
  watch(
    () => route.fullPath,
    (to, from) => {
      const enteringLibrary = library.isLibraryRoot(to)
      if (library.isLibraryRoot(from) && !enteringLibrary) library.captureLibraryBrowse()
      nodePage.value = 1
      nodeLoadedPage.value = 1
      if (enteringLibrary && library.restorePendingBrowse()) return
      libraryRestore.value = null
      page.value = 1
      void loadScope()
    },
  )
  async function boot() {
    ready.value = true
    loading.value = true
    // 分类、标签与任务角标是辅助信息：普通读取失败只降级自身，不把漫画库变成“没有作品”。
    const [terms, taskList] = await Promise.allSettled([library.loadCategoriesAndTags(), loadTasks()])
    const denied = [terms, taskList].some(
      (result) => result.status === 'rejected' && result.reason instanceof ApiError && result.reason.status === 403,
    )
    // 403 表示当前入口只开放阅读接口，管理端整体不可用；此时不继续请求资料。
    if (denied) {
      scopeFailed.value = true
      forbidden.value = true
      error.value = '此地址仅开放阅读接口，无法管理资料。管理端仅在本机回环地址开放，请使用本机管理入口。'
      loading.value = false
      return
    }
    if (terms.status === 'rejected') termsError.value = message(terms.reason)
    if (taskList.status === 'rejected') taskError.value = message(taskList.reason)
    await loadScope()
  }
  void boot()
  const timer = window.setInterval(async () => {
    if (
      ctx.isDisposed() ||
      document.hidden ||
      !ready.value ||
      polling ||
      busy.value ||
      (!activeTasks.value &&
        !submittedActive.value &&
        !['queued', 'running', 'cancelling'].includes(selectedTask.value?.status ?? ''))
    )
      return
    polling = true
    try {
      const before = activeTasks.value
      let submittedFinished = false
      if (submittedActive.value && submittedTask.value) {
        submittedTask.value = await taskApi.detail(submittedTask.value.id)
        submittedFinished = !submittedActive.value
      }
      await loadTasks()
      await taskCenter.refreshSelectedTask()
      if ((submittedFinished || (before && !activeTasks.value)) && !orderMode.value) {
        if (submittedFinished && submittedBatch.value) {
          submittedBatch.value = await commands.previewDetail(submittedBatch.value.id)
          const result = submittedBatch.value
          notice.value = `批量结果：成功 ${result.succeededCount} 项，失败 ${result.failedCount} 项，阻止 ${result.blockedCount} 项，取消 ${result.cancelledCount} 项。逐项原因请查看任务。`
        } else if (submittedFinished && submittedTask.value) {
          notice.value =
            submittedTask.value.status === 'succeeded'
              ? '任务已完成，列表与占用已刷新。'
              : `任务${submittedTask.value.status === 'failed' ? '失败' : '已取消'}，请查看执行结果。`
        }
        await refreshStatistics()
        if (section.value !== 'tasks') await loadScope()
      }
    } catch (e) {
      taskError.value = message(e)
    } finally {
      polling = false
    }
  }, 500)
  onBeforeUnmount(() => {
    ctx.markDisposed()
    ++ctx.generation.scope
    ++ctx.generation.focus
    ++ctx.generation.storage
    ++ctx.generation.task
    window.clearInterval(timer)
  })
  return {
    importResultPages,
    setImportPage,
    relatedImportTask,
    taskResultsReady,
    showStorageObservation,
    batchReceipt,
    resumeBatch,
    openImportedTask,
    taskTrail,
    relatedTask,
    backTask,
    closeTask,
    selectTask,
    openRecovered: (id: string) => router.push({ path: '/manage', query: { comic: id } }),
    acceptExternalTask: (task: Task, batch: BatchPreview | null = null) => run(() => accepted(task, batch)),
    openTask,
    refreshTerms,
    termsError,
    forbidden,
    deletingCatalogs,
    canBatchDeleteCatalogs,
    showBatchDeleteCatalogs,
    reparentTo,
    catalogDeleteTargets,
    showDeleteCatalog,
    showTranscode,
    transcodeAcknowledged,
    showExport,
    exportForm,
    taskArtifacts,
    artifactsLoading,
    canBatchTrash,
    batchSelectedTrash,
    resourceStorage,
    resourceStorageLoading,
    resourceStorageError,
    retryResourceStorage,
    pendingResource,
    showRefresh,
    showDetails,
    closeInspector,
    showMove,
    moveTarget,
    moveRows,
    moveTargets,
    section,
    submittedTask,
    viewSubmittedTask: async () => {
      if (!submittedTask.value) return
      await router.push('/manage/tasks')
      await inspectTask(submittedTask.value)
    },
    comicId,
    catalogId,
    chapterId,
    root,
    loading,
    loadingMore,
    loadMoreError,
    scopeFailed,
    busy,
    writable,
    error,
    notice,
    ready,
    records,
    statistics,
    detail,
    chapter,
    focused,
    focusedRow,
    selectedMedia,
    selected,
    mode,
    inspector,
    selectionMode,
    tileSize,
    previewId,
    orderMode,
    canOrder,
    scopeTotal,
    nodePage,
    nodePageCount,
    changeNodePage,
    loadMoreNode,
    beginOrder,
    cancelOrder,
    saveOrder,
    page,
    libraryBasePage,
    total,
    keyword,
    category,
    uncategorized,
    tagIds,
    tagMode,
    untagged,
    hq,
    lq,
    attention,
    sort,
    sortOrder,
    nodeSort,
    categories,
    tags,
    tasks,
    summary,
    activeTasks,
    taskGroups,
    taskGroupPage,
    loadMoreTaskGroup,
    retryTaskGroup,
    nextEvent,
    moreTaskEvents,
    moreTaskItems,
    taskTotal,
    taskListLoaded,
    taskListFailed,
    taskStatus,
    taskType,
    taskKeyword,
    taskOldest,
    filterTasks,
    selectedTask,
    events,
    items,
    itemTotal,
    taskError,
    trash,
    trashPage,
    trashBasePage,
    trashTotal,
    trashLoadingMore,
    trashLoadMoreError,
    loadMoreTrash,
    goTrashPage,
    trashKeyword,
    trashPending,
    trashPendingTotal,
    batchTrash,
    purgeAcknowledged,
    previewTotal,
    morePreviewItems,
    dialog,
    dialogTitle,
    dialogError,
    importKind,
    sourcePath,
    importTitle,
    edit,
    node,
    nodeError,
    nodeParents,
    catalogPath,
    preview,
    previewItems,
    heading,
    rows,
    breadcrumbs,
    tree,
    navigate,
    scope,
    focus,
    open,
    select,
    selectAll,
    loadScope: () => (ready.value ? loadScope() : boot()),
    loadMoreLibrary,
    libraryRestore,
    libraryRestored,
    refreshCurrentScope,
    filters,
    showImport,
    showEdit,
    showNode,
    clearNodeError,
    batch,
    showTrash,
    submit,
    reorder,
    move,
    taskAction,
    refreshStorage,
  }
}
