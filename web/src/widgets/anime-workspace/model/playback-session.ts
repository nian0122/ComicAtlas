import type { AnimePlaybackSession } from '@/entities/anime'
import { safePlaybackUrl } from '@/entities/anime'
import { videoErrorMessage } from '@/shared/lib/media-error'
import type { HlsAttachment, HlsCallbacks } from '@/shared/media/hls'

export type AttachHls = (video: HTMLVideoElement, url: string, callbacks?: HlsCallbacks) => Promise<HlsAttachment>

export interface PlaybackControllerOptions {
  /** 默认注入 shared/media/hls 的 attachHls；测试可注入假引擎。 */
  attachHls: AttachHls
  onError?: (message: string) => void
  /** 校验同源播放代理路径；默认取当前页面 origin。 */
  origin?: string
}

export interface PlaybackController {
  /** 按会话协议挂接视频；切换会话会先释放旧引擎与旧视频源。 */
  load(video: HTMLVideoElement, session: AnimePlaybackSession): void
  /** 重试当前会话：销毁现有引擎后重新挂接。 */
  retry(): void
  /** 清空当前播放但保留控制器，供会话短暂为空后再次使用。 */
  clear(): void
  /** 销毁控制器；之后任何 load/retry 都不再生效。 */
  destroy(): void
}

const INVALID_URL_MESSAGE = '播放地址不可用，请重试'
const UNSUPPORTED_PROTOCOL_MESSAGE = '不支持的播放格式'

/**
 * 站内视频播放控制器：file 走原生 video 源，hls 委托共享 attachHls 适配器。
 * 所有异步挂接、媒体错误与重试都带会话代次，过期回调只做清理不上报。
 */
export function createPlaybackController(options: PlaybackControllerOptions): PlaybackController {
  let video: HTMLVideoElement | null = null
  let session: AnimePlaybackSession | null = null
  let attachment: HlsAttachment | null = null
  let errorBinding: { video: HTMLVideoElement; handler: EventListener } | null = null
  let generation = 0
  let destroyed = false
  let reported = false

  function detachErrorBinding() {
    if (!errorBinding) return
    errorBinding.video.removeEventListener('error', errorBinding.handler)
    errorBinding = null
  }

  function fail(message: string) {
    if (destroyed || reported) return
    reported = true
    options.onError?.(message)
  }

  function destroyAttachment() {
    if (!attachment) return
    const current = attachment
    attachment = null
    current.destroy()
  }

  function clearVideoSource() {
    if (!video) return
    video.removeAttribute('src')
    video.load()
  }

  function bindVideoError(target: HTMLVideoElement, token: number) {
    const handler: EventListener = () => {
      if (destroyed || token !== generation) return
      fail(videoErrorMessage(target.error))
    }
    target.addEventListener('error', handler)
    errorBinding = { video: target, handler }
  }

  function start() {
    const target = video
    const currentSession = session
    if (!target || !currentSession) return
    const current = ++generation
    reported = false
    const url = safePlaybackUrl(currentSession.playbackUrl, options.origin)
    if (!url) {
      fail(INVALID_URL_MESSAGE)
      return
    }
    bindVideoError(target, current)
    const protocol: string = currentSession.protocol
    if (protocol === 'file') {
      // 原生文件源直接交给 video.src；浏览器会同步反映到 src 属性。
      target.src = url
      target.load()
      return
    }
    if (protocol !== 'hls') {
      fail(UNSUPPORTED_PROTOCOL_MESSAGE)
      return
    }
    let pending: Promise<HlsAttachment>
    try {
      pending = options.attachHls(target, url, {
        onError: (message) => {
          if (destroyed || current !== generation) return
          fail(message)
        },
      })
    } catch {
      fail(videoErrorMessage({ code: 2 } as MediaError))
      return
    }
    Promise.resolve(pending).then(
      (handle) => {
        if (destroyed || current !== generation) {
          handle.destroy()
          return
        }
        attachment = handle
      },
      () => {
        if (destroyed || current !== generation) return
        fail(videoErrorMessage({ code: 2 } as MediaError))
      },
    )
  }

  function releaseCurrent() {
    generation += 1
    detachErrorBinding()
    destroyAttachment()
    clearVideoSource()
  }

  function load(nextVideo: HTMLVideoElement, nextSession: AnimePlaybackSession) {
    if (destroyed) return
    releaseCurrent()
    video = nextVideo
    session = nextSession
    start()
  }

  function retry() {
    if (destroyed || !video || !session) return
    releaseCurrent()
    start()
  }

  function clear() {
    if (destroyed) return
    releaseCurrent()
    video = null
    session = null
  }

  return {
    load,
    retry,
    clear,
    destroy() {
      if (destroyed) return
      destroyed = true
      releaseCurrent()
      video = null
      session = null
    },
  }
}
