/**
 * 短视频倍速：0.5 到 5 的八档标准阶梯，并记住上次选择。
 * 倍速只属于短视频模式，不写入后端；没有存储或存储损坏时按 1× 播放。
 */
export const PLAYBACK_RATES = [0.5, 0.75, 1, 1.25, 1.5, 2, 3, 5] as const

export type PlaybackRate = (typeof PLAYBACK_RATES)[number]

export const PLAYBACK_RATE_KEY = 'comicatlas.web.reader-video.rate'

const DEFAULT_PLAYBACK_RATE: PlaybackRate = 1

interface PlaybackRateStorage {
  getItem(key: string): string | null
  setItem(key: string, value: string): void
}

export function isPlaybackRate(value: unknown): value is PlaybackRate {
  return typeof value === 'number' && (PLAYBACK_RATES as readonly number[]).includes(value)
}

export function readPlaybackRate(
  storage: PlaybackRateStorage | undefined = typeof localStorage === 'undefined' ? undefined : localStorage,
): PlaybackRate {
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
  storage: PlaybackRateStorage | undefined = typeof localStorage === 'undefined' ? undefined : localStorage,
): void {
  try {
    storage?.setItem(PLAYBACK_RATE_KEY, JSON.stringify(rate))
  } catch {
    /* 存储不可用时不阻断播放 */
  }
}
