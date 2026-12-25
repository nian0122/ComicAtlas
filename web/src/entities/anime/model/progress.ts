export interface PlaybackClock {
  currentTime: number
  duration: number
}

export interface ProgressSaveInput {
  positionMs: number
  durationMs: number
  ended?: boolean
}

export interface ProgressSaveOptions {
  keepalive: boolean
}

export type ProgressSave = (input: ProgressSaveInput, options: ProgressSaveOptions) => unknown

export interface ProgressReporter {
  /** 原生 play 事件：从这里开始才进入保存状态并启动 5 秒节流。 */
  onPlay(clock: PlaybackClock): void
  /** 有效 timeupdate（currentTime>0）同样视为真实播放开始。 */
  onTimeUpdate(clock: PlaybackClock): void
  onPause(clock: PlaybackClock): void
  onSeeked(clock: PlaybackClock): void
  onEnded(clock: PlaybackClock): void
  /** 页面隐藏、pagehide 或手动补写；hidden 离开传 keepalive。 */
  flush(clock?: PlaybackClock, options?: { keepalive?: boolean }): Promise<void>
  /** 切换剧集、组件卸载：停止计时并尝试 keepalive 发送最终位置。 */
  dispose(clock?: PlaybackClock): Promise<void>
  isStarted(): boolean
}

/** 播放进度节流间隔：约每 5 秒保存一次。 */
export const PROGRESS_SAVE_INTERVAL_MS = 5000

function normalizeMs(seconds: number): number {
  if (!Number.isFinite(seconds) || seconds <= 0) return 0
  return Math.round(seconds * 1000)
}

export function progressSample(clock: PlaybackClock, ended = false): ProgressSaveInput {
  const durationMs = normalizeMs(clock.duration)
  const rawPosition = normalizeMs(clock.currentTime)
  const positionMs = durationMs > 0 ? Math.min(rawPosition, durationMs) : rawPosition
  return ended ? { positionMs, durationMs, ended: true } : { positionMs, durationMs }
}

/**
 * 真实播放进度上报器：只在 play 或有效 timeupdate 后记录；
 * 请求串行并合并最新待发值，失败静默吞掉，不阻塞播放器。
 */
export function createProgressReporter(save: ProgressSave): ProgressReporter {
  let started = false
  let active = false
  let destroyed = false
  let endedFlag = false
  let timer: ReturnType<typeof setInterval> | undefined
  let latest: ProgressSaveInput = { positionMs: 0, durationMs: 0 }
  let pending: { input: ProgressSaveInput; keepalive: boolean } | null = null
  let inFlight: Promise<void> | null = null
  let waiters: (() => void)[] = []

  function settleWaiters() {
    if (inFlight || pending) return
    const current = waiters
    waiters = []
    for (const resolve of current) resolve()
  }

  function pump() {
    if (inFlight) return
    const job = pending
    if (!job) {
      settleWaiters()
      return
    }
    pending = null
    let result: unknown
    try {
      result = save(job.input, { keepalive: job.keepalive })
    } catch {
      result = undefined
    }
    inFlight = Promise.resolve(result)
      .catch(() => undefined)
      .then(() => {
        inFlight = null
        pump()
      })
  }

  function enqueue(input: ProgressSaveInput, keepalive: boolean) {
    if (!started) return
    if (pending) {
      pending = { input, keepalive: pending.keepalive || keepalive }
    } else {
      pending = { input, keepalive }
    }
    pump()
  }

  function drain(): Promise<void> {
    if (!inFlight && !pending) return Promise.resolve()
    return new Promise<void>((resolve) => waiters.push(resolve))
  }

  function stopTimer() {
    if (timer !== undefined) clearInterval(timer)
    timer = undefined
  }

  function ensureTimer() {
    if (timer !== undefined) return
    timer = setInterval(() => {
      if (active && started && !destroyed) enqueue(latest, false)
    }, PROGRESS_SAVE_INTERVAL_MS)
  }

  function track(clock: PlaybackClock) {
    latest = progressSample(clock, endedFlag)
  }

  function sampleForSave(clock?: PlaybackClock): ProgressSaveInput {
    if (clock) track(clock)
    return endedFlag ? { ...latest, ended: true } : { ...latest }
  }

  return {
    onPlay(clock) {
      if (destroyed) return
      started = true
      active = true
      endedFlag = false
      track(clock)
      ensureTimer()
    },
    onTimeUpdate(clock) {
      if (destroyed) return
      if (!started && (!Number.isFinite(clock.currentTime) || clock.currentTime <= 0)) return
      if (!started) {
        started = true
        active = true
        ensureTimer()
      }
      track(clock)
    },
    onPause(clock) {
      if (destroyed || !started) return
      active = false
      stopTimer()
      enqueue(sampleForSave(clock), false)
    },
    onSeeked(clock) {
      if (destroyed || !started) return
      endedFlag = false
      enqueue(sampleForSave(clock), false)
    },
    onEnded(clock) {
      if (destroyed || !started) return
      active = false
      endedFlag = true
      stopTimer()
      enqueue(sampleForSave(clock), false)
    },
    flush(clock, options) {
      if (destroyed) return drain()
      if (!started) return Promise.resolve()
      enqueue(sampleForSave(clock), Boolean(options?.keepalive))
      return drain()
    },
    dispose(clock) {
      if (destroyed) return drain()
      active = false
      stopTimer()
      if (started) enqueue(sampleForSave(clock), true)
      destroyed = true
      return drain()
    },
    isStarted() {
      return started
    },
  }
}
