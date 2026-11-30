/**
 * 在线来源封面统一改走同源取图地址。
 *
 * 上游图床可能按 Referer 防盗链（例如 MyComic 的图床只接受自己的站点来源），
 * 浏览器跨站渲染无法携带该 Referer，因此由后端按来源请求头取图。
 * 同源或相对地址保持原样。
 */
export function onlineCoverUrl(sourceId: string, cover: string | null | undefined): string | null {
  if (!cover) return null
  if (!/^https?:\/\//i.test(cover)) return cover
  return `/api/v1/online-sources/${encodeURIComponent(sourceId)}/image?url=${encodeURIComponent(cover)}`
}
