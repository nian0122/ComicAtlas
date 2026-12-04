import type { Task } from '@/entities/task'
import { managementCommands as commands, type BatchItem, type BatchPreview, type BatchRequest } from '../api/commands'

export interface BatchPreviewContent {
  preview: BatchPreview
  items: BatchItem[]
  total: number
}
export interface BatchPreviewGuards {
  preview?: (value: BatchPreview) => void
  items?: (value: BatchItem[]) => void
}

/**
 * 创建服务端冻结预览并读取第一页清单。
 * 操作自己的契约校验放在 guards 中，调用方不再各写一遍请求顺序。
 */
export async function createBatchPreview(
  request: BatchRequest,
  guards: BatchPreviewGuards = {},
): Promise<BatchPreviewContent> {
  const preview = await commands.preview(request)
  guards.preview?.(preview)
  const page = await commands.previewItems(preview.id)
  guards.items?.(page.items)
  return { preview, items: page.items, total: page.total }
}

export async function readBatchPreviewPage(preview: BatchPreview, page: number, guards: BatchPreviewGuards = {}) {
  const value = await commands.previewItems(preview.id, page)
  guards.items?.(value.items)
  return value
}

export async function confirmBatchPreview(preview: BatchPreview, key: string): Promise<Task> {
  const task = await commands.confirm(preview, key)
  if (
    !task.id ||
    task.type !== 'command_batch' ||
    task.targetType !== preview.operation ||
    task.targetId !== preview.id
  )
    throw new Error('受理任务与原批次不一致，请继续核对原批次')
  return task
}

export function batchPreviewExpired(preview: BatchPreview, at = Date.now()) {
  const expires = Date.parse(preview.expiresAt)
  return !Number.isFinite(expires) || expires <= at
}

const batchErrorLabels: Record<string, string> = {
  NO_VIDEOS: '没有登记视频',
  TARGET_NOT_FOUND: '对象已不存在或不可用',
  TARGET_BUSY: '对象正在处理中',
  BATCH_SCOPE_CHANGED: '操作范围已变化，请重新预览',
  BATCH_DEPENDENCY_FAILED: '前置项目未完成',
}

const batchStatusLabels: Record<string, string> = {
  pending: '待处理',
  eligible: '可执行',
  blocked: '暂时无法执行',
  covered: '与其他项目一并处理',
  succeeded: '已完成',
  failed: '处理失败',
  cancelled: '已取消',
}

/** 批量预览逐项的通用状态文案；漫画库、回收与本地标记共用。 */
export function batchItemStatusLabel(item: BatchItem) {
  if (item.coveredBy) return `由第 ${item.coveredBy} 项一并处理`
  if (item.errorCode) return batchErrorLabels[item.errorCode] ?? '暂时无法处理，请查看诊断详情'
  return batchStatusLabels[item.status] ?? '状态待核对'
}
