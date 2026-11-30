import { computed, ref, type ComputedRef, type Ref } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { ApiError, getApiErrorMessage } from '@/shared/api/http'

export interface WorkspaceGeneration {
  scope: number
  focus: number
  storage: number
  task: number
  tasks: number
  trashPending: number
}

export interface WorkspaceContext {
  route: ReturnType<typeof useRoute>
  router: ReturnType<typeof useRouter>
  section: ComputedRef<string>
  comicId: ComputedRef<string>
  catalogId: ComputedRef<string>
  chapterId: ComputedRef<string>
  root: ComputedRef<boolean>
  loading: Ref<boolean>
  busy: Ref<boolean>
  ready: Ref<boolean>
  error: Ref<string>
  notice: Ref<string>
  dialogError: Ref<string>
  scopeFailed: Ref<boolean>
  generation: WorkspaceGeneration
  isDisposed: () => boolean
  markDisposed: () => void
  message: (e: unknown) => string
  run: (action: () => Promise<void>, inDialog?: boolean, archiveExport?: boolean) => Promise<void>
}

/** 跨域共享状态：只放反馈、请求代次与路由范围，业务状态由各域自己持有。 */
export function createWorkspaceContext(): WorkspaceContext {
  const route = useRoute(),
    router = useRouter()
  const section = computed(() =>
    typeof route.params.section === 'string' && route.params.section ? route.params.section : 'library',
  )
  const comicId = computed(() => (typeof route.query.comic === 'string' ? route.query.comic : ''))
  const catalogId = computed(() => (typeof route.query.catalog === 'string' ? route.query.catalog : ''))
  const chapterId = computed(() => (typeof route.query.chapter === 'string' ? route.query.chapter : ''))
  const root = computed(() => !comicId.value)
  const loading = ref(false),
    busy = ref(false),
    ready = ref(false),
    error = ref(''),
    notice = ref(''),
    dialogError = ref(''),
    scopeFailed = ref(false)
  const generation: WorkspaceGeneration = {
    scope: 0,
    focus: 0,
    storage: 0,
    task: 0,
    tasks: 0,
    trashPending: 0,
  }
  let disposed = false
  function message(e: unknown) {
    return e instanceof ApiError && e.status === 409
      ? '资料已被其他操作修改，请刷新后重新操作。'
      : getApiErrorMessage(e, '操作失败，请重试')
  }
  async function run(action: () => Promise<void>, inDialog = false, archiveExport = false) {
    if (busy.value) return
    busy.value = true
    if (inDialog) dialogError.value = ''
    else error.value = ''
    try {
      await action()
    } catch (e) {
      if (inDialog) dialogError.value = archiveExport ? getApiErrorMessage(e, '创建归档失败，请重试') : message(e)
      else error.value = message(e)
    } finally {
      busy.value = false
    }
  }
  return {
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
    generation,
    isDisposed: () => disposed,
    markDisposed: () => {
      disposed = true
    },
    message,
    run,
  }
}
