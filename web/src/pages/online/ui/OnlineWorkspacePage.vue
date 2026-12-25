<script setup lang="ts">
import { computed, nextTick, onBeforeUnmount, onMounted, ref, watch } from 'vue'
import { RouterLink, useRouter } from 'vue-router'
import { ManagementShell } from '@/widgets/management-shell'
import { AnimeWorkspace } from '@/widgets/anime-workspace'
import { OnlineMediumSwitch, useOnlineMedium, type OnlineMedium } from '@/features/online-medium'
import type { AnimeSource } from '@/entities/anime'
import {
  OnlineWorkspace,
  OnlineWorkInspector,
  chapterReaderTarget,
  chapterDownloadLabel as formatChapterDownloadLabel,
  useWorkDetail,
  useWorkFavorite,
} from '@/widgets/online-workspace'
import { useTaskBadge } from '@/entities/task'
import { useOnlineFavorites } from '@/entities/online-favorite'
import {
  languageLabel,
  onlineCoverUrl,
  type OnlineChapter,
  type OnlineMangaSummary,
  type OnlineSource,
  type SourceIdentity,
} from '@/entities/online-source'
import { IdentityTile } from '@/shared/ui/identity-tile'
import { ManagementIcon, ManagementImage } from '@/shared/ui/management'

const router = useRouter()
type WorkspaceExpose = {
  refresh: () => Promise<void>
  refreshing: boolean
  refreshable: boolean
  workOpen: boolean
  workSummary: OnlineMangaSummary | null
  workSourceId: string
  workSourceName: string
  stageSource: OnlineSource | null
  stageIdentity?: SourceIdentity
  stageSummary: { count: number; loading: boolean; error: string; scope: string }
  backToSources: () => void
  closeWork: () => void
  chapterOpen: boolean
  activeChapter: OnlineChapter | null
  openChapterScope: (chapterKey: string) => void
  closeChapter: () => void
  openSourceById: (sourceId: string) => void
}
const workspace = ref<WorkspaceExpose>()
/** 在线页顶部的内容形态切换：漫画沿用书源工作区，动漫使用 CloudStream 来源与站内播放器。 */
type AnimeWorkspaceExpose = {
  refresh: () => Promise<void>
  refreshing: boolean
  source: AnimeSource | null
  sourceMeta: string
  stageCountLabel: string
  workOpen: boolean
  workTitle: string
  workCover: string
  workMeta: string
  backToSources: () => void
  closeWork: () => void
}
const { medium, setMedium } = useOnlineMedium()
const animeMode = computed(() => medium.value === 'anime')
const animeWorkspace = ref<AnimeWorkspaceExpose>()
function onMediumChange(value: OnlineMedium) {
  void setMedium(value)
}
const animeSource = computed(() => animeWorkspace.value?.source ?? null)
const animeSourceMeta = computed(() => animeWorkspace.value?.sourceMeta ?? '')
const animeSourceCount = computed(() => animeWorkspace.value?.stageCountLabel ?? '')
const animeWorkOpen = computed(() => Boolean(animeWorkspace.value?.workOpen))
const animeWorkTitle = computed(() => animeWorkspace.value?.workTitle || '动漫作品')
const animeWorkCover = computed(() => animeWorkspace.value?.workCover ?? '')
const animeWorkMeta = computed(() => animeWorkspace.value?.workMeta ?? '')
const activeTasks = useTaskBadge('online_download')
const onlineFavorites = useOnlineFavorites()
const onlineFavoriteCount = computed(() => onlineFavorites.count)

/** 管理端在线工作台持有作品详情模型：应用栏作品头、章节可和右侧检查器共用同一份状态。 */
const workDetail = useWorkDetail()

const INSPECTOR_KEY = 'comicatlas.online.inspector'
const inspectorOpen = ref(localStorage.getItem(INSPECTOR_KEY) === 'open')
watch(inspectorOpen, (value) => localStorage.setItem(INSPECTOR_KEY, value ? 'open' : 'closed'))

