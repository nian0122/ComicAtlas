import { resolveMediaPageSize, type MediaItemInfo, type MediaPageSize } from '@/entities/media'
import type { ReaderMode } from './reader-preferences'

export interface ReaderSpread {
  pages: number[]
  leading: number
  landscape: boolean
}

export type MediaPageSizeLookup = (page: MediaItemInfo) => MediaPageSize | undefined

/** 宽图与视频独占一屏；没有尺寸的页面按竖页处理。 */
export function isWidePage(page: MediaItemInfo, measured?: MediaPageSize): boolean {
  if (page.mediaType === 'video') return true
  const size = resolveMediaPageSize(page, measured)
  return size.width > size.height
}

export function buildSpreads(pages: MediaItemInfo[], measured?: MediaPageSizeLookup): ReaderSpread[] {
  const wide = (page: MediaItemInfo) => isWidePage(page, measured?.(page))
  const spreads: ReaderSpread[] = []
  // 第 1 页按封面处理；跨页从第 2–3 页开始，和实体书的翻法一致。
  let index = 0
  if (pages.length) {
    spreads.push({ pages: [0], leading: 1, landscape: wide(pages[0]!) })
    index = 1
  }
  while (index < pages.length) {
    const current = pages[index]!
    if (wide(current) || !pages[index + 1] || wide(pages[index + 1]!)) {
      spreads.push({ pages: [index], leading: index + 1, landscape: wide(current) })
      index += 1
      continue
    }
    spreads.push({ pages: [index, index + 1], leading: index + 1, landscape: false })
    index += 2
  }
  return spreads
}

/** 双页页标：成对显示“2–3”，封面/横向单页显示单页。 */
export function spreadPageLabel(spreads: ReaderSpread[], page: number): string {
  const spread = spreads[spreadIndexForPage(spreads, page)]
  if (!spread) return String(page)
  return spread.pages.length > 1
    ? `${spread.leading}–${spread.leading + spread.pages.length - 1}`
    : String(spread.leading)
}

/** 双页页尺的前后步进：一次跨过一个完整跨页，封面到 2–3 只走 1 页。 */
export function spreadStep(spreads: ReaderSpread[], page: number): { next: number; previous: number } {
  const index = spreadIndexForPage(spreads, page)
  const current = spreads[index]
  const next = spreads[index + 1]
  const previous = spreads[index - 1]
  return {
    next: next && current ? next.leading - current.leading : 1,
    previous: previous && current ? current.leading - previous.leading : 1,
  }
}

export function spreadIndexForPage(spreads: ReaderSpread[], page: number): number {
  const index = spreads.findIndex((spread) => spread.pages.includes(page - 1))
  return Math.max(0, index)
}

export function leadingPageAt(spreads: ReaderSpread[], index: number): number {
  return spreads[index]?.leading ?? 1
}

export function rulerTickCount(total: number, width: number, compact = width < 320): number {
  if (compact) return Math.min(total, total > 60 ? 6 : 12)
  return total > 60 ? 10 : total
}

export function rulerRatio(page: number, total: number): number {
  return total > 1 ? (page - 1) / (total - 1) : 0
}

export function pageFromRatio(ratio: number, total: number): number {
  if (total <= 1) return 1
  return Math.min(total, Math.max(1, Math.round(ratio * (total - 1)) + 1))
}

/** 双页与设置回退共用同一断点，避免三处各写一个 900。 */
export const READER_DOUBLE_MIN_WIDTH = 900

export function canUseDouble(width: number): boolean {
  return width >= READER_DOUBLE_MIN_WIDTH
}

export function effectiveReaderMode(mode: ReaderMode, width: number): ReaderMode {
  return mode === 'double' && !canUseDouble(width) ? 'single' : mode
}
