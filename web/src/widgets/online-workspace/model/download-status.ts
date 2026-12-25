import { formatDate } from '@/shared/ui/management'
import type { DownloadTaskState } from './use-work-downloads'

export interface ChapterDownloadFact {
  imported: string | null | undefined
  pending: boolean
  taskState?: DownloadTaskState
}

/** 章节列表、下载队列与检查器共用同一套下载任务文案，失败时保留任务给出的原因。 */
export function downloadTaskLabel(state: DownloadTaskState | undefined): string {
  if (!state) return ''
  switch (state.status) {
    case 'queued':
      return '排队中'
    case 'running':
      return state.totalCount ? `下载中 ${state.completedCount}/${state.totalCount}` : '下载中'
    case 'cancelling':
      return '暂停中'
    case 'cancelled':
      return '已暂停'
    case 'failed':
      return state.failureMessage || '下载失败'
    case 'succeeded':
      return '已完成'
  }
}

/** 已下载与提交中的章节不再显示下载动作，其余章节使用所在入口的动作文案。 */
export function chapterDownloadLabel(fact: ChapterDownloadFact, idleLabel: string): string {
  if (fact.imported) return '已下载'
  if (fact.taskState) return downloadTaskLabel(fact.taskState)
  if (fact.pending) return '已提交'
  return idleLabel
}

export function chapterUploadedLabel(value: string | null | undefined): string {
  if (!value || Number.isNaN(new Date(value).getTime())) return ''
  return formatDate(value)
}
