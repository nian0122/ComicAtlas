<script setup lang="ts">
import { computed, ref, watch, nextTick, onMounted, onBeforeUnmount } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import {
  ReaderCatalogPanel,
  ReaderJumpPanel,
  ReaderSettingsPanel,
  canUseDouble,
  createOnlineReaderProviders,
  leadingPageAt,
  localReaderProvider,
  readReaderPreferences,
  readerCommand,
  spreadIndexForPage,
  useReaderStore,
  writeReaderPreferences,
  type OnlineReaderRef,
  type OnlineWorkRef,
  type ReaderCatalogChapter,
  type ReaderDirection,
  type ReaderFit,
  type ReaderMode,
  type ReaderPosition,
  type ReaderPreferences,
  type ReaderQuality,
} from '@/features/reader-navigation'
import { useReadingNavigation } from '@/features/reading-navigation'
import { ReadingMarkDialog, type ReadingMarkTarget } from '@/features/reading-marks'
import { onlineSourceApi } from '@/entities/online-source'
import { useScopedBack } from '@/shared/lib/history-back'
import { toggleFullscreen } from '@/shared/lib/fullscreen'
import { canUpgradeImage, CinemaViewport } from '@/widgets/cinema-viewport'
import { ReaderChrome, ReaderChapterTransition } from '@/widgets/cinema-chrome'
import { AppButton } from '@/shared/ui/button'
import { ReadingState } from '@/shared/ui/reading'
import { useReaderPreload } from '../model/use-reader-preload'
import { useReaderToolbar } from '../model/use-reader-toolbar'
import { useReaderSpread } from '../model/use-reader-spread'
import { useReaderProgress } from '../model/use-reader-progress'
const route = useRoute(),
  router = useRouter(),
  store = useReaderStore(),
  navigation = useReadingNavigation(),
  backToWorkspace = useScopedBack(['/online', '/manage/online']),
  backToDetail = useScopedBack(['/comic', '/library', '/history', '/favorites'])
const viewport = ref<InstanceType<typeof CinemaViewport>>(),
  readerRoot = ref<HTMLElement>(),
  workTitle = ref(''),
  sourceName = ref(''),
  chromeRevealed = ref(false),
  catalogChapters = ref<ReaderCatalogChapter[]>([]),
  catalogUnavailable = ref(false),
  chapterEnd = ref(false),
  viewportWidth = ref(typeof window === 'undefined' ? 0 : window.innerWidth),
  readerSession = ref(0),
  ready = ref(false)
