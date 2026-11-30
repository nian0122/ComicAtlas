import { computed, nextTick, ref, shallowRef, type ComputedRef, type Ref } from 'vue'
import { comicCoverUrl, type ComicDetailVO } from '@/entities/comic'
import type { ChapterResponse } from '@/entities/chapter'
import type { StorageObject } from '@/entities/storage'
import type { Task } from '@/entities/task'
import type { TrashEntry } from '@/entities/trash'
import type { DirectoryTarget } from '@/entities/directory-move'
import type { ReactionTarget, SavedReaction } from '@/entities/managed-reaction'
import type { BatchPreview } from '@/features/manage-items'
import type { FileRow } from '@/widgets/management-files'
import type { MetadataTarget } from '@/widgets/management-metadata'
import type { HqTarget } from '@/widgets/management-hq-release'
import type { LqTarget } from '@/widgets/management-lq'
import type { UploadTarget } from '@/widgets/management-upload'

export interface ManagementPanelsDeps {
  rows: ComputedRef<FileRow[]>
  selected: Ref<string[]>
  selectionMode: Ref<boolean>
  detail: Ref<ComicDetailVO | null>
  focusedRow: ComputedRef<FileRow | null>
  selectedMedia: ComputedRef<ChapterResponse['items'][number] | null>
  chapterId: ComputedRef<string>
  chapter: Ref<ChapterResponse | null>
  records: Ref<StorageObject[]>
  root: ComputedRef<boolean>
  writable: ComputedRef<boolean>
  busy: Ref<boolean>
  notice: Ref<string>
  openTask: (id: string) => Promise<void>
  acceptExternalTask: (task: Task, batch: BatchPreview | null) => void
  refreshCurrentScope: () => Promise<boolean>
  openRecovered: (id: string) => void
  submittedTask: Ref<Task | null>
  isDisposed: () => boolean
  focusSelectionFallback: (choosing: boolean) => void
  closeFormDialog: () => void
}

