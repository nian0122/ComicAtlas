import { computed, ref } from 'vue'
import { defineStore } from 'pinia'
import { getApiErrorMessage } from '@/shared/api/http'
import { animeApi } from '../api'
import type { AnimeFavoriteInput, AnimeFavoriteView } from './types'

/** 收藏动作以来源与作品 URL 标识，首次收藏完成前也能正确锁定同一作品。 */
export function animeFavoriteKey(sourceId: string, url: string) {
  return `${sourceId}\u0000${url}`
}

/**
 * 动漫收藏是阅读端、管理端工作区、收藏页与更新动态共享的状态。
 * 切换采用乐观更新；失败回滚并给出安全文案，完成后静默刷新服务端快照。
 */
export const useAnimeFavoriteStore = defineStore('anime-favorites', () => {
  const items = ref<AnimeFavoriteView[]>([])
  const loading = ref(false)
  const loaded = ref(false)
  const stale = ref(false)
  const error = ref('')
  const message = ref('')
  /** 提示来自失败时用 role="alert" 与错误色；成功提示保持中性。 */
  const messageError = ref(false)
  const pending = ref<Set<string>>(new Set())
  const count = computed(() => items.value.length)
  const newEpisodeTotal = computed(() => items.value.reduce((total, item) => total + item.newEpisodes, 0))
  let listSequence = 0
  let activeLoad: Promise<void> | undefined
  let visibilityBound = false

  function setPending(key: string, active: boolean) {
    const next = new Set(pending.value)
    if (active) next.add(key)
    else next.delete(key)
    pending.value = next
  }

  function findFavorite(sourceId: string, url: string) {
    return items.value.find((item) => item.sourceId === sourceId && item.url === url)
  }

  function isFavorite(sourceId: string, workKey: string) {
    if (!workKey) return false
    return items.value.some((item) => item.sourceId === sourceId && item.workKey === workKey)
  }

  function isFavoriteUrl(sourceId: string, url: string) {
    if (!url) return false
    return Boolean(findFavorite(sourceId, url))
  }

  function isPending(sourceId: string, url: string) {
    return pending.value.has(animeFavoriteKey(sourceId, url))
  }

  function newEpisodesFor(sourceId: string, url: string) {
    return findFavorite(sourceId, url)?.newEpisodes ?? 0
  }

  /** 收藏页、工作区重新可见时刷新已失效的收藏快照（例如刚看完一集）。 */
  function bindVisibilityRefresh() {
    if (visibilityBound || typeof document === 'undefined') return
    visibilityBound = true
    document.addEventListener('visibilitychange', () => {
      if (document.visibilityState === 'visible' && stale.value) void refresh()
    })
  }

  async function load(): Promise<void> {
    bindVisibilityRefresh()
    if (activeLoad) return activeLoad
    const sequence = ++listSequence
    loading.value = true
    error.value = ''
    const run = (async () => {
      try {
        const data = await animeApi.favorites()
        if (sequence !== listSequence) return
        items.value = data.items
        loaded.value = true
        stale.value = false
      } catch (cause) {
        if (sequence === listSequence) error.value = getApiErrorMessage(cause, '动漫收藏读取失败')
      } finally {
        if (sequence === listSequence) loading.value = false
      }
    })()
    activeLoad = run
    try {
      await run
    } finally {
      if (activeLoad === run) activeLoad = undefined
    }
  }

  /**
   * 写操作成功后重新读取服务端收藏，覆盖乐观结果。
   * 写操作已经成功，重新读取失败时保留当前列表；下次显式读取会重新暴露错误。
   */
  async function refresh(): Promise<void> {
    const sequence = ++listSequence
    // 覆盖读取取代尚未完成的显式读取，由这里结束它的加载态。
    loading.value = false
    try {
      const data = await animeApi.favorites()
      if (sequence !== listSequence) return
      items.value = data.items
      loaded.value = true
      stale.value = false
      error.value = ''
    } catch {
      // 保留写操作后的本地列表；显式刷新会显示读取失败。
    }
  }

  async function ensureFresh(): Promise<void> {
    bindVisibilityRefresh()
    if (loading.value && activeLoad) return activeLoad
    if (loaded.value && !stale.value && !error.value) return
    await load()
  }

  function markStale() {
    stale.value = true
  }

  async function remove(favorite: AnimeFavoriteView): Promise<boolean> {
    const key = animeFavoriteKey(favorite.sourceId, favorite.url)
    if (pending.value.has(key)) return false
    if (!favorite.workKey) return false
    const previous = items.value
    const exists = previous.some((item) => item.sourceId === favorite.sourceId && item.url === favorite.url)
    if (!exists) return true
    setPending(key, true)
    message.value = ''
    messageError.value = false
    items.value = previous.filter((item) => !(item.sourceId === favorite.sourceId && item.url === favorite.url))
    try {
      await animeApi.removeFavorite(favorite.sourceId, favorite.workKey)
      await refresh()
      message.value = '已取消收藏'
      return true
    } catch (cause) {
      items.value = previous
      messageError.value = true
      message.value = getApiErrorMessage(cause, '取消收藏失败')
      return false
    } finally {
      setPending(key, false)
    }
  }

  async function toggle(input: AnimeFavoriteInput): Promise<boolean> {
    const key = animeFavoriteKey(input.sourceId, input.url)
    if (pending.value.has(key)) return false
    const existing = findFavorite(input.sourceId, input.url)
    if (existing) return remove(existing)
    const previous = items.value
    const temporary: AnimeFavoriteView = {
      sourceId: input.sourceId,
      workKey: '',
      url: input.url,
      title: input.title,
      posterUrl: input.posterUrl,
      type: input.type,
      sourceName: input.sourceName,
      sourceAvailable: true,
      newEpisodes: 0,
      createdAt: new Date().toISOString(),
    }
    setPending(key, true)
    message.value = ''
    messageError.value = false
    items.value = [temporary, ...previous]
    try {
      const saved = await animeApi.putFavorite(input.sourceId, input.url)
      const current = items.value
      const replaced = current.map((item) =>
        item.sourceId === input.sourceId && item.url === input.url
          ? { ...saved, sourceName: saved.sourceName || input.sourceName }
          : item,
      )
      // 覆盖读取可能已经先返回了服务端列表：列表里已有该作品时不再重复插入临时项。
      items.value = replaced.some((item) => item.sourceId === input.sourceId && item.url === input.url)
        ? replaced
        : [saved, ...current.filter((item) => item !== temporary)]
      loaded.value = true
      await refresh()
      message.value = '已收藏'
      return true
    } catch (cause) {
      items.value = previous
      messageError.value = true
      message.value = getApiErrorMessage(cause, '收藏失败')
      return false
    } finally {
      setPending(key, false)
    }
  }

  async function seen(sourceId: string, workKey: string): Promise<boolean> {
    const previous = items.value
    const matched = previous.some(
      (item) => item.sourceId === sourceId && item.workKey === workKey && item.newEpisodes > 0,
    )
    if (matched) {
      items.value = previous.map((item) =>
        item.sourceId === sourceId && item.workKey === workKey ? { ...item, newEpisodes: 0 } : item,
      )
    }
    message.value = ''
    messageError.value = false
    try {
      await animeApi.seenFavorite(sourceId, workKey)
      await refresh()
      return true
    } catch (cause) {
      if (matched) items.value = previous
      messageError.value = true
      message.value = getApiErrorMessage(cause, '确认已看失败')
      return false
    }
  }

  function clearError() {
    error.value = ''
  }

  function clearMessage() {
    message.value = ''
    messageError.value = false
  }

  return {
    items,
    loading,
    loaded,
    stale,
    error,
    message,
    messageError,
    pending,
    count,
    newEpisodeTotal,
    findFavorite,
    isFavorite,
    isFavoriteUrl,
    isPending,
    newEpisodesFor,
    load,
    refresh,
    ensureFresh,
    markStale,
    toggle,
    remove,
    seen,
    clearError,
    clearMessage,
  }
})