const {
  toolbar,
  sheet,
  collapse,
  showToolbar,
  revealToolbar,
  pauseHide,
  resumeHide,
  hideByScroll,
  open,
  dispose: disposeToolbar,
} = useReaderToolbar(readerRoot)
watch([workTitle, () => store.chapterTitle], ([work, chapter]) => {
  if (work) document.title = `${work}${chapter ? ` · ${chapter}` : ''} · 漫图馆`
})
watch(toolbar, (visible) => {
  if (visible) chromeRevealed.value = true
})
/** 在线试读走同一阅读视图，用来源、作品与章节键构造数据提供方。 */
const online = computed(() => route.name === 'reader-online')
const onlineWork = computed<OnlineWorkRef | null>(() => {
  if (!online.value) return null
  const sourceId = typeof route.query.source === 'string' ? route.query.source : ''
  const workKey = typeof route.query.work === 'string' ? route.query.work : ''
  return sourceId && workKey ? { sourceId, workKey } : null
})
const onlineRef = computed<OnlineReaderRef | null>(() => {
  const work = onlineWork.value
  const chapterKey = typeof route.query.chapter === 'string' ? route.query.chapter : ''
  return work && chapterKey ? { ...work, chapterKey } : null
})
const onlineProviders = createOnlineReaderProviders()
const provider = computed(() =>
  onlineWork.value ? onlineProviders.providerFor(onlineWork.value) : localReaderProvider,
)
watch(online, (value) => {
  // 离开在线阅读时释放同一作品的 provider，重新进入时重新读取章节与详情。
  if (!value) onlineProviders.reset()
})
const fromReader = computed(() => route.query.from === 'reader')
/** 当前在线试读实际加载的来源与作品；用于区分自身的路由同步与外部跳转。 */
const activeOnlineWork = ref<OnlineWorkRef | null>(null)
/** 在线阅读需要露出书名、来源与章节；来源名只取一次，失败不阻塞阅读。 */
let loadedSourceId = ''
watch(
  () => onlineRef.value?.sourceId,
  async (sourceId) => {
    if (!sourceId) {
      sourceName.value = ''
      loadedSourceId = ''
      return
    }
    if (sourceId === loadedSourceId) return
    loadedSourceId = sourceId
    try {
      const sources = await onlineSourceApi.list()
      if (loadedSourceId === sourceId) sourceName.value = sources.find((source) => source.id === sourceId)?.name ?? ''
    } catch {
      /* 来源名是辅助信息，失败时保持为空。 */
    }
  },
  { immediate: true },
)
const saved = readReaderPreferences()
const mode = ref<ReaderMode>(saved.mode),
  direction = ref<ReaderDirection>(saved.direction),
  fit = ref<ReaderFit>(saved.fit),
  gap = ref(saved.gap),
  quality = ref<ReaderQuality>(saved.quality)
const {
  activeImage,
  previewImage,
  preparingNext,
  prepareNext,
  stopPreparing,
  takePrepared,
  releaseActiveIfDifferent,
  clearPreview,
  dispose: disposePreload,
} = useReaderPreload(store, ready, quality)

const finalChapter = computed(() => ready.value && !store.nextChapterId && store.totalPages > 0)
const chapterOrder = computed(() => {
  const index = catalogChapters.value.findIndex((item) => item.id === store.chapterId)
  return index >= 0 ? index + 1 : 0
})
const {
  pageMeasures,
  spreads,
  doubleMode,
  rulerPage,
  pageLabel,
  pageLabelFor,
  steps,
  rulerPosition,
  rulerPositionTotal,
  rulerPageForPosition,
  anchorPage,
} = useReaderSpread(store, mode, viewportWidth)
const {
  completedAnchor,
  completionSaved,
  persist,
  complete,
  schedulePersist,
  cancelScheduled,
  resetCompletion,
  pagehide,
} = useReaderProgress(store, ready, finalChapter, anchorPage)
const readerStatus = computed<{ text: string; action?: string } | null>(() => {
  if (store.progressSaveError) return { text: '未保存', action: 'save' }
  if (store.progressLoadError) return { text: '位置未恢复', action: 'load' }
  if (mode.value === 'double' && !canUseDouble(viewportWidth.value)) return { text: '双页不可用', action: 'settings' }
  return null
})
const currentMedia = computed(() => store.pages[store.currentPage - 1])
const canUpgradePage = computed(
  () => quality.value === 'lq' && !!currentMedia.value && canUpgradeImage(currentMedia.value),
)
const backLabel = computed(() =>
  route.query.origin === 'history' || route.query.origin === 'favorites'
    ? '返回作品'
    : online.value
      ? '返回在线作品'
      : '返回',
)
const nextChapterTitle = computed(
  () => catalogChapters.value.find((chapter) => chapter.id === store.nextChapterId)?.title ?? '',
)
const sequenceTail = computed(() => store.tailChapter)
const tailChapterOrder = computed(() => {
  const tail = sequenceTail.value
  return tail ? catalogChapters.value.findIndex((chapter) => chapter.id === tail.id) + 1 : 0
})
const stripFooterState = computed<'loading' | 'failed' | 'empty' | 'final' | null>(() => {
  if (mode.value !== 'strip') return null
  const tail = sequenceTail.value
  if (!tail) return null
  if (store.appendState === 'loading') return 'loading'
  if (store.appendState === 'failed') return 'failed'
  if (store.appendState === 'empty') return 'empty'
  if (!tail.nextChapterId) return 'final'
  return null
})
const markTargets = computed<ReadingMarkTarget[]>(() => {
  const targets: ReadingMarkTarget[] = []
  if (!store.supportsMarks) return targets
  if (store.comicId)
    targets.push({
      kind: 'comic',
      id: store.comicId,
      label: '作品',
      title: workTitle.value || '当前作品',
    })
  if (store.chapterId)
    targets.push({
      kind: 'chapter',
      id: store.chapterId,
      label: '本章',
      title: store.chapterTitle || '当前章节',
    })
  const media = store.pages[store.currentPage - 1]
  if (media)
    targets.push({
      kind: 'media',
      id: media.id,
      label: '当前页',
      title: `第 ${store.currentPage} 页 · ${media.mediaType === 'video' ? '视频' : '图片'}`,
    })
  return targets
})
watch([mode, direction, fit, gap, quality], () => {
  writeReaderPreferences({
    mode: mode.value,
    direction: direction.value,
    fit: fit.value,
    gap: gap.value,
    quality: quality.value,
  })
})
let routeTimer: ReturnType<typeof setTimeout> | undefined

