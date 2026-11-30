import type { Inventory, Statistics, StorageQuery } from '@/entities/storage'

export type StorageSort = 'totalBytes' | 'hqBytes' | 'lqBytes' | 'title'
export type StorageAttention = NonNullable<StorageQuery['attention']>

export interface ObservedUsage {
  key: string
  name: string
  usage: { files: number; bytes: number }
}
export interface AttentionItem {
  key: StorageAttention
  label: string
  value: string
  hint: string
  count: number
}

export function registeredBytes(inventory: Inventory): number {
  return inventory.hq.bytes + inventory.lq.bytes + inventory.covers.bytes
}

export function observedUsage(observation: Statistics['observation']): ObservedUsage[] {
  const usage = observation?.usage
  if (!usage) return []
  return [
    { key: 'hq', name: '原件', usage: usage.hq },
    { key: 'lq', name: '轻量副本', usage: usage.lq },
    { key: 'covers', name: '漫画封面', usage: usage.covers },
    { key: 'metadata', name: '作品元数据', usage: usage.metadata ?? { files: 0, bytes: 0 } },
    { key: 'staging', name: '任务暂存', usage: usage.staging },
    { key: 'trash', name: '回收文件', usage: usage.trash },
    { key: 'exports', name: '导出产物', usage: usage.exports },
    { key: 'retired', name: '保留旧版本', usage: usage.retired },
    { key: 'other', name: '其他', usage: usage.other },
  ]
}

export function observedTotal(items: ObservedUsage[]): number {
  return items.reduce((sum, item) => sum + item.usage.bytes, 0)
}

export function observedMediaBytes(observation: Statistics['observation']): number {
  const usage = observation?.usage
  return usage ? usage.hq.bytes + usage.lq.bytes + usage.covers.bytes : 0
}

export function nonRegisteredUsage(items: ObservedUsage[]): ObservedUsage[] {
  return items.filter(
    (item) =>
      ['metadata', 'staging', 'trash', 'exports', 'retired', 'other'].includes(item.key) && item.usage.bytes > 0,
  )
}

export function actualSegments(
  observation: Statistics['observation'],
  nonRegisteredBytes: number,
): { key: string; name: string; bytes: number }[] {
  const usage = observation?.usage
  if (!usage) return []
  return [
    { key: 'hq', name: '原件', bytes: usage.hq.bytes },
    { key: 'lq', name: '轻量副本', bytes: usage.lq.bytes },
    { key: 'covers', name: '漫画封面', bytes: usage.covers.bytes },
    { key: 'other', name: '非登记', bytes: nonRegisteredBytes },
  ].filter((segment) => segment.bytes > 0)
}

export function actualBarLabel(segments: { name: string; bytes: number }[], format: (bytes: number) => string): string {
  return segments.map((segment) => `${segment.name} ${format(segment.bytes)}`).join('，') || '媒体卷为空'
}

export function deltaClass(delta: number): string {
  return delta > 0 ? 'is-positive' : delta < 0 ? 'is-negative' : ''
}

export function deltaHint(delta: number): string {
  return delta > 0
    ? '实际盘上比登记多，可能含未登记或残留文件'
    : delta < 0
      ? '登记比实际盘上多，可能有缺失文件'
      : '与登记一致'
}

export function refreshStatusLabel(status: string): string {
  return (
    (
      {
        queued: '排队中',
        running: '进行中',
        succeeded: '成功',
        failed: '失败',
        cancelling: '取消中',
        cancelled: '已取消',
      } as Record<string, string>
    )[status] ?? status
  )
}

export function freePercent(device: Statistics['device']): number {
  return device && device.totalBytes > 0 ? Math.round((device.availableBytes / device.totalBytes) * 100) : 0
}

export function attentionItems(inventory: Inventory, format: (bytes: number) => string): AttentionItem[] {
  return [
    {
      key: 'can_release',
      label: '可释放原件',
      value: format(inventory.availableBytes ?? 0),
      hint: `${inventory.availableImages ?? 0} 张可用图片`,
      count: inventory.availableImages ?? 0,
    },
    {
      key: 'missing_lq',
      label: '缺失轻量副本',
      value: `${inventory.missingLq ?? 0} 张`,
      hint: '可生成轻量副本',
      count: inventory.missingLq ?? 0,
    },
  ]
}

export function visibleAttention(items: AttentionItem[]): AttentionItem[] {
  return items.filter((item) => item.count > 0)
}

export function attentionLabel(items: AttentionItem[], attention: string): string {
  return items.find((item) => item.key === attention)?.label ?? ''
}

export function sortLabel(sort: StorageSort): string {
  return (
    {
      totalBytes: '按登记大小降序',
      hqBytes: '按原件大小降序',
      lqBytes: '按轻量副本大小降序',
      title: '按标题升序',
    } as const
  )[sort]
}

export function listCountLabel(input: {
  hasLoaded: boolean
  total: number
  listError: string
  attention: string
  attentionLabel: string
  sortLabel: string
}): string {
  if (!input.hasLoaded) return '数量暂不可用'
  const prefix = input.listError ? '上次结果：' : ''
  const attentionText = input.attention ? ` · ${input.attentionLabel}` : ''
  return `${prefix}共 ${input.total} 部${attentionText} · ${input.sortLabel}`
}

export function signedBytes(value: number, format: (bytes: number) => string): string {
  if (value === 0) return '0 B'
  return `${value > 0 ? '+' : '-'}${format(Math.abs(value))}`
}

export function actualPercent(value: number, total: number): string {
  return total > 0 ? `${(value / total) * 100}%` : '0%'
}
