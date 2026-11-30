import { computed, ref } from 'vue'
import { trashApi, type TrashEntry } from '@/entities/trash'
import type { WorkspaceContext } from './workspace-context'

export interface TrashDeps {
  reload: () => void
}

/** 回收站：列表、分页、未收尾计数。 */
export function useTrash(ctx: WorkspaceContext, deps: TrashDeps) {
  const trash = ref<TrashEntry[]>([]),
    trashPage = ref(1),
    trashBasePage = ref(1),
    trashTotal = ref(0),
    trashLoadingMore = ref(false),
    trashLoadMoreError = ref(''),
    trashKeyword = ref('')
  type TrashPending = { trashing: number; restoring: number; purging: number }
  const trashPending = ref<TrashPending | null>(null)
  const trashPendingTotal = computed(() =>
    trashPending.value ? trashPending.value.trashing + trashPending.value.restoring + trashPending.value.purging : 0,
  )
  async function loadTrash(generation: number) {
    const requestedPage = trashPage.value
    const result = await trashApi.list({ page: requestedPage, pageSize: 20, keyword: trashKeyword.value })
    if (generation === ctx.generation.scope && !ctx.isDisposed()) {
      trash.value = result.items
      trashTotal.value = result.total
      trashBasePage.value = requestedPage
      void loadTrashPending()
    }
  }
  async function loadTrashPending() {
    const generation = ++ctx.generation.trashPending
    try {
      const [trashing, restoring, purging] = await Promise.all([
        trashApi.list({ page: 1, pageSize: 1, state: 'trashing' }),
        trashApi.list({ page: 1, pageSize: 1, state: 'restoring' }),
        trashApi.list({ page: 1, pageSize: 1, state: 'purging' }),
      ])
      if (ctx.isDisposed() || generation !== ctx.generation.trashPending) return
      trashPending.value = { trashing: trashing.total, restoring: restoring.total, purging: purging.total }
    } catch {
      if (!ctx.isDisposed() && generation === ctx.generation.trashPending) trashPending.value = null
    }
  }
  async function loadMoreTrash() {
    if (ctx.section.value !== 'trash' || ctx.loading.value || trashLoadingMore.value) return
    if (!trash.value.length || trashTotal.value === 0 || trash.value.length >= trashTotal.value) return
    if (trashPage.value * 20 >= trashTotal.value) return
    const generation = ctx.generation.scope,
      next = trashPage.value + 1
    trashLoadingMore.value = true
    trashLoadMoreError.value = ''
    try {
      const result = await trashApi.list({ page: next, pageSize: 20, keyword: trashKeyword.value })
      if (ctx.isDisposed() || generation !== ctx.generation.scope) return
      trash.value = [...trash.value, ...result.items.filter((item) => !trash.value.some((row) => row.id === item.id))]
      trashTotal.value = result.total
      trashPage.value = next
    } catch (e) {
      if (!ctx.isDisposed() && generation === ctx.generation.scope) trashLoadMoreError.value = ctx.message(e)
    } finally {
      if (!ctx.isDisposed() && generation === ctx.generation.scope) trashLoadingMore.value = false
    }
  }
  function goTrashPage(target: number) {
    if (ctx.loading.value || trashBasePage.value === target) return
    const pages = Math.max(1, Math.ceil(trashTotal.value / 20))
    if (target < 1 || target > pages) return
    trashPage.value = target
    deps.reload()
  }

  return {
    trash,
    trashPage,
    trashBasePage,
    trashTotal,
    trashLoadingMore,
    trashLoadMoreError,
    trashKeyword,
    trashPending,
    trashPendingTotal,
    loadTrash,
    loadTrashPending,
    loadMoreTrash,
    goTrashPage,
  }
}
