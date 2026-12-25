import { computed, nextTick, ref, watch, type ComputedRef, type Ref } from 'vue'
import { comicApi, type ComicDetailVO } from '@/entities/comic'
import type { StorageObject } from '@/entities/storage'
import type { FileRow } from '@/widgets/management-files'
import { managementCommands as commands } from '@/features/manage-items'
import { ApiError } from '@/shared/api/http'
import { randomUUID } from '@/shared/lib/uuid'
import { nodeNameError } from './node-name'
import type { useBatchActions } from './use-batch-actions'
import type { WorkspaceContext } from './workspace-context'

export interface ManageDialogsDeps {
  detail: Ref<ComicDetailVO | null>
  chapterId: ComputedRef<string>
  catalogId: ComputedRef<string>
  root: ComputedRef<boolean>
  orderMode: ComputedRef<boolean>
  rows: ComputedRef<FileRow[]>
  sourceRows: ComputedRef<FileRow[]>
  selected: Ref<string[]>
  focused: Ref<string>
  writable: ComputedRef<boolean>
  canBatchDeleteCatalogs: ComputedRef<boolean>
  focusedRow: ComputedRef<FileRow | null>
  resourceStorage: Ref<StorageObject | null>
  reload: () => Promise<void>
}

/** 页面表单弹窗：草稿、校验、提交编排与幂等键；批量预览状态由 batch 域持有。 */
export function useManageDialogs(
  ctx: WorkspaceContext,
  deps: ManageDialogsDeps,
  batch: ReturnType<typeof useBatchActions>,
) {
  const dialog = ref(''),
    dialogTitle = ref(''),
    key = ref('')
  const importKind = ref<'directories' | 'archives'>('directories'),
    sourcePath = ref(''),
    importTitle = ref('')
  const edit = ref({
    title: '',
    originalTitle: '',
    author: '',
    description: '',
    categoryId: '',
    tagIds: [] as string[],
    version: 0,
  })
  const deletingCatalogs = ref<{ id: string; title: string; depth: number }[]>([]),
    reparentTo = ref('')
  const node = ref({ id: '', kind: 'catalogs' as 'catalogs' | 'chapters', title: '', parentId: '', version: 0 })
  const nodeError = ref('')
  const moveTarget = ref(''),
    moveVersion = ref(0),
    moveRows = ref<FileRow[]>([])
  const moveTargets = computed(() => {
    const blocked = catalogDescendants(moveRows.value.filter((row) => row.kind === 'catalog').map((row) => row.id))
    return (deps.detail.value?.catalogs ?? []).filter(
      (catalog) => !blocked.has(catalog.id) && catalog.id !== deps.catalogId.value,
    )
  })
  const pendingResource = ref<{
    kind: 'comics' | 'chapters' | 'media'
    id: string
    title: string
    operation: 'refresh' | 'transcode'
    images: number | null
    videos: number | null
  } | null>(null)
  const transcodeAcknowledged = ref(false)
  const exportForm = ref({ id: '', title: '', format: 'cbz' as 'cbz' | 'zip', multipart: false, partMiB: 64 })

  function catalogDescendants(ids: string[]) {
    const blocked = new Set(ids)
    let changed = true
    while (changed) {
      changed = false
      for (const entry of deps.detail.value?.catalogs ?? []) {
        if (entry.parentId && blocked.has(entry.parentId) && !blocked.has(entry.id)) {
          blocked.add(entry.id)
          changed = true
        }
      }
    }
    return blocked
  }
  const catalogDeleteTargets = computed(() => {
    const blocked = catalogDescendants(deletingCatalogs.value.map((entry) => entry.id))
    return (deps.detail.value?.catalogs ?? []).filter((entry) => !blocked.has(entry.id))
  })
  function catalogPath(id: string) {
    const parts: string[] = [],
      seen = new Set<string>()
    while (id && !seen.has(id)) {
      seen.add(id)
      const entry = deps.detail.value?.catalogs.find((value) => value.id === id)
      if (!entry) break
      parts.unshift(entry.title)
      id = entry.parentId ?? ''
    }
    return parts.join(' / ')
  }
  function clearNodeError() {
    nodeError.value = ''
  }
  function catalogDepth(id: string) {
    let depth = 0,
      current = deps.detail.value?.catalogs.find((entry) => entry.id === id)?.parentId ?? ''
    const seen = new Set<string>()
    while (current && !seen.has(current)) {
      seen.add(current)
      depth++
      current = deps.detail.value?.catalogs.find((entry) => entry.id === current)?.parentId ?? ''
    }
    return depth
  }
  function openCatalogDelete(rows: FileRow[]) {
    if (!deps.writable.value || !deps.detail.value) return
    const chosen = rows.filter((row) => row.kind === 'catalog')
    if (!chosen.length) return
    const blocked = catalogDescendants(chosen.map((row) => row.id))
    deletingCatalogs.value = chosen
      .map((row) => ({ id: row.id, title: row.title, depth: catalogDepth(row.id) }))
      .sort((a, b) => b.depth - a.depth)
    const parents = new Set(
      chosen.map((row) => deps.detail.value?.catalogs.find((entry) => entry.id === row.id)?.parentId ?? ''),
    )
    const candidate = parents.size === 1 ? [...parents][0] : ''
    reparentTo.value = candidate && !blocked.has(candidate) ? candidate : ''
    showDialog('deleteCatalog', chosen.length > 1 ? '删除所选目录并保留内容' : '删除目录并保留内容')
  }
  function showDeleteCatalog(row: FileRow) {
    openCatalogDelete([row])
  }
  function showBatchDeleteCatalogs() {
    if (!deps.canBatchDeleteCatalogs.value) return
    openCatalogDelete(deps.sourceRows.value.filter((row) => deps.selected.value.includes(row.id)))
  }
  function showDialog(kind: string, title: string) {
    dialog.value = kind
    dialogTitle.value = title
    ctx.dialogError.value = ''
    batch.purgeAcknowledged.value = false
    transcodeAcknowledged.value = false
    key.value = randomUUID()
  }
  function showImport() {
    sourcePath.value = ''
    importTitle.value = ''
    showDialog('import', '导入漫画资料')
  }
  function showRefresh() {
    const row = deps.focusedRow.value,
      usage = deps.resourceStorage.value
    if (!row || !usage || row.kind !== 'comic' || !usage.operations.refreshMetadata.canSubmit) return
    pendingResource.value = {
      kind: 'comics',
      id: row.id,
      title: row.title,
      operation: 'refresh',
      images: usage.inventory.images,
      videos: usage.inventory.videos,
    }
    showDialog('resource', '核对媒体')
  }
  function showTranscode() {
    const row = deps.focusedRow.value,
      usage = deps.resourceStorage.value
    if (!row || !deps.writable.value || !['comic', 'chapter', 'video'].includes(row.kind)) return
    if (row.kind !== 'video' && (!usage?.operations.transcode.canSubmit || !usage.inventory.videos)) return
    pendingResource.value = {
      kind: row.kind === 'comic' ? 'comics' : row.kind === 'chapter' ? 'chapters' : 'media',
      id: row.id,
      title: row.title,
      operation: 'transcode',
      images: row.kind === 'video' ? null : (usage?.inventory.images ?? null),
      videos: row.kind === 'video' ? 1 : (usage?.inventory.videos ?? null),
    }
    showDialog('resource', '视频转码')
  }
  function showExport() {
    if (!deps.detail.value || !deps.writable.value) return
    exportForm.value = {
      id: deps.detail.value.id,
      title: deps.detail.value.title,
      format: 'cbz',
      multipart: false,
      partMiB: 64,
    }
    showDialog('export', '导出整部漫画')
  }
  watch(
    () => [exportForm.value.format, exportForm.value.multipart, exportForm.value.partMiB],
    () => {
      if (dialog.value === 'export' && !ctx.busy.value) key.value = randomUUID()
    },
  )
  function showMove() {
    if (!deps.detail.value || deps.root.value || deps.chapterId.value || deps.orderMode.value) return
    moveRows.value = deps.sourceRows.value.filter((row) => deps.selected.value.includes(row.id))
    if (!moveRows.value.length) return
    moveTarget.value = ''
    moveVersion.value = deps.detail.value.structureVersion
    showDialog('move', '移动到其他目录')
  }
  function showEdit() {
    const value = deps.detail.value
    if (!value) return
    edit.value = {
      title: value.title,
      originalTitle: value.originalTitle ?? '',
      author: value.author,
      description: value.description,
      categoryId: value.category?.id ?? '',
      tagIds: value.tags.map((tag) => tag.id),
      version: value.version,
    }
    showDialog('edit', '编辑漫画资料')
  }
  function showNode(kind: 'catalogs' | 'chapters', row?: FileRow) {
    if (!deps.detail.value || !deps.writable.value || deps.orderMode.value) return
    const current = row
      ? kind === 'catalogs'
        ? deps.detail.value.catalogs.find((catalog) => catalog.id === row.id)
        : deps.detail.value.chapters.find((chapter) => chapter.id === row.id)
      : null
    const parent = current ? ('parentId' in current ? current.parentId : current.catalogId) : deps.catalogId.value
    node.value = {
      id: row?.id ?? '',
      kind,
      title: row?.title ?? '',
      parentId: parent ?? '',
      version: deps.detail.value.structureVersion,
    }
    nodeError.value = ''
    showDialog('node', row ? '重命名或移动' : kind === 'catalogs' ? '新建目录' : '新建章节')
  }
  const nodeParents = computed(() => {
    const blocked = catalogDescendants(node.value.kind === 'catalogs' && node.value.id ? [node.value.id] : [])
    return (deps.detail.value?.catalogs ?? []).filter((entry) => !blocked.has(entry.id))
  })
  async function showTrash(row: FileRow) {
    if (!deps.writable.value || row.kind === 'catalog') return
    if (row.kind === 'comic') {
      await batch.previewOperation(
        { operation: 'comic_trash', selection: { mode: 'ids', ids: [row.id] } },
        '确认移入回收站',
      )
      return
    }
    await batch.previewTargetTrash(row.kind === 'chapter' ? 'chapter_trash' : 'media_trash', [row.id])
  }
  function resumeBatch() {
    const receipt = batch.batchReceipt.value
    if (!receipt || ctx.busy.value) return
    batch.preview.value = receipt.preview
    batch.previewItems.value = receipt.items
    batch.previewTotal.value = receipt.total
    batch.previewPage.value = receipt.page
    showDialog('batch', '核对原批次受理结果')
    key.value = receipt.key
    transcodeAcknowledged.value = receipt.preview.operation === 'video_transcode'
    batch.purgeAcknowledged.value = receipt.preview.operation === 'trash_purge'
    ctx.dialogError.value = '尚未取得原批次的受理结果。继续确认将核对同一批次，不重新选择对象。'
  }
  async function submit() {
    await ctx.run(
      async () => {
        if (dialog.value === 'import')
          await batch.accepted(
            await commands.import(importKind.value, sourcePath.value, importTitle.value.trim(), key.value),
          )
        else if (dialog.value === 'edit' && deps.detail.value) {
          await commands.edit(deps.detail.value.id, {
            ...edit.value,
            originalTitle: edit.value.originalTitle || null,
            categoryId: edit.value.categoryId || null,
          })
          dialog.value = ''
          ctx.notice.value = '漫画资料已保存'
          await deps.reload()
        } else if (dialog.value === 'deleteCatalog' && deps.detail.value && deletingCatalogs.value.length) {
          if (reparentTo.value && !catalogDeleteTargets.value.some((entry) => entry.id === reparentTo.value))
            throw new Error('请选择有效的接收位置')
          let version = deps.detail.value.structureVersion,
            deleted = 0
          try {
            for (const entry of deletingCatalogs.value) {
              const result = await commands.deleteCatalog(
                deps.detail.value.id,
                entry.id,
                version,
                reparentTo.value || null,
              )
              version = result.version
              deleted++
            }
          } catch (e) {
            if (!deleted) throw e
            dialog.value = ''
            deps.focused.value = ''
            await deps.reload()
            ctx.error.value = `已删除 ${deleted} 个目录，后续删除失败：${ctx.message(e)}。已刷新结构，请重新选择剩余目录后重试。`
            return
          }
          dialog.value = ''
          deps.focused.value = ''
          ctx.notice.value =
            deleted > 1 ? `已删除 ${deleted} 个目录，子内容已移动到接收位置` : '目录已删除，子内容已移动到接收位置'
          await deps.reload()
        } else if (dialog.value === 'node' && deps.detail.value) {
          nodeError.value = nodeNameError(node.value.title)
          if (nodeError.value) return
          if (
            node.value.parentId &&
            !deps.detail.value.catalogs.some((catalog) => catalog.id === node.value.parentId)
          ) {
            ctx.dialogError.value = '所选位置已不存在，请重新选择。'
            return
          }
          const creating = !node.value.id
          let result: Awaited<ReturnType<typeof commands.node>>
          try {
            result = await commands.node(deps.detail.value.id, node.value.kind, node.value.id || null, {
              version: node.value.version,
              title: node.value.title.trim(),
              parentId: node.value.parentId || null,
            })
          } catch (e) {
            if (!(e instanceof ApiError) || e.status !== 409) throw e
            const latest = await comicApi.detail(deps.detail.value.id)
            deps.detail.value = latest
            node.value.version = latest.structureVersion
            if (node.value.parentId && !latest.catalogs.some((catalog) => catalog.id === node.value.parentId))
              node.value.parentId = latest.catalogs.some((catalog) => catalog.id === deps.catalogId.value)
                ? deps.catalogId.value
                : ''
            ctx.dialogError.value = '目录结构已被其他操作更新，已载入最新版本；请确认名称和位置后再次提交。'
            return
          }
          dialog.value = ''
          nodeError.value = ''
          const label = node.value.kind === 'catalogs' ? '目录' : '章节'
          ctx.notice.value = `${creating ? '已创建' : '已更新'}${label}「${result.node.title}」`
          await deps.reload()
          const revealed = deps.rows.value.find((row) => row.id === result.node.id)
          if (revealed) {
            deps.focused.value = revealed.id
            await nextTick()
            document
              .querySelector<HTMLElement>(`[data-file-id="${CSS.escape(revealed.id)}"]`)
              ?.scrollIntoView({ block: 'nearest' })
          }
        } else if (dialog.value === 'move' && deps.detail.value) {
          if (moveTarget.value === deps.catalogId.value) throw new Error('请选择其他目录')
          await commands.move(
            deps.detail.value.id,
            moveVersion.value,
            moveTarget.value || null,
            moveRows.value.map((row) => ({ type: row.kind === 'catalog' ? 'catalog' : 'chapter', id: row.id })),
          )
          dialog.value = ''
          ctx.notice.value = '所选内容已移动，原有相对顺序已保留'
          await deps.reload()
        } else if (dialog.value === 'batch' && batch.preview.value) {
          await batch.submitBatch(key.value, transcodeAcknowledged.value)
        } else if (dialog.value === 'resource' && pendingResource.value) {
          const pending = pendingResource.value
          if (pending.operation === 'transcode') {
            if (!transcodeAcknowledged.value) throw new Error('请先确认视频转码影响')
            await batch.accepted(await commands.transcode(pending.kind, pending.id, key.value))
          } else {
            await batch.accepted(await commands.refreshComic(pending.id, key.value))
          }
        } else if (dialog.value === 'export') {
          const form = exportForm.value
          const partBytes = form.multipart ? Math.round(Number(form.partMiB) * 1024 * 1024) : 0
          if (form.multipart && (!Number.isFinite(partBytes) || partBytes < 65536 || partBytes > 4294967295))
            throw new Error('分卷大小必须在 64 KiB 至 4 GiB 以下')
          await batch.accepted(await commands.exportComic(form.id, { format: form.format, partBytes }, key.value))
        }
      },
      true,
      dialog.value === 'export',
    )
    if (dialog.value === 'node' && nodeError.value) {
      await nextTick()
      document.getElementById('mw-node-title')?.focus()
    }
  }
  function closeDialog() {
    dialog.value = ''
  }

  return {
    dialog,
    dialogTitle,
    key,
    importKind,
    sourcePath,
    importTitle,
    edit,
    deletingCatalogs,
    reparentTo,
    catalogDeleteTargets,
    node,
    nodeError,
    nodeParents,
    moveTarget,
    moveVersion,
    moveRows,
    moveTargets,
    pendingResource,
    transcodeAcknowledged,
    exportForm,
    catalogPath,
    clearNodeError,
    showDeleteCatalog,
    showBatchDeleteCatalogs,
    showDialog,
    showImport,
    showRefresh,
    showTranscode,
    showExport,
    showMove,
    showEdit,
    showNode,
    showTrash,
    resumeBatch,
    submit,
    closeDialog,
  }
}