function routeChapterKey() {
  if (online.value) {
    const source = typeof route.query.source === 'string' ? route.query.source : ''
    const work = typeof route.query.work === 'string' ? route.query.work : ''
    const chapter = typeof route.query.chapter === 'string' ? route.query.chapter : ''
    return `online:${source}:${work}:${chapter}`
  }
  return `local:${String(route.params.chapterId ?? '')}`
}

function activeChapterKey() {
  if (online.value) {
    const work = activeOnlineWork.value
    return work ? `online:${work.sourceId}:${work.workKey}:${store.chapterId}` : ''
  }
  return `local:${store.chapterId}`
}

function routeTargetKey() {
  const media = typeof route.query.media === 'string' ? route.query.media : ''
  return `${routeChapterKey()}:${media}`
}

function activeRouteKey() {
  const media = store.activeMedia?.id ?? ''
  return `${activeChapterKey()}:${media}`
}

function syncRoute() {
  if (mode.value !== 'strip' || !ready.value || !store.activeMedia) return
  if (routeTargetKey() === activeRouteKey()) return
  clearTimeout(routeTimer)
  routeTimer = undefined
  if (online.value) {
    const ref = onlineRef.value
    if (!ref) return
    void router.replace({
      name: 'reader-online',
      query: {
        ...route.query,
        source: ref.sourceId,
        work: ref.workKey,
        chapter: store.chapterId,
        media: store.activeMedia.id,
      },
    })
    return
  }
  void router.replace({
    name: 'reader',
    params: { chapterId: store.chapterId },
    query: { ...route.query, media: store.activeMedia.id },
  })
}

function scheduleRouteSync() {
  clearTimeout(routeTimer)
  routeTimer = setTimeout(syncRoute, 700)
}

function clearRouteSync() {
  clearTimeout(routeTimer)
  routeTimer = undefined
}