const workOpen = computed(() => Boolean(workspace.value?.workOpen))
const workSummary = computed(() => workspace.value?.workSummary ?? null)
const workKey = computed(() => workDetail.selectedWork.value?.workKey ?? workSummary.value?.workKey ?? '')
const sourceId = computed(() => workDetail.workSourceId.value || workspace.value?.workSourceId || '')
const sourceName = computed(() => workspace.value?.workSourceName ?? '')
const workTitle = computed(
  () => workDetail.detail.value?.title || workDetail.selectedWork.value?.title || workSummary.value?.title || '作品',
)
const workAuthor = computed(
  () => workDetail.detail.value?.author || workDetail.selectedWork.value?.author || workSummary.value?.author || '',
)
const workStatus = computed(() => workDetail.detail.value?.status || '')
const chapterCount = computed(() => workDetail.chapters.value.length)
const downloadedCount = workDetail.downloadedCount
const workCover = computed(() => {
  const cover = workDetail.selectedWork.value?.cover || workSummary.value?.cover || ''
  return cover && sourceId.value ? onlineCoverUrl(sourceId.value, cover) : null
})
const workMeta = computed(() => {
  const parts = [workAuthor.value, workStatus.value].filter((part) => part && part !== '未知')
  if (downloadedCount.value) parts.push(`已下载 ${downloadedCount.value}`)
  if (!parts.length) return workDetail.detailLoading.value ? '正在读取作品与章节…' : '来源未提供作者与状态'
  return parts.join(' · ')
})

/* 单个书源是工作台里的当前范围：身份、版本与结果数量跟随时迁，而不是页内再放一条标题。 */
const stageOpen = computed(() => !workOpen.value && Boolean(workspace.value?.stageSource))
const stageSource = computed(() => workspace.value?.stageSource ?? null)
const stageIdentity = computed(() => workspace.value?.stageIdentity)
const stageSummary = computed(() => workspace.value?.stageSummary ?? { count: 0, loading: false, error: '', scope: '' })
const stageMeta = computed(() => {
  const source = stageSource.value
  if (!source) return ''
  const extension = stageIdentity.value?.extensionName
  return [languageLabel(source.language), extension && extension !== source.name ? extension : '', `v${source.version}`]
    .filter(Boolean)
    .join(' · ')
})
const stageCountLabel = computed(() => {
  if (stageSummary.value.loading) return '读取中…'
  if (stageSummary.value.error) return '读取失败'
  if (stageSummary.value.scope) {
    const unit = stageSummary.value.scope.startsWith('搜索') ? '个结果' : '部'
    return `${stageSummary.value.scope} · ${stageSummary.value.count} ${unit}`
  }
  return `已加载 ${stageSummary.value.count} 部`
})

const {
  favorite,
  favoritePending,
  toggle: toggleFavorite,
} = useWorkFavorite(() => ({
  sourceId: sourceId.value,
  sourceName: sourceName.value,
  workKey: workDetail.selectedWork.value?.workKey ?? '',
  title: workDetail.detail.value?.title || workDetail.selectedWork.value?.title || '',
  author: workDetail.detail.value?.author || workDetail.selectedWork.value?.author || '',
  cover: workDetail.selectedWork.value?.cover || '',
}))

/** 主行动优先落到第一个未读章节；全部已读时回到第一章，文案改为“重新阅读”。 */
const resumeChapter = computed(
  () =>
    workDetail.chapters.value.find((chapter) => !workDetail.chapterStates.value[chapter.key]?.read) ??
    workDetail.chapters.value[0] ??
    null,
)
const resumePosition = computed(() => {
  const chapter = resumeChapter.value
  if (!chapter) return 0
  return workDetail.chapters.value.findIndex((item) => item.key === chapter.key) + 1
})
const hasReadChapter = computed(() =>
  workDetail.chapters.value.some((chapter) => workDetail.chapterStates.value[chapter.key]?.read),
)
const startLabel = computed(() => {
  if (!workDetail.chapters.value.length) return '暂无章节'
  if (!hasReadChapter.value) return '开始阅读'
  if (resumeChapter.value && !workDetail.chapterStates.value[resumeChapter.value.key]?.read) {
    return `继续阅读 · 第 ${resumePosition.value} 章`
  }
  return '重新阅读'
})
const startTarget = computed(() => {
  const chapter = resumeChapter.value
  if (!chapter || !sourceId.value) return null
  return chapterReaderTarget({
    sourceId: sourceId.value,
    workKey: workKey.value,
    chapterKey: chapter.key,
    chapterId: workDetail.chapterImports.value[chapter.key],
  })
})

