export interface ActivePolling {
  start(): void
  stop(): void
  /** 立即按新的节奏重新计时，用于任务刚受理或状态变化后。 */
  wake(): void
}

/**
 * 活跃任务轮询：按固定快节奏检查，但只有 active 为真且页面可见时才真正读取；
 * 上一次读取完成后才安排下一次，避免慢请求叠加。
 */
export function createActivePolling(
  run: () => void | Promise<void>,
  active: () => boolean,
  interval = 500,
): ActivePolling {
  let timer: ReturnType<typeof setTimeout> | undefined
  let stopped = true
  let running = false

  function clear() {
    if (timer !== undefined) {
      clearTimeout(timer)
      timer = undefined
    }
  }

  function schedule() {
    clear()
    if (stopped) return
    timer = setTimeout(() => void tick(), interval)
  }

  async function tick() {
    timer = undefined
    if (stopped) return
    const hidden = typeof document !== 'undefined' && document.hidden
    if (!hidden && active() && !running) {
      running = true
      try {
        await run()
      } finally {
        running = false
      }
    }
    schedule()
  }

  return {
    start() {
      if (!stopped) return
      stopped = false
      schedule()
    },
    stop() {
      stopped = true
      clear()
    },
    wake() {
      schedule()
    },
  }
}
