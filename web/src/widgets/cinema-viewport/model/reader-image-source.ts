import type { MediaItemInfo } from '@/entities/media'
import type { ReaderQuality } from '@/features/reader-navigation'

/** 可用轻量副本地址；缺失或失效时返回 null，由调用方回落到原件。 */
export function lowQualityImageUrl(media: MediaItemInfo): string | null {
  if (media.mediaType !== 'image' || !media.lq?.available || !media.lq.contentUrl) return null
  return media.lq.contentUrl
}

/** 可读原件地址；已释放或未登记原件时返回 null。 */
export function highQualityImageUrl(media: MediaItemInfo): string | null {
  if (media.mediaType !== 'image' || media.hqState !== 'available' || !media.contentUrl) return null
  return media.contentUrl
}

/**
 * 单页取图：轻量模式走 auto，由后端在 LQ 可用时返回 LQ、缺失或失效时回退 HQ；
 * 指定单页高清或高清模式走 HQ，HQ 不可用时回落 LQ/原件。
 */
export function readerPageSource(media: MediaItemInfo, quality: ReaderQuality, highQualityRequested = false): string {
  if (media.mediaType === 'video') return media.autoContentUrl
  if (quality === 'hq' || highQualityRequested) {
    return highQualityImageUrl(media) ?? lowQualityImageUrl(media) ?? media.contentUrl
  }
  return media.autoContentUrl
}

/** 只有同时存在 LQ 和 HQ 时，单页长按升级才有意义。 */
export function canUpgradeImage(media: MediaItemInfo): boolean {
  return lowQualityImageUrl(media) !== null && highQualityImageUrl(media) !== null
}