/* 章节是作品页内的下一级范围：应用栏只放返回路径与本章主操作，页面内容交给章节舞台。 */
const chapterOpen = computed(() => Boolean(workspace.value?.chapterOpen))
const activeChapter = computed(() => workspace.value?.activeChapter ?? null)
const chapterTitle = computed(() => activeChapter.value?.title || '未命名章节')
const chapterPosition = computed(() => {
  if (!activeChapter.value) return 0
  return workDetail.chapters.value.findIndex((chapter) => chapter.key === activeChapter.value?.key) + 1
})
const showChapterPosition = computed(() => {
  const position = chapterPosition.value
  if (!position) return false
  return !new RegExp(`第\\s*${position}\\s*[话章回]`).test(chapterTitle.value)
})
const previousChapter = computed(() =>
  chapterPosition.value > 1 ? workDetail.chapters.value[chapterPosition.value - 2] : null,
)
const nextChapter = computed(() =>
  chapterPosition.value > 0 ? workDetail.chapters.value[chapterPosition.value] : null,
)
function openChapterByKey(key: string) {
  workspace.value?.openChapterScope(key)
}
function openPreviousChapter() {
  if (previousChapter.value) openChapterByKey(previousChapter.value.key)
}
function openNextChapter() {
  if (nextChapter.value) openChapterByKey(nextChapter.value.key)
}
const chapterStartTarget = computed(() => {
  const chapter = activeChapter.value
  if (!chapter || !sourceId.value) return null
  return chapterReaderTarget({
    sourceId: sourceId.value,
    workKey: workKey.value,
    chapterKey: chapter.key,
    chapterId: workDetail.chapterImports.value[chapter.key],
  })
})
const chapterImported = computed(() =>
  activeChapter.value ? workDetail.chapterImports.value[activeChapter.value.key] : null,
)
const chapterPending = computed(() =>
  activeChapter.value ? workDetail.pendingImports.value.has(activeChapter.value.key) : false,
)
const chapterTask = computed(() =>
  activeChapter.value ? workDetail.taskStates.value[activeChapter.value.key] : undefined,
)
const chapterDownload = computed(() => ({
  imported: chapterImported.value,
  pending: chapterPending.value,
  taskState: chapterTask.value,
}))
const chapterDownloadLabel = computed(() => formatChapterDownloadLabel(chapterDownload.value, '保存到本地作品'))
const chapterDownloadDisabled = computed(() =>
  Boolean(chapterImported.value || chapterPending.value || chapterTask.value),
)
const chapterMeta = computed(() =>
  [sourceName.value, formatChapterDownloadLabel(chapterDownload.value, '未下载')].filter(Boolean).join(' · '),
)

const undownloadedCount = computed(() => workDetail.undownloadedChapters.value.length)
const selectedCount = computed(() => workDetail.selectedChapters.value.length)
/** 选择会话里应用栏只服务选择；没有选择时主操作禁用，而不是回落下载全部。 */
const choosing = computed(() => workDetail.selectionMode.value || selectedCount.value > 0)
const canDownloadAll = computed(
  () => workDetail.importsLoaded.value && undownloadedCount.value > 0 && !workDetail.downloading.value,
)
const canDownloadSelected = computed(() => selectedCount.value > 0 && !workDetail.downloading.value)
const canDownload = computed(() => (choosing.value ? canDownloadSelected.value : canDownloadAll.value))
const downloadLabel = computed(() =>
  choosing.value ? `保存所选 (${selectedCount.value})` : `保存未下载章节 (${undownloadedCount.value})`,
)
const downloadShortLabel = computed(() =>
  choosing.value ? `保存所选 (${selectedCount.value})` : `保存 (${undownloadedCount.value})`,
)
const downloadAria = computed(() =>
  choosing.value ? `保存所选 ${selectedCount.value} 章` : `保存未下载章节 ${undownloadedCount.value} 章`,
)
const downloadHint = computed(() => (choosing.value && !selectedCount.value ? '先选择章节' : undefined))
function downloadAll() {
  if (canDownloadAll.value) void workDetail.downloadUndownloaded()
}
function requestDownload() {
  if (choosing.value) {
    if (canDownloadSelected.value) void workDetail.downloadSelected()
    return
  }
  downloadAll()
}

