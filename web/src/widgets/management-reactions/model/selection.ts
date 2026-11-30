import { reactionKey, type ManagedReaction, type ReactionTarget } from '@/entities/managed-reaction'

/** 跨栏选集共用一份上限；服务端与阅读端都按同一批量口径拒绝超限。 */
export const SELECTION_LIMIT = 100

export interface SelectionChange {
  selected: ReactionTarget[]
  error: string
}

/** 切换单项：已选则移出，未选则追加快照；超出上限时保持原选集并返回原因。 */
export function toggleSelection(selected: ReactionTarget[], row: ManagedReaction): SelectionChange {
  const key = reactionKey(row)
  if (selected.some((item) => reactionKey(item) === key))
    return { selected: selected.filter((item) => reactionKey(item) !== key), error: '' }
  if (selected.length >= SELECTION_LIMIT) return { selected, error: '一次最多选择 100 项，请先处理当前选集' }
  return { selected: [...selected, { ...row }], error: '' }
}

/** 一栏内可修改的已加载项是否全部选中；用作栏头的“全选本栏”。 */
export function allLoadedSelected(selected: ReactionTarget[], rows: ManagedReaction[]) {
  const keys = new Set(selected.map(reactionKey))
  const allowed = rows.filter((row) => row.canChange)
  return allowed.length > 0 && allowed.every((row) => keys.has(reactionKey(row)))
}

/** 全选或取消本栏已加载项；只影响该栏，不影响另一栏与跨页历史选集。 */
export function selectLoaded(selected: ReactionTarget[], rows: ManagedReaction[]): SelectionChange {
  const allowed = rows.filter((row) => row.canChange)
  if (allLoadedSelected(selected, rows)) {
    const keys = new Set(allowed.map(reactionKey))
    return { selected: selected.filter((item) => !keys.has(reactionKey(item))), error: '' }
  }
  const keys = new Set(selected.map(reactionKey))
  const extra = allowed.filter((row) => !keys.has(reactionKey(row)))
  if (selected.length + extra.length > SELECTION_LIMIT)
    return { selected, error: '选择已加载项将超过 100 项，请先处理当前选集' }
  return { selected: [...selected, ...extra.map((row) => ({ ...row }))], error: '' }
}

/** 重新读取一栏后，用同一身份的新对象替换选集快照，避免沿用过期状态。 */
export function refreshSelectedRows(selected: ReactionTarget[], rows: ManagedReaction[]) {
  const fresh = new Map(rows.map((row) => [reactionKey(row), row]))
  return selected.map((item) => fresh.get(reactionKey(item)) ?? item)
}
