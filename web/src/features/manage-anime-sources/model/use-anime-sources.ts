import { computed, ref } from 'vue'
import { animeApi, type AnimeManagedSource, type AnimeSourcePatch } from '@/entities/anime'
import { getApiErrorMessage } from '@/shared/api/http'
import {
  ANIME_SOURCE_SORT_MAX,
  ANIME_SOURCE_SORT_MIN,
  existingSourceGroups,
  normalizeSourceGroup,
  orderedManagedSources,
  validateSourceGroup,
} from './source-settings'

export type SourceMoveDirection = -1 | 1

/**
 * 管理端动漫来源设置：只读取本地来源与设置，所有动作乐观更新；
 * 失败回滚相关行并在原位给出安全错误，忙碌时锁定相关行。
 */
export function useAnimeSources() {
  const sources = ref<AnimeManagedSource[]>([])
  const loading = ref(false)
  const loaded = ref(false)
  const error = ref('')
  const pending = ref<Set<string>>(new Set())
  const errors = ref<Record<string, string>>({})
  let sequence = 0
  let disposed = false

  const ordered = computed(() => orderedManagedSources(sources.value))
  const groups = computed(() => existingSourceGroups(sources.value))

  function isPending(id: string) {
    return pending.value.has(id)
  }

  function setPending(ids: readonly string[], active: boolean) {
    const next = new Set(pending.value)
    for (const id of ids) {
      if (active) next.add(id)
      else next.delete(id)
    }
    pending.value = next
  }

  function clearErrors(ids: readonly string[]) {
    if (!ids.some((id) => id in errors.value)) return
    const next = { ...errors.value }
    for (const id of ids) delete next[id]
    errors.value = next
  }

  function setErrors(ids: readonly string[], message: string) {
    const next = { ...errors.value }
    for (const id of ids) next[id] = message
    errors.value = next
  }

  function applySource(saved: AnimeManagedSource) {
    sources.value = sources.value.map((item) => (item.id === saved.id ? saved : item))
  }

  function clearError(id: string) {
    clearErrors([id])
  }

  async function load(quiet = false): Promise<void> {
    if (disposed) return
    const request = ++sequence
    if (!quiet) loading.value = true
    error.value = ''
    try {
      const data = await animeApi.manageSources()
      if (disposed || request !== sequence) return
      sources.value = data.items
      loaded.value = true
    } catch (cause) {
      if (disposed || request !== sequence) return
      error.value = getApiErrorMessage(cause, '动漫来源读取失败')
    } finally {
      if (!disposed && request === sequence) loading.value = false
    }
  }

  function refresh(): Promise<void> {
    return load()
  }

  async function patchSource(
    source: AnimeManagedSource,
    patch: AnimeSourcePatch,
    fallbackMessage: string,
  ): Promise<boolean> {
    if (disposed || isPending(source.id)) return false
    const previous = sources.value
    clearErrors([source.id])
    sources.value = previous.map((item) => (item.id === source.id ? { ...item, ...patch } : item))
    setPending([source.id], true)
    try {
      const saved = await animeApi.updateSource(source.id, patch)
      if (disposed) return false
      applySource(saved)
      return true
    } catch (cause) {
      if (!disposed) {
        sources.value = previous
        setErrors([source.id], getApiErrorMessage(cause, fallbackMessage))
      }
      return false
    } finally {
      if (!disposed) setPending([source.id], false)
    }
  }

  function setEnabled(source: AnimeManagedSource, enabled: boolean): Promise<boolean> {
    return patchSource(source, { enabled }, enabled ? '启用来源失败' : '停用来源失败')
  }

  function toggleEnabled(source: AnimeManagedSource): Promise<boolean> {
    return setEnabled(source, !source.enabled)
  }

  function setHidden(source: AnimeManagedSource, hidden: boolean): Promise<boolean> {
    return patchSource(source, { hidden }, hidden ? '隐藏来源失败' : '恢复来源失败')
  }

  function toggleHidden(source: AnimeManagedSource): Promise<boolean> {
    return setHidden(source, !source.hidden)
  }

  async function setGroup(sourceIds: readonly string[], rawGroup: string): Promise<boolean> {
    if (disposed) return false
    const known = new Set(sources.value.map((source) => source.id))
    const ids = [...new Set(sourceIds)].filter((id) => known.has(id))
    if (!ids.length || ids.length > 200 || ids.some(isPending)) return false
    const invalid = validateSourceGroup(rawGroup)
    if (invalid) {
      setErrors(ids, invalid)
      return false
    }
    const group = normalizeSourceGroup(rawGroup)
    const previous = sources.value
    clearErrors(ids)
    sources.value = previous.map((item) => (ids.includes(item.id) ? { ...item, group } : item))
    setPending(ids, true)
    try {
      await animeApi.updateSourceGroups(ids, group)
      return !disposed
    } catch (cause) {
      if (!disposed) {
        sources.value = previous
        setErrors(ids, getApiErrorMessage(cause, '设置来源分组失败'))
      }
      return false
    } finally {
      if (!disposed) setPending(ids, false)
    }
  }

  async function move(source: AnimeManagedSource, direction: SourceMoveDirection): Promise<boolean> {
    if (disposed || isPending(source.id)) return false
    const current = orderedManagedSources(sources.value)
    const index = current.findIndex((item) => item.id === source.id)
    const targetIndex = index + direction
    if (index < 0 || targetIndex < 0 || targetIndex >= current.length) return false
    const neighbor = current[targetIndex]!
    if (isPending(neighbor.id)) return false
    clearErrors([source.id, neighbor.id])
    const previous = sources.value
    let changes: { id: string; sortOrder: number }[]
    if (source.sortOrder === neighbor.sortOrder) {
      const nextOrder = source.sortOrder + direction
      if (nextOrder < ANIME_SOURCE_SORT_MIN || nextOrder > ANIME_SOURCE_SORT_MAX) return false
      changes = [{ id: source.id, sortOrder: nextOrder }]
    } else {
      changes = [
        { id: source.id, sortOrder: neighbor.sortOrder },
        { id: neighbor.id, sortOrder: source.sortOrder },
      ]
    }
    setPending([source.id, neighbor.id], true)
    const optimistic = new Map(changes.map((change) => [change.id, change.sortOrder]))
    sources.value = previous.map((item) =>
      optimistic.has(item.id) ? { ...item, sortOrder: optimistic.get(item.id)! } : item,
    )
    const applied: string[] = []
    try {
      for (const change of changes) {
        const saved = await animeApi.updateSource(change.id, { sortOrder: change.sortOrder })
        applied.push(change.id)
        if (disposed) return false
        applySource(saved)
      }
      return true
    } catch (cause) {
      if (!disposed) {
        sources.value = previous
        setErrors([source.id], getApiErrorMessage(cause, '调整来源顺序失败'))
      }
      // 已成功的半次交换尽力写回原值，避免服务端顺序与本地回滚结果不一致。
      for (const id of applied) {
        const original = previous.find((item) => item.id === id)
        if (original) await animeApi.updateSource(id, { sortOrder: original.sortOrder }).catch(() => undefined)
      }
      return false
    } finally {
      if (!disposed) setPending([source.id, neighbor.id], false)
    }
  }

  function dispose() {
    disposed = true
    sequence += 1
  }

  return {
    sources,
    ordered,
    groups,
    loading,
    loaded,
    error,
    pending,
    errors,
    isPending,
    load,
    refresh,
    setEnabled,
    toggleEnabled,
    setHidden,
    toggleHidden,
    setGroup,
    move,
    clearError,
    dispose,
  }
}

export type AnimeSourcesModel = ReturnType<typeof useAnimeSources>
