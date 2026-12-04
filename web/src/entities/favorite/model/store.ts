import { computed, ref } from 'vue'
import { defineStore } from 'pinia'
import { getApiErrorMessage } from '@/shared/api/http'
import { favoritesApi, type FavoriteItem } from '../api'

export const FAVORITES_PAGE_SIZE = 48

/** 本地喜欢的分页与排序；阅读端收藏页和管理端收藏共用同一份状态。 */
export const useFavoritesStore = defineStore('favorites', () => {
  const items = ref<FavoriteItem[]>([])
  const total = ref(0)
  const loaded = ref(false)
  const stale = ref(false)
  const oldest = ref(false)
  const basePage = ref(1)
  const page = ref(0)
  const loading = ref(false)
  const error = ref('')
  const loadMoreError = ref('')
  const hasMore = computed(() => items.value.length < total.value)

  async function fetchPage(target: number, append = false) {
    if (append && (loading.value || !hasMore.value)) return
    loading.value = true
    if (append) loadMoreError.value = ''
    else error.value = ''
    try {
      const data = await favoritesApi.list(oldest.value, target, FAVORITES_PAGE_SIZE)
      items.value = append
        ? [...items.value, ...data.items.filter((item) => !items.value.some((old) => old.targetId === item.targetId))]
        : data.items
      total.value = data.total
      page.value = target
      if (!append) basePage.value = target
      if (!append) stale.value = false
      loaded.value = true
    } catch (reason) {
      const message = getApiErrorMessage(reason, '收藏加载失败')
      if (append) loadMoreError.value = message
      else error.value = message
    } finally {
      loading.value = false
    }
  }

  /** 写操作成功后标记过期；收藏页进入时重读，避免沿用操作前的列表与计数。 */
  function markStale() {
    if (loaded.value) stale.value = true
  }

  async function ensureFresh() {
    if (!loaded.value) {
      if (!loading.value) await fetchPage(1)
      return
    }
    if (stale.value && !loading.value) await reloadLoaded()
  }

  async function changeOrder() {
    await fetchPage(1)
  }

  /** 取消喜欢后重读当前已加载窗口；删项会让后续页面前移，不能只删本地卡片。 */
  async function reloadLoaded() {
    if (loading.value) return
    const first = basePage.value
    const last = Math.max(first, page.value)
    loading.value = true
    error.value = ''
    try {
      const pages = await Promise.all(
        Array.from({ length: last - first + 1 }, (_, offset) =>
          favoritesApi.list(oldest.value, first + offset, FAVORITES_PAGE_SIZE),
        ),
      )
      const latest = pages[pages.length - 1]!
      const collected = pages.flatMap((data) => data.items)
      items.value = collected
      total.value = latest.total
      loaded.value = true
      stale.value = false
      page.value = last
      if (!collected.length && latest.total > 0) {
        basePage.value = 1
        page.value = 0
        loading.value = false
        await fetchPage(1)
      }
    } catch (reason) {
      error.value = getApiErrorMessage(reason, '收藏加载失败')
    } finally {
      loading.value = false
    }
  }

  return {
    items,
    total,
    loaded,
    stale,
    oldest,
    basePage,
    page,
    loading,
    error,
    loadMoreError,
    hasMore,
    fetchPage,
    markStale,
    ensureFresh,
    changeOrder,
    reloadLoaded,
  }
})