let loadSequence = 0
async function load() {
  persist()
  clearRouteSync()
  ready.value = false
  chapterEnd.value = false
  clearPreview()
  const sequence = ++loadSequence
  pauseHide()
  sheet.value = ''
  workTitle.value = ''
  catalogChapters.value = []
  const id = onlineRef.value?.chapterKey ?? String(route.params.chapterId ?? '')
  pageMeasures.clear()
  releaseActiveIfDifferent(id)
  takePrepared(id)
  stopPreparing()
  if (!id || id.length > 200) {
    store.discardPreparedChapter()
    store.error = '无效章节'
    store.loading = false
    return
  }
  store.setProvider(provider.value)
  await store.loadChapter(id)
  if (sequence !== loadSequence || store.error) return
  activeOnlineWork.value =
    online.value && onlineRef.value ? { sourceId: onlineRef.value.sourceId, workKey: onlineRef.value.workKey } : null
  resetCompletion()
  if (typeof route.query.media === 'string') {
    if (!store.goToMedia(route.query.media)) {
      store.error = '请求的媒体不在当前章节'
      return
    }
  } else await store.restoreProgress()
  if (sequence !== loadSequence) return
  readerSession.value += 1
  await nextTick()
  await viewport.value?.jump(store.currentPage)
  if (sequence !== loadSequence) return
  ready.value = true
  catalogUnavailable.value = false
  // 切章保留工具栏展开状态；加载结束后重新排定 4.5s 自动隐藏。
  resumeHide()
  try {
    const catalog = await provider.value.loadCatalog(store.comicId)
    if (sequence === loadSequence && catalog) {
      workTitle.value = catalog.title
      catalogChapters.value = catalog.chapters
    }
  } catch {
    if (sequence === loadSequence) catalogUnavailable.value = true
  }
}
watch(
  () => [
    route.name,
    route.params.chapterId,
    route.query.source,
    route.query.work,
    route.query.chapter,
    route.query.media,
  ],
  () => {
    if (ready.value && routeChapterKey() === activeChapterKey()) return
    void load()
  },
  { immediate: true },
)
watch(
  [ready, () => store.activeMedia?.id, () => store.progressLoadError],
  ([isReady, mediaId, loadError], previous) => {
    if (!isReady || loadError || !mediaId) return
    const wasReady = previous?.[0]
    if (finalChapter.value && store.currentPage === store.totalPages) {
      complete()
    } else if (wasReady && !completedAnchor.value) {
      schedulePersist()
    }
  },
)
watch([ready, () => store.chapterId, () => store.activeMedia?.id], ([isReady, chapterId, mediaId], previous) => {
  if (!isReady || !mediaId) return
  if (!previous?.[0] || chapterId !== previous[1]) syncRoute()
  else scheduleRouteSync()
})
watch(mode, async (next, previous) => {
  if (previous === 'strip' && next !== 'strip') {
    store.collapseSequenceToActive()
    await nextTick()
    window.scrollTo({ top: 0, behavior: 'instant' })
  }
})
function position(page: number) {
  if (ready.value) store.goToPage(page)
}
function onStripPosition(position: ReaderPosition) {
  if (ready.value) store.setActivePosition(position.chapterId, position.page)
}
function onStripNearEnd() {
  if (mode.value === 'strip' && ready.value) void store.ensureNextChapter()
}
function retryStatus() {
  if (readerStatus.value?.action === 'settings') {
    open('settings')
    return
  }
  if (store.progressSaveError) persist()
  else if (store.progressLoadError) void retryRestore()
}
function ignoreGestureTarget(target: EventTarget | null): boolean {
  return target instanceof Element && !!target.closest('.reader-chrome, dialog, input, select, textarea')
}
function onWheel(event: WheelEvent) {
  if (mode.value !== 'strip' || sheet.value || event.ctrlKey || Math.abs(event.deltaY) < 8) return
  if (ignoreGestureTarget(event.target)) return
  if (event.deltaY > 0) hideByScroll()
  else revealToolbar()
}
let touchStartY = 0,
  touchStartX = 0,
  touchHandled = false
