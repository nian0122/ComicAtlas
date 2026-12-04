import { computed, onBeforeUnmount, ref, type ComputedRef } from 'vue'
import { reactionApi, type ReactionValue } from '@/entities/reaction'
import { nextMark } from '@/features/reading-marks'
import { getApiErrorMessage } from '@/shared/api/http'

/** 媒体标记与双击心形反馈：标记只影响侧栏，不阻断播放。 */
export function useMediaReactions<T extends { id: string }>(
  current: ComputedRef<T | null>,
  notify: (text: string, tone?: 'alert' | 'status') => void,
) {
  const reactions = ref<Record<string, ReactionValue>>({}),
    reactionReady = ref(false),
    reactionPending = ref(false),
    burst = ref<{ key: number; x: number; y: number } | null>(null)
  let reactionSequence = 0,
    burstTimer: ReturnType<typeof setTimeout> | undefined
  const currentReaction = computed<ReactionValue>(() =>
    current.value ? (reactions.value[current.value.id] ?? 'none') : 'none',
  )
  async function loadReaction(): Promise<void> {
    const item = current.value
    if (!item) {
      reactionReady.value = false
      return
    }
    if (reactions.value[item.id] !== undefined) {
      reactionReady.value = true
      return
    }
    const sequence = ++reactionSequence
    reactionReady.value = false
    try {
      const saved = await reactionApi.get('media', item.id)
      if (sequence === reactionSequence) reactions.value = { ...reactions.value, [item.id]: saved.value }
    } catch {
      // 标记状态只影响侧栏，不阻断播放。
    } finally {
      if (sequence === reactionSequence) reactionReady.value = true
    }
  }
  async function toggleReaction(target: 'like' | 'dislike'): Promise<void> {
    const item = current.value
    if (!item || reactionPending.value || !reactionReady.value) return
    const previous = reactions.value[item.id] ?? 'none'
    const value = nextMark(previous, target)
    reactions.value = { ...reactions.value, [item.id]: value }
    reactionPending.value = true
    try {
      const saved = await reactionApi.set('media', item.id, value)
      reactions.value = { ...reactions.value, [item.id]: saved.value }
      if (saved.value === 'like') notify('已加入喜欢 · 可在收藏里筛选', 'status')
    } catch (reason: unknown) {
      reactions.value = { ...reactions.value, [item.id]: previous }
      notify(getApiErrorMessage(reason, '保存媒体标记失败'), 'alert')
    } finally {
      reactionPending.value = false
    }
  }
  function showBurst(x: number, y: number): void {
    burst.value = { key: Date.now(), x, y }
    clearTimeout(burstTimer)
    burstTimer = setTimeout(() => (burst.value = null), 520)
  }
  function clearBurst(): void {
    clearTimeout(burstTimer)
    burst.value = null
  }
  onBeforeUnmount(() => clearTimeout(burstTimer))

  return {
    reactions,
    reactionReady,
    reactionPending,
    currentReaction,
    burst,
    loadReaction,
    toggleReaction,
    showBurst,
    clearBurst,
  }
}
