/** 阅读端封面下方统一预留两行标题与一行元信息；320 降为两列保住页码与来源。 */
export const READING_COVER_GRID = {
  columns: 5,
  compactColumns: 3,
  narrowColumns: 2,
  extraRowHeight: 78,
  compactExtraRowHeight: 96,
} as const

/** 漫画库与收藏共用五列，历史六列；卡片与文本高度共用阅读端规格。 */
export const LIBRARY_COVER_GRID = { ...READING_COVER_GRID } as const

/** 手机在线收藏的来源行会折成来源与状态两行，文本区需要比单行卡多留一行。 */
export const ONLINE_FAVORITES_COVER_GRID = {
  ...READING_COVER_GRID,
  extraRowHeight: 78,
  compactExtraRowHeight: 96,
  narrowExtraRowHeight: 96,
} as const

/** 阅读历史是时间线，桌面多一列提高扫读密度；收藏保持五列。 */
export const HISTORY_COVER_GRID = {
  ...READING_COVER_GRID,
  columns: 6,
  extraRowHeight: 78,
  compactExtraRowHeight: 96,
  narrowExtraRowHeight: 96,
} as const

/** 本地喜欢与阅读端封面共用极简文本区。 */
export const FAVORITES_COVER_GRID = {
  ...READING_COVER_GRID,
  extraRowHeight: 78,
  compactExtraRowHeight: 96,
} as const
