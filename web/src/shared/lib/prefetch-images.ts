/**
 * 预取图片并消费响应体，只用于把页图预热进 HTTP 缓存。
 * 使用固定数量的 worker 控制并发；不创建 blob URL、不保存引用，失败与中止一律忽略。
 */
export async function prefetchImages(urls: string[], limit: number, signal: AbortSignal): Promise<void> {
  if (limit <= 0 || !urls.length) return
  let next = 0
  async function worker() {
    while (true) {
      if (signal.aborted) return
      const index = next++
      if (index >= urls.length) return
      try {
        const response = await fetch(urls[index]!, { signal, priority: 'low' })
        if (response.ok) await response.arrayBuffer()
        else await response.body?.cancel()
      } catch {
        // 预取只是加速，失败交给进入该页后的正常加载流程。
      }
    }
  }
  await Promise.all(Array.from({ length: Math.min(limit, urls.length) }, worker))
}
