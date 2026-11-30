import { ref } from 'vue'
import { getApiErrorMessage } from '@/shared/api/http'
import { onlineFavoriteApi, type OnlineUpdate } from '@/entities/online-favorite'
import type { OnlineUpdateGroup } from './updates'

export const ONLINE_UPDATES_PAGE_SIZE = 20

/** 管理端更新动态：服务端分页；确认已看后刷新当前页并同步收藏计数。 */
export function useOnlineUpdates() {
  const items = ref<OnlineUpdate[]>([])
  const page = ref(1)
  const total = ref(0)
  const pageSize = ONLINE_UPDATES_PAGE_SIZE
  const loading = ref(false)
  const loaded = ref(false)
  const error = ref('')
  const pending = ref<Set<string>>(new Set())

  function isPending(groupKey: string) {
    return pending.value.has(groupKey)
  }

  function setPending(groupKey: string, active: boolean) {
    const next = new Set(pending.value)
    if (active) next.add(groupKey)
    else next.delete(groupKey)
    pending.value = next
  }

  async function load(target = page.value) {
    loading.value = true
    error.value = ''
    try {
      const data = await onlineFavoriteApi.updates(target, pageSize)
      items.value = data.items
      page.value = data.page
      total.value = data.total
      loaded.value = true
    } catch (cause) {
      error.value = getApiErrorMessage(cause, '更新动态读取失败')
    } finally {
      loading.value = false
    }
  }

  async function setPage(target: number) {
    if (target < 1 || target === page.value) return
    await load(target)
  }

  async function markSeen(group: OnlineUpdateGroup): Promise<boolean> {
    if (isPending(group.key)) return false
    setPending(group.key, true)
    error.value = ''
    try {
      await onlineFavoriteApi.seen(group.sourceId, group.workKey)
      await reloadAfterSeen()
      return true
    } catch (cause) {
      error.value = getApiErrorMessage(cause, '确认已看失败')
      return false
    } finally {
      setPending(group.key, false)
    }
  }

  async function reloadAfterSeen() {
    await load()
    if (items.value.length === 0 && page.value > 1) {
      await load(page.value - 1)
    }
  }

  return {
    items,
    page,
    total,
    pageSize,
    loading,
    loaded,
    error,
    isPending,
    load,
    refresh: () => load(),
    setPage,
    markSeen,
  }
}
