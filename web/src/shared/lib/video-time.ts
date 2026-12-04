/** 视频时间的格式化与跳转边界：阅读器与短视频共用同一套秒数语义。 */
export function formatTime(value: number): string {
  if (!Number.isFinite(value) || value < 0) return '00:00'
  const seconds = Math.floor(value)
  return `${String(Math.floor(seconds / 60)).padStart(2, '0')}:${String(seconds % 60).padStart(2, '0')}`
}

export function seekTarget(current: number, delta: number, duration: number): number {
  if (!Number.isFinite(duration) || duration <= 0) return 0
  return Math.min(duration, Math.max(0, current + delta))
}
