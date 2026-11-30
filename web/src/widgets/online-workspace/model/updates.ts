import type { OnlineUpdate } from '@/entities/online-favorite'

export interface OnlineUpdateGroup {
  key: string
  sourceId: string
  sourceName: string
  sourceAvailable: boolean
  workKey: string
  workTitle: string
  author: string
  cover: string
  chapters: OnlineUpdate[]
}

/**
 * 更新动态按作品聚合。接口按首次发现时间倒序返回，
 * 同一作品同一轮检查的章节时间相同并相邻，因此只合并相邻项。
 */
export function groupUpdates(items: OnlineUpdate[]): OnlineUpdateGroup[] {
  const groups: OnlineUpdateGroup[] = []
  for (const item of items) {
    const key = `${item.sourceId}\u0000${item.workKey}`
    const last = groups[groups.length - 1]
    if (last?.key === key) {
      last.chapters.push(item)
      continue
    }
    groups.push({
      key,
      sourceId: item.sourceId,
      sourceName: item.sourceName,
      sourceAvailable: item.sourceAvailable,
      workKey: item.workKey,
      workTitle: item.workTitle,
      author: item.author,
      cover: item.cover,
      chapters: [item],
    })
  }
  return groups
}

/** 更新时间使用本地时区；无效时间不伪造结果。 */
export function formatUpdateTime(value: string): string {
  const date = new Date(value)
  if (Number.isNaN(date.getTime())) return ''
  return new Intl.DateTimeFormat('zh-CN', {
    month: '2-digit',
    day: '2-digit',
    hour: '2-digit',
    minute: '2-digit',
    hour12: false,
  }).format(date)
}
