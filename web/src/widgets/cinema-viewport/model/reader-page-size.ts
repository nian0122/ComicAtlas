import { resolveMediaPageSize, type MediaItemInfo, type MediaPageSize } from '@/entities/media'

/** 页面高度与内容宽度的比值，用于虚拟列表计算真实滚动高度。 */
export function readerPageHeightRatio(page: MediaItemInfo, measured?: MediaPageSize) {
  const size = resolveMediaPageSize(page, measured)
  return size.height / size.width
}

/** 页面自身的宽高比，视频占位框和图片占位保持一致。 */
export function readerPageAspectRatio(page: MediaItemInfo, measured?: MediaPageSize) {
  const size = resolveMediaPageSize(page, measured)
  return `${size.width} / ${size.height}`
}

/** 虚拟列表单项高度：内容高度加页间留白。 */
export function readerPageHeight(
  page: MediaItemInfo,
  width: number,
  gap: boolean,
  first: boolean,
  measured?: MediaPageSize,
) {
  const content = Math.max(1, Math.round(Math.max(0, width) * readerPageHeightRatio(page, measured)))
  return content + (gap && !first ? 8 : 0)
}
