/** 阅读端封面下方统一预留两行标题与一行元信息；320 降为两列保住页码与来源。 */
export const READING_COVER_GRID = {
  columns: 5,
  compactColumns: 3,
  narrowColumns: 2,
  extraRowHeight: 78,
} as const

/** 漫画库保留更宽的四列封面，卡片与文本高度共用阅读端规格。 */
export const LIBRARY_COVER_GRID = { ...READING_COVER_GRID, columns: 4 } as const

/** 手机在线收藏的来源行会折成来源与状态两行，文本区需要比单行卡多留一行。 */
export const ONLINE_FAVORITES_COVER_GRID = {
  ...READING_COVER_GRID,
  extraRowHeight: 78,
  compactExtraRowHeight: 94,
} as const

/** 阅读历史多一行「时间 · 来源」与一行「详情」；手机副行可折两行。 */
export const HISTORY_COVER_GRID = {
  ...READING_COVER_GRID,
  extraRowHeight: 144,
  compactExtraRowHeight: 160,
  narrowExtraRowHeight: 144,
} as const

/** 本地喜欢多一行「详情」，其余与阅读端封面一致。 */
export const FAVORITES_COVER_GRID = {
  ...READING_COVER_GRID,
  extraRowHeight: 124,
  compactExtraRowHeight: 124,
} as const