/** 页面级弹窗接线：只保存开关与触发参数，数据动作仍由工作区模型提供。 */
export function useManagementPanels(deps: ManagementPanelsDeps) {
  const metadataOpen = ref(false),
    metadataTargets = ref<MetadataTarget[]>([]),
    metadataPreview = ref('')
  let metadataTrigger: HTMLElement | null = null
  function showMetadata(selected = false, previewId = '') {
    metadataTrigger = document.activeElement instanceof HTMLElement ? document.activeElement : null
    metadataTargets.value = selected
      ? deps.rows.value
          .filter((row) => deps.selected.value.includes(row.id) && row.kind === 'comic')
          .map((row) => ({ id: row.id, title: row.title, cover: row.cover }))
      : []
    metadataPreview.value = previewId
    metadataOpen.value = true
  }
  const choosing = computed(() => deps.selectionMode.value || deps.selected.value.length > 0)
  async function closeMetadata() {
    metadataOpen.value = false
    await nextTick()
    if (deps.isDisposed()) return
    if (
      metadataTrigger?.isConnected &&
      metadataTrigger.getClientRects().length &&
      !metadataTrigger.closest('[inert]') &&
      !metadataTrigger.matches(':disabled')
    ) {
      metadataTrigger.focus({ preventScroll: true })
    } else deps.focusSelectionFallback(choosing.value)
  }
  function inspectMetadataTask(id: string) {
    metadataOpen.value = false
    void deps.openTask(id)
  }
  async function metadataSaved() {
    deps.notice.value = '整批资料已保存，正在重新读取漫画库。'
    if (await deps.refreshCurrentScope())
      deps.notice.value = '整批资料已保存，漫画库已更新；保留当前筛选和仍在本页的选集。'
  }
  const sidecarOpen = ref(false),
    sidecarComic = ref(''),
    sidecarTask = ref('')
  function showSidecar(comic = '', task = '') {
    sidecarComic.value = comic
    sidecarTask.value = task
    sidecarOpen.value = true
  }
  function inspectSidecarTask(id: string) {
    sidecarOpen.value = false
    void deps.openTask(id)
  }
  const recoveryOpen = ref(false),
    recoveryMode = ref<'scan' | 'repair'>('scan'),
    recoveryComic = ref(''),
    recoveryTask = ref('')
  const analysisOpen = ref(false),
    analysisComic = ref(''),
    analysisTask = ref('')
  function showAnalysis(comic = '', task = '') {
    analysisComic.value = comic
    analysisTask.value = task
    analysisOpen.value = true
  }
  function closeAnalysis(changed: boolean) {
    analysisOpen.value = false
    if (changed) void deps.refreshCurrentScope()
  }
  function inspectAnalysisTask(id: string) {
    analysisOpen.value = false
    void deps.openTask(id)
  }
  function showRecovery(mode: 'scan' | 'repair', comic = '', task = '') {
    recoveryMode.value = mode
    recoveryComic.value = comic
    recoveryTask.value = task
    recoveryOpen.value = true
  }
  function inspectRecoveryTask(id: string) {
    recoveryOpen.value = false
    void deps.openTask(id)
  }
  function closeRecovery(changed: boolean) {
    recoveryOpen.value = false
    if (changed) void deps.refreshCurrentScope()
  }
  function openRecoveredComic(id: string) {
    recoveryOpen.value = false
    deps.openRecovered(id)
  }
  const directoryOpen = ref(false),
    directoryTask = ref(''),
    directoryTargets = ref<DirectoryTarget[]>([])
  const selectedRatingRows = computed(() => deps.rows.value.filter((row) => deps.selected.value.includes(row.id)))
  const canMoveDirectory = computed(
    () =>
      deps.root.value &&
      deps.selected.value.length > 0 &&
      deps.selected.value.length <= 10000 &&
      selectedRatingRows.value.length === deps.selected.value.length &&
      selectedRatingRows.value.every((row) => row.kind === 'comic'),
  )
  function showDirectoryMove() {
    if (!canMoveDirectory.value) return
    directoryTargets.value = selectedRatingRows.value.map((row) => ({
      id: row.id,
      title: row.title,
      cover: row.cover,
    }))
    directoryTask.value = ''
    directoryOpen.value = true
  }
  function showDirectorySingle() {
    if (!deps.detail.value) return
    directoryTargets.value = [
      { id: deps.detail.value.id, title: deps.detail.value.title, cover: deps.detail.value.coverUrl },
    ]
    directoryTask.value = ''
    directoryOpen.value = true
  }
  function resumeDirectory(id: string) {
    directoryTargets.value = []
    directoryTask.value = id
    directoryOpen.value = true
  }
  function closeDirectory(changed: boolean) {
    directoryOpen.value = false
    if (changed) void deps.refreshCurrentScope()
  }
  function inspectDirectoryTask(id: string) {
    directoryOpen.value = false
    void deps.openTask(id)
  }
  const lifecycleOpen = ref(false),
    lifecycleEntry = ref(''),
    lifecycleState = ref<TrashEntry['state']>('trashing')
  function showLifecycle(id = '', state: TrashEntry['state'] = 'trashing') {
    lifecycleEntry.value = id
    lifecycleState.value = state
    lifecycleOpen.value = true
  }
  function inspectLifecycleTask(id: string) {
    lifecycleOpen.value = false
    void deps.openTask(id)
  }
  const ratingOpen = ref(false),
    ratingTargets = ref<ReactionTarget[]>([])
  const canRateSelected = computed(
    () =>
      deps.selected.value.length > 0 &&
      deps.selected.value.length <= 100 &&
      selectedRatingRows.value.length === deps.selected.value.length &&
      selectedRatingRows.value.every((row) => row.kind !== 'catalog'),
  )
  function showRating() {
    if (!canRateSelected.value) return
    ratingTargets.value = selectedRatingRows.value.map((row) => ({
      targetType: row.kind === 'comic' ? 'comic' : row.kind === 'chapter' ? 'chapter' : 'media',
      targetId: row.id,
      title: row.title,
      comicTitle: deps.root.value ? row.title : deps.detail.value?.title,
      previewUrl: row.previewImages[0] || row.cover || undefined,
      hidden: false,
      canChange: true,
    }))
    ratingOpen.value = true
  }
  async function ratingSaved(result: SavedReaction[]) {
    ratingOpen.value = false
    deps.submittedTask.value = null
    deps.notice.value = `已保存 ${result.length} 项标记；仅修改所选对象。`
    await deps.refreshCurrentScope()
  }
  const hqOpen = ref(false),
    hqTarget = ref<HqTarget | null>(null),
    hqIds = ref<string[]>([])
  function showHqResource() {
    const row = deps.focusedRow.value
    if (!row || !['comic', 'chapter'].includes(row.kind)) return
    hqIds.value = []
    hqTarget.value = {
      kind: row.kind === 'comic' ? 'comics' : 'chapters',
      id: row.id,
      title: row.title,
      cover: row.previewImages[0] || row.cover,
    }
    hqOpen.value = true
  }
  function showHqStorage(kind: 'comics' | 'chapters', id: string, title: string) {
    hqIds.value = []
    hqTarget.value = {
      kind,
      id,
      title,
      cover: kind === 'comics' ? comicCoverUrl(id) : null,
    }
    hqOpen.value = true
  }
  function showHqBatch(ids: string[]) {
    hqTarget.value = null
    hqIds.value = [...ids]
    hqOpen.value = true
  }
  function acceptedHq(task: Task, batch: BatchPreview | null) {
    hqOpen.value = false
    deps.acceptExternalTask(task, batch)
  }
  const lqOpen = ref(false),
    lqTarget = ref<LqTarget | null>(null),
    lqObjects = ref<StorageObject[]>([])
  function showLqSingle() {
    const row = deps.focusedRow.value
    if (!row || !['comic', 'chapter'].includes(row.kind)) return
    lqTarget.value = {
      kind: row.kind === 'comic' ? 'comics' : 'chapters',
      id: row.id,
      title: row.title,
      cover: row.kind === 'comic' ? comicCoverUrl(row.id) : null,
    }
    lqObjects.value = []
    lqOpen.value = true
  }
  function showLqBatch(objects: StorageObject[]) {
    if (!objects.length) return
    lqTarget.value = null
    lqObjects.value = objects
    lqOpen.value = true
  }
  function showLibraryLq() {
    showLqBatch(deps.records.value.filter((item) => deps.selected.value.includes(item.id)))
  }
  function showLqSingleFromStorage(item: StorageObject) {
    lqTarget.value = {
      kind: 'comics',
      id: item.id,
      title: item.title,
      cover: comicCoverUrl(item.id),
    }
    lqObjects.value = []
    lqOpen.value = true
  }
  function acceptedLq(task: Task, batch: BatchPreview | null) {
    lqOpen.value = false
    deps.acceptExternalTask(task, batch)
  }
  const uploadOpen = ref(false),
    uploadTarget = ref<UploadTarget | null>(null),
    uploadSessionId = ref(''),
    uploadSeed = shallowRef<File[]>([])
  function showUpload(replace = false, seed: File[] = []) {
    if (!deps.chapter.value || !deps.detail.value) return
    uploadSeed.value = seed
    uploadTarget.value = {
      chapterId: deps.chapter.value.chapter.id,
      comicId: deps.detail.value.id,
      title: deps.chapter.value.chapter.title,
      replaceMediaId: replace ? (deps.selectedMedia.value?.id ?? null) : null,
      replaceTitle: replace ? (deps.selectedMedia.value?.fileName ?? '') : '',
    }
    uploadSessionId.value = ''
    uploadOpen.value = true
  }
  function closeUpload() {
    uploadOpen.value = false
    uploadSeed.value = []
  }
  function restoreUpload(id: string) {
    uploadTarget.value = null
    uploadSeed.value = []
    uploadSessionId.value = id
    uploadOpen.value = true
  }
  function inspectUploadTask(id: string) {
    closeUpload()
    void deps.openTask(id)
  }
  const coverOpen = ref(false)
  async function coverChanged() {
    coverOpen.value = false
    deps.notice.value = '漫画封面选择已保存，正在重新读取当前范围。'
    if (await deps.refreshCurrentScope()) deps.notice.value = '漫画封面选择已保存，重排不会改变封面选择'
    else deps.notice.value = '漫画封面选择已保存，重新读取失败，请手动刷新'
  }
  const termsOpen = ref(false),
    scanOpen = ref(false),
    scanTaskId = ref('')
  function showScan(id = '') {
    scanTaskId.value = id
    deps.closeFormDialog()
    scanOpen.value = true
  }
  function inspectImportTask(id: string) {
    scanOpen.value = false
    void deps.openTask(id)
  }

  return {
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
    selectedRatingRows,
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
  }
}