const workRefreshing = computed(
  () => workDetail.detailLoading.value || workDetail.importsLoading.value || workDetail.statesLoading.value,
)
const refreshing = computed(() =>
  animeMode.value
    ? Boolean(animeWorkspace.value?.refreshing)
    : workOpen.value
      ? workRefreshing.value
      : (workspace.value?.refreshing ?? false),
)
const refreshable = computed(() =>
  animeMode.value ? true : workOpen.value ? !chapterOpen.value : (workspace.value?.refreshable ?? false),
)

function refreshCurrent() {
  if (animeMode.value) {
    void animeWorkspace.value?.refresh()
    return
  }
  if (workOpen.value) {
    workDetail.retryDetail()
    return
  }
  void workspace.value?.refresh()
}

function closeWork() {
  workspace.value?.closeWork()
}

/** 面包屑中的书源是作品的直属上级：直接打开该书源，而不是回退到进入作品前的历史位置。 */
function openWorkSource() {
  if (sourceId.value) workspace.value?.openSourceById(sourceId.value)
}

const inspectorToggle = ref<HTMLButtonElement>()
function setInspector(open: boolean) {
  inspectorOpen.value = open
  if (!open) void nextTick(() => inspectorToggle.value?.focus())
}

function onDocumentKeydown(event: KeyboardEvent) {
  if (event.key !== 'Escape' || !inspectorOpen.value) return
  // 目标选择/批量确认等原生 dialog 先处理自己的 Escape。
  if (document.querySelector('dialog[open]')) return
  event.preventDefault()
  setInspector(false)
}
onMounted(() => {
  document.addEventListener('keydown', onDocumentKeydown)
  // 应用栏常驻在线收藏入口，落地页就先把数量读出来。
  if (!onlineFavorites.loaded && !onlineFavorites.loading) void onlineFavorites.load()
})
onBeforeUnmount(() => document.removeEventListener('keydown', onDocumentKeydown))

// 作品关闭时清掉详情与下载轮询；页面仍可继续浏览其它作品。
watch(workOpen, (open) => {
  if (!open) workDetail.closeWork()
})
// 进入章节时收起作品检查器，避免章节页与详情面板同时占位。
watch(chapterOpen, (open) => {
  if (open) inspectorOpen.value = false
})
// 从章节行的“详情”进入时自动打开右侧检查器。
watch(
  () => workDetail.inspectedChapterKey.value,
  (key) => {
    if (key) setInspector(true)
  },
)

function navigate(section: string) {
  if (section === 'online') {
    void router.push({ name: 'online' })
    return
  }
  void router.push(section === 'library' ? '/manage' : `/manage/${section}`)
}
</script>

