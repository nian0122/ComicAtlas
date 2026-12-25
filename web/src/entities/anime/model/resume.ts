import type { AnimeMediaDetail, AnimeProgressItem } from './types'

export interface ResumeChoice {
  episodeKey: string
  positionMs: number
}

/** 显式集键：有未完成进度定位保存位置，已完成或没有进度从头准备。 */
export function resumePositionForEpisode(progressItems: readonly AnimeProgressItem[], episodeKey: string): number {
  const progress = progressItems.find((item) => item.episodeKey === episodeKey)
  if (!progress || progress.completed) return 0
  return Math.max(0, progress.positionMs)
}

/**
 * 智能续播选择：
 * 1. 无有效进度选首集从头；
 * 2. 最近一集未完成定位保存位置；
 * 3. 最近一集已完成且有下一集，下一集从头（忽略下一集更早的旧进度）；
 * 4. 最近一集已完成且已是最后一集，最后一集从头。
 * 进度所属剧集已不在当前详情中时忽略该条，不猜测新旧剧集对应关系。
 */
export function chooseResumeEpisode(
  detail: Pick<AnimeMediaDetail, 'episodes'>,
  progressItems: readonly AnimeProgressItem[],
): ResumeChoice | null {
  const episodes = detail.episodes
  if (!episodes.length) return null
  const byKey = new Map(episodes.map((episode, index) => [episode.episodeKey, index]))
  let latest: AnimeProgressItem | null = null
  for (const item of progressItems) {
    if (!byKey.has(item.episodeKey)) continue
    if (!latest || Date.parse(item.updatedAt) > Date.parse(latest.updatedAt)) latest = item
  }
  if (!latest) return { episodeKey: episodes[0]!.episodeKey, positionMs: 0 }
  const index = byKey.get(latest.episodeKey)!
  if (!latest.completed) {
    return { episodeKey: latest.episodeKey, positionMs: Math.max(0, latest.positionMs) }
  }
  const next = episodes[index + 1]
  if (next) return { episodeKey: next.episodeKey, positionMs: 0 }
  return { episodeKey: latest.episodeKey, positionMs: 0 }
}
