import { groupByLanguage, type ContentWarning, type MihonExtension, type MihonSource } from '@/entities/online-source'

export type ExtensionStatusFilter = 'all' | 'installed' | 'updates'

export interface ExtensionFilter {
  query: string
  language: string
  status: ExtensionStatusFilter
  warning: ContentWarning | ''
  repository: string
}

/** 目录条目与已安装快照合并后的展示模型；状态以已安装快照为准。 */
export interface ExtensionView {
  packageName: string
  name: string
  iconUrl: string
  versionName: string
  versionCode: number
  extensionApi: string
  contentWarning: ContentWarning | ''
  repositoryId: string
  repositoryName: string
  repositoryMissing: boolean
  installed: boolean
  hasUpdate: boolean
  sources: MihonSource[]
}

export const EXTENSION_PAGE_SIZE = 20

const collator = new Intl.Collator('zh-Hans-CN', { numeric: true, sensitivity: 'base' })

function mergeSources(catalogSources: MihonSource[], installedSources: MihonSource[]): MihonSource[] {
  if (!installedSources.length) return catalogSources
  const enabled = new Map(installedSources.map((source) => [source.id, source.enabled]))
  return catalogSources.map((source) => ({ ...source, enabled: enabled.get(source.id) ?? source.enabled ?? false }))
}

/**
 * 合并扩展仓库目录与已安装快照：
 * 名称、图标、来源以目录为准；installed/hasUpdate 以已安装版本计算；目录不可用时退回已安装快照。
 */
export function mergeExtensions(catalog: MihonExtension[] | null, installed: MihonExtension[]): ExtensionView[] {
  const installedByPackage = new Map(installed.map((extension) => [extension.packageName, extension]))
  const hasCatalog = Boolean(catalog?.length)
  const base = catalog?.length ? catalog : installed

  const views: ExtensionView[] = base.map((entry) => {
    const current = installedByPackage.get(entry.packageName)
    const isInstalled = current !== undefined || entry.installed === true
    const sources = current ? mergeSources(entry.sources, current.sources) : entry.sources
    return {
      packageName: entry.packageName,
      name: entry.name || current?.name || '',
      iconUrl: entry.iconUrl || current?.iconUrl || '',
      versionName: entry.versionName,
      versionCode: entry.versionCode,
      extensionApi: entry.extensionApi ?? '',
      contentWarning: entry.contentWarning ?? current?.contentWarning ?? '',
      repositoryId: entry.repositoryId ?? '',
      repositoryName: entry.repositoryName ?? '',
      repositoryMissing: hasCatalog ? false : Boolean(entry.repositoryId && !entry.repositoryName),
      installed: isInstalled,
      hasUpdate: current
        ? entry.versionCode > current.versionCode || current.hasUpdate === true
        : entry.hasUpdate === true,
      sources,
    }
  })

  const listed = new Set(base.map((entry) => entry.packageName))
  for (const current of installed) {
    if (listed.has(current.packageName)) continue
    views.push({
      packageName: current.packageName,
      name: current.name || '',
      iconUrl: current.iconUrl || '',
      versionName: current.versionName,
      versionCode: current.versionCode,
      extensionApi: current.extensionApi ?? '',
      contentWarning: current.contentWarning ?? '',
      repositoryId: current.repositoryId ?? '',
      repositoryName: current.repositoryName ?? '',
      repositoryMissing: Boolean(current.repositoryId && !current.repositoryName),
      installed: true,
      hasUpdate: current.hasUpdate === true,
      sources: current.sources,
    })
  }
  return views.sort(
    (left, right) =>
      collator.compare(left.name || left.packageName, right.name || right.packageName) ||
      collator.compare(left.packageName, right.packageName),
  )
}

function extensionLanguages(view: ExtensionView): string[] {
  return groupByLanguage(view.sources).map((group) => group.label)
}

export function filterExtensions(views: ExtensionView[], filter: ExtensionFilter): ExtensionView[] {
  const keyword = filter.query.trim().toLowerCase()
  return views.filter((view) => {
    const matchesQuery =
      !keyword ||
      view.name.toLowerCase().includes(keyword) ||
      view.packageName.toLowerCase().includes(keyword) ||
      view.sources.some((source) => source.name.toLowerCase().includes(keyword))
    const matchesLanguage = !filter.language || extensionLanguages(view).includes(filter.language)
    const matchesStatus = filter.status === 'all' || (filter.status === 'installed' ? view.installed : view.hasUpdate)
    const matchesWarning = !filter.warning || view.contentWarning === filter.warning
    const matchesRepository = !filter.repository || view.repositoryId === filter.repository
    return matchesQuery && matchesLanguage && matchesStatus && matchesWarning && matchesRepository
  })
}

export function extensionStatusCounts(views: ExtensionView[]): Record<ExtensionStatusFilter, number> {
  return {
    all: views.length,
    installed: views.filter((view) => view.installed).length,
    updates: views.filter((view) => view.hasUpdate).length,
  }
}

export function extensionRepositoryOptions(
  views: ExtensionView[],
): { id: string; label: string; count: number }[] {
  const counts = new Map<string, { label: string; count: number }>()
  for (const view of views) {
    if (!view.repositoryId) continue
    const current = counts.get(view.repositoryId)
    if (current) current.count += 1
    else counts.set(view.repositoryId, { label: view.repositoryName || '未知仓库', count: 1 })
  }
  return [...counts.entries()].map(([id, value]) => ({ id, ...value }))
}

export function extensionLanguageOptions(views: ExtensionView[]): { label: string; count: number }[] {
  const counts = new Map<string, number>()
  for (const view of views) {
    for (const label of extensionLanguages(view)) counts.set(label, (counts.get(label) ?? 0) + 1)
  }
  const ordered = groupByLanguage(views.flatMap((view) => view.sources)).map((group) => group.label)
  return ordered.filter((label) => counts.has(label)).map((label) => ({ label, count: counts.get(label) ?? 0 }))
}

export function extensionPage(views: ExtensionView[], page: number) {
  const pages = Math.max(1, Math.ceil(views.length / EXTENSION_PAGE_SIZE))
  const current = Math.min(Math.max(1, page), pages)
  const start = (current - 1) * EXTENSION_PAGE_SIZE
  return { items: views.slice(start, start + EXTENSION_PAGE_SIZE), pages, page: current }
}

export function sourceSummary(view: ExtensionView): string {
  const labels = extensionLanguages(view)
  if (!labels.length) return '无来源'
  return `${labels.join(' / ')} · ${view.sources.length} 个来源`
}

export function extensionDisplayName(view: ExtensionView): string {
  return view.name || view.packageName
}
