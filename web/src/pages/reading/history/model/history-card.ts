import type { HistoryVO } from '@/entities/history'
import { onlineCoverUrl } from '@/entities/online-source'

/** 在线历史封面由后端按来源取图；本地封面已是同源地址。 */
export function historyCover(item: HistoryVO): string | null {
  return item.kind === 'online' ? onlineCoverUrl(item.sourceId, item.coverUrl) : item.coverUrl
}

export function historyTarget(item: HistoryVO): string {
  if (item.kind === 'local') {
    return `/reader/${encodeURIComponent(item.chapterId)}?media=${encodeURIComponent(item.mediaId)}`
  }
  return `/reader/online?source=${encodeURIComponent(item.sourceId)}&work=${encodeURIComponent(item.workKey)}&chapter=${encodeURIComponent(item.chapterKey)}&from=reader`
}

/** 页码前置；来源身份走第二行，避免把页码那一行挤掉。 */
export function historyMeta(item: HistoryVO): string {
  const progress = item.completed ? '已读完' : item.pageNumber ? `第 ${item.pageNumber} 页` : ''
  return [progress, item.chapterTitle].filter(Boolean).join(' · ')
}

/** 时间线要能回答「昨晚读的那本」：今天/昨天带时刻，近一周给天数，更早给日期。 */
export function historyWhen(item: HistoryVO, now = new Date()): string {
  const date = new Date(item.updatedAt)
  if (Number.isNaN(date.getTime())) return ''
  const startOfToday = new Date(now.getFullYear(), now.getMonth(), now.getDate())
  const startOfDay = new Date(date.getFullYear(), date.getMonth(), date.getDate())
  const days = Math.round((startOfToday.getTime() - startOfDay.getTime()) / 86_400_000)
  const time = `${String(date.getHours()).padStart(2, '0')}:${String(date.getMinutes()).padStart(2, '0')}`
  if (days === 0) return `今天 ${time}`
  if (days === 1) return `昨天 ${time}`
  if (days > 1 && days < 7) return `${days} 天前`
  const month = `${date.getMonth() + 1}月${date.getDate()}日`
  return date.getFullYear() === now.getFullYear() ? month : `${date.getFullYear()}年${month}`
}

/** 本地条目明确标「本地」；在线的来源名优先，加载失败与来源缺失分开表达。 */
export function historySource(item: HistoryVO, sourceNames: Record<string, string> | null): string {
  if (item.kind === 'local') return '本地'
  if (!sourceNames) return '来源加载失败'
  return sourceNames[item.sourceId] ?? '来源不可用'
}
