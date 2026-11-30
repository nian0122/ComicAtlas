/** 只有从系统拖入的文件才进入上传投放；应用内排序等拖动不带 Files 类型。 */
export function hasFileDrag(event: DragEvent): boolean {
  const types = event.dataTransfer?.types
  return !!types && Array.from(types).includes('Files')
}
export function filesFromDrop(event: DragEvent): File[] {
  return event.dataTransfer ? Array.from(event.dataTransfer.files) : []
}
export function hasDroppedDirectory(event: DragEvent): boolean {
  const items = event.dataTransfer?.items
  if (!items) return false
  return Array.from(items).some((item) => {
    const entry = typeof item.webkitGetAsEntry === 'function' ? item.webkitGetAsEntry() : null
    return entry?.isDirectory === true
  })
}
/** 拖拽悬停期只读取文件数和大小的摘要，不读取内容。 */
export function dragFileSummary(event: DragEvent): { count: number; bytes: number } | null {
  const transfer = event.dataTransfer
  if (!transfer) return null
  const count = transfer.items?.length || transfer.files?.length || 0
  if (!count) return null
  let bytes = 0
  for (const item of Array.from(transfer.items ?? [])) {
    const file = item.getAsFile()
    if (file) bytes += file.size
  }
  return { count, bytes }
}
