/** 切换全屏；浏览器不支持或被拒绝时返回 false，不抛出。 */
export async function toggleFullscreen(target: HTMLElement = document.documentElement): Promise<boolean> {
  try {
    if (document.fullscreenElement) await document.exitFullscreen()
    else await target.requestFullscreen()
    return true
  } catch {
    return false
  }
}
