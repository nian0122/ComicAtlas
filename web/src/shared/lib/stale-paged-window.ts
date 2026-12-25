import { computed, ref, shallowRef } from 'vue'
import { getApiErrorMessage } from '@/shared/api/http'

export interface PagedWindowPage<T> {
  items: T[]
  total: number
}

export interface PagedWindowOptions<T> {
  pageSize: number
  keyOf: (item: T) => string
  fetchPage: (page: number, pageSize: number) => Promise<PagedWindowPage<T>>
  errorMessage: string
  appendErrorMessage?: string
}

/**
 * 可追加、可标脏并原位重载的分页窗口。
 * 只处理请求代次、去重、总数和页码；具体排序、持久化与错误文案由调用方提供。
 */
export function createPagedWindow<T>(options: PagedWindowOptions<T>) {
  const items = shallowRef<T[]>([])
  const total = ref(0)
  const loaded = ref(false)
  const stale = ref(false)
  const basePage = ref(1)
  const page = ref(0)
  const loading = ref(false)
  const loadingMore = ref(false)
  const error = ref('')
  const loadMoreError = ref('')
  const hasMore = computed(() => items.value.length < total.value)
  let generation = 0

  function unique(values: T[]): T[] {
    const seen = new Set<string>()
    return values.filter((item) => {
      const key = options.keyOf(item)
      if (seen.has(key)) return false
      seen.add(key)
      return true
    })
  }

  async function fetchPage(target: number, append = false) {
    if (append && (loadingMore.value || loading.value || !hasMore.value)) return
    const current = ++generation
    if (append) loadingMore.value = true
    else loading.value = true
    error.value = ''
    loadMoreError.value = ''
    try {
      const data = await options.fetchPage(target, options.pageSize)
      if (current !== generation) return
      items.value = unique(append ? [...items.value, ...data.items] : data.items)
      total.value = data.total
      page.value = target
      loaded.value = true
      if (!append) {
        basePage.value = target
        stale.value = false
      }
    } catch (reason) {
      if (current !== generation) return
      const message = getApiErrorMessage(
        reason,
        append ? (options.appendErrorMessage ?? options.errorMessage) : options.errorMessage,
      )
      if (append) loadMoreError.value = message
      else error.value = message
    } finally {
      if (current === generation) {
        loading.value = false
        loadingMore.value = false
      }
    }
  }

  /** 只在已有成功结果时标脏，避免未进入列表就先发请求。 */
  function markStale() {
    if (loaded.value) stale.value = true
  }

  async function ensureFresh() {
    if (!loaded.value) {
      if (!loading.value) await fetchPage(1)
      return
    }
    if (stale.value && !loading.value && !loadingMore.value) await reloadLoaded()
  }

  /** 并行重读当前已加载页并原位替换；总数增长后窗口仍保留，收缩到空时回退第一页。 */
  async function reloadLoaded() {
    if (loading.value || loadingMore.value) return
    const first = basePage.value
    const last = Math.max(first, page.value)
    const current = ++generation
    loading.value = true
    error.value = ''
    try {
      const pages = await Promise.all(
        Array.from({ length: last - first + 1 }, (_, offset) => options.fetchPage(first + offset, options.pageSize)),
      )
      if (current !== generation) return
      const latest = pages[pages.length - 1]!
      items.value = unique(pages.flatMap((data) => data.items))
      total.value = latest.total
      loaded.value = true
      stale.value = false
      basePage.value = first
      page.value = last
      if (!items.value.length && latest.total > 0) {
        basePage.value = 1
        page.value = 0
        loading.value = false
        await fetchPage(1)
      }
    } catch (reason) {
      if (current === generation) error.value = getApiErrorMessage(reason, options.errorMessage)
    } finally {
      if (current === generation) loading.value = false
    }
  }

  return {
    items,
    total,
    loaded,
    stale,
    basePage,
    page,
    loading,
    loadingMore,
    error,
    loadMoreError,
    hasMore,
    fetchPage,
    markStale,
    ensureFresh,
    reloadLoaded,
  }
}