<template>
  <ManagementShell
    section="online"
    title="在线"
    :active-tasks="activeTasks"
    :busy="false"
    :inspector="!animeMode && workOpen && inspectorOpen && !chapterOpen"
    :outline="false"
    :works="!animeMode && (workOpen || stageOpen)"
    :works-label="chapterOpen ? '当前章节' : workOpen ? '当前在线作品' : '当前书源'"
    :refreshing="refreshing"
    :refreshable="refreshable"
    @section="navigate"
    @refresh="refreshCurrent"
    @inspector-close="setInspector(false)"
  >
    <template #heading>
      <template v-if="!animeMode">
        <div v-if="chapterOpen && activeChapter" class="mw-appbar-works" data-testid="online-chapter-head">
          <ManagementImage class="mw-works-poster" :src="workCover" :alt="workTitle" />
          <div class="mw-works-copy">
            <nav class="mw-works-path" aria-label="当前位置">
              <button
                type="button"
                class="mw-works-back"
                data-testid="chapter-stage-back"
                aria-label="返回进入作品前的位置"
                @click="closeWork"
              >
                <ManagementIcon name="back" :size="14" />
              </button>
              <button
                type="button"
                data-testid="chapter-stage-online"
                aria-label="返回全部在线书源"
                @click="workspace?.backToSources()"
              >
                在线
              </button>
              <template v-if="sourceName">
                <span aria-hidden="true">/</span>
                <button type="button" data-testid="chapter-back-source" :title="sourceName" @click="openWorkSource">
                  {{ sourceName }}
                </button>
              </template>
              <span aria-hidden="true">/</span>
              <button
                type="button"
                data-testid="chapter-back-work"
                :title="workTitle"
                @click="workspace?.closeChapter()"
              >
                {{ workTitle }}
              </button>
            </nav>
            <div class="mw-title-line">
              <h1 :title="chapterTitle">{{ chapterTitle }}</h1>
              <span v-if="showChapterPosition" class="mw-muted">第 {{ chapterPosition }} 章</span>
            </div>
            <p class="mw-works-meta">{{ chapterMeta }}</p>
          </div>
        </div>
        <div v-else-if="workOpen" class="mw-appbar-works" data-testid="online-work-head">
          <ManagementImage class="mw-works-poster" :src="workCover" :alt="workTitle" />
          <div class="mw-works-copy">
            <nav class="mw-works-path" aria-label="当前位置">
              <button
                type="button"
                class="mw-works-back"
                data-testid="work-stage-back"
                aria-label="返回进入作品前的位置"
                @click="closeWork"
              >
                <ManagementIcon name="back" :size="14" />
              </button>
              <button
                type="button"
                data-testid="work-stage-online"
                aria-label="返回全部在线书源"
                @click="workspace?.backToSources()"
              >
                在线
              </button>
              <template v-if="sourceName">
                <span aria-hidden="true">/</span>
                <button type="button" data-testid="work-stage-source" :title="sourceName" @click="openWorkSource">
                  {{ sourceName }}
                </button>
              </template>
            </nav>
            <div class="mw-title-line">
              <h1 :title="workTitle">{{ workTitle }}</h1>
              <span v-if="chapterCount" class="mw-muted">{{ chapterCount }} 章</span>
            </div>
            <p class="mw-works-meta">{{ workMeta }}</p>
          </div>
        </div>
        <div v-else-if="stageSource" class="mw-appbar-works" data-testid="online-source-head">
          <IdentityTile class="online-source-mark" :name="stageSource.name" :url="stageIdentity?.iconUrl" :size="40" />
          <div class="mw-works-copy">
            <nav class="mw-works-path" aria-label="当前位置">
              <button
                type="button"
                data-testid="source-stage-back"
                aria-label="返回全部在线书源"
                @click="workspace?.backToSources()"
              >
                <ManagementIcon name="back" :size="12" />在线
              </button>
            </nav>
            <div class="mw-title-line">
              <h1 :title="stageSource.name">{{ stageSource.name }}</h1>
              <span class="mw-muted" aria-live="polite">{{ stageCountLabel }}</span>
            </div>
            <p class="mw-works-meta">{{ stageMeta }}</p>
          </div>
        </div>
        <div v-else class="mw-appbar-copy">
          <div class="mw-title-line"><h1 title="在线">在线</h1></div>
        </div>
      </template>
      <div v-else-if="animeMode && animeWorkOpen" class="mw-appbar-works" data-testid="anime-work-head">
        <ManagementImage
          class="mw-works-poster anime-appbar-poster"
          :src="animeWorkCover || null"
          :alt="animeWorkTitle"
        />
        <div class="mw-works-copy">
          <nav class="mw-works-path" aria-label="当前位置">
            <button
              type="button"
              class="mw-works-back"
              data-testid="anime-back"
              aria-label="返回来源浏览"
              @click="animeWorkspace?.closeWork()"
            >
              <ManagementIcon name="back" :size="14" />
            </button>
            <button
              type="button"
              data-testid="anime-work-online"
              aria-label="返回动漫来源目录"
              @click="animeWorkspace?.backToSources()"
            >
              在线
            </button>
            <template v-if="animeSource">
              <span aria-hidden="true">/</span>
              <button
                type="button"
                data-testid="anime-work-source"
                :title="animeSource.name"
                @click="animeWorkspace?.closeWork()"
              >
                {{ animeSource.name }}
              </button>
            </template>
          </nav>
          <div class="mw-title-line">
            <h1 :title="animeWorkTitle">{{ animeWorkTitle }}</h1>
          </div>
          <p class="mw-works-meta">{{ animeWorkMeta }}</p>
        </div>
      </div>
      <div v-else-if="animeMode && animeSource" class="mw-appbar-works" data-testid="anime-source-head">
        <IdentityTile class="online-source-mark" :name="animeSource.name" :url="animeSource.iconUrl" :size="40" />
        <div class="mw-works-copy">
          <nav class="mw-works-path" aria-label="当前位置">
            <button
              type="button"
              data-testid="anime-source-back"
              aria-label="返回动漫来源目录"
              @click="animeWorkspace?.backToSources()"
            >
              <ManagementIcon name="back" :size="12" />在线
            </button>
          </nav>
          <div class="mw-title-line">
            <h1 :title="animeSource.name">{{ animeSource.name }}</h1>
            <span class="mw-muted" aria-live="polite">{{ animeSourceCount }}</span>
          </div>
          <p class="mw-works-meta">{{ animeSourceMeta }}</p>
        </div>
      </div>
      <div v-else class="mw-appbar-copy">
        <div class="mw-title-line">
          <h1 title="在线">在线</h1>
          <span class="mw-muted">动漫</span>
        </div>
      </div>
    </template>

    <template #actions>
      <template v-if="!animeMode">
        <template v-if="chapterOpen && activeChapter">
          <div class="online-chapter-nav" role="group" aria-label="章节导航">
            <button
              type="button"
              class="mw-icon-button"
              :disabled="!previousChapter"
              :aria-label="previousChapter ? `上一章：${previousChapter.title}` : '已经是第一章'"
              :title="previousChapter ? `上一章：${previousChapter.title}` : '已经是第一章'"
              data-testid="online-chapter-previous"
              @click="openPreviousChapter()"
            >
              <ManagementIcon name="back" :size="15" />
            </button>
            <button
              type="button"
              class="mw-icon-button"
              :disabled="!nextChapter"
              :aria-label="nextChapter ? `下一章：${nextChapter.title}` : '已经是最后一章'"
              :title="nextChapter ? `下一章：${nextChapter.title}` : '已经是最后一章'"
              data-testid="online-chapter-next"
              @click="openNextChapter()"
            >
              <ManagementIcon name="right" :size="15" />
            </button>
          </div>
          <RouterLink
            v-if="chapterStartTarget"
            :to="chapterStartTarget"
            class="mw-button mw-button-primary"
            data-testid="online-chapter-read"
          >
            <ManagementIcon name="book" :size="15" />阅读本章
          </RouterLink>
          <span v-else class="mw-button online-head-disabled" aria-disabled="true">
            <ManagementIcon name="book" :size="15" />阅读本章
          </span>
          <button
            type="button"
            class="mw-button"
            :disabled="chapterDownloadDisabled"
            data-testid="online-chapter-download"
            @click="workDetail.downloadChapter(activeChapter.key)"
          >
            <ManagementIcon name="download" :size="15" />{{ chapterDownloadLabel }}
          </button>
        </template>
        <template v-else-if="workOpen">
          <template v-if="!inspectorOpen">
            <RouterLink
              v-if="startTarget"
              :to="startTarget"
              class="mw-button mw-works-secondary"
              data-testid="online-start"
            >
              <ManagementIcon name="book" :size="16" />{{ startLabel }}
            </RouterLink>
            <span v-else class="mw-button mw-works-secondary online-head-disabled" aria-disabled="true">
              <ManagementIcon name="book" :size="16" />{{ startLabel }}
            </span>
            <button
              type="button"
              class="mw-button mw-works-secondary online-head-favorite"
              :class="{ 'is-favorite': favorite }"
              :aria-pressed="favorite"
              :disabled="favoritePending"
              data-testid="online-work-favorite"
              @click="toggleFavorite()"
            >
              <ManagementIcon name="heart" :size="15" />{{ favorite ? '已收藏' : '收藏' }}
            </button>
          </template>
          <button
            type="button"
            class="mw-button mw-button-primary online-download-primary"
            :disabled="!canDownload"
            :aria-label="downloadAria"
            :title="downloadHint"
            :data-testid="choosing ? 'online-download' : 'online-header-download'"
            @click="requestDownload()"
          >
            <ManagementIcon name="download" :size="15" />
            <span class="online-download-long">{{ downloadLabel }}</span>
            <span class="online-download-short">{{ downloadShortLabel }}</span>
          </button>
          <button
            ref="inspectorToggle"
            type="button"
            class="mw-icon-button"
            :aria-label="inspectorOpen ? '关闭详情面板' : '打开详情面板'"
            :aria-expanded="inspectorOpen"
            aria-controls="online-work-inspector"
            data-testid="online-inspector-toggle"
            @click="setInspector(!inspectorOpen)"
          >
            <ManagementIcon :name="inspectorOpen ? 'hidePanel' : 'showPanel'" />
          </button>
        </template>
        <RouterLink
          v-else
          :to="{ path: '/manage/favorites', query: { scope: 'online' } }"
          class="mw-button"
          data-testid="online-favorites-link"
        >
          <ManagementIcon name="bookmark" :size="15" />在线收藏{{
            onlineFavoriteCount ? ` ${onlineFavoriteCount} 部` : ''
          }}
        </RouterLink>
      </template>
    </template>

    <div class="mw-content mw-online-content">
      <div class="online-medium-bar">
        <OnlineMediumSwitch :model-value="medium" surface="management" @update:model-value="onMediumChange" />
        <span class="mw-muted">
          {{ animeMode ? '选一间影厅，打开作品即自动准备首集与可播线路' : '选择漫画书源，浏览作品并保存章节' }}
        </span>
      </div>
      <OnlineWorkspace
        v-show="!animeMode"
        ref="workspace"
        surface="management"
        :work-detail="workDetail"
        :active="!animeMode"
      />
      <AnimeWorkspace v-if="animeMode" ref="animeWorkspace" surface="management" />
    </div>

    <template #inspector>
      <OnlineWorkInspector
        :model="workDetail"
        :source-id="sourceId"
        :source-name="sourceName"
        @close="setInspector(false)"
      />
    </template>
  </ManagementShell>
</template>

<style scoped>
.online-medium-bar {
  display: flex;
  flex-wrap: wrap;
  align-items: center;
  gap: 8px 12px;
  margin-bottom: 14px;
  font-size: 12px;
}
.online-head-favorite.is-favorite {
  border-color: var(--atlas-accent);
  background: var(--atlas-accent-soft);
  color: var(--atlas-accent);
}
.online-head-favorite.is-favorite :deep(svg) {
  fill: currentColor;
}
.online-chapter-nav {
  display: inline-flex;
  align-items: center;
  gap: 2px;
}
.online-download-short {
  display: none;
}
@media (max-width: 1180px) {
  .online-download-long {
    display: none;
  }
  .online-download-short {
    display: inline;
  }
}
.online-head-disabled {
  border: 1px solid var(--atlas-line);
  background: var(--atlas-surface);
  color: var(--atlas-faint);
  cursor: default;
}
.online-source-mark {
  flex: 0 0 auto;
}
.mw-online-content {
  min-width: 0;
}
.anime-appbar-poster {
  background: var(--mw-canvas);
  object-fit: contain;
}
</style>