function onTouchStart(event: TouchEvent) {
  touchHandled = true
  if (mode.value !== 'strip' || sheet.value || event.touches.length !== 1) return
  if (ignoreGestureTarget(event.target)) return
  const touch = event.touches[0]!
  touchStartY = touch.clientY
  touchStartX = touch.clientX
  touchHandled = false
}
function onTouchMove(event: TouchEvent) {
  if (mode.value !== 'strip' || sheet.value || touchHandled || event.touches.length !== 1) return
  const touch = event.touches[0]!
  const deltaY = touch.clientY - touchStartY,
    deltaX = touch.clientX - touchStartX
  if (Math.abs(deltaY) < 12 || Math.abs(deltaX) > Math.abs(deltaY)) return
  touchHandled = true
  if (deltaY < 0) hideByScroll()
  else revealToolbar()
}
async function jump(page: number) {
  const target = doubleMode.value ? leadingPageAt(spreads.value, spreadIndexForPage(spreads.value, page)) : page
  store.goToPage(target)
  await nextTick()
  await viewport.value?.seek(target, toolbar.value ? 56 : 0)
}
function applyPreferences(value: ReaderPreferences) {
  mode.value = value.mode
  direction.value = value.direction
  fit.value = value.fit
  gap.value = value.gap
  quality.value = value.quality
}
function chapter(id: string | null) {
  if (!id) return
  persist()
  const ref = onlineRef.value
  if (ref) {
    // 在线试读换章只替换同一个阅读记录，返回时直接回到进入阅读前的在线工作区。
    void router.replace({
      name: 'reader-online',
      query: {
        source: ref.sourceId,
        work: ref.workKey,
        chapter: id,
        ...(fromReader.value ? { from: 'reader' } : {}),
        ...(typeof route.query.origin === 'string' ? { origin: route.query.origin } : {}),
      },
    })
    return
  }
  navigation.goToReader(id, typeof route.query.origin === 'string' ? { origin: route.query.origin } : {})
}
async function jumpToLoadedChapter(chapterId: string) {
  store.setActivePosition(chapterId, 1)
  await nextTick()
  await viewport.value?.jumpToPosition({ chapterId, page: 1 }, toolbar.value ? 56 : 0)
}
function selectChapter(chapterId: string | null) {
  if (!chapterId) return
  sheet.value = ''
  if (mode.value === 'strip' && store.sequence.some((chapter) => chapter.id === chapterId)) {
    void jumpToLoadedChapter(chapterId)
    return
  }
  chapter(chapterId)
}
async function goToAdjacentChapter(direction: 1 | -1) {
  if (mode.value !== 'strip') {
    chapter(direction > 0 ? store.nextChapterId : store.prevChapterId)
    return
  }
  const targetId = await store.resolveAdjacentChapter(direction)
  if (targetId) selectChapter(targetId)
}
function openVideo() {
  if (online.value) return
  const media = store.pages[store.currentPage - 1]
  if (!store.chapterId) return
  navigation.goToVideo(store.chapterId, { ...route.query, ...(media ? { media: media.id } : {}) })
}
function leave() {
  persist()
  clearRouteSync()
  const fromList = route.query.origin === 'history' || route.query.origin === 'favorites'
  if (fromList) {
    if (online.value) {
      const current = onlineRef.value
      void router.replace({
        name: 'online-catalog',
        query: current ? { source: current.sourceId, work: current.workKey } : {},
      })
      return
    }
    if (store.comicId) {
      void router.replace({ name: 'comic-detail', params: { id: String(store.comicId) } })
      return
    }
  }
  if (online.value) {
    // 从在线工作区进入时沿浏览器历史回退，保留搜索关键词、来源范围与作品状态。
    backToWorkspace(() => {
      const current = onlineRef.value
      void router.replace({
        name: fromReader.value ? 'online-catalog' : 'online',
        query: current ? { source: current.sourceId, work: current.workKey } : {},
      })
    })
    return
  }
  // 从详情/书架进入时沿历史回退，避免“返回详情”再压一条记录、系统返回又回到阅读器。
  backToDetail(() => navigation.goToDetailReplacing(store.comicId))
}
/** 加载态没有章节数据，退回到进入阅读器之前的来源；仍不可用时回漫画库。 */
function leaveLoading() {
  if (online.value) {
    leave()
    return
  }
  backToDetail(() => navigation.goToSourceReplacing())
}
function upgradeCurrentPage() {
  viewport.value?.upgradeCurrent()
  sheet.value = ''
}
function keydown(event: KeyboardEvent) {
  if (sheet.value) return
  if (event.defaultPrevented) return
  const target = event.target as HTMLElement
  if (event.key === 'Escape' && toolbar.value) {
    collapse()
    return
  }
  if (target.closest('input,select,textarea,button,a,video')) return
  const command = readerCommand(event, direction.value)
  if (!command) return
  event.preventDefault()
  switch (command) {
    case 'toggle-chrome':
      showToolbar()
      break
    case 'previous-page':
      if (mode.value === 'strip') return
      viewport.value?.previous()
      break
    case 'next-page':
      if (mode.value === 'strip') return
      viewport.value?.next()
      break
    case 'previous-chapter':
      void goToAdjacentChapter(-1)
      break
    case 'next-chapter':
      void goToAdjacentChapter(1)
      break
    case 'first-page':
      void jump(1)
      break
    case 'last-page':
      void jump(store.totalPages)
      break
    case 'fullscreen':
      void toggleFullscreen()
      break
    case 'catalog':
      open('catalog')
      break
    case 'mark':
      if (store.supportsMarks) open('mark')
      break
    case 'upgrade':
      if (canUpgradePage.value) upgradeCurrentPage()
      break
  }
}
async function retryRestore() {
  await store.restoreProgress()
  if (!store.progressLoadError) {
    await viewport.value?.jump(store.currentPage)
  }
}
function measureViewport() {
  viewportWidth.value = window.innerWidth
}
onMounted(() => {
  window.addEventListener('resize', measureViewport)
  window.addEventListener('wheel', onWheel, { passive: true })
  window.addEventListener('touchstart', onTouchStart, { passive: true })
  window.addEventListener('touchmove', onTouchMove, { passive: true })
  window.addEventListener('keydown', keydown)
  window.addEventListener('pagehide', pagehide)
})
onBeforeUnmount(() => {
  persist()
  clearRouteSync()
  disposePreload()
  disposeToolbar()
  store.discardPreparedChapter()
  loadSequence++
  cancelScheduled()
  window.removeEventListener('resize', measureViewport)
  window.removeEventListener('wheel', onWheel)
  window.removeEventListener('touchstart', onTouchStart)
  window.removeEventListener('touchmove', onTouchMove)
  window.removeEventListener('keydown', keydown)
  window.removeEventListener('pagehide', pagehide)
})
</script>
<template>
  <main
    ref="readerRoot"
    class="ca-scope cinema-reader"
    :class="[
      mode === 'strip' ? 'is-strip' : 'is-paged',
      { 'has-chrome': toolbar, 'has-chapter-end': mode !== 'strip' && chapterEnd },
    ]"
    tabindex="-1"
    aria-label="阅读器"
  >
    <h1 class="ca-sr-only">{{ workTitle || '漫画阅读' }}{{ store.chapterTitle ? ` · ${store.chapterTitle}` : '' }}</h1>
    <div v-if="store.loading" class="reader-loading" role="status" aria-label="正在加载本章">
      <div class="reader-loading-page" aria-hidden="true" />
      <p>载入本章</p>
      <div class="reader-loading-squares" aria-hidden="true"><i /><i /><i /></div>
      <button type="button" class="reader-loading-exit" @click="leaveLoading">返回</button>
    </div>
    <ReadingState
      v-else-if="store.error"
      error
      title="载入失败"
      :message="store.error"
      action="重试"
      action-variant="primary"
      @action="load"
      ><AppButton variant="text" @click="leave">返回</AppButton></ReadingState
    ><ReadingState v-else-if="!store.pages.length" title="本章暂无可阅读内容"
      ><AppButton variant="text" @click="leave">返回</AppButton></ReadingState
    >
    <template v-else>
      <CinemaViewport
        ref="viewport"
        :pages="store.pages"
        :items="store.stripItems"
        :position="store.activePosition"
        :session="readerSession"
        :current="store.currentPage"
        :mode="mode"
        :direction="direction"
        :fit="fit"
        :gap="gap"
        :quality="quality"
        :enabled="ready"
        :preparing-next="preparingNext"
        :prepared-image="activeImage"
        :measures="pageMeasures"
        :first-tap-guard="!chromeRevealed && viewportWidth < 900"
        @position="position"
        @strip-position="onStripPosition"
        @near-end="onStripNearEnd"
        @prepare-next="prepareNext"
        @toggle="showToolbar"
        @open="revealToolbar"
        @chapter-end="chapterEnd = $event"
      />
      <ReaderChapterTransition
        v-if="mode !== 'strip' && chapterEnd && !toolbar"
        :chapter-order="chapterOrder"
        :chapter-total="catalogChapters.length"
        :next-title="nextChapterTitle"
        :preview-url="previewImage"
        :has-next="!!store.nextChapterId"
        :completed="!store.nextChapterId && completionSaved"
        @next="chapter(store.nextChapterId)"
        @back="leave"
      />
      <ReaderChapterTransition
        v-if="mode === 'strip' && stripFooterState"
        inline
        :loading="stripFooterState === 'loading'"
        :failed="stripFooterState === 'failed'"
        :empty="stripFooterState === 'empty'"
        :chapter-order="tailChapterOrder"
        :chapter-total="catalogChapters.length"
        next-title=""
        :has-next="false"
        :completed="completionSaved"
        @retry="void store.retryNextChapter()"
        @back="leave"
      />
    </template>
    <Transition name="reader-chrome">
      <ReaderChrome
        v-if="toolbar && !store.loading && !store.error && store.pages.length"
        :work-title="workTitle"
        :chapter-title="store.chapterTitle"
        :source-name="sourceName"
        :back-label="backLabel"
        :page="rulerPage"
        :page-label="pageLabel"
        :page-label-for="pageLabelFor"
        :total="store.totalPages"
        :media-type="currentMedia?.mediaType"
        :position="rulerPosition"
        :position-total="rulerPositionTotal"
        :page-for-position="rulerPageForPosition"
        :chapter-order="chapterOrder"
        :chapter-total="catalogChapters.length"
        :can-prev="!!store.prevChapterId"
        :can-next="!!store.nextChapterId"
        :marks="store.supportsMarks"
        :local-video="!online"
        :direction="direction"
        :step-next="steps.next"
        :step-previous="steps.previous"
        :status="readerStatus"
        @back="leave"
        @video="openVideo"
        @settings="open('settings')"
        @mark="open('mark')"
        @previous-chapter="void goToAdjacentChapter(-1)"
        @next-chapter="void goToAdjacentChapter(1)"
        @catalog="open('catalog')"
        @seek="jump"
        @jump="open('jump')"
        @retry="retryStatus"
        @pause="pauseHide"
        @resume="resumeHide"
      />
    </Transition>
    <ReaderCatalogPanel
      :open="sheet === 'catalog'"
      :chapters="catalogChapters"
      :current-id="store.chapterId"
      :unavailable="catalogUnavailable"
      @close="sheet = ''"
      @select="selectChapter"
    />
    <ReaderSettingsPanel
      :open="sheet === 'settings'"
      :preferences="{ mode, direction, fit, gap, quality }"
      :page-number="store.currentPage"
      :can-upgrade-page="canUpgradePage"
      :quality-available="!online"
      :marks-available="!online"
      @close="sheet = ''"
      @update="applyPreferences"
      @upgrade-page="upgradeCurrentPage"
    />
    <ReaderJumpPanel
      :open="sheet === 'jump'"
      :page="store.currentPage"
      :total="store.totalPages"
      @close="sheet = ''"
      @seek="jump"
    />
    <ReadingMarkDialog
      v-if="store.supportsMarks"
      id="reader-marks"
      :open="sheet === 'mark'"
      :targets="markTargets"
      @close="sheet = ''"
    />
  </main>
