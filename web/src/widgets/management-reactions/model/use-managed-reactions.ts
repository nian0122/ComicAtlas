import { computed, onBeforeUnmount, ref } from 'vue'
import {
  managedReactionApi,
  reactionKey,
  type ManagedReaction,
  type ReactionQuery,
  type ReactionType,
} from '@/entities/managed-reaction'
import { getApiErrorMessage } from '@/shared/api/http'

export const REACTION_PAGE_SIZE = 20

export interface ReactionFilters {
  targetType: ReactionType | ''
  mediaType: '' | 'image' | 'video'
  value: '' | 'like' | 'dislike'
  includeTrashed: boolean
  oldest: boolean
}

export interface ReactionFeedOptions {
  filters: ReactionFilters
  /** 重新读取整页后回传，供上层把选集快照换成同一身份的当前状态。 */
  onLoaded?: (rows: ManagedReaction[]) => void
}

/** 标记分页：一次一种筛选口径，页码与追加状态只跟随当前查询。 */
export function useManagedReactionFeed(options: ReactionFeedOptions) {
  const rows = ref<ManagedReaction[]>([]),
    page = ref(1),
    loadedPage = ref(1),
    total = ref(0),
    loading = ref(false),
    loadingMore = ref(false),
    hasLoaded = ref(false),
    listFailed = ref(false),
    error = ref(''),
    appendError = ref('')
  const hasMore = computed(() => rows.value.length < total.value)
  let generation = 0,
    controller: AbortController | null = null,
    disposed = false
  function reset() {
    generation++
    controller?.abort()
    controller = null
    rows.value = []
    total.value = 0
    page.value = 1
    loadedPage.value = 1
    hasLoaded.value = false
    listFailed.value = false
    error.value = ''
    appendError.value = ''
    loadingMore.value = false
  }
  async function load(append = false) {
    if (append && (loading.value || loadingMore.value || listFailed.value || !hasMore.value)) return
    const current = ++generation
    controller?.abort()
    controller = new AbortController()
    if (append) loadingMore.value = true
    else {
      loading.value = true
      loadingMore.value = false
      appendError.value = ''
      listFailed.value = false
      error.value = ''
    }
    const target = append ? loadedPage.value + 1 : page.value
    const query: ReactionQuery = {
      page: target,
      pageSize: REACTION_PAGE_SIZE,
      targetType: options.filters.targetType,
      value: options.filters.value,
      mediaType: options.filters.targetType === 'media' ? options.filters.mediaType : undefined,
      includeTrashed: options.filters.includeTrashed,
      oldest: options.filters.oldest,
    }
    try {
      const result = await managedReactionApi.list(query, controller.signal)
      if (disposed || current !== generation) return
      // 清理或筛选后末页可能已经不存在，按服务端总数回到最后一页，不保留空页页码。
      if (!append && result.total > 0 && target > Math.ceil(result.total / REACTION_PAGE_SIZE)) {
        page.value = Math.ceil(result.total / REACTION_PAGE_SIZE)
        loadedPage.value = page.value
        await load()
        return
      }
      if (!append && !result.total) {
        page.value = 1
        loadedPage.value = 1
      }
      if (append) {
        rows.value = [
          ...rows.value,
          ...result.items.filter((item) => !rows.value.some((row) => reactionKey(row) === reactionKey(item))),
        ]
        loadedPage.value = target
      } else {
        rows.value = result.items
        page.value = target
        loadedPage.value = target
        options.onLoaded?.(result.items)
      }
      total.value = result.total
      hasLoaded.value = true
    } catch (e) {
      if (!disposed && current === generation) {
        if (append) appendError.value = getApiErrorMessage(e, '追加本地标记失败')
        else {
          listFailed.value = true
          error.value = getApiErrorMessage(e, '读取本地标记失败')
        }
      }
    } finally {
      if (!disposed && current === generation) {
        if (append) loadingMore.value = false
        else loading.value = false
      }
    }
  }
  function changePage(next: number) {
    if (loading.value || loadingMore.value) return
    page.value = next
    loadedPage.value = next
    void load()
  }
  function loadMore() {
    void load(true)
  }
  function retryLoadMore() {
    appendError.value = ''
    void load(true)
  }
  onBeforeUnmount(() => {
    disposed = true
    generation++
    controller?.abort()
  })
  return {
    rows,
    page,
    total,
    loading,
    loadingMore,
    hasLoaded,
    hasMore,
    listFailed,
    error,
    appendError,
    reset,
    load,
    changePage,
    loadMore,
    retryLoadMore,
  }
}
