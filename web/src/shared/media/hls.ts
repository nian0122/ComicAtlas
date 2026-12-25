import { videoErrorMessage } from '@/shared/lib/media-error'

/** 仅声明适配层用到的最小 hls.js 形状，便于测试注入假引擎。 */
export interface HlsErrorData {
  fatal?: boolean
  type?: string
}

export interface HlsEngine {
  attachMedia(media: HTMLVideoElement): void
  loadSource(url: string): void
  destroy(): void
  on(event: string, handler: (event: string, data: HlsErrorData) => void): void
}

export interface HlsRuntime {
  isSupported(): boolean
  readonly Events: { readonly ERROR: string }
  readonly ErrorTypes?: { readonly NETWORK_ERROR?: string; readonly MEDIA_ERROR?: string }
  new (): HlsEngine
}

export interface HlsCallbacks {
  onError?: (message: string) => void
}

export interface HlsAdapterOptions {
  /** 测试注入点：默认动态 import hls.js，只在需要 MSE 时加载。 */
  loadHls?: () => Promise<HlsRuntime> | HlsRuntime
}

export interface HlsAttachment {
  destroy(): void
  retry(): void
}

const UNSUPPORTED_MESSAGE = '当前浏览器不支持 HLS 播放'

/** 仅当浏览器原生声明可播放 m3u8 时使用 video.src，Safari 走此分支。 */
export function canUseNativeHls(video: HTMLVideoElement): boolean {
  return typeof video.canPlayType === 'function' && video.canPlayType('application/vnd.apple.mpegurl') !== ''
}

async function loadDefaultHls(): Promise<HlsRuntime> {
  const module = await import('hls.js')
  return module.default as unknown as HlsRuntime
}

function hlsErrorMessage(type: string | undefined, runtime: HlsRuntime): string {
  if (type === runtime.ErrorTypes?.NETWORK_ERROR) return videoErrorMessage({ code: 2 } as MediaError)
  if (type === runtime.ErrorTypes?.MEDIA_ERROR) return videoErrorMessage({ code: 4 } as MediaError)
  return videoErrorMessage(null)
}

/**
 * 为视频元素挂接 HLS 播放：原生可播优先，否则按需动态加载 hls.js。
 * 返回的句柄立即可用于销毁或重试，异步导入完成时若已销毁或已过期则不再挂接。
 */
export function attachHls(
  video: HTMLVideoElement,
  url: string,
  callbacks: HlsCallbacks = {},
  options: HlsAdapterOptions = {},
): Promise<HlsAttachment> {
  const loadHls = options.loadHls ?? loadDefaultHls
  let destroyed = false
  let mode: 'native' | 'hls' | null = null
  let attached = false
  let engine: HlsEngine | null = null
  let generation = 0
  let runtimePromise: Promise<HlsRuntime> | undefined

  function notifyError(message: string) {
    callbacks.onError?.(message)
  }

  function loadRuntime() {
    if (!runtimePromise) {
      runtimePromise = Promise.resolve()
        .then(() => loadHls())
        .catch((error: unknown) => {
          runtimePromise = undefined
          throw error
        })
    }
    return runtimePromise
  }

  function detach() {
    if (engine) {
      const current = engine
      engine = null
      current.destroy()
    }
    if (attached) {
      attached = false
      video.removeAttribute('src')
      video.load()
    }
  }

  function startHls(current: number) {
    loadRuntime().then(
      (runtime) => {
        if (destroyed || current !== generation) return
        if (!runtime.isSupported()) {
          notifyError(UNSUPPORTED_MESSAGE)
          return
        }
        const instance = new runtime()
        engine = instance
        attached = true
        instance.on(runtime.Events.ERROR, (_event, data) => {
          if (destroyed || current !== generation || !data.fatal) return
          notifyError(hlsErrorMessage(data.type, runtime))
        })
        instance.attachMedia(video)
        instance.loadSource(url)
      },
      () => {
        if (destroyed || current !== generation) return
        notifyError(videoErrorMessage({ code: 2 } as MediaError))
      },
    )
  }

  function start() {
    const current = ++generation
    if (canUseNativeHls(video)) {
      mode = 'native'
      attached = true
      video.src = url
      video.load()
      return
    }
    mode = 'hls'
    startHls(current)
  }

  start()

  return Promise.resolve({
    destroy() {
      if (destroyed) return
      destroyed = true
      generation += 1
      detach()
    },
    retry() {
      if (destroyed) return
      // 原生直接用同一地址重新加载；hls.js 则销毁旧引擎后重新挂接。
      if (mode === 'hls') detach()
      start()
    },
  })
}
