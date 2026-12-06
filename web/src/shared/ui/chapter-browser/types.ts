export type ChapterCardKind = 'chapter' | 'catalog'

export interface ChapterCardMeta {
  text: string
  tone?: 'success' | 'warning' | 'faint'
  testId?: string
}

/** 章节卡只接收展示数据；业务取数与动作留在各自 widget。 */
export interface ChapterCardView {
  id: string
  title: string
  index: string
  /** 首张代表图；不再把多张页面拼在卡面，避免空白页留下空洞。 */
  preview: string | null
  meta: ChapterCardMeta[]
  kind?: ChapterCardKind
}
