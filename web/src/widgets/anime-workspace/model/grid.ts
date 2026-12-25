import { READING_COVER_GRID } from '@/shared/ui/work-cover-card'

/**
 * 管理端封面按 3:4 展示（WorkCoverCard coverRatio="3:4"），
 * VirtualGrid 的 aspectRatio 是“高 / 宽”，因此取 4/3；避免沿用 2:3 默认值撑大行高。
 */
export const ANIME_MANAGEMENT_GRID = {
  columns: 6,
  compactColumns: 4,
  phoneColumns: 3,
  aspectRatio: 4 / 3,
  columnGap: 14,
  rowGap: 24,
  compactColumnGap: 10,
  compactRowGap: 20,
  extraRowHeight: 68,
  compactExtraRowHeight: 68,
} as const

/** 阅读端沿用书架同一份列数、2:3 比例、行距与文本预留，不另起一套网格节奏。 */
export const ANIME_READER_GRID = {
  ...READING_COVER_GRID,
  aspectRatio: 1.5,
  columnGap: 20,
  rowGap: 38,
  compactColumnGap: 10,
} as const
