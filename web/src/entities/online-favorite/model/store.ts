import { computed, ref } from 'vue'
import { defineStore } from 'pinia'
import { getApiErrorMessage } from '@/shared/api/http'
import { onlineFavoriteApi } from '../api'
import type { OnlineFavorite, OnlineFavoriteInput } from './types'

function keyOf(sourceId: string, workKey: string) {
  return `${sourceId}\u0000${workKey}`
}

/**
 * 在线收藏是跨收藏页、源页、全源结果与作品页共享的状态。
 * 切换采用乐观更新；失败回滚并在页面显示一条 status 文案。
 */
export const useOnlineFavorites = defineStore('online-favorites', () => {
  const items = ref<OnlineFavorite[]>([])
  const loading = ref(false)
  const loaded = ref(false)
  const error = ref('')
  const message = ref('')
  /** 提示来自失败时用 role="alert" 与错误色；成功提示保持中性。 */
  const messageError = ref(false)
  const pending = ref<Set<string>>(new Set())
  const count = computed(() => items.value.length)
  let listSequence = 0

  function isFavorite(sourceId: string, workKey: string) {
    return items.value.some((item) => item.sourceId === sourceId && item.workKey === workKey)
  }

  function isPending(sourceId: string, workKey: string) {
    return pending.value.has(keyOf(sourceId, workKey))
  }

  function setPending(key: string, active: boolean) {
    const next = new Set(pending.value)
    if (active) next.add(key)
    else next.delete(key)
    pending.value = next
  }

  async function load() {
    const sequence = ++listSequence
    loading.value = true
    error.value = ''
    try {
      const data = await onlineFavoriteApi.list()
      if (sequence !== listSequence) return
      items.value = data.items
      loaded.value = true
    } catch (cause) {
      if (sequence === listSequence) error.value = getApiErrorMessage(cause, '收藏读取失败')
    } finally {
      if (sequence === listSequence) loading.value = false
    }
  }

  /**
   * 写操作成功后重新读取服务端收藏，覆盖乐观结果。
   * 写操作已经成功，重新读取失败时保留当前列表；下次显式读取会重新暴露错误。
   */
  async function refresh() {
    const sequence = ++listSequence
    // 覆盖读取取代尚未完成的显式读取，由这里结束它的加载态。
    loading.value = false
    try {
      const data = await onlineFavoriteApi.list()
      if (sequence !== listSequence) return
      items.value = data.items
      loaded.value = true
      error.value = ''
    } catch {
      // 保留写操作后的本地列表；显式刷新会显示读取失败。
    }
  }

  async function remove(sourceId: string, workKey: string) {
    const key = keyOf(sourceId, workKey)
    if (pending.value.has(key)) return
    const previous = items.value
    if (!previous.some((item) => keyOf(item.sourceId, item.workKey) === key)) return
    setPending(key, true)
    message.value = ''
    messageError.value = false
    items.value = previous.filter((item) => keyOf(item.sourceId, item.workKey) !== key)
    try {
      await onlineFavoriteApi.remove(sourceId, workKey)
      await refresh()
      message.value = '已取消收藏'
    } catch (cause) {
      items.value = previous
      messageError.value = true
      message.value = getApiErrorMessage(cause, '取消收藏失败')
    } finally {
      setPending(key, false)
    }
  }

  async function toggle(input: OnlineFavoriteInput) {
    const key = keyOf(input.sourceId, input.workKey)
    if (pending.value.has(key)) return
    if (isFavorite(input.sourceId, input.workKey)) {
      await remove(input.sourceId, input.workKey)
      return
    }
    const previous = items.value
    const temporary: OnlineFavorite = {
      ...input,
      sourceName: input.sourceName ?? '',
      sourceAvailable: true,
      createdAt: new Date().toISOString(),
      comicId: '',
      binding: 'none',
      downloadedChapters: 0,
      newChapters: 0,
      autoDownload: false,
      lastCheckedAt: '',
      lastError: '',
      latestChapter: null,
    }
    setPending(key, true)
    message.value = ''
    messageError.value = false
    items.value = [temporary, ...previous]
    try {
      const saved = await onlineFavoriteApi.add(input)
      items.value = items.value.map((item) =>
        keyOf(item.sourceId, item.workKey) === key
          ? { ...saved, sourceName: saved.sourceName || temporary.sourceName }
          : item,
      )
      await refresh()
      message.value = '已收藏'
    } catch (cause) {
      items.value = previous
      messageError.value = true
      message.value = getApiErrorMessage(cause, '收藏失败')
    } finally {
      setPending(key, false)
    }
  }

  async function saveTracking(sourceId: string, workKey: string, autoDownload: boolean): Promise<boolean> {
    const key = keyOf(sourceId, workKey)
    const previous = items.value
    messageError.value = false
    items.value = previous.map((item) =>
      keyOf(item.sourceId, item.workKey) === key ? { ...item, autoDownload } : item,
    )
    try {
      const saved = await onlineFavoriteApi.tracking(sourceId, workKey, autoDownload)
      items.value = items.value.map((item) => (keyOf(item.sourceId, item.workKey) === key ? saved : item))
      await refresh()
      message.value = autoDownload ? '已开启自动下载' : '已关闭自动下载'
      return true
    } catch (cause) {
      items.value = previous
      messageError.value = true
      message.value = getApiErrorMessage(cause, '自动下载设置失败')
      return false
    }
  }

  async function seen(sourceId: string, workKey: string) {
    const key = keyOf(sourceId, workKey)
    const previous = items.value
    if (!previous.some((item) => keyOf(item.sourceId, item.workKey) === key && item.newChapters > 0)) return
    items.value = previous.map((item) =>
      keyOf(item.sourceId, item.workKey) === key ? { ...item, newChapters: 0 } : item,
    )
    try {
      await onlineFavoriteApi.seen(sourceId, workKey)
      await refresh()
    } catch {
      items.value = previous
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
    error,
    message,
    messageError,
    pending,
    count,
    isFavorite,
    isPending,
    load,
    toggle,
    remove,
    saveTracking,
    seen,
    clearError,
    clearMessage,
  }
})
