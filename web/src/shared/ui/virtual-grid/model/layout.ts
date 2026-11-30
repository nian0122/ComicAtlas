export interface VirtualGridLayout {
  columns: number
  columnGap: number
  rowGap: number
  columnWidth: number
  rowHeight: number
  stride: number
}

export interface VirtualGridLayoutOptions {
  width: number
  compact: boolean
  columns: number
  compactColumns: number
  aspectRatio: number
  columnGap: number
  rowGap: number
  compactColumnGap: number
  compactRowGap: number
  extraRowHeight: number
  /** 手机端文字区可能与桌面不同（例如来源行折成两行）；未提供时沿用 extraRowHeight。 */
  compactExtraRowHeight?: number
}

/**
 * 封面网格的尺寸换算集中在纯函数里，组件只负责测量容器宽度和视口断点。
 * 行高包含行间距，itemSize 因此可直接作为 RecycleScroller 的行高。
 */
export function computeVirtualGridLayout(options: VirtualGridLayoutOptions): VirtualGridLayout | null {
  if (!Number.isFinite(options.width) || options.width <= 0) return null
  const columns = Math.max(1, Math.floor(options.compact ? options.compactColumns : options.columns))
  const columnGap = Math.max(0, options.compact ? options.compactColumnGap : options.columnGap)
  const rowGap = Math.max(0, options.compact ? options.compactRowGap : options.rowGap)
  const columnWidth = Math.max(0, (options.width - columnGap * (columns - 1)) / columns)
  const extraRowHeight = options.compact
    ? (options.compactExtraRowHeight ?? options.extraRowHeight)
    : options.extraRowHeight
  return {
    columns,
    columnGap,
    rowGap,
    columnWidth,
    rowHeight: columnWidth * options.aspectRatio + rowGap + Math.max(0, extraRowHeight),
    stride: columnWidth + columnGap,
  }
}
