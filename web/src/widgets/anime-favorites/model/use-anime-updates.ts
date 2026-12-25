import { ref } from 'vue'
import { animeApi, useAnimeFavoriteStore, type AnimeUpdateItem } from '@/entities/anime'
import { getApiErrorMessage } from '@/shared/api/http'
import type { AnimeUpdateGroup } from './updates'

export const ANIME_UPDATES_PAGE_SIZE = 20

/** 管理端动漫更新动态：服务端分页；全部已看调用 seen 后刷新当前页与收藏计数。 */
export function useAnimeUpdates() {
  const favorites = useAnimeFavoriteStore()
  const items = ref<AnimeUpdateItem[]>([])
  const page = ref(1)
  const total = ref(0)
  const pageSize = ANIME_UPDATES_PAGE_SIZE
  const loading = ref(false)
  const loaded = ref(false)
  const error = ref('')
  const pending = ref<Set<string>>(new Set())
  let sequence = 0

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
    const request = ++sequence
    loading.value = true
    error.value = ''
    try {
      const data = await animeApi.updates(target, pageSize)
      if (request !== sequence) return
      items.value = data.items
      page.value = data.page
      total.value = data.total
      loaded.value = true
    } catch (cause) {
      if (request === sequence) error.value = getApiErrorMessage(cause, '动漫更新读取失败')
    } finally {
      if (request === sequence) loading.value = false
    }
  }

  async function setPage(target: number) {
    if (target < 1 || target === page.value) return
    await load(target)
  }

  async function reloadAfterSeen() {
    await load()
    if (items.value.length === 0 && page.value > 1) await load(page.value - 1)
  }

  async function markSeen(group: AnimeUpdateGroup): Promise<boolean> {
    if (isPending(group.key)) return false
    setPending(group.key, true)
    error.value = ''
    try {
      const saved = await favorites.seen(group.sourceId, group.workKey)
      if (!saved) {
        error.value = favorites.message || '确认已看失败'
        return false
      }
      await reloadAfterSeen()
      return true
    } catch (cause) {
      error.value = getApiErrorMessage(cause, '确认已看失败')
      return false
    } finally {
      setPending(group.key, false)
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
