import { getApiErrorMessage } from '@/shared/api/http'
import type { AnimeMediaSummary, AnimePlaybackSession, AnimeStreamCandidate } from './types'

/** 播放代理固定挂在同源 `/api/v1/anime/playback/` 下，播放器只接受这一前缀。 */
export const ANIME_PLAYBACK_PREFIX = '/api/v1/anime/playback/'

/**
 * 默认选择首个可播放线路；手动指定的线路可播放时优先后者。
 * 手动线路不可播放或已不存在时回退到首个可播放线路。
 */
export function selectPlaybackCandidate(
  candidates: readonly AnimeStreamCandidate[],
  currentId?: string,
): AnimeStreamCandidate | undefined {
  if (currentId) {
    const manual = candidates.find((candidate) => candidate.id === currentId && candidate.playable)
    if (manual) return manual
  }
  return candidates.find((candidate) => candidate.playable)
}

/**
 * 返回失败线路之后的下一个可播放线路；不回绕，末尾即视为线路耗尽。
 * 未指定失败线路时返回首个可播放线路。
 */
export function nextPlaybackCandidate(
  candidates: readonly AnimeStreamCandidate[],
  failedId?: string,
): AnimeStreamCandidate | undefined {
  if (!failedId) return candidates.find((candidate) => candidate.playable)
  const index = candidates.findIndex((candidate) => candidate.id === failedId)
  if (index < 0) return candidates.find((candidate) => candidate.playable)
  return candidates.slice(index + 1).find((candidate) => candidate.playable)
}

/** 线路标签只使用后端返回的公开元数据，不涉及上游地址与请求头。 */
export function candidateLabel(candidate: AnimeStreamCandidate): string {
  const parts: string[] = []
  const source = candidate.source.trim()
  if (source) parts.push(source)
  if (typeof candidate.quality === 'number' && Number.isFinite(candidate.quality) && candidate.quality > 0) {
    parts.push(`${candidate.quality}P`)
  }
  const type = candidate.type.trim()
  if (type) parts.push(type.toUpperCase())
  return parts.join(' · ') || '未命名线路'
}

/** 不可播线路优先显示后端安全原因，缺失时给出统一兜底文案。 */
export function candidateUnavailableReason(candidate: AnimeStreamCandidate): string {
  return candidate.reason?.trim() || '当前线路暂不可用'
}

/** 字幕轨道标签：常见语言给出中文名，其余回落到语言代码或序号。 */
export function subtitleTrackLabel(lang: string | undefined, index: number): string {
  const key = lang?.trim().toLowerCase() ?? ''
  if (key === 'zh' || key.startsWith('zh-') || key === 'chs' || key === 'cht') return '中文'
  if (key === 'en' || key.startsWith('en-')) return 'English'
  if (key === 'ja' || key === 'jp') return '日本語'
  return lang?.trim() || `字幕 ${index + 1}`
}

/**
 * 解析站内播放代理地址：只允许同源且路径以播放代理前缀开头，
 * 绝对地址会被归一为同源相对路径，跨域或路径穿越地址一律拒绝。
 */
export function safePlaybackUrl(url: string, origin?: string): string | null {
  const base = origin ?? (typeof window !== 'undefined' ? window.location.origin : '')
  if (!base) return null
  const value = url.trim()
  if (!value) return null
  let parsed: URL
  try {
    parsed = new URL(value, base)
  } catch {
    return null
  }
  if (parsed.origin !== base) return null
  if (!parsed.pathname.startsWith(ANIME_PLAYBACK_PREFIX)) return null
  if (parsed.pathname.split('/').includes('..')) return null
  return `${parsed.pathname}${parsed.search}${parsed.hash}`
}

export interface AnimeMergeResult<T> {
  items: T[]
  /** 本次新增（去重后）的条目数；为 0 表示后端报告还有下一页但没有新内容。 */
  added: number
}

/** 合并媒体条目：按非空 url 去重追加，空 url 条目全部保留并计入新增。 */
function mergeMediaItems(
  current: readonly AnimeMediaSummary[],
  incoming: readonly AnimeMediaSummary[],
): AnimeMergeResult<AnimeMediaSummary> {
  const items = [...current]
  const seen = new Set(items.map((item) => item.url).filter(Boolean))
  let added = 0
  for (const item of incoming) {
    if (item.url && seen.has(item.url)) continue
    if (item.url) seen.add(item.url)
    items.push({ ...item })
    added += 1
  }
  return { items, added }
}

/**
 * 合并同一首页页签的下一页：按非空 url 去重追加，保留无 url 项。
 * 只读取并复制输入，不跨页签合并或去重。
 */
export function mergeAnimeHomeItems(
  current: readonly AnimeMediaSummary[],
  incoming: readonly AnimeMediaSummary[],
): AnimeMergeResult<AnimeMediaSummary> {
  return mergeMediaItems(current, incoming)
}

/** 合并搜索第一页/后续页结果：按 url 去重追加，不修改已有列表。 */
export function mergeAnimeSearchItems(
  current: readonly AnimeMediaSummary[],
  incoming: readonly AnimeMediaSummary[],
): AnimeMergeResult<AnimeMediaSummary> {
  return mergeMediaItems(current, incoming)
}

export interface PlaybackFailure {
  candidate: AnimeStreamCandidate
  message: string
}

export interface PlaybackFallbackOptions {
  /** 创建播放会话；失败时由回退流程自动尝试下一条可播线路。 */
  requestPlayback: (candidateId: string) => Promise<AnimePlaybackSession>
  /** 手动选中的线路或当前失败线路。 */
  startId?: string
  /** 已失败线路，不再重复尝试。 */
  failedIds?: readonly string[]
  /** 请求期间是否已过期（切换来源/剧集、取消或卸载）。 */
  isStale?: () => boolean
}

export type PlaybackFallbackOutcome =
  | { status: 'playing'; candidate: AnimeStreamCandidate; session: AnimePlaybackSession; failures: PlaybackFailure[] }
  | { status: 'exhausted'; failures: PlaybackFailure[] }
  | { status: 'stale'; failures: PlaybackFailure[] }

/**
 * 从选中线路开始创建播放会话；请求失败时按候选顺序尝试下一条可播线路。
 * 返回本次尝试新增的失败记录，调用方负责保持已失败线路列表与提示文案。
 */
export async function startPlaybackFallback(
  candidates: readonly AnimeStreamCandidate[],
  options: PlaybackFallbackOptions,
): Promise<PlaybackFallbackOutcome> {
  const failed = new Set(options.failedIds ?? [])
  const failures: PlaybackFailure[] = []
  const isStale = options.isStale ?? (() => false)

  let next = selectPlaybackCandidate(candidates, options.startId)
  while (next && failed.has(next.id)) next = nextPlaybackCandidate(candidates, next.id)

  while (next) {
    if (isStale()) return { status: 'stale', failures }
    try {
      const session = await options.requestPlayback(next.id)
      if (isStale()) return { status: 'stale', failures }
      return { status: 'playing', candidate: next, session, failures }
    } catch (error) {
      if (isStale()) return { status: 'stale', failures }
      failures.push({ candidate: next, message: getApiErrorMessage(error, '播放线路加载失败，请稍后重试') })
      failed.add(next.id)
      next = nextPlaybackCandidate(candidates, next.id)
      while (next && failed.has(next.id)) next = nextPlaybackCandidate(candidates, next.id)
    }
  }
  return { status: 'exhausted', failures }
}
