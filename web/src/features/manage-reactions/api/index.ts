import { request } from '@/shared/api/http'
import {
  reactionKey,
  type ReactionTarget,
  type ReactionType,
  type ReactionValue,
  type SavedReaction,
} from '@/entities/managed-reaction'
import { reactionChanges } from '../model/changes'

interface ReactionItem {
  targetType: ReactionType
  targetId: string
  value: ReactionValue
}

async function writeReactionItems(scope: 'active' | 'management', items: ReactionItem[]) {
  const result = await request<SavedReaction[]>(
    scope === 'active' ? '/reactions/batch' : '/management/reactions/batch',
    { method: 'PUT', body: { items } },
  )
  const wanted = new Map(items.map((item) => [reactionKey(item), item.value]))
  const received = new Set(result.map(reactionKey))
  if (
    result.length !== items.length ||
    received.size !== wanted.size ||
    result.some((item) => wanted.get(reactionKey(item)) !== item.value)
  )
    throw new Error('保存响应与所选范围不一致，请刷新后核对实际结果')
  return result
}

export async function saveReactions(
  targets: readonly ReactionTarget[],
  value: ReactionValue,
  scope: 'active' | 'management',
) {
  return writeReactionItems(scope, reactionChanges(targets, value, scope))
}

/** 收藏页的单个取消喜欢与管理端批量改标记走同一条写路径。 */
export async function clearReaction(targetType: ReactionType, targetId: string) {
  return writeReactionItems('management', [{ targetType, targetId, value: 'none' }])
}
