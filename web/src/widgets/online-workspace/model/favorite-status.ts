import type { OnlineFavorite } from '@/entities/online-favorite'

export function favoriteBindingLabel(item: OnlineFavorite): string {
  if (item.binding === 'active') return `已保存 · 下载 ${item.downloadedChapters} 章`
  if (item.binding === 'trashed') return '本地作品已回收'
  return '未保存'
}

export function favoriteCheckLabel(item: OnlineFavorite): string {
  if (item.lastError) return item.lastError
  if (!item.lastCheckedAt) return '尚未检查'
  const date = new Date(item.lastCheckedAt)
  if (Number.isNaN(date.getTime())) return '最近检查'
  return `最近检查 ${date.toLocaleString('zh-CN', { hour12: false })}`
}

/** 阅读端只保留阅读相关信息：来源是否可用、新章节与已保存；检查与自动下载不出现。 */
export function favoriteReaderMeta(item: OnlineFavorite): string[] {
  if (!item.sourceAvailable) return []
  const parts: string[] = []
  if (item.newChapters > 0) parts.push(`新 ${item.newChapters} 话`)
  if (item.binding === 'active') parts.push('已入库')
  return parts
}