</template>
<style scoped>
.cinema-reader {
  --reader-video-bar-inset: 0px;
  min-height: 100dvh;
  background: #0b0b0a;
  padding-bottom: 50px;
  touch-action: manipulation;
}
/* 页底只有一张可用工作台：视频条让开阅读器底栏与章末过渡条，不互相覆盖。 */
.cinema-reader.is-paged.has-chapter-end {
  --reader-video-bar-inset: 88px;
}
.cinema-reader.has-chrome {
  --reader-video-bar-inset: 68px;
}
@media (max-width: 899px) {
  .cinema-reader.has-chrome {
    --reader-video-bar-inset: 120px;
  }
}
@media (max-width: 899px) and (max-height: 520px) and (orientation: landscape) {
  .cinema-reader.has-chrome {
    --reader-video-bar-inset: 50px;
  }
}
.cinema-reader.is-paged {
  height: 100dvh;
  overflow: hidden;
  padding-bottom: 0;
  overscroll-behavior: none;
}
.cinema-reader.is-strip {
  padding-bottom: calc(80px + env(safe-area-inset-bottom));
}
/* 手机底栏 44 页尺行 + 58 工具行 + 12 安全边，留出 16px 让章末过渡条完整露出。 */
@media (max-width: 899px) {
  .cinema-reader.is-strip {
    padding-bottom: calc(130px + env(safe-area-inset-bottom));
  }
}
@media (max-width: 899px) and (max-height: 520px) and (orientation: landscape) {
  .cinema-reader.is-strip {
    padding-bottom: calc(62px + env(safe-area-inset-bottom));
  }
}
.cinema-reader:focus {
  outline: none;
}
.cinema-reader :deep(.ca-empty) {
  min-height: 100dvh;
}
.cinema-reader :deep(.ca-empty h2) {
  font-family: var(--reader-display-font);
  font-size: 24px;
  font-weight: 400;
  letter-spacing: 0.12em;
}
.cinema-reader :deep(.ca-empty p) {
  max-width: 420px;
  font-size: 12.5px;
}
.cinema-reader :deep(.ca-empty .app-button--primary) {
  min-height: 46px;
  padding: 0 30px;
  border-radius: 0;
}
.cinema-reader :deep(.ca-empty .app-button--text) {
  min-height: 44px;
}
.reader-loading {
  display: flex;
  flex-direction: column;
  align-items: center;
  justify-content: center;
  gap: 14px;
  min-height: 100dvh;
  color: #8e8b86;
  background: #0b0b0a;
}
.reader-loading-page {
  width: min(56vw, 240px);
  aspect-ratio: 2 / 3;
  background: #141412;
  border: 1px solid #ffffff14;
}
.reader-loading p {
  margin: 0;
  font-size: 11px;
  letter-spacing: 0.14em;
}
.reader-loading-squares {
  display: flex;
  gap: 6px;
}
.reader-loading-squares i {
  width: 3px;
  height: 3px;
  background: #f2f0ec;
  opacity: 0.35;
  animation: reader-load 900ms ease-in-out infinite;
}
.reader-loading-squares i:nth-child(2) {
  animation-delay: 120ms;
}
.reader-loading-squares i:nth-child(3) {
  animation-delay: 240ms;
}
.reader-loading-exit {
  min-height: 44px;
  margin-top: 4px;
  padding: 0 18px;
  color: #8e8b86;
  background: none;
  border: 0;
  font: inherit;
  font-size: 12px;
  letter-spacing: 0.08em;
  cursor: pointer;
}
.reader-loading-exit:hover {
  color: #f2f0ec;
}
@keyframes reader-load {
  0%,
  100% {
    opacity: 0.25;
  }
  50% {
    opacity: 1;
  }
}
@media (prefers-reduced-motion: reduce) {
  .reader-loading-squares i {
    animation: none;
    opacity: 0.7;
  }
}
</style>
