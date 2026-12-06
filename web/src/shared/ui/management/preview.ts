/** 管理端媒体预览的归一化条目：本地媒体与在线来源页面共用同一套预览。 */
export interface ManagementPreviewItem {
  id: string
  title: string
  mediaType: 'image' | 'video'
  src: string
  thumb?: string | null
}
