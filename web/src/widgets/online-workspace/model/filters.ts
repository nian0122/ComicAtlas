import type { OnlineFilterChange, OnlineFilterState, OnlineSourceFilter } from '@/entities/online-source'

/** 对话框内的草稿：只保存被用户改过的控件，键是位置路径。 */
export type FilterDraft = Record<string, OnlineFilterState>

const MAX_FILTER_CHANGES = 200
const MAX_FILTER_DEPTH = 4
const MAX_FILTER_INDEX = 4095

export function filterKey(positions: number[]): string {
  return positions.join('.')
}

/** 扩展声明的默认状态；排序没有默认选中时为 null。 */
export function filterDefaultState(filter: OnlineSourceFilter): OnlineFilterState | null {
  return filter.state ?? null
}

/** 从已应用变化恢复草稿，打开对话框时回到上次状态。 */
export function draftFromChanges(changes: OnlineFilterChange[]): FilterDraft {
  const draft: FilterDraft = {}
  for (const change of changes) draft[filterKey(change.positions)] = change.value
  return draft
}

/**
 * 把草稿与来源声明合并成稀疏变化：只提交与默认值不同的控件。
 * 分组、标题和分隔线本身不提交，只递归它们的子项。
 */
export function changesFromDraft(filters: OnlineSourceFilter[], draft: FilterDraft): OnlineFilterChange[] {
  const changes: OnlineFilterChange[] = []
  const visit = (items: OnlineSourceFilter[], base: number[]) => {
    items.forEach((filter, index) => {
      const positions = [...base, index]
      if (filter.type === 'group') {
        visit(filter.items ?? [], positions)
        return
      }
      if (filter.type === 'header' || filter.type === 'separator' || positions.length > MAX_FILTER_DEPTH) return
      const state = draft[filterKey(positions)] ?? filterDefaultState(filter)
      if (!state || stateEquals(state, filterDefaultState(filter))) return
      changes.push({ positions, value: state })
    })
  }
  visit(filters, [])
  return sortChanges(changes).slice(0, MAX_FILTER_CHANGES)
}

/** 当前已应用筛选中有多少项会真正影响请求。 */
export function activeFilterCount(changes: OnlineFilterChange[]): number {
  return changes.length
}

/** 已应用变化写入 URL；空列表不写参数。 */
export function encodeFilterChanges(changes: OnlineFilterChange[]): string {
  const normalized = sortChanges(changes).slice(0, MAX_FILTER_CHANGES)
  return normalized.length ? JSON.stringify(normalized) : ''
}

/**
 * 从 URL 恢复变化；非法或超限内容按“没有筛选”处理，
 * 避免坏链接阻断源页，也避免把不可信状态转发给后端。
 */
export function decodeFilterChanges(text: string): OnlineFilterChange[] {
  if (!text) return []
  let parsed: unknown
  try {
    parsed = JSON.parse(text)
  } catch {
    return []
  }
  if (!Array.isArray(parsed) || parsed.length === 0) return []
  const byKey = new Map<string, OnlineFilterChange>()
  for (const item of parsed) {
    const change = changeOf(item)
    if (!change) continue
    byKey.set(filterKey(change.positions), change)
  }
  return sortChanges([...byKey.values()]).slice(0, MAX_FILTER_CHANGES)
}

export function sameFilterChanges(left: OnlineFilterChange[], right: OnlineFilterChange[]): boolean {
  return encodeFilterChanges(left) === encodeFilterChanges(right)
}

function changeOf(value: unknown): OnlineFilterChange | null {
  if (!value || typeof value !== 'object' || Array.isArray(value)) return null
  const item = value as Record<string, unknown>
  const positions = positionsOf(item.positions)
  const state = stateOf(item.value)
  if (!positions || !state) return null
  return { positions, value: state }
}

function positionsOf(value: unknown): number[] | null {
  if (!Array.isArray(value) || value.length === 0 || value.length > MAX_FILTER_DEPTH) return null
  const positions: number[] = []
  for (const item of value) {
    if (typeof item !== 'number' || !Number.isInteger(item) || item < 0 || item > MAX_FILTER_INDEX) return null
    positions.push(item)
  }
  return positions
}

function stateOf(value: unknown): OnlineFilterState | null {
  if (!value || typeof value !== 'object' || Array.isArray(value)) return null
  const state = value as Record<string, unknown>
  const fields = ['select', 'text', 'checkBox', 'triState', 'sort'].filter((field) => field in state)
  if (fields.length !== 1) return null
  const field = fields[0]
  if (field === 'select') {
    const select = state.select
    return isIndex(select) ? { select } : null
  }
  if (field === 'text') {
    return typeof state.text === 'string' ? { text: state.text } : null
  }
  if (field === 'checkBox') {
    return typeof state.checkBox === 'boolean' ? { checkBox: state.checkBox } : null
  }
  if (field === 'triState') {
    const triState = state.triState
    return triState === 0 || triState === 1 || triState === 2 ? { triState } : null
  }
  const sort = state.sort
  if (!sort || typeof sort !== 'object' || Array.isArray(sort)) return null
  const sortValue = sort as Record<string, unknown>
  if (!isIndex(sortValue.index) || typeof sortValue.ascending !== 'boolean') return null
  return { sort: { index: sortValue.index, ascending: sortValue.ascending } }
}

function isIndex(value: unknown): value is number {
  return typeof value === 'number' && Number.isInteger(value) && value >= 0 && value <= MAX_FILTER_INDEX
}

function stateEquals(left: OnlineFilterState, right: OnlineFilterState | null): boolean {
  return JSON.stringify(left) === JSON.stringify(right)
}

function sortChanges(changes: OnlineFilterChange[]): OnlineFilterChange[] {
  return [...changes].sort((left, right) => comparePositions(left.positions, right.positions))
}

function comparePositions(left: number[], right: number[]): number {
  const length = Math.min(left.length, right.length)
  for (let index = 0; index < length; index += 1) {
    if (left[index] !== right[index]) return left[index] - right[index]
  }
  return left.length - right.length
}
