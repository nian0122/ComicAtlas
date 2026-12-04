/**
 * 视频播放位置记忆：只活在当前前端会话里，不写入后端阅读进度。
 * 按视频地址保留最近 80 条，虚拟列表卸载后重新挂载时恢复。
 */
const LIMIT = 80
const positions = new Map<string, number>()

export function rememberVideoPosition(src: string, seconds: number): void {
  if (!src || !Number.isFinite(seconds) || seconds <= 0) return
  positions.delete(src)
  positions.set(src, seconds)
  while (positions.size > LIMIT) {
    const oldest = positions.keys().next().value
    if (oldest === undefined) break
    positions.delete(oldest)
  }
}

export function recallVideoPosition(src: string): number {
  if (!src) return 0
  const value = positions.get(src)
  if (value === undefined) return 0
  // 重新取用也视为最近使用，避免长章节滚动时把正在看的视频挤出去。
  positions.delete(src)
  positions.set(src, value)
  return value
}

export function clearVideoPosition(src: string): void {
  positions.delete(src)
}
