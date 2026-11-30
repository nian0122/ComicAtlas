import type { LocationQuery, LocationQueryRaw } from 'vue-router'

export interface OnlineQueryState {
  source: string
  section: string
  category: string
  group: string
  q: string
  work: string
  /** 已应用的来源筛选变化，JSON 文本；空表示没有筛选。 */
  filters: string
}

function text(value: unknown): string {
  return typeof value === 'string' ? value : ''
}

/** 在线工作区只剩浏览与作品页；收藏已迁到 /manage/favorites。 */
export function readOnlineQuery(query: LocationQuery): OnlineQueryState {
  return {
    source: text(query.source),
    section: text(query.section),
    category: text(query.category),
    group: text(query.group),
    q: text(query.q),
    work: text(query.work),
    filters: text(query.filters),
  }
}

export function buildOnlineQuery(state: OnlineQueryState): LocationQueryRaw {
  const query: LocationQueryRaw = {}
  if (state.source) query.source = state.source
  if (state.section) query.section = state.section
  if (state.category) query.category = state.category
  if (state.group) query.group = state.group
  if (state.q) query.q = state.q
  if (state.work) query.work = state.work
  if (state.filters) query.filters = state.filters
  return query
}
