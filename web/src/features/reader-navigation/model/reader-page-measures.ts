import { reactive } from 'vue'
import { resolveMediaPageSize, type MediaItemInfo, type MediaPageSize } from '@/entities/media'
import type { MediaPageSizeLookup } from './reader-layout'

export interface ReaderPageMeasures {
  /** 登记图片实际解码尺寸；尺寸无效或未变化时返回 false。 */
  measure(page: MediaItemInfo, size: MediaPageSize): boolean
  get: MediaPageSizeLookup
  clear(): void
}

/**
 * 阅读器的实测页面尺寸。接口元数据可能缺失或不准确，用实际解码尺寸纠正
 * 连续滚动的页高、分页的适配尺寸与双页的宽图分组。
 */
export function useReaderPageMeasures(): ReaderPageMeasures {
  const sizes = reactive(new Map<string, MediaPageSize>())
  function measure(page: MediaItemInfo, size: MediaPageSize) {
    if (!(size.width > 0) || !(size.height > 0)) return false
    // 已生效的尺寸可能来自接口元数据；与实测一致时不必重排页面。
    const current = resolveMediaPageSize(page, sizes.get(page.id))
    if (current.width === size.width && current.height === size.height) return false
    sizes.set(page.id, { width: size.width, height: size.height })
    return true
  }
  return {
    measure,
    get: (page) => sizes.get(page.id),
    clear: () => sizes.clear(),
  }
}
