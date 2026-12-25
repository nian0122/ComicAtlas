import { computed, nextTick, ref, type ComputedRef, type Ref } from 'vue'
import type { Task } from '@/entities/task'
import {
  batchPreviewExpired,
  confirmBatchPreview,
  createBatchPreview,
  readBatchPreviewPage,
  requiresBatchConfirmation,
  type BatchItem,
  type BatchPreview,
  type BatchRequest,
  type TrashOperation,
  type TrashSelection,
} from '@/features/manage-items'
import { ApiError } from '@/shared/api/http'
import type { WorkspaceContext } from './workspace-context'

export interface BatchActionDeps {
  writable: ComputedRef<boolean>
  selected: Ref<string[]>
  chapterId: ComputedRef<string>
  canBatchTrash: ComputedRef<boolean>
  loadTasks: () => Promise<void>
  refresh: () => Promise<boolean>
}

export interface BatchActionHooks {
  openBatchDialog: (title: string) => void
  resumeBatch: () => void
  closeDialog: () => void
}

/** 漫画库批量预览、确认与回收：预览状态与回执由这里持有，弹窗开关通过 hooks 交给页面弹窗域。 */
export function useBatchActions(ctx: WorkspaceContext, deps: BatchActionDeps, hooks: BatchActionHooks) {
  const preview = ref<BatchPreview | null>(null),
    previewItems = ref<BatchItem[]>([]),
    previewTotal = ref(0),
    previewPage = ref(1),
    purgeAcknowledged = ref(false),
    batchReceipt = ref<{
      preview: BatchPreview
      items: BatchItem[]
      total: number
      page: number
      key: string
    } | null>(null)
  const submittedTask = ref<Task | null>(null)
  const submittedBatch = ref<BatchPreview | null>(null)
  const submittedActive = computed(
    () => submittedTask.value !== null && ['queued', 'running', 'cancelling'].includes(submittedTask.value.status),
  )

  async function previewOperation(request: BatchRequest, title: string) {
    if (batchReceipt.value) {
      hooks.resumeBatch()
      return false
    }
    const trigger = document.activeElement instanceof HTMLElement ? document.activeElement : null
    let success = false
    await ctx.run(async () => {
      const content = await createBatchPreview(request, {
        preview: (value) => {
          if (
            value.operation !== request.operation ||
            (requiresBatchConfirmation(request.operation) ? !value.confirmationToken : !!value.confirmationToken)
          )
            throw new Error('操作预览契约不完整，请重新核对')
          if (request.operation === 'trash_purge' && !value.purge) throw new Error('永久清理预览缺少范围统计')
        },
        items: (value) => {
          if (
            request.operation === 'video_transcode' &&
            value.some((item) => !Number.isSafeInteger(item.videoCount) || Number(item.videoCount) < 0)
          )
            throw new Error('视频预览未返回有效的登记视频数，请重新核对')
        },
      })
      preview.value = content.preview
      previewItems.value = content.items
      previewTotal.value = content.total
      previewPage.value = 1
      success = true
    }, false)
    if (success) {
      await nextTick()
      if (trigger?.isConnected && !trigger.matches(':disabled')) trigger.focus({ preventScroll: true })
      hooks.openBatchDialog(title)
    }
    return success
  }
  async function batch(operation: 'metadata_refresh' | 'video_transcode' | 'comic_trash') {
    if (batchReceipt.value) {
      hooks.resumeBatch()
      return
    }
    if (!deps.selected.value.length) return
    await previewOperation(
      { operation, selection: { mode: 'ids', ids: [...deps.selected.value] } },
      operation === 'comic_trash' ? '确认移入回收站' : operation === 'video_transcode' ? '批量视频转码' : '核对媒体',
    )
  }
  async function batchTrash(operation: TrashOperation, selection: TrashSelection) {
    if (selection.mode === 'ids' && !selection.ids.length) return
    // 冻结本次选集：筛选模式只提交条件与排除项，不把跨页结果展开成 ID。
    const trashSelection: TrashSelection =
      selection.mode === 'ids'
        ? { mode: 'ids', ids: [...selection.ids] }
        : {
            mode: 'filter',
            filter: { ...selection.filter },
            ...(selection.excludedIds?.length ? { excludedIds: [...selection.excludedIds] } : {}),
          }
    await previewOperation(
      { operation, trashSelection },
      operation === 'trash_restore' ? '确认恢复所选内容' : '确认永久清理',
    )
  }
  async function previewTargetTrash(operation: 'chapter_trash' | 'media_trash', ids: string[]) {
    if (!ids.length) return
    await previewOperation({ operation, targetSelection: { mode: 'ids', ids: [...ids] } }, '确认移入回收站')
  }
  async function batchSelectedTrash() {
    if (!deps.canBatchTrash.value) return
    await previewTargetTrash(deps.chapterId.value ? 'media_trash' : 'chapter_trash', deps.selected.value)
  }
  async function submitBatch(key: string, transcodeAcknowledged: boolean) {
    if (!preview.value) return
    if (preview.value.operation === 'trash_purge' && !purgeAcknowledged.value)
      throw new Error('请先核对永久清理范围并确认无法恢复')
    if (preview.value.operation === 'video_transcode' && !transcodeAcknowledged)
      throw new Error('请先确认批量视频转码影响')
    const firstConfirmation = !batchReceipt.value
    if (!batchReceipt.value) {
      if (batchPreviewExpired(preview.value)) throw new Error('操作预览已过期，请关闭后重新核对范围')
      batchReceipt.value = {
        preview: preview.value,
        items: [...previewItems.value],
        total: previewTotal.value,
        page: previewPage.value,
        key,
      }
    }
    const receipt = batchReceipt.value
    let task: Task
    try {
      task = await confirmBatchPreview(receipt.preview, receipt.key)
    } catch (e) {
      if (firstConfirmation && e instanceof ApiError && [400, 403, 404, 409].includes(e.status))
        batchReceipt.value = null
      throw e
    }
    batchReceipt.value = null
    await accepted(task, receipt.preview)
  }
  async function morePreviewItems() {
    if (!preview.value || previewItems.value.length >= previewTotal.value) return
    await ctx.run(async () => {
      const result = await readBatchPreviewPage(preview.value!, previewPage.value + 1, {
        items: (value) => {
          if (
            preview.value?.operation === 'video_transcode' &&
            value.some((item) => !Number.isSafeInteger(item.videoCount) || Number(item.videoCount) < 0)
          )
            throw new Error('视频预览未返回有效的登记视频数，保留已读取的范围')
        },
      })
      previewItems.value.push(...result.items)
      previewTotal.value = result.total
      previewPage.value++
    }, true)
  }
  async function accepted(task: Task, batchPreview: BatchPreview | null = null) {
    submittedTask.value = task
    submittedBatch.value = batchPreview
    ctx.notice.value = `已提交任务：${task.title || task.type}。执行结果请在任务中心查看。`
    hooks.closeDialog()
    await deps.loadTasks()
    await deps.refresh()
  }

  return {
    preview,
    previewItems,
    previewTotal,
    previewPage,
    purgeAcknowledged,
    batchReceipt,
    submittedTask,
    submittedBatch,
    submittedActive,
    previewOperation,
    batch,
    batchTrash,
    previewTargetTrash,
    batchSelectedTrash,
    submitBatch,
    morePreviewItems,
    accepted,
  }
}
