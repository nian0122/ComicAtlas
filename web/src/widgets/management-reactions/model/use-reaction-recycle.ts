import { computed, ref } from 'vue'
import type { Task } from '@/entities/task'
import {
  batchPreviewExpired,
  confirmBatchPreview,
  createBatchPreview,
  dislikedTrashFilter,
  type BatchItem,
  type BatchPreview,
  type BatchRequest,
} from '@/features/manage-items'
import { getApiErrorMessage } from '@/shared/api/http'
import { randomUUID } from '@/shared/lib/uuid'
import type { RecycleGroup, RecycleRequest } from './recycle'

export interface RecycleGroupState {
  targetType: RecycleGroup['targetType']
  preview: BatchPreview
  items: BatchItem[]
  key: string
  task: Task | null
}

export interface RecycleSummary {
  selectedCount: number
  eligibleCount: number
  blockedCount: number
}

const typeLabels: Record<RecycleGroup['targetType'], string> = { comic: '漫画', chapter: '章节', media: '媒体' }

function requestFor(group: RecycleGroup): BatchRequest {
  if (group.scope === 'filter') {
    return group.targetType === 'chapter'
      ? {
          operation: 'chapter_trash',
          targetSelection: { mode: 'filter', filter: dislikedTrashFilter('chapter') },
        }
      : {
          operation: 'media_trash',
          targetSelection: { mode: 'filter', filter: dislikedTrashFilter('media', group.mediaType) },
        }
  }
  return group.targetType === 'comic'
    ? { operation: 'comic_trash', selection: { mode: 'ids', ids: [...group.ids] } }
    : {
        operation: group.targetType === 'chapter' ? 'chapter_trash' : 'media_trash',
        targetSelection: { mode: 'ids', ids: [...group.ids] },
      }
}

/** 本地标记账本的回收：只复用冻结预览、确认令牌与提交顺序，弹窗由账本自己持有。 */
export function useReactionRecycle(options: { writable: () => boolean; onRecycled: () => void | Promise<void> }) {
  const open = ref(false)
  const busy = ref(false)
  const error = ref('')
  const groups = ref<RecycleGroupState[]>([])
  const previews = ref<Record<string, string | null>>({})

  const summary = computed<RecycleSummary>(() => ({
    selectedCount: groups.value.reduce((total, group) => total + group.preview.selectedCount, 0),
    eligibleCount: groups.value.reduce((total, group) => total + group.preview.eligibleCount, 0),
    blockedCount: groups.value.reduce((total, group) => total + group.preview.blockedCount, 0),
  }))
  const items = computed(() =>
    groups.value.flatMap((group) =>
      group.items.map((item) => ({ ...item, title: `${typeLabels[group.targetType]} · ${item.title}` })),
    ),
  )
  const pendingCount = computed(
    () => groups.value.filter((group) => !group.task && group.preview.eligibleCount > 0).length,
  )
  const expiresAt = computed(() => groups.value.map((group) => group.preview.expiresAt).sort()[0] ?? '')
  const canSubmit = computed(
    () =>
      !busy.value &&
      pendingCount.value > 0 &&
      groups.value.every((group) => group.task || !batchPreviewExpired(group.preview)),
  )

  function reset() {
    open.value = false
    error.value = ''
    groups.value = []
    previews.value = {}
  }

  async function recycle(payload: RecycleRequest) {
    if (!options.writable()) return
    const valid = payload.groups.filter((group) =>
      group.scope === 'filter' ? group.targetType !== 'comic' : group.ids.length > 0,
    )
    if (!valid.length) return
    reset()
    previews.value = Object.fromEntries(valid.flatMap((group) => group.previews).map((item) => [item.id, item.url]))
    busy.value = true
    try {
      const states: RecycleGroupState[] = []
      for (const group of valid) {
        const request = requestFor(group)
        const content = await createBatchPreview(request, {
          preview: (value) => {
            if (value.operation !== request.operation || !value.confirmationToken)
              throw new Error('操作预览契约不完整，请重新核对')
            if (batchPreviewExpired(value)) throw new Error('操作预览已过期，请重新选择')
          },
        })
        states.push({
          targetType: group.targetType,
          preview: content.preview,
          items: content.items,
          key: randomUUID(),
          task: null,
        })
      }
      groups.value = states
      open.value = true
    } catch (reason) {
      error.value = getApiErrorMessage(reason, '回收预览失败，请重新核对')
    } finally {
      busy.value = false
    }
  }

  async function submit() {
    if (busy.value || !open.value) return
    const pending = groups.value.filter((group) => !group.task && group.preview.eligibleCount > 0)
    if (!pending.length) {
      reset()
      return
    }
    if (pending.some((group) => batchPreviewExpired(group.preview))) {
      error.value = '部分预览已过期，请关闭后重新选择剩余类型'
      return
    }
    busy.value = true
    error.value = ''
    let failure: unknown = null
    for (const group of pending) {
      try {
        group.task = await confirmBatchPreview(group.preview, group.key)
      } catch (reason) {
        failure = reason
        break
      }
    }
    const submitted = groups.value.filter((group) => group.task).length
    if (failure) {
      error.value = submitted
        ? `已提交 ${submitted} 个类型，剩余类型提交失败：${getApiErrorMessage(failure, '请重试剩余类型')}`
        : getApiErrorMessage(failure, '回收提交失败，请重试')
      busy.value = false
      return
    }
    busy.value = false
    reset()
    await options.onRecycled()
  }

  function close() {
    if (busy.value) return
    reset()
  }

  return {
    open,
    busy,
    error,
    groups,
    previews,
    summary,
    items,
    pendingCount,
    expiresAt,
    canSubmit,
    recycle,
    submit,
    close,
  }
}
