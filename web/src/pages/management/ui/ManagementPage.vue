<script setup lang="ts">
import { AppSearch } from '@/shared/ui/search'
import { ManagementPagedFeed } from '@/shared/ui/pagination'
import { reactive, ref, computed, watch, onMounted, onBeforeUnmount } from 'vue'
import { hasFileDrag, filesFromDrop, dragFileSummary, hasDroppedDirectory } from '@/shared/lib/file-drop'
import { ManagementMetadata } from '@/widgets/management-metadata'
import { ManagementSidecar } from '@/widgets/management-sidecar'
import { ManagementSystem } from '@/widgets/management-system'
import { ManagementAi } from '@/widgets/management-ai'
import { ManagementRecovery } from '@/widgets/management-recovery'
import { ManagementDirectoryMove } from '@/widgets/management-directory-move'
import { ManagementLifecycle } from '@/widgets/management-lifecycle'
import { ManagementReactionConfirm } from '@/widgets/management-reactions'
import { RouterLink } from 'vue-router'
import type { TrashEntry } from '@/entities/trash'
import { ManagementHqRelease } from '@/widgets/management-hq-release'
import { ManagementLqDialog } from '@/widgets/management-lq'
import { ManagementUpload, ManagementUploadDropPlane } from '@/widgets/management-upload'
import { ManagementCover } from '@/widgets/management-cover'
import { ManagementImportScan } from '@/widgets/management-imports'
import { ManagementTerms } from '@/widgets/management-terms'
import { ManagementShell } from '@/widgets/management-shell'
import { ManagementTree } from '@/widgets/management-tree'
import { ManagementFiles } from '@/widgets/management-files'
import { ManagementOrder } from '@/widgets/management-order'
import { ManagementTrash } from '@/widgets/management-trash'
import { ManagementStorage } from '@/widgets/management-storage'

import { ManagementTasks } from '@/widgets/management-tasks'
import {
  ManagementActionMenu,
  ManagementIcon,
  ManagementImage,
  ManagementMediaPreview,
  type ManagementPreviewItem,
} from '@/shared/ui/management'
import { useManagementWorkspace } from '../model/use-management-workspace'
import { useManagementPanels } from '../model/use-management-panels'
import type { LibraryFilters } from '../model/library-filters'
import ManagementInspector from './ManagementInspector.vue'
import ManagementLibraryToolbar from './ManagementLibraryToolbar.vue'
import ManagementImportDialog from './ManagementImportDialog.vue'
import ManagementResourceDialog from './ManagementResourceDialog.vue'
import ManagementExportDialog from './ManagementExportDialog.vue'
import ManagementEditDialog from './ManagementEditDialog.vue'
import ManagementNodeDialog from './ManagementNodeDialog.vue'
import ManagementDeleteCatalogDialog from './ManagementDeleteCatalogDialog.vue'
import ManagementMoveDialog from './ManagementMoveDialog.vue'
import ManagementBatchDialog from './ManagementBatchDialog.vue'
import ManagementHelpDialog from './ManagementHelpDialog.vue'
const systemPanel = ref<{ refresh: () => Promise<void> }>()
const systemRefreshing = ref(false)
const helpOpen = ref(false)
let disposed = false
onBeforeUnmount(() => {
  disposed = true
})
const workspace = useManagementWorkspace()
const panels = useManagementPanels({
  rows: workspace.rows,
  selected: workspace.selected,
  selectionMode: workspace.selectionMode,
  detail: workspace.detail,
  focusedRow: workspace.focusedRow,
  selectedMedia: workspace.selectedMedia,
  chapterId: workspace.chapterId,
  chapter: workspace.chapter,
  records: workspace.records,
  root: workspace.root,
  writable: workspace.writable,
  busy: workspace.busy,
  notice: workspace.notice,
  openTask: workspace.openTask,
  acceptExternalTask: workspace.acceptExternalTask,
  refreshCurrentScope: workspace.refreshCurrentScope,
  openRecovered: workspace.openRecovered,
  submittedTask: workspace.submittedTask,
  isDisposed: () => disposed,
  focusSelectionFallback: (choosing) => {
    if (choosing) toolbarRef.value?.focusChoosing()
    else toolbarRef.value?.focusTrigger()
  },
  closeFormDialog: () => {
    workspace.dialog.value = ''
  },
})
const {
  metadataOpen,
  metadataTargets,
  metadataPreview,
  showMetadata,
  closeMetadata,
  inspectMetadataTask,
  metadataSaved,
  sidecarOpen,
  sidecarComic,
  sidecarTask,
  showSidecar,
  inspectSidecarTask,
  recoveryOpen,
  recoveryMode,
  recoveryComic,
  recoveryTask,
  showRecovery,
  closeRecovery,
  inspectRecoveryTask,
  openRecoveredComic,
  analysisOpen,
  analysisComic,
  analysisTask,
  showAnalysis,
  closeAnalysis,
  inspectAnalysisTask,
  directoryOpen,
  directoryTask,
  directoryTargets,
  canMoveDirectory,
  showDirectoryMove,
  showDirectorySingle,
  resumeDirectory,
  closeDirectory,
  inspectDirectoryTask,
  lifecycleOpen,
  lifecycleEntry,
  lifecycleState,
  showLifecycle,
  inspectLifecycleTask,
  ratingOpen,
  ratingTargets,
  canRateSelected,
  showRating,
  ratingSaved,
  hqOpen,
  hqTarget,
  hqIds,
  showHqResource,
  showHqStorage,
  showHqBatch,
  acceptedHq,
  lqOpen,
  lqTarget,
  lqObjects,
  showLqSingle,
  showLqBatch,
  showLibraryLq,
  showLqSingleFromStorage,
  acceptedLq,
  uploadOpen,
  uploadTarget,
  uploadSessionId,
  uploadSeed,
  showUpload,
  closeUpload,
  restoreUpload,
  inspectUploadTask,
  coverOpen,
  coverChanged,
  termsOpen,
  scanOpen,
  scanTaskId,
  showScan,
  inspectImportTask,
} = panels
const w = reactive(workspace)
/** 本地媒体与在线页面共用同一份管理端预览控件，这里只把章节媒体映射成预览条目。 */
const previewItems = computed<ManagementPreviewItem[]>(() =>
  (w.chapter?.items ?? []).map((item) => ({
    id: item.id,
    title: item.fileName,
    mediaType: item.mediaType,
    src: item.autoContentUrl,
    thumb: item.previewUrl,
  })),
)
const dragActive = ref(false),
  dragCount = ref(0),
  dragBytes = ref(0)
