import type { AnimeMediaSummary } from '@/entities/anime'

/** 单个首页页签的独立状态：加载、分页、追加与错误都只属于该页签。 */
export interface AnimeHomeTabState {
  items: AnimeMediaSummary[]
  pageStarts: number[]
  page: number
  hasNext: boolean
  loaded: boolean
  loading: boolean
  error: string
  loadingMore: boolean
  moreError: string
}

/** 页签请求代次与在途控制器；与状态一起按 section 隔离。 */
export interface AnimeHomeTabChannel {
  state: AnimeHomeTabState
  gen: number
  loadController?: AbortController
  moreController?: AbortController
}

export interface HomeTabRequest {
  gen: number
  controller: AbortController
}

export function createHomeTabState(): AnimeHomeTabState {
  return {
    items: [],
    pageStarts: [],
    page: 1,
    hasNext: false,
    loaded: false,
    loading: false,
    error: '',
    loadingMore: false,
    moreError: '',
  }
}

export function createHomeTabChannel(): AnimeHomeTabChannel {
  return { state: createHomeTabState(), gen: 0 }
}

/** 发起页签首屏/重试请求：中止旧请求并递增代次，重置页码与错误。 */
export function beginHomeTabLoad(channel: AnimeHomeTabChannel): HomeTabRequest {
  channel.moreController?.abort()
  channel.moreController = undefined
  channel.state.loadingMore = false
  channel.loadController?.abort()
  const controller = new AbortController()
  channel.loadController = controller
  const gen = ++channel.gen
  channel.state.loading = true
  channel.state.error = ''
  channel.state.page = 1
  channel.state.hasNext = false
  channel.state.moreError = ''
  return { gen, controller }
}

/** 发起当前页签追加请求；未加载完成、无下一页或已有并发追加时返回 null。 */
export function beginHomeTabMore(channel: AnimeHomeTabChannel): HomeTabRequest | null {
  if (channel.state.loading || channel.state.loadingMore || !channel.state.hasNext) return null
  channel.moreController?.abort()
  const controller = new AbortController()
  channel.moreController = controller
  channel.state.loadingMore = true
  channel.state.moreError = ''
  return { gen: channel.gen, controller }
}

export function isCurrentHomeTabRequest(
  channel: AnimeHomeTabChannel,
  request: HomeTabRequest,
  kind: 'load' | 'more',
): boolean {
  if (request.controller.signal.aborted) return false
  if (channel.gen !== request.gen) return false
  if (kind === 'load') return channel.loadController === request.controller
  return channel.moreController === request.controller
}

/** 只取消在途请求并作废代次，保留已成功数据、页码与失败状态。 */
export function cancelHomeTabRequests(channel: AnimeHomeTabChannel): void {
  channel.gen += 1
  channel.loadController?.abort()
  channel.moreController?.abort()
  channel.loadController = undefined
  channel.moreController = undefined
  channel.state.loading = false
  channel.state.loadingMore = false
}

/** 只取消在途追加请求，不影响同页签的首屏请求。 */
export function cancelHomeTabMore(channel: AnimeHomeTabChannel): void {
  channel.moreController?.abort()
  channel.moreController = undefined
  channel.state.loadingMore = false
}

/** 清空页签的全部内容、分页、错误与在途请求。 */
export function resetHomeTabChannel(channel: AnimeHomeTabChannel): void {
  cancelHomeTabRequests(channel)
  Object.assign(channel.state, createHomeTabState())
}
