export type SwipeTurn = 'next' | 'previous' | null

export interface SwipeGesture {
  dx: number
  dy: number
  elapsed: number
  width: number
  /** 阅读方向下的前进行号：1 为左→右，-1 为右→左。 */
  actionSide: 1 | -1
  canNext: boolean
  canPrevious: boolean
}

/** 横向手势起判距离；低于它视为点按，不进入拖动。 */
export const SWIPE_START = 12
/** 快速滑动：短距离但速度足够时也提交。 */
const SWIPE_FLICK_VELOCITY = 0.5
const SWIPE_FLICK_MIN = 24

/** 拖动位移：可翻页方向跟手，边界处阻尼，不把页面拖出视口。 */
export function swipeOffset(
  dx: number,
  canNext: boolean,
  canPrevious: boolean,
  actionSide: 1 | -1,
  width: number,
): number {
  const forward = (dx < 0 && actionSide === 1) || (dx > 0 && actionSide === -1)
  const allowed = forward ? canNext : canPrevious
  if (!allowed) return dx * 0.2
  return Math.max(-width, Math.min(width, dx))
}

/**
 * 松手判定：越过 20% 宽度，或达到最小位移的快速滑动才翻页。
 * 方向按阅读方向解释，不能在边界外提交。
 */
export function swipeTurn(gesture: SwipeGesture): SwipeTurn {
  const { dx, dy, elapsed, width, actionSide, canNext, canPrevious } = gesture
  if (Math.abs(dx) <= SWIPE_START || Math.abs(dx) <= Math.abs(dy)) return null
  const distance = Math.abs(dx)
  const fast = distance >= SWIPE_FLICK_MIN && distance / Math.max(1, elapsed) >= SWIPE_FLICK_VELOCITY
  if (distance < width * 0.2 && !fast) return null
  const forward = (dx < 0 && actionSide === 1) || (dx > 0 && actionSide === -1)
  if (forward) return canNext ? 'next' : null
  return canPrevious ? 'previous' : null
}
