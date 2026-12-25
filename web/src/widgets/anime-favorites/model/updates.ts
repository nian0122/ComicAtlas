import type { AnimeUpdateItem } from '@/entities/anime'

export interface AnimeUpdateGroup {
  key: string
  sourceId: string
  workKey: string
  url: string
  title: string
  posterUrl?: string
  type?: string
  sourceName: string
  sourceAvailable: boolean
  episodes: AnimeUpdateItem[]
}

/**
 * 更新动态按相邻同作品聚合：接口按首次发现时间倒序返回，
 * 同一作品同一轮检查发现的新剧集相邻，因此只合并相邻项。
 */
export function groupAnimeUpdates(items: readonly AnimeUpdateItem[]): AnimeUpdateGroup[] {
  const groups: AnimeUpdateGroup[] = []
  for (const item of items) {
    const key = `${item.sourceId}\u0000${item.workKey}`
    const last = groups[groups.length - 1]
    if (last?.key === key) {
      last.episodes.push(item)
      continue
    }
    groups.push({
      key,
      sourceId: item.sourceId,
      workKey: item.workKey,
      url: item.url,
      title: item.title,
      posterUrl: item.posterUrl,
      type: item.type,
      sourceName: item.sourceName,
      sourceAvailable: item.sourceAvailable,
      episodes: [item],
    })
  }
  return groups
}