function resetPageDrop() {
  dragActive.value = false
  dragCount.value = 0
  dragBytes.value = 0
}
function readPageDragSummary(event: DragEvent) {
  const summary = dragFileSummary(event)
  if (!summary || summary.count === dragCount.value) return
  dragCount.value = summary.count
  dragBytes.value = summary.bytes
}
function uploadDropAllowed() {
  return (
    w.section === 'library' &&
    !!w.chapterId &&
    !!w.detail &&
    w.writable &&
    !w.orderMode &&
    !w.busy &&
    !uploadOpen.value &&
    !document.querySelector('dialog[open]')
  )
}
function handleDragEnter(event: DragEvent) {
  if (!hasFileDrag(event) || !uploadDropAllowed()) return
  event.preventDefault()
  dragActive.value = true
  readPageDragSummary(event)
}
function handleDragOver(event: DragEvent) {
  if (!hasFileDrag(event)) return
  event.preventDefault()
  if (!dragActive.value && !uploadDropAllowed()) return
  dragActive.value = true
  if (event.dataTransfer) event.dataTransfer.dropEffect = 'copy'
  readPageDragSummary(event)
}
function handleDragLeave(event: DragEvent) {
  if (!hasFileDrag(event)) return
  if (!event.relatedTarget) resetPageDrop()
}
function handlePageKeyDown(event: KeyboardEvent) {
  if (event.key === 'Escape' && dragActive.value) resetPageDrop()
  if (event.ctrlKey || event.metaKey || event.altKey) return
  const target = event.target as HTMLElement | null
  if (
    target?.closest(
      'textarea, select, [contenteditable="true"], input:not([type="checkbox"]):not([type="radio"]):not([type="range"])',
    )
  )
    return
  if (event.defaultPrevented || document.querySelector('dialog[open]')) return
  if (event.key === '?') {
    event.preventDefault()
    helpOpen.value = true
    return
  }
  if (event.key !== '/' && event.key !== 'd' && event.key !== 'D' && event.key !== 'a' && event.key !== 'A') return
  if (w.section !== 'library') return
  if (event.key === '/' && !event.shiftKey && !w.selectionMode) {
    const input = document.querySelector<HTMLInputElement>('.mw-library-search input')
    if (!input) return
    event.preventDefault()
    input.focus()
    return
  }
  if ((event.key === 'd' || event.key === 'D') && !w.selectionMode && !w.busy && !w.orderMode) {
    event.preventDefault()
    if (w.inspector) w.inspector = false
    else if (w.focusedRow) w.showDetails(w.focusedRow)
    return
  }
  if ((event.key === 'a' || event.key === 'A') && w.selectionMode) {
    event.preventDefault()
    w.selectAll()
  }
}
function handleDrop(event: DragEvent) {
  if (!hasFileDrag(event)) return
  event.preventDefault()
  const files = filesFromDrop(event)
  resetPageDrop()
  if (!files.length || document.querySelector('dialog[open]')) return
  if (w.section !== 'library' || !w.chapterId) {
    w.notice = '拖入上传需要先进入章节。'
    return
  }
  if (!w.detail || !w.writable) {
    w.notice = '当前内容只读，不能上传媒体。'
    return
  }
  if (w.orderMode) {
    w.notice = '排序进行中，完成或取消排序后再拖入文件。'
    return
  }
  if (w.busy) {
    w.notice = '工作区正在处理其他操作，稍后再拖入文件。'
    return
  }
  if (hasDroppedDirectory(event)) {
    w.notice = '暂不支持拖入文件夹，请拖入其中的图片或视频文件。'
    return
  }
  uploadSeed.value = files
  showUpload(false, files)
}
function bindPageDrop() {
  window.addEventListener('dragenter', handleDragEnter)
  window.addEventListener('dragover', handleDragOver)
  window.addEventListener('dragleave', handleDragLeave)
  window.addEventListener('drop', handleDrop)
  window.addEventListener('blur', resetPageDrop)
  window.addEventListener('keydown', handlePageKeyDown)
}
function unbindPageDrop() {
  window.removeEventListener('dragenter', handleDragEnter)
  window.removeEventListener('dragover', handleDragOver)
  window.removeEventListener('dragleave', handleDragLeave)
  window.removeEventListener('drop', handleDrop)
  window.removeEventListener('blur', resetPageDrop)
  window.removeEventListener('keydown', handlePageKeyDown)
}
onMounted(bindPageDrop)
onBeforeUnmount(unbindPageDrop)
const headerRefreshing = computed(() => w.loading || systemRefreshing.value)
async function refreshCurrent() {
  if (w.section !== 'system') {
    void w.loadScope()
    return
  }
  systemRefreshing.value = true
  try {
    await systemPanel.value?.refresh()
  } finally {
    systemRefreshing.value = false
  }
}
const trashPendingState = computed<TrashEntry['state']>(() => {
  const pending = w.trashPending
  if (pending?.trashing) return 'trashing'
  if (pending?.restoring) return 'restoring'
  if (pending?.purging) return 'purging'
  return 'trashing'
})
watch(
  () => [w.comicId, w.chapterId, w.selectedMedia?.id],
  () => {
    coverOpen.value = false
  },
)
function searchTrash() {
  w.trashPage = 1
  void w.loadScope()
}
const activeLibraryFilters = computed(
  () =>
    Number(!!w.category || w.uncategorized) +
    Number(!!w.tagIds.length || w.untagged) +
    Number(!!w.hq) +
    Number(!!w.lq) +
    Number(!!w.attention),
)
const nodeParentOptions = computed(() =>
  w.nodeParents.map((entry) => ({ id: entry.id, label: w.catalogPath(entry.id) })),
)
const catalogDeleteOptions = computed(() =>
  w.catalogDeleteTargets.map((entry) => ({ id: entry.id, label: w.catalogPath(entry.id) })),
)
const moveTargetOptions = computed(() =>
  w.moveTargets.map((entry) => ({ id: entry.id, label: w.catalogPath(entry.id) })),
)
const movePositionLabel = computed(
  () =>
    `${w.detail?.title ?? ''} / ${w.detail?.catalogs.find((catalog) => catalog.id === w.catalogId)?.title || '漫画根目录'}`,
)
const toolbarRef = ref<InstanceType<typeof ManagementLibraryToolbar>>()
const libraryRowIds = computed(() => w.rows.map((row) => row.id))
const libraryFilterModel = computed<LibraryFilters>({
  get: () => ({
    keyword: w.keyword,
    category: w.category,
    uncategorized: w.uncategorized,
    tagIds: w.tagIds,
    tagMode: w.tagMode,
    untagged: w.untagged,
    hq: w.hq,
    lq: w.lq,
    attention: w.attention,
    sort: w.sort,
    sortOrder: w.sortOrder,
  }),
  set: (value) => applyLibraryFilters(value),
})
function applyLibraryFilters(value: LibraryFilters) {
  w.keyword = value.keyword
  w.category = value.category
  w.uncategorized = value.uncategorized
  w.tagIds = value.tagIds
  w.tagMode = value.tagMode
  w.untagged = value.untagged
  w.hq = value.hq
  w.lq = value.lq
  w.attention = value.attention
  w.sort = value.sort
  w.sortOrder = value.sortOrder
  void w.filters()
}
const libraryPageCount = computed(() => (w.total === null ? 0 : Math.max(1, Math.ceil(w.total / 20))))
function goLibraryPage(target: number) {
  if (!w.root || w.loading || w.busy || w.total === null) return
  if (target < 1 || target > libraryPageCount.value || target === w.libraryBasePage) return
  w.page = target
  void w.loadScope()
}
function changeLibraryPage(target: number) {
  if (w.root) goLibraryPage(target)
  else goNodePage(target)
}
function loadMoreLibraryPage() {
  if (w.root) void w.loadMoreLibrary()
  else void w.loadMoreNode()
}
function retryLibraryPage() {
  if (w.root) void w.loadMoreLibrary()
  else void w.loadMoreNode()
}
function goNodePage(target: number) {
  if (w.root || w.loading || w.busy || w.orderMode || target === w.nodePage) return
  if (target < 1 || target > w.nodePageCount) return
  void w.changeNodePage(target)
}
const scopeCountLabel = computed(() => {
  if (w.loading) return '读取中…'
  if (w.scopeFailed) return w.root && w.total !== null ? `${w.total} 部作品（上次结果）` : '数量暂不可用'
  if (w.root) return w.total === null ? '数量暂不可用' : `${w.total} 部作品`
  return w.chapterId ? `${w.scopeTotal} 个媒体` : `${w.scopeTotal} 项内容`
})
const worksHead = computed(() => w.section === 'library' && !w.root && !!w.detail)
const appbarTitle = computed(() =>
  w.section === 'library' && !w.root && !w.catalogId && !w.chapterId ? '作品内容' : (w.heading ?? '漫画管理'),
)
const appbarMeta = computed(() => (w.section === 'library' && w.root ? scopeCountLabel.value : ''))
const emptyState = computed(() => {
  if (w.scopeFailed) return { title: '暂时无法读取内容', message: '请使用上方“重试读取”重新读取。' }
  if (w.root)
    return w.keyword || activeLibraryFilters.value
      ? { title: '没有匹配的漫画', message: '调整搜索条件，或清除当前筛选。' }
      : { title: '漫画库还没有作品', message: '使用右上角“导入漫画”添加作品。' }
  return w.chapterId
    ? { title: '这个章节还没有媒体', message: '把图片或视频拖到这里，或使用右上角“上传媒体”。' }
    : { title: '这里还没有内容', message: '使用右上角“新建章节”或“新建目录”添加内容。' }
})
</script>

