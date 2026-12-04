/** 章节标题若自带「第 N 话」，列表已有独立话序时只保留副标题。 */
export function chapterDisplayTitle(title: string): string {
  return title.replace(/^第\s*\d+\s*话\s*[·、:：-]?\s*/, '').trim()
}
