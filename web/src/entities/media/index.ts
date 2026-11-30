export interface MediaLqInfo {
  state: string
  available: boolean
  contentUrl: string | null
}

export interface MediaItemInfo {
  id: string
  pageNumber: number
  contentUrl: string
  autoContentUrl: string
  width: number | null
  height: number | null
  mediaType: 'image' | 'video'
  hqState: string
  lq: MediaLqInfo | null
}

/** 页面布局尺寸：优先图片实际解码尺寸，其次接口元数据，最后按媒体类型回退。 */
export interface MediaPageSize {
  width: number
  height: number
}

export function resolveMediaPageSize(page: MediaItemInfo, measured?: MediaPageSize): MediaPageSize {
  if (measured && measured.width > 0 && measured.height > 0) return measured
  if (page.width && page.height) return { width: page.width, height: page.height }
  return page.mediaType === 'video' ? { width: 16, height: 9 } : { width: 2, height: 3 }
}
