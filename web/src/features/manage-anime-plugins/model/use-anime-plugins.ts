import { computed, ref } from 'vue'
import {
  animeApi,
  type AnimeCatalog,
  type AnimeCatalogPlugin,
  type AnimeHostStatus,
  type AnimeManageStatus,
  type AnimePlugin,
  type AnimeRepository,
} from '@/entities/anime'
import { taskApi, type TaskStatus } from '@/entities/task'
import { getApiErrorMessage } from '@/shared/api/http'

const POLL_INTERVAL = 1500
const INSTALL_FAILURE_FALLBACK = '安装任务失败，可在任务中心查看原因'
const TERMINAL_STATUS = new Set<TaskStatus>(['succeeded', 'failed', 'cancelled'])

export interface AnimePluginTask {
  taskId: string
  label: string
  status: TaskStatus
  stage: string
}

/** 目录条目与已安装快照合并后的视图，供界面展示与动作调用共用。 */
export interface AnimePluginView {
  id: string
  name: string
  version: string
  latestVersion: string
  language: string
  types: string[]
  iconUrl: string
  repositoryId: string
  repositoryName: string
  installed: boolean
  hasUpdate: boolean
}

export interface AnimeRepositoryView extends AnimeRepository {
  error: string
}

export type AnimePluginInstallTarget = Pick<AnimePluginView, 'id' | 'name' | 'installed'>
export type AnimePluginRemoveTarget = Pick<AnimePluginView, 'id' | 'name'>
export type AnimeRepositoryTarget = Pick<AnimeRepository, 'id' | 'name' | 'url'>

function catalogPluginView(
  plugin: AnimeCatalogPlugin,
  installedPlugin: AnimePlugin | undefined,
  statusLoaded: boolean,
  repoNames: Map<string, string>,
): AnimePluginView {
  const installed = statusLoaded ? Boolean(installedPlugin) : plugin.installed
  return {
    id: plugin.id,
    name: installedPlugin?.name || plugin.name || plugin.id,
    version: installedPlugin?.version || plugin.version,
    latestVersion: plugin.version,
    language: installedPlugin?.language || plugin.language,
    types: [...plugin.types],
    iconUrl: installedPlugin?.iconUrl || plugin.iconUrl,
    repositoryId: plugin.repositoryId,
    repositoryName: repoNames.get(plugin.repositoryId) || installedPlugin?.repositoryName.trim() || plugin.repositoryId,
    installed,
    hasUpdate: installed && plugin.hasUpdate,
  }
}

function installedOnlyView(plugin: AnimePlugin, repoNames: Map<string, string>): AnimePluginView {
  return {
    id: plugin.id,
    name: plugin.name || plugin.id,
    version: plugin.version,
    latestVersion: plugin.version,
    language: plugin.language,
    types: [],
    iconUrl: plugin.iconUrl,
    repositoryId: plugin.repositoryId,
    repositoryName: repoNames.get(plugin.repositoryId) || plugin.repositoryName.trim() || plugin.repositoryId,
    installed: true,
    hasUpdate: false,
  }
}

