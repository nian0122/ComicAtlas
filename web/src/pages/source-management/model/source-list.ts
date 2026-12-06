import { groupByLanguage, languageLabel, type ContentWarning, type OnlineRule } from '@/entities/online-source'

export type SourceStateFilter = 'all' | 'enabled' | 'disabled' | 'hidden'

export interface SourceFilter {
  query: string
  language: string
  state: SourceStateFilter
  packageName: string
  warning: ContentWarning | ''
}

function matchesQuery(source: OnlineRule, keyword: string): boolean {
  if (!keyword) return true
  return [source.name, source.id, source.extensionName ?? '', source.group].some((value) =>
    value.toLowerCase().includes(keyword),
  )
}

function matchesState(source: OnlineRule, state: SourceStateFilter): boolean {
  if (state === 'enabled') return source.enabled
  if (state === 'disabled') return !source.enabled
  if (state === 'hidden') return source.hidden
  return true
}

/** 先按来源自身条件筛选；状态筛选由调用方在统计后应用，保证计数与列表一致。 */
export function filterSources(sources: OnlineRule[], filter: SourceFilter): OnlineRule[] {
  const keyword = filter.query.trim().toLowerCase()
  return sources.filter(
    (source) =>
      matchesQuery(source, keyword) &&
      (!filter.language || languageLabel(source.language) === filter.language) &&
      (!filter.packageName || source.packageName === filter.packageName) &&
      (!filter.warning || source.contentWarning === filter.warning) &&
      matchesState(source, filter.state),
  )
}

export function sourceStateCounts(sources: OnlineRule[]): Record<SourceStateFilter, number> {
  return {
    all: sources.length,
    enabled: sources.filter((source) => source.enabled).length,
    disabled: sources.filter((source) => !source.enabled).length,
    hidden: sources.filter((source) => source.hidden).length,
  }
}

export function sourceLanguageOptions(sources: OnlineRule[]): { label: string; count: number }[] {
  return groupByLanguage(sources).map((group) => ({ label: group.label, count: group.items.length }))
}

/** 来源副行标签：规则与内置适配器没有扩展包，按类型给出可读名称。 */
export function sourceOriginLabel(source: OnlineRule): string {
  switch (source.kind) {
    case 'extension':
      return source.extensionName || source.packageName || '扩展'
    case 'rule':
      return 'JSON 规则'
    case 'builtin':
      return '内置适配器'
    default:
      throw new Error(`未知书源类型：${String((source as { kind?: string }).kind)}`)
  }
}
