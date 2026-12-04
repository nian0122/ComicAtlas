import type { HistoryVO } from '@/entities/history'
import { onlineCoverUrl } from '@/entities/online-source'

/** 在线历史封面由后端按来源取图；本地封面已是同源地址。 */
export function historyCover(item: HistoryVO): string | null {
  return item.kind === 'online' ? onlineCoverUrl(item.sourceId, item.coverUrl) : item.coverUrl
}

export function historyTarget(item: HistoryVO): string {
  if (item.kind === 'local') {
    return `/reader/${encodeURIComponent(item.chapterId)}?media=${encodeURIComponent(item.mediaId)}&origin=history`
  }
  return `/reader/online?source=${encodeURIComponent(item.sourceId)}&work=${encodeURIComponent(item.workKey)}&chapter=${encodeURIComponent(item.chapterKey)}&from=reader&origin=history`
}

/** 历史卡只保留阅读位置；章节名与来源不再占一行。 */
export function historyMeta(item: HistoryVO): string {
  if (item.completed) return '已读完'
  return item.pageNumber ? `第 ${item.pageNumber} 页` : ''
}

export interface HistoryGroup {
  key: string
  label: string
  items: HistoryVO[]
}

/** 历史按天分组的锚点；跨页时同一天合并到最近的分组，避免一组只有一条。 */
export function groupHistory(items: HistoryVO[], now = new Date()): HistoryGroup[] {
  const startOfToday = new Date(now.getFullYear(), now.getMonth(), now.getDate())
  const groups: HistoryGroup[] = []
  const byKey = new Map<string, HistoryGroup>()
  for (const item of items) {
    const date = new Date(item.updatedAt)
    const valid = !Number.isNaN(date.getTime())
    const startOfDay = valid ? new Date(date.getFullYear(), date.getMonth(), date.getDate()) : new Date(0)
    const days = Math.round((startOfToday.getTime() - startOfDay.getTime()) / 86_400_000)
    const key = !valid
      ? 'unknown'
      : days === 0
        ? 'today'
        : days === 1
          ? 'yesterday'
          : days > 1 && days < 7
            ? 'week'
            : `${date.getFullYear()}-${date.getMonth() + 1}`
    const label = !valid
      ? '更早'
      : days === 0
        ? '今天'
        : days === 1
          ? '昨天'
          : days > 1 && days < 7
            ? '近 7 天'
            : `${date.getFullYear()}年${date.getMonth() + 1}月`
    let group = byKey.get(key)
    if (!group) {
      group = { key, label, items: [] }
      byKey.set(key, group)
      groups.push(group)
    }
    group.items.push(item)
  }
  return groups
}