/** 动漫插件管理状态：宿主、仓库、目录与已安装快照、安装任务轮询与卸载。 */
export function useAnimePlugins() {
  const status = ref<AnimeManageStatus | null>(null)
  const catalog = ref<AnimeCatalog | null>(null)
  const catalogLoaded = ref(false)
  const statusLoading = ref(false)
  const catalogLoading = ref(false)
  const statusError = ref('')
  const catalogError = ref('')
  const actionError = ref('')
  const notice = ref('')
  const pending = ref<Record<string, AnimePluginTask>>({})
  const errors = ref<Record<string, string>>({})
  /** 安装请求受理中的插件，直到 taskId 返回或受理失败才清理。 */
  const starting = ref<Record<string, string>>({})
  const removing = ref('')
  const repositoryBusy = ref('')
  const repositoryError = ref('')

  const installed = computed(() => status.value?.plugins ?? [])
  const host = computed<AnimeHostStatus | null>(() => status.value?.host ?? null)
  const repositories = computed(() => status.value?.repositories ?? [])
  const repositoryErrors = computed<Record<string, string>>(() => {
    const result: Record<string, string> = {}
    for (const repository of catalog.value?.repositories ?? []) {
      const message = repository.error?.trim()
      if (message) result[repository.id] = message
    }
    return result
  })
  const repositoryViews = computed<AnimeRepositoryView[]>(() =>
    repositories.value.map((repository) => ({
      ...repository,
      error: repositoryErrors.value[repository.id] ?? '',
    })),
  )
  const views = computed<AnimePluginView[]>(() => {
    const catalogPlugins = catalog.value?.plugins ?? []
    const statusPlugins = status.value?.plugins ?? []
    const statusLoaded = status.value !== null
    const installedById = new Map(statusPlugins.map((plugin) => [plugin.id, plugin]))
    const repoNames = new Map<string, string>()
    for (const repository of catalog.value?.repositories ?? [])
      if (repository.name?.trim()) repoNames.set(repository.id, repository.name.trim())
    for (const repository of status.value?.repositories ?? [])
      if (repository.name?.trim()) repoNames.set(repository.id, repository.name.trim())
    const result = catalogPlugins.map((plugin) =>
      catalogPluginView(plugin, installedById.get(plugin.id), statusLoaded, repoNames),
    )
    const known = new Set(catalogPlugins.map((plugin) => plugin.id))
    for (const plugin of statusPlugins) if (!known.has(plugin.id)) result.push(installedOnlyView(plugin, repoNames))
    return result
  })

  let disposed = false
  let statusRequest = 0
  let catalogRequest = 0
  let refreshSequence = 0
  let latestRefresh: Promise<void> | undefined

  async function loadStatus(quiet = false) {
    if (disposed) return
    const request = ++statusRequest
    if (!quiet) statusLoading.value = true
    statusError.value = ''
    try {
      const next = await animeApi.status()
      if (disposed || request !== statusRequest) return
      status.value = next
    } catch (cause) {
      if (disposed || request !== statusRequest) return
      statusError.value = getApiErrorMessage(cause, '动漫宿主状态读取失败')
    } finally {
      if (!disposed && request === statusRequest) statusLoading.value = false
    }
  }

  async function loadCatalog(quiet = false) {
    if (disposed) return
    const request = ++catalogRequest
    if (!quiet) catalogLoading.value = true
    catalogError.value = ''
    try {
      const next = await animeApi.catalog()
      if (disposed || request !== catalogRequest) return
      catalog.value = next
      catalogLoaded.value = true
    } catch (cause) {
      if (disposed || request !== catalogRequest) return
      catalogError.value = getApiErrorMessage(cause, '动漫插件目录读取失败')
    } finally {
      if (!disposed && request === catalogRequest) catalogLoading.value = false
    }
  }

  function refresh(): Promise<void> {
    if (disposed) return Promise.resolve()
    const sequence = ++refreshSequence
    const run = Promise.all([loadStatus(), loadCatalog()]).then(() => undefined)
    latestRefresh = run
    return run.then(async () => {
      // 若期间已有更新的刷新，等待其完成，确保调用方返回时最新快照已应用。
      while (!disposed && sequence !== refreshSequence) {
        const newer = latestRefresh
        if (!newer) break
        await newer
        if (newer === latestRefresh) break
      }
    })
  }

  /** 首次进入或重试时读取宿主状态与插件目录。 */
  async function load() {
    await refresh()
  }

  let timer: ReturnType<typeof setInterval> | undefined
  let polling = false
  /** 记录安装前是否已安装，仅用于成功通知区分「已更新」与「已安装」。 */
  const updating = new Set<string>()

  function stopPolling() {
    if (timer !== undefined) clearInterval(timer)
    timer = undefined
  }

  function ensurePolling() {
    if (disposed || timer !== undefined) return
    timer = setInterval(() => void poll(), POLL_INTERVAL)
  }

  function clearError(pluginId: string) {
    if (!(pluginId in errors.value)) return
    const next = { ...errors.value }
    delete next[pluginId]
    errors.value = next
  }

  function clearStarting(pluginId: string) {
    if (!(pluginId in starting.value)) return
    const next = { ...starting.value }
    delete next[pluginId]
    starting.value = next
  }

  function finish(pluginId: string) {
    const next = { ...pending.value }
    delete next[pluginId]
    pending.value = next
    updating.delete(pluginId)
    if (!Object.keys(next).length) stopPolling()
  }

  async function poll() {
    if (polling || disposed) return
    const entries = Object.entries(pending.value)
    if (!entries.length) {
      stopPolling()
      return
    }
    polling = true
    const completed: { pluginId: string; taskId: string; label: string; wasUpdate: boolean }[] = []
    try {
      await Promise.all(
        entries.map(async ([pluginId, task]) => {
          try {
            const detail = await taskApi.detail(task.taskId)
            if (disposed || pending.value[pluginId]?.taskId !== task.taskId) return
            if (detail.status === 'succeeded') {
              const wasUpdate = updating.has(pluginId)
              // 保留 pending 锁定安装与卸载，等完成刷新应用最新快照后再解除。
              pending.value = {
                ...pending.value,
                [pluginId]: { ...task, status: detail.status, stage: detail.stage },
              }
              completed.push({ pluginId, taskId: task.taskId, label: task.label, wasUpdate })
            } else if (TERMINAL_STATUS.has(detail.status)) {
              finish(pluginId)
              const message = detail.failure?.message?.trim()
              errors.value = { ...errors.value, [pluginId]: message || INSTALL_FAILURE_FALLBACK }
            } else {
              pending.value = {
                ...pending.value,
                [pluginId]: { ...task, status: detail.status, stage: detail.stage },
              }
            }
          } catch (cause) {
            if (disposed || pending.value[pluginId]?.taskId !== task.taskId) return
            finish(pluginId)
            errors.value = {
              ...errors.value,
              [pluginId]: getApiErrorMessage(cause, '读取动漫插件安装任务失败'),
            }
          }
        }),
      )
      if (disposed) return
      if (completed.length) {
        await refresh()
        if (disposed) return
        const messages: string[] = []
        for (const item of completed) {
          if (pending.value[item.pluginId]?.taskId !== item.taskId) continue
          finish(item.pluginId)
          messages.push(item.wasUpdate ? `已更新 ${item.label}` : `已安装 ${item.label}`)
        }
        if (messages.length) notice.value = messages.join('，')
      }
    } finally {
      polling = false
      if (!disposed && !Object.keys(pending.value).length) stopPolling()
    }
  }

  async function install(plugin: AnimePluginInstallTarget) {
    if (pending.value[plugin.id] || starting.value[plugin.id] || removing.value === plugin.id) return
    const label = plugin.name || plugin.id
    starting.value = { ...starting.value, [plugin.id]: label }
    clearError(plugin.id)
    actionError.value = ''
    notice.value = ''
    try {
      const { taskId } = await animeApi.installPlugin(plugin.id)
      if (disposed) return
      if (plugin.installed) updating.add(plugin.id)
      else updating.delete(plugin.id)
      pending.value = {
        ...pending.value,
        [plugin.id]: { taskId, label, status: 'queued', stage: '' },
      }
      ensurePolling()
    } catch (cause) {
      if (disposed) return
      errors.value = {
        ...errors.value,
        [plugin.id]: getApiErrorMessage(cause, '动漫插件安装受理失败'),
      }
    } finally {
      if (!disposed) clearStarting(plugin.id)
    }
  }

  async function removePlugin(plugin: AnimePluginRemoveTarget) {
    if (removing.value || pending.value[plugin.id] || starting.value[plugin.id]) return
    clearError(plugin.id)
    actionError.value = ''
    notice.value = ''
    removing.value = plugin.id
    try {
      await animeApi.removePlugin(plugin.id)
      if (disposed) return
      notice.value = `已卸载 ${plugin.name || plugin.id}`
      await refresh()
    } catch (cause) {
      if (disposed) return
      errors.value = {
        ...errors.value,
        [plugin.id]: getApiErrorMessage(cause, '卸载动漫插件失败'),
      }
    } finally {
      if (!disposed) removing.value = ''
    }
  }

  /** 打开仓库对话框时清空上次动作错误，避免重开后仍显示旧提示。 */
  function clearRepositoryError() {
    repositoryError.value = ''
  }

  async function addRepository(url: string) {
    if (repositoryBusy.value) return
    const value = url.trim()
    if (!value) {
      repositoryError.value = '请输入动漫插件仓库地址'
      return
    }
    repositoryBusy.value = 'add'
    repositoryError.value = ''
    actionError.value = ''
    notice.value = ''
    try {
      const added = await animeApi.addRepository(value)
      if (disposed) return
      notice.value = `已添加动漫插件仓库 ${added.name || added.url}`
      await refresh()
    } catch (cause) {
      if (disposed) return
      repositoryError.value = getApiErrorMessage(cause, '添加动漫插件仓库失败')
    } finally {
      if (!disposed) repositoryBusy.value = ''
    }
  }

  async function removeRepository(repository: AnimeRepositoryTarget) {
    if (repositoryBusy.value) return
    repositoryBusy.value = repository.id
    repositoryError.value = ''
    actionError.value = ''
    notice.value = ''
    try {
      await animeApi.removeRepository(repository.id)
      if (disposed) return
      notice.value = `已移除动漫插件仓库 ${repository.name || repository.url}`
      await refresh()
    } catch (cause) {
      if (disposed) return
      repositoryError.value = getApiErrorMessage(cause, '移除动漫插件仓库失败')
    } finally {
      if (!disposed) repositoryBusy.value = ''
    }
  }

  function dispose() {
    disposed = true
    stopPolling()
    starting.value = {}
    updating.clear()
  }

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
    starting,
    removing,
    repositoryBusy,
    repositoryError,
    host,
    installed,
    repositories,
    repositoryErrors,
    repositoryViews,
    views,
    clearRepositoryError,
    loadStatus,
    loadCatalog,
    load,
    refresh,
    install,
    removePlugin,
    addRepository,
    removeRepository,
    dispose,
  }
}

export type AnimePluginsModel = ReturnType<typeof useAnimePlugins>
