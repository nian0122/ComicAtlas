import type { ComputedRef, Ref } from 'vue'
import type { ComicDetailVO } from '@/entities/comic'
import type { FileRow } from '@/widgets/management-files'
import { managementCommands as commands } from '@/features/manage-items'
import type { WorkspaceContext } from './workspace-context'

export interface OrderModeDeps {
  writable: ComputedRef<boolean>
  canOrder: ComputedRef<boolean>
  detail: Ref<ComicDetailVO | null>
  chapterId: ComputedRef<string>
  catalogId: ComputedRef<string>
  rows: ComputedRef<FileRow[]>
  sourceRows: ComputedRef<FileRow[]>
  selected: Ref<string[]>
  focused: Ref<string>
  orderDraft: Ref<FileRow[] | null>
  orderVersion: Ref<number>
  orderMode: ComputedRef<boolean>
  reload: () => Promise<void>
}

/** 排序会话：整组同级顺序在单一草稿里调整，保存时才提交完整标识与当前版本。 */
export function useOrderMode(ctx: WorkspaceContext, deps: OrderModeDeps) {
  function beginOrder() {
    if (!deps.writable.value || !deps.canOrder.value || !deps.detail.value) return
    const node = deps.detail.value.chapters.find((chapter) => chapter.id === deps.chapterId.value)
    if (deps.chapterId.value && !node) {
      ctx.error.value = '章节排序版本缺失，请重新加载'
      return
    }
    deps.orderVersion.value = deps.chapterId.value ? node!.mediaVersion : deps.detail.value.structureVersion
    deps.orderDraft.value = [...deps.sourceRows.value]
  }
  function cancelOrder() {
    deps.orderDraft.value = null
  }
  function reorder(from: string, to: string, after = false) {
    if (!deps.orderDraft.value || ctx.busy.value || from === to) return
    const ids = deps.selected.value.includes(from) ? deps.selected.value : [from]
    if (ids.includes(to)) return
    const group = deps.orderDraft.value.filter((row) => ids.includes(row.id))
    const remaining = deps.orderDraft.value.filter((row) => !ids.includes(row.id))
    const index = remaining.findIndex((row) => row.id === to)
    if (index < 0 || !group.length) return
    remaining.splice(index + (after ? 1 : 0), 0, ...group)
    deps.orderDraft.value = remaining
  }
  async function saveOrder() {
    if (!deps.writable.value || !deps.orderDraft.value || !deps.detail.value) return
    const draft = [...deps.orderDraft.value]
    await ctx.run(async () => {
      if (deps.chapterId.value)
        await commands.mediaOrder(
          deps.chapterId.value,
          deps.orderVersion.value,
          draft.map((row) => row.id),
        )
      else
        await commands.structureOrder(
          deps.detail.value!.id,
          deps.orderVersion.value,
          deps.catalogId.value || null,
          draft.map((row) => ({ type: row.kind === 'catalog' ? 'catalog' : 'chapter', id: row.id })),
        )
      deps.orderDraft.value = null
      await deps.reload()
      ctx.notice.value = '顺序已保存'
    })
  }
  function move(direction: -1 | 1) {
    if (!deps.orderDraft.value) return
    const group = deps.selected.value.length ? deps.selected.value : [deps.focused.value]
    const indices = deps.rows.value.flatMap((row, index) => (group.includes(row.id) ? [index] : []))
    if (!indices.length) return
    const target = deps.rows.value[direction === -1 ? Math.min(...indices) - 1 : Math.max(...indices) + 1]
    if (target) reorder(group[0]!, target.id, direction === 1)
  }

  return { beginOrder, cancelOrder, reorder, saveOrder, move }
}
