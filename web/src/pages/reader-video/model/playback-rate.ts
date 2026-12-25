/**
 * 短视频倍速：0.1–10 的连续值，滑块按分段对数刻度排布，常用倍速作为吸附刻度。
 * 1–4× 占中间四成，2–4× 以 3× 为中心；0.1–1× 与 4–10× 分别压缩在两端，服务扫读。
 * 倍速只属于短视频模式，不写入后端；没有存储或存储损坏时按 1× 播放。
 */
export const PLAYBACK_RATE_MARKERS = [0.5, 0.75, 1, 1.25, 1.5, 2, 3, 4, 5, 6, 7] as const

export const MIN_PLAYBACK_RATE = 0.1
export const MAX_PLAYBACK_RATE = 10

export type PlaybackRate = number

export const PLAYBACK_RATE_KEY = 'comicatlas.web.reader-video.rate'

const DEFAULT_PLAYBACK_RATE: PlaybackRate = 1

interface RateAnchor {
  rate: PlaybackRate
  position: number
}

/** 位置不是按单一对数轴均分：1–4× 占 22%–62%，3× 正好在 50%。 */
const RATE_ANCHORS: readonly RateAnchor[] = [
  { rate: MIN_PLAYBACK_RATE, position: 0 },
  { rate: 0.5, position: 0.12 },
  { rate: 1, position: 0.22 },
  { rate: 2, position: 0.38 },
  { rate: 3, position: 0.5 },
  { rate: 4, position: 0.62 },
  { rate: 7, position: 0.82 },
  { rate: MAX_PLAYBACK_RATE, position: 1 },
]

interface PlaybackRateStorage {
  getItem(key: string): string | null
  setItem(key: string, value: string): void
}

function defaultStorage(): PlaybackRateStorage | undefined {
  return typeof localStorage === 'undefined' ? undefined : localStorage
}

export function isPlaybackRate(value: unknown): value is PlaybackRate {
  return typeof value === 'number' && Number.isFinite(value) && value >= MIN_PLAYBACK_RATE && value <= MAX_PLAYBACK_RATE
}

/** 倍速归一化：接受数字或数字字符串，保留两位小数；空值、非数字与越界返回 null。 */
export function parsePlaybackRate(value: unknown): PlaybackRate | null {
  const numeric =
    typeof value === 'number' ? value : typeof value === 'string' && value.trim() !== '' ? Number(value) : Number.NaN
  if (!Number.isFinite(numeric)) return null
  const rate = Math.round(numeric * 100) / 100
  return isPlaybackRate(rate) ? rate : null
}

/** 分段对数刻度：0.1 与 10 位于两端，3× 在正中；返回 0–1。 */
export function playbackRateToPosition(rate: PlaybackRate): number {
  if (!Number.isFinite(rate)) return playbackRateToPosition(DEFAULT_PLAYBACK_RATE)
  const clamped = Math.min(MAX_PLAYBACK_RATE, Math.max(MIN_PLAYBACK_RATE, rate))
  let index = 0
  while (index < RATE_ANCHORS.length - 2 && clamped > RATE_ANCHORS[index + 1].rate) index++
  const start = RATE_ANCHORS[index]
  const end = RATE_ANCHORS[index + 1]
  if (clamped === start.rate) return start.position
  if (clamped === end.rate) return end.position
  const t = Math.log(clamped / start.rate) / Math.log(end.rate / start.rate)
  return start.position + t * (end.position - start.position)
}

/** 分段对数刻度的反算，保留两位小数；位置超出 0–1 时夹到两端。 */
export function playbackRateFromPosition(position: number): PlaybackRate {
  if (!Number.isFinite(position)) return DEFAULT_PLAYBACK_RATE
  const clamped = Math.min(1, Math.max(0, position))
  let index = 0
  while (index < RATE_ANCHORS.length - 2 && clamped > RATE_ANCHORS[index + 1].position) index++
  const start = RATE_ANCHORS[index]
  const end = RATE_ANCHORS[index + 1]
  if (clamped === start.position) return start.rate
  if (clamped === end.position) return end.rate
  const t = (clamped - start.position) / (end.position - start.position)
  return parsePlaybackRate(start.rate * (end.rate / start.rate) ** t) ?? DEFAULT_PLAYBACK_RATE
}

export function readPlaybackRate(storage: PlaybackRateStorage | undefined = defaultStorage()): PlaybackRate {
  if (!storage) return DEFAULT_PLAYBACK_RATE
  try {
    const raw = storage.getItem(PLAYBACK_RATE_KEY)
    if (!raw) return DEFAULT_PLAYBACK_RATE
    const value: unknown = JSON.parse(raw)
    return isPlaybackRate(value) ? value : DEFAULT_PLAYBACK_RATE
  } catch {
    return DEFAULT_PLAYBACK_RATE
  }
}

export function writePlaybackRate(
  rate: PlaybackRate,
  storage: PlaybackRateStorage | undefined = defaultStorage(),
): void {
  try {
    storage?.setItem(PLAYBACK_RATE_KEY, JSON.stringify(rate))
  } catch {
    /* 存储不可用时不阻断播放 */
  }
}
