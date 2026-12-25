import type { HistoryVO } from '@/entities/history'
import { onlineCoverUrl } from '@/entities/online-source'

/** 在线历史封面由后端按来源取图；本地与动漫封面已是同源地址。 */
export function historyCover(item: HistoryVO): string | null {
  return item.kind === 'online' ? onlineCoverUrl(item.sourceId, item.coverUrl) : item.coverUrl
}

export function historyTarget(item: HistoryVO): string {
  if (item.kind === 'local') {
    return `/reader/${encodeURIComponent(item.chapterId)}?media=${encodeURIComponent(item.mediaId)}&origin=history`
  }
  if (item.kind === 'anime') {
    // 动漫历史不带显式集键，由工作区按进度智能续播。
    return `/online?medium=anime&animeSource=${encodeURIComponent(item.sourceId)}&animeWork=${encodeURIComponent(item.workUrl)}`
  }
  return `/reader/online?source=${encodeURIComponent(item.sourceId)}&work=${encodeURIComponent(item.workKey)}&chapter=${encodeURIComponent(item.chapterKey)}&from=reader&origin=history`
}

function formatClock(ms: number): string {
  const totalSeconds = Math.max(0, Math.floor(ms / 1000))
  const hours = Math.floor(totalSeconds / 3600)
  const minutes = Math.floor((totalSeconds % 3600) / 60)
  const seconds = totalSeconds % 60
  const mm = String(minutes).padStart(2, '0')
  const ss = String(seconds).padStart(2, '0')
  return hours > 0 ? `${hours}:${mm}:${ss}` : `${mm}:${ss}`
}

/** 历史卡只保留阅读位置；动漫显示观看进度与时长，完成显示已看完。 */
export function historyMeta(item: HistoryVO): string {
  if (item.kind === 'anime') {
    if (item.completed) return '已看完'
    const position = formatClock(item.positionMs)
    if (item.durationMs > 0) return `已看 ${position} / ${formatClock(item.durationMs)}`
    return item.positionMs > 0 ? `已看 ${position}` : ''
  }
  if (item.completed) return '已读完'
  return item.pageNumber ? `第 ${item.pageNumber} 页` : ''
}

/** 动漫历史统一使用「继续观看」，由工作区决定下一集与位置。 */
export function historyOpenLabel(item: HistoryVO): string {
  const meta = historyMeta(item)
  if (item.kind === 'anime') return `继续观看《${item.title}》${meta ? `，${meta}` : ''}`
  return `${item.completed ? '再看一次' : '继续阅读'}《${item.title}》${meta ? `，${meta}` : ''}`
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