<template>
  <ManagementShell
    :section="w.section"
    :title="appbarTitle"
    :meta="appbarMeta"
    :active-tasks="w.activeTasks"
    :busy="w.busy || w.orderMode"
    :inspector="w.inspector && w.section === 'library' && w.ready"
    :outline="!!w.detail && !!w.comicId && w.section === 'library'"
    :works="worksHead"
    :refreshing="headerRefreshing"
    @section="w.navigate"
    @refresh="refreshCurrent"
    @inspector-close="w.closeInspector"
  >
    <template #tree>
      <ManagementTree
        v-if="w.detail && w.comicId && w.section === 'library'"
        :root-id="w.detail.id"
        :root-title="w.detail.title"
        :entries="w.tree"
        :catalog-id="w.catalogId"
        :chapter-id="w.chapterId"
        @root="w.scope(w.detail.id)"
        @catalog="w.scope(w.detail.id, $event)"
        @chapter="w.scope(w.detail.id, '', $event)"
      />
    </template>

    <template v-if="worksHead" #heading>
      <div class="mw-appbar-works">
        <ManagementImage class="mw-works-poster" :src="w.detail?.coverUrl ?? null" :alt="w.detail?.title ?? ''" />
        <div class="mw-works-copy">
          <nav class="mw-works-path" aria-label="资料位置">
            <button type="button" @click="w.scope()"><ManagementIcon name="back" :size="12" />全部漫画</button>
            <template v-if="w.catalogId || w.chapterId">
              <span aria-hidden="true">/</span>
              <button type="button" @click="w.scope(w.comicId)">{{ w.detail?.title }}</button>
              <template v-for="entry in w.breadcrumbs" :key="entry.id">
                <span aria-hidden="true">/</span>
                <button type="button" @click="w.scope(w.comicId, entry.id)">{{ entry.title }}</button>
              </template>
            </template>
          </nav>
          <div class="mw-title-line">
            <h1 :title="w.heading">{{ w.heading }}</h1>
            <span class="mw-muted" aria-live="polite">{{ scopeCountLabel }}</span>
          </div>
          <p class="mw-works-meta">
            <span v-if="w.detail?.author">{{ w.detail.author }} · </span>{{ w.detail?.chapters.length }} 个章节<template
              v-if="w.detail?.category"
            >
              · {{ w.detail.category.name }}</template
            >
          </p>
        </div>
      </div>
    </template>

    <template #actions>
      <RouterLink
        v-if="worksHead"
        :to="`/comic/${w.detail?.id}`"
        class="app-button app-button--secondary mw-works-secondary"
        ><ManagementIcon name="book" :size="15" />阅读详情</RouterLink
      >
      <button
        v-if="w.section === 'library' && w.root && !w.forbidden"
        class="mw-button mw-root-secondary"
        :disabled="!w.writable"
        @click="termsOpen = true"
      >
        分类与标签
      </button>
      <button
        v-if="w.section === 'library' && w.root && !w.selected.length && !w.forbidden"
        class="mw-button mw-root-secondary"
        :disabled="!w.writable"
        @click="showMetadata()"
      >
        批量编辑资料
      </button>
      <button
        v-if="w.section === 'library' && w.root"
        :class="['mw-button', { 'mw-button-primary': !w.forbidden }]"
        :title="w.forbidden ? '管理端仅在本机回环地址开放' : undefined"
        :disabled="!w.writable"
        @click="w.showImport"
      >
        <ManagementIcon name="plus" />导入漫画
      </button>
      <button
        v-if="w.section === 'library' && !w.root && !w.chapterId"
        class="mw-button mw-works-secondary"
        :disabled="!w.writable || w.orderMode"
        @click="w.showNode('catalogs')"
      >
        <ManagementIcon name="folder" :size="14" />新建目录
      </button>
      <button
        v-if="w.section === 'library' && !w.root"
        class="mw-button mw-button-primary"
        :disabled="!w.writable || w.orderMode"
        @click="w.chapterId ? showUpload() : w.showNode('chapters')"
      >
        <ManagementIcon name="plus" />{{ w.chapterId ? '上传媒体' : '新建章节' }}
      </button>
      <ManagementActionMenu
        v-if="w.section === 'library' && w.root && w.inspector"
        class="mw-appbar-overflow"
        label="更多维护"
        aria-label="更多维护"
      >
        <button class="mw-button" :disabled="!w.writable" @click="termsOpen = true">分类与标签</button>
        <button class="mw-button" :disabled="!w.writable" @click="showMetadata()">批量编辑资料</button>
        <button class="mw-button" :disabled="w.loading" @click="refreshCurrent()">刷新当前页面</button>
      </ManagementActionMenu>
      <button
        v-if="w.section === 'library' && !w.forbidden"
        type="button"
        class="mw-icon-button"
        aria-label="切换详情面板"
        :aria-pressed="w.inspector"
        @click="w.inspector = !w.inspector"
      >
        <ManagementIcon :name="w.inspector ? 'hidePanel' : 'showPanel'" />
      </button>
      <button
        type="button"
        class="mw-button mw-help-button"
        aria-label="管理台使用说明"
        aria-keyshortcuts="?"
        title="管理台使用说明（?）"
        @click="helpOpen = true"
      >
        <ManagementIcon name="help" :size="15" /><span>帮助</span>
      </button>
    </template>
    <div class="mw-content">
      <p v-if="w.notice" class="mw-notice" role="status">
        {{ w.notice }}<button v-if="w.submittedTask" class="mw-button" @click="w.viewSubmittedTask">查看任务</button
        ><button class="mw-icon-button" aria-label="关闭通知" @click="w.notice = ''">
          <ManagementIcon name="close" :size="14" />
        </button>
      </p>
      <div v-if="w.error" class="mw-error mw-error-bar" role="alert">
        {{ w.error }}<button class="mw-button" :disabled="w.loading" @click="w.loadScope">重试读取</button>
      </div>
      <p v-if="w.termsError" class="mw-notice" role="status">
        <ManagementIcon name="warning" :size="14" />
        分类与标签读取失败，筛选条件暂不完整。{{ w.termsError }}
        <button class="mw-button" :disabled="w.busy || w.loading" @click="w.refreshTerms">重新读取</button>
      </p>
      <p v-if="w.batchReceipt" class="mw-notice" role="status">
        有一批操作尚未取得受理结果。<button class="mw-button" :disabled="w.busy" @click="w.resumeBatch">
          继续核对原批次
        </button>
      </p>

      <template v-if="w.section === 'library' && w.ready">
        <ManagementLibraryToolbar
          v-if="!w.forbidden"
          ref="toolbarRef"
          :root="w.root"
          :chapter-id="w.chapterId"
          :scope-total="w.scopeTotal"
          :keyword="w.keyword"
          :sort="w.sort"
          :sort-order="w.sortOrder"
          :node-sort="w.nodeSort"
          :mode="w.mode"
          :tile-size="w.tileSize"
          :selection-mode="w.selectionMode"
          :selected="w.selected"
          :row-ids="libraryRowIds"
          :focused="w.focused"
          :filter="libraryFilterModel"
          :categories="w.categories"
          :tags="w.tags"
          :can-order="w.canOrder"
          :order-mode="w.orderMode"
          :can-batch-trash="w.canBatchTrash"
          :can-batch-delete-catalogs="w.canBatchDeleteCatalogs"
          :can-rate-selected="canRateSelected"
          :can-move-directory="canMoveDirectory"
          :writable="w.writable"
          :busy="w.busy"
          @update:keyword="w.keyword = $event"
          @update:sort="w.sort = $event"
          @update:sort-order="w.sortOrder = $event"
          @update:node-sort="w.nodeSort = $event"
          @update:mode="w.mode = $event"
          @update:tile-size="w.tileSize = $event"
          @update:selection-mode="w.selectionMode = $event"
          @apply-filter="applyLibraryFilters"
          @apply="w.filters()"
          @clear-selection="w.selected = []"
          @select-all="w.selectAll()"
          @begin-order="w.beginOrder"
          @cancel-order="w.cancelOrder"
          @save-order="w.saveOrder"
          @move="w.move"
          @move-to="w.showMove"
          @metadata="showMetadata(true)"
          @rate="showRating"
          @refresh-metadata="w.batch('metadata_refresh')"
          @transcode="w.batch('video_transcode')"
          @generate-lq="showLibraryLq"
          @release-hq="showHqBatch(w.selected)"
          @move-directory="showDirectoryMove"
          @trash="w.batch('comic_trash')"
          @trash-selected="w.batchSelectedTrash"
          @delete-catalogs="w.showBatchDeleteCatalogs"
        />
        <ManagementOrder
          v-if="w.orderMode"
          :rows="w.rows"
          :selected="w.selected"
          :active="w.focused"
          :busy="w.busy"
          :unit="w.chapterId ? '项媒体' : '项内容'"
          @reorder="w.reorder"
          @move="w.move"
          @focus="w.focused = $event"
        />
        <template v-else>
          <div v-if="w.loading" class="mw-loading" role="status">
            <ManagementIcon name="loading" class="mw-spin" />正在读取资料…
          </div>
          <ManagementPagedFeed
            v-else
            :items="w.rows"
            :page="w.root ? w.libraryBasePage : w.nodePage"
            :total="w.root ? (w.total ?? 0) : w.scopeTotal"
            :page-size="w.root ? 20 : 50"
            :infinite="true"
            :loading="w.loading"
            :loading-more="w.root ? w.loadingMore : false"
            :append-error="w.root ? w.loadMoreError : ''"
            :disabled="w.loading || w.busy"
            :label="w.root ? '漫画库分页' : '内容分页'"
            :restore="w.libraryRestore"
            @page-change="changeLibraryPage"
            @load-more="loadMoreLibraryPage"
            @retry="retryLibraryPage"
            @restored="w.libraryRestored"
          >
            <template #default="{ items }">
              <ManagementFiles
                :rows="items"
                :selected="w.selected"
                :active="w.focused"
                :mode="w.mode"
                :busy="w.busy"
                :loading="false"
                :selection-mode="w.selectionMode"
                :inspecting="w.inspector"
                :tile-size="w.tileSize"
                :empty-title="emptyState.title"
                :empty-message="emptyState.message"
                @open="w.open"
                @focus="w.focus"
                @details="w.showDetails"
                @select="w.select"
                @select-all="w.selectAll"
              />
            </template>
          </ManagementPagedFeed>
        </template>
        <footer
          v-if="
            !w.orderMode &&
            !w.loading &&
            !w.scopeFailed &&
            (!w.root ? w.scopeTotal > 0 : w.total !== null && w.records.length < w.total)
          "
          class="mw-pagination"
        >
          <span>{{
            w.root
              ? `已加载 ${w.records.length} 部 · 共 ${w.total} 部漫画`
              : `共 ${w.scopeTotal} 项 · 单击打开，勾选后整理`
          }}</span>
        </footer>
      </template>

      <ManagementSystem v-else-if="w.section === 'system' && w.ready" ref="systemPanel" />
      <ManagementTasks
        v-else-if="w.section === 'tasks' && w.ready"
        :tasks="w.tasks"
        :groups="w.taskGroups"
        :next-event="w.nextEvent"
        :artifacts="w.taskArtifacts"
        :artifacts-loading="w.artifactsLoading"
        :parent-task="w.taskTrail.at(-1)?.state.task.title || (w.taskTrail.length ? '上一级批次' : '')"
        :return-task-id="w.taskTrail[0]?.state.task.id || ''"
        :import-page="w.selectedTask ? (w.importResultPages[w.selectedTask.id] ?? 1) : 1"
        :summary="w.summary"
        :selected="w.selectedTask"
        :events="w.events"
        :items="w.items"
        :item-total="w.itemTotal"
        :loading="w.loading"
        :busy="w.busy"
        :total="w.taskTotal"
        :list-loaded="w.taskListLoaded"
        :list-failed="w.taskListFailed"
        :error="w.taskError"
        :status="w.taskStatus"
        :type="w.taskType"
        :keyword="w.taskKeyword"
        :oldest="w.taskOldest"
        @import-page="w.setImportPage"
        @results-ready="w.taskResultsReady"
        @storage="w.showStorageObservation"
        @related="w.relatedTask"
        @back="w.backTask"
        @imported="w.openImportedTask"
        @filters="w.filterTasks"
        @group-page="w.taskGroupPage"
        @group-load-more="w.loadMoreTaskGroup"
        @group-retry="w.retryTaskGroup"
        @more-events="w.moreTaskEvents"
        @more-items="w.moreTaskItems"
        @close="w.closeTask"
        @inspect="w.selectTask"
        @scan="showScan"
        @upload="restoreUpload"
        @inspect-import="w.relatedImportTask"
        @audit="showLifecycle"
        @directory="resumeDirectory"
        @recovery="(id) => showRecovery('scan', '', id)"
        @analysis="(id) => showAnalysis('', id)"
        @sidecar="(id) => showSidecar('', id)"
        @metadata="(id) => showMetadata(false, id)"
        @repair="(comic, id) => showRecovery('repair', comic, id)"
        @action="w.taskAction"
      />

      <template v-else-if="w.section === 'trash' && w.ready"
        ><div class="mw-toolbar" role="search" aria-label="搜索回收站">
          <AppSearch
            v-model="w.trashKeyword"
            label="搜索回收内容"
            placeholder="搜索回收内容"
            :disabled="w.busy"
            @search="searchTrash"
          />
        </div>
        <p v-if="w.trashPendingTotal" class="mw-notice" role="status">
          <ManagementIcon name="warning" :size="14" />
          有 {{ w.trashPendingTotal }} 条回收、恢复或清理尚未收尾，回收站只列出已回收内容。
          <button
            class="mw-button"
            title="回收、恢复或清理任务尚未完成确认"
            @click="showLifecycle('', trashPendingState)"
          >
            查看未收尾记录
          </button>
        </p>
        <ManagementTrash
          :entries="w.trash"
          :writable="w.writable"
          :loading="w.loading"
          :loading-more="w.trashLoadingMore"
          :total="w.trashTotal"
          :page="w.trashBasePage"
          :keyword="w.trashKeyword"
          :append-error="w.trashLoadMoreError"
          :failed="w.scopeFailed"
          @restore="(selection) => w.batchTrash('trash_restore', selection)"
          @purge="(selection) => w.batchTrash('trash_purge', selection)"
          @audit="showLifecycle"
          @page-change="w.goTrashPage"
          @load-more="w.loadMoreTrash"
          @retry="w.loadMoreTrash"
      /></template>

      <ManagementStorage
        v-else-if="w.section === 'storage' && w.statistics"
        :statistics="w.statistics"
        :writable="w.writable"
        :busy="w.busy"
        @audit="showLifecycle()"
        @recover="showRecovery('scan')"
        @release="showHqStorage"
        @release-batch="showHqBatch"
        @refresh="w.refreshStorage"
        @generate="showLqBatch"
        @generate-single="showLqSingleFromStorage"
      />
      <div v-else-if="w.section === 'storage'" class="mw-empty">
        <ManagementIcon name="storage" :size="40" />
        <h2>{{ w.loading ? '正在读取存储统计' : '暂时无法读取存储统计' }}</h2>
        <p>
          {{
            w.loading ? '读取完成后会显示实际与登记占用。' : '读取失败不代表没有数据；请使用上方“重试读取”重新读取。'
          }}
        </p>
      </div>
    </div>

    <template #inspector>
      <ManagementInspector
        :row="w.focusedRow"
        :detail="w.detail"
        :selected-media="w.selectedMedia"
        :storage="w.resourceStorage"
        :storage-loading="w.resourceStorageLoading"
        :storage-error="w.resourceStorageError"
        :writable="w.writable"
        :selected-count="w.selected.length"
        :chapter-id="w.chapterId"
        :chapter-title="w.chapter?.chapter.title ?? ''"
        @close="w.closeInspector"
        @edit="w.showEdit"
        @rename="w.showNode"
        @set-cover="coverOpen = true"
        @replace-media="showUpload(true)"
        @retry-storage="w.retryResourceStorage()"
        @generate-lq="showLqSingle"
        @release-hq="showHqResource"
        @transcode="w.showTranscode"
        @refresh-metadata="w.showRefresh"
        @trash="w.showTrash"
        @analysis="showAnalysis($event)"
        @sidecar="showSidecar($event)"
        @export="w.showExport"
        @move-directory="showDirectorySingle"
        @delete-catalog="w.showDeleteCatalog"
      />
    </template>
    <template #overlay
      ><ManagementUploadDropPlane
        :open="dragActive"
        :title="w.chapter?.chapter.title ?? ''"
        :count="dragCount"
        :bytes="dragBytes"
      />
      <ManagementMediaPreview
        :items="previewItems"
        :active="w.previewId"
        :title="w.heading || ''"
        @close="w.previewId = ''"
        @change="w.previewId = $event"
      />
      <ManagementRecovery
        v-if="recoveryOpen"
        :key="recoveryMode + ':' + recoveryComic + ':' + recoveryTask"
        :mode="recoveryMode"
        :comic-id="recoveryComic"
        :task-id="recoveryTask"
        :writable="w.writable"
        @close="closeRecovery"
        @accepted="w.acceptExternalTask"
        @task="inspectRecoveryTask"
        @repair="(id) => showRecovery('repair', id)"
        @scan="(id) => showRecovery('scan', '', id)"
        @comic="openRecoveredComic"
      />
      <ManagementMetadata
        v-if="metadataOpen"
        :key="metadataPreview"
        :targets="metadataTargets"
        :preview-id="metadataPreview"
        :writable="w.writable"
        @close="closeMetadata"
        @saved="metadataSaved"
        @accepted="w.acceptExternalTask"
        @task="inspectMetadataTask"
      />
      <ManagementSidecar
        v-if="sidecarOpen"
        :key="sidecarComic + ':' + sidecarTask"
        :comic-id="sidecarComic"
        :task-id="sidecarTask"
        :writable="w.writable"
        @close="sidecarOpen = false"
        @accepted="w.acceptExternalTask"
        @task="inspectSidecarTask"
      />
      <ManagementAi
        v-if="analysisOpen"
        :key="analysisComic + ':' + analysisTask"
        :comic-id="analysisComic"
        :task-id="analysisTask"
        :writable="w.writable"
        @close="closeAnalysis"
        @accepted="w.acceptExternalTask"
        @task="inspectAnalysisTask"
      />
      <ManagementDirectoryMove
        v-if="directoryOpen"
        :targets="directoryTargets"
        :task-id="directoryTask"
        :writable="w.writable"
        @close="closeDirectory"
        @accepted="w.acceptExternalTask"
        @task="inspectDirectoryTask"
      />
      <ManagementLifecycle
        v-if="lifecycleOpen"
        :open="lifecycleOpen"
        :entry-id="lifecycleEntry"
        :initial-state="lifecycleState"
        :writable="w.writable"
        @close="lifecycleOpen = false"
        @accepted="w.acceptExternalTask"
        @task="inspectLifecycleTask"
      />
      <ManagementReactionConfirm
        :open="ratingOpen"
        :items="ratingTargets"
        scope="active"
        @close="ratingOpen = false"
        @saved="ratingSaved"
      />
      <ManagementHqRelease
        :open="hqOpen"
        :target="hqTarget"
        :ids="hqIds"
        :workspace-busy="w.busy"
        @close="hqOpen = false"
        @accepted="acceptedHq"
      />
      <ManagementLqDialog
        :open="lqOpen"
        :target="lqTarget"
        :objects="lqObjects"
        :workspace-busy="w.busy"
        @close="lqOpen = false"
        @accepted="acceptedLq"
      />
      <ManagementUpload
        :open="uploadOpen"
        :target="uploadTarget"
        :session-id="uploadSessionId"
        :initial-files="uploadSeed"
        :workspace-busy="w.busy"
        @close="closeUpload"
        @accepted="w.acceptExternalTask"
        @inspect="inspectUploadTask"
      />
      <ManagementCover
        v-if="w.detail && w.selectedMedia"
        :open="coverOpen"
        :comic-id="w.detail.id"
        :media-id="w.selectedMedia.id"
        :title="w.selectedMedia.fileName"
        :preview-url="w.selectedMedia.previewUrl"
        :writable="w.writable"
        @close="coverOpen = false"
        @changed="coverChanged"
      />
      <ManagementImportScan
        :open="scanOpen"
        :task-id="scanTaskId"
        :workspace-busy="w.busy"
        @close="scanOpen = false"
        @accepted="w.acceptExternalTask"
        @inspect="inspectImportTask"
      />
      <ManagementTerms :open="termsOpen" @close="termsOpen = false" @changed="w.refreshTerms" />
      <ManagementHelpDialog :open="helpOpen" :section="w.section" @close="helpOpen = false" />
      <ManagementImportDialog
        :open="w.dialog === 'import'"
        :title="w.dialogTitle"
        :busy="w.busy"
        :error="w.dialogError"
        :kind="w.importKind"
        :source-path="w.sourcePath"
        :work-title="w.importTitle"
        @close="w.dialog = ''"
        @submit="w.submit"
        @scan="showScan()"
        @update:kind="w.importKind = $event"
        @update:source-path="w.sourcePath = $event"
        @update:work-title="w.importTitle = $event"
      />
      <ManagementResourceDialog
        :open="w.dialog === 'resource'"
        :title="w.dialogTitle"
        :busy="w.busy"
        :error="w.dialogError"
        :target="w.pendingResource"
        :transcode-acknowledged="w.transcodeAcknowledged"
        @close="w.dialog = ''"
        @submit="w.submit"
        @update:transcode-acknowledged="w.transcodeAcknowledged = $event"
      />
      <ManagementExportDialog
        :open="w.dialog === 'export'"
        :title="w.dialogTitle"
        :busy="w.busy"
        :error="w.dialogError"
        :draft="w.exportForm"
        @close="w.dialog = ''"
        @submit="w.submit"
        @update:draft="w.exportForm = $event"
      />
      <ManagementEditDialog
        :open="w.dialog === 'edit'"
        :title="w.dialogTitle"
        :busy="w.busy"
        :error="w.dialogError"
        :draft="w.edit"
        :categories="w.categories"
        :tags="w.tags"
        @close="w.dialog = ''"
        @submit="w.submit"
        @update:draft="w.edit = $event"
      />
      <ManagementNodeDialog
        :open="w.dialog === 'node'"
        :title="w.dialogTitle"
        :busy="w.busy"
        :error="w.dialogError"
        :draft="w.node"
        :node-error="w.nodeError"
        :options="nodeParentOptions"
        @close="w.dialog = ''"
        @submit="w.submit"
        @update:draft="w.node = $event"
        @clear-error="w.clearNodeError()"
      />
      <ManagementDeleteCatalogDialog
        :open="w.dialog === 'deleteCatalog'"
        :title="w.dialogTitle"
        :busy="w.busy"
        :error="w.dialogError"
        :targets="w.deletingCatalogs"
        :reparent-to="w.reparentTo"
        :options="catalogDeleteOptions"
        @close="w.dialog = ''"
        @submit="w.submit"
        @update:reparent-to="w.reparentTo = $event"
      />
      <ManagementMoveDialog
        :open="w.dialog === 'move'"
        :title="w.dialogTitle"
        :busy="w.busy"
        :error="w.dialogError"
        :position-label="movePositionLabel"
        :rows="w.moveRows"
        :target="w.moveTarget"
        :options="moveTargetOptions"
        :allow-root="!!w.catalogId"
        @close="w.dialog = ''"
        @submit="w.submit"
        @update:target="w.moveTarget = $event"
      />
      <ManagementBatchDialog
        :open="w.dialog === 'batch'"
        :title="w.dialogTitle"
        :busy="w.busy"
        :error="w.dialogError"
        :preview="w.preview"
        :items="w.previewItems"
        :total="w.previewTotal"
        :receipt-pending="!!w.batchReceipt"
        :transcode-acknowledged="w.transcodeAcknowledged"
        :purge-acknowledged="w.purgeAcknowledged"
        :trash-entries="w.trash"
        :library-rows="w.rows"
        @close="w.dialog = ''"
        @submit="w.submit"
        @more="w.morePreviewItems"
        @update:transcode-acknowledged="w.transcodeAcknowledged = $event"
        @update:purge-acknowledged="w.purgeAcknowledged = $event"
      />
    </template>
  </ManagementShell>
</template>
