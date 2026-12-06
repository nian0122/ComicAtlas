export interface FileRow {
  id: string
  title: string
  kind: 'comic' | 'catalog' | 'chapter' | 'image' | 'video'
  subtitle: string
  /** 章节/目录卡左下角的顺序标签；其他行留空。 */
  index?: string
  videoSource?: string
  cover: string | null
  previewImages: string[]
  bytes: number | null
  count: number | null
  hq: string | null
  lq: string | null
}
