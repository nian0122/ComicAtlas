import type { AnimeMediaSummary } from '@/entities/anime'

/** 排片墙统一呈现模型：来源摘要只在展示层转成海报卡。 */
export interface AnimeDisplayWork {
  url: string
  title: string
  cover: string
  type: string
  summary: AnimeMediaSummary
}

export function toAnimeDisplayWork(summary: AnimeMediaSummary): AnimeDisplayWork {
  return {
    url: summary.url,
    title: summary.name,
    cover: summary.posterUrl ?? '',
    type: summary.type?.trim() ?? '',
    summary,
  }
}
