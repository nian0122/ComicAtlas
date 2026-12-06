import { computed, onBeforeUnmount, onMounted, ref } from 'vue'
import {
  mihonExtensionApi,
  type MihonCatalog,
  type MihonExtension,
  type MihonExtensionStatus,
  type MihonRepository,
} from '@/entities/online-source'
import { taskApi, type TaskStatus } from '@/entities/task'
import { getApiErrorMessage } from '@/shared/api/http'
import { mergeExtensions, type ExtensionView } from './extension-catalog'

const POLL_INTERVAL = 1500
const TERMINAL_STATUS = new Set<TaskStatus>(['succeeded', 'failed', 'cancelled'])

export interface ExtensionTask {
  taskId: string
  label: string
  update: boolean
  status: TaskStatus
  stage: string
}

export interface ExtensionOptions {
  /** 扩展安装/卸载改变了来源清单时通知页面刷新书源列表。 */
  onChange?: () => void
}

/** 扩展管理状态：目录、已安装快照、安装/更新任务轮询与卸载。 */
export function useMihonExtensions(options: ExtensionOptions = {}) {
  const status = ref<MihonExtensionStatus | null>(null)
  const catalog = ref<MihonCatalog | null>(null)
  const catalogLoaded = ref(false)
  const statusLoading = ref(false)
  const catalogLoading = ref(false)
  const statusError = ref('')
  const catalogError = ref('')
  const actionError = ref('')
  const notice = ref('')
  const pending = ref<Record<string, ExtensionTask>>({})
  const errors = ref<Record<string, string>>({})
  const removing = ref('')
  const repositoryBusy = ref('')
  const repositoryError = ref('')

  const installed = computed(() => status.value?.installed ?? [])
  const host = computed(() => status.value?.host ?? null)
  const repositories = computed(() => catalog.value?.repositories ?? status.value?.repositories ?? [])

  /**
   * 目录读取失败时状态接口只回退仓库 id、名称为空；用仓库列表按 id 补齐名称，
   * 避免已安装扩展在合并后被误判为「仓库已移除」。
   */
  function withRepositoryNames(entries: MihonExtension[], known: MihonRepository[]): MihonExtension[] {
    if (!entries.length || !known.length) return entries
    const names = new Map(known.map((repository) => [repository.id, repository.name ?? '']))
    return entries.map((entry) => {
      if (entry.repositoryName || !entry.repositoryId) return entry
      const name = names.get(entry.repositoryId)
      return name ? { ...entry, repositoryName: name } : entry
    })
  }

  const views = computed(() =>
    mergeExtensions(
      catalog.value?.extensions ?? null,
      withRepositoryNames(status.value?.installed ?? [], repositories.value),
    ),
  )

  async function loadStatus(quiet = false) {
    if (!quiet) statusLoading.value = true
    statusError.value = ''
    try {
      status.value = await mihonExtensionApi.status()
    } catch (cause) {
      statusError.value = getApiErrorMessage(cause, '扩展宿主状态读取失败')
    } finally {
      if (!quiet) statusLoading.value = false
    }
  }

  let catalogTask: Promise<void> | undefined

  function loadCatalog(): Promise<void> {
    if (catalogTask) return catalogTask
    const task = (async () => {
      catalogLoading.value = true
      catalogError.value = ''
      try {
        catalog.value = await mihonExtensionApi.catalog()
        catalogLoaded.value = true
        await loadStatus(true)
      } catch (cause) {
        catalogError.value = getApiErrorMessage(cause, '扩展仓库目录读取失败')
      } finally {
        catalogLoading.value = false
      }
    })()
    catalogTask = task
    void task.finally(() => {
      if (catalogTask === task) catalogTask = undefined
    })
    return task
  }

  async function refresh() {
    await Promise.all([loadCatalog(), loadStatus()])
  }

  let timer: ReturnType<typeof setInterval> | undefined
  let polling = false

  function stopPolling() {
    if (timer !== undefined) clearInterval(timer)
    timer = undefined
  }

  function ensurePolling() {
    if (timer !== undefined) return
    timer = setInterval(() => void poll(), POLL_INTERVAL)
  }

  function clearError(packageName: string) {
    if (!(packageName in errors.value)) return
    const next = { ...errors.value }
    delete next[packageName]
    errors.value = next
  }

  function finish(packageName: string) {
    const next = { ...pending.value }
    delete next[packageName]
    pending.value = next
    if (!Object.keys(next).length) stopPolling()
  }

  async function poll() {
    if (polling) return
    const entries = Object.entries(pending.value)
    if (!entries.length) {
      stopPolling()
      return
    }
    polling = true
    try {
      let changed = false
      await Promise.all(
        entries.map(async ([packageName, task]) => {
          try {
            const detail = await taskApi.detail(task.taskId)
            if (detail.status === 'succeeded') {
              finish(packageName)
              notice.value = task.update ? `已更新 ${task.label}` : `已安装 ${task.label}`
              changed = true
            } else if (TERMINAL_STATUS.has(detail.status)) {
              finish(packageName)
              errors.value = {
                ...errors.value,
                [packageName]:
                  detail.failure?.message ??
                  (detail.status === 'cancelled' ? '安装任务已取消' : '安装任务失败，可在任务中心查看原因'),
              }
            } else {
              pending.value = {
                ...pending.value,
                [packageName]: { ...task, status: detail.status, stage: detail.stage },
              }
            }
          } catch (cause) {
            finish(packageName)
            errors.value = { ...errors.value, [packageName]: getApiErrorMessage(cause, '读取安装任务失败') }
          }
        }),
      )
      if (changed) {
        await loadStatus(true)
        options.onChange?.()
      }
    } finally {
      polling = false
      if (!Object.keys(pending.value).length) stopPolling()
    }
  }

  async function install(view: Pick<ExtensionView, 'packageName' | 'name' | 'installed'>) {
    if (pending.value[view.packageName]) return
    clearError(view.packageName)
    actionError.value = ''
    notice.value = ''
    try {
      const { taskId } = await mihonExtensionApi.install(view.packageName)
      pending.value = {
        ...pending.value,
        [view.packageName]: {
          taskId,
          label: view.name || view.packageName,
          update: view.installed,
          status: 'queued',
          stage: '',
        },
      }
      ensurePolling()
    } catch (cause) {
      errors.value = { ...errors.value, [view.packageName]: getApiErrorMessage(cause, '扩展安装受理失败') }
    }
  }

  async function remove(view: Pick<ExtensionView, 'packageName' | 'name'>) {
    if (removing.value) return
    clearError(view.packageName)
    actionError.value = ''
    notice.value = ''
    removing.value = view.packageName
    try {
      await mihonExtensionApi.remove(view.packageName)
      notice.value = `已卸载 ${view.name || view.packageName}`
      await loadStatus(true)
      options.onChange?.()
    } catch (cause) {
      errors.value = { ...errors.value, [view.packageName]: getApiErrorMessage(cause, '卸载扩展失败') }
    } finally {
      removing.value = ''
    }
  }

  /** 打开仓库对话框时清空上次动作的错误，避免重开后仍显示旧提示。 */
  function clearRepositoryError() {
    repositoryError.value = ''
  }

  async function addRepository(url: string) {
    if (repositoryBusy.value) return
    repositoryBusy.value = 'add'
    repositoryError.value = ''
    notice.value = ''
    try {
      const added = await mihonExtensionApi.addRepository(url)
      notice.value = `已添加扩展仓库 ${added.name || added.url}`
      await refresh()
      options.onChange?.()
    } catch (cause) {
      repositoryError.value = getApiErrorMessage(cause, '添加扩展仓库失败')
    } finally {
      repositoryBusy.value = ''
    }
  }

  async function removeRepository(repository: MihonRepository) {
    if (repositoryBusy.value) return
    repositoryBusy.value = repository.id
    repositoryError.value = ''
    notice.value = ''
    try {
      await mihonExtensionApi.removeRepository(repository.id)
      notice.value = `已移除扩展仓库 ${repository.name || repository.url}`
      await refresh()
      options.onChange?.()
    } catch (cause) {
      repositoryError.value = getApiErrorMessage(cause, '移除扩展仓库失败')
    } finally {
      repositoryBusy.value = ''
    }
  }

  async function confirmRepository(id: string, fingerprint: string) {
    if (repositoryBusy.value) return
    repositoryBusy.value = id
    repositoryError.value = ''
    notice.value = ''
    try {
      await mihonExtensionApi.confirmRepository(id, fingerprint)
      notice.value = '已确认扩展仓库签名指纹'
      await loadCatalog()
      await loadStatus(true)
    } catch (cause) {
      repositoryError.value = getApiErrorMessage(cause, '确认仓库指纹失败')
    } finally {
      repositoryBusy.value = ''
    }
  }

  onMounted(() => void loadStatus())
  onBeforeUnmount(stopPolling)

  return {
    status,
    catalog,
    catalogLoaded,
    statusLoading,
    catalogLoading,
    statusError,
    catalogError,
    actionError,
    notice,
    pending,
    errors,
    removing,
    views,
    installed,
    host,
    repositories,
    repositoryBusy,
    repositoryError,
    clearRepositoryError,
    loadStatus,
    loadCatalog,
    refresh,
    install,
    remove,
    addRepository,
    removeRepository,
    confirmRepository,
  }
}
