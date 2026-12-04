<script setup lang="ts">
import { computed, nextTick, onBeforeUnmount, onMounted, ref, watch } from 'vue'
import { RouterLink, useRouter } from 'vue-router'
import { ManagementShell } from '@/widgets/management-shell'
import {
  OnlineWorkspace,
  OnlineWorkInspector,
  chapterReaderTarget,
  useWorkDetail,
  useWorkFavorite,
} from '@/widgets/online-workspace'
import { useTaskBadge } from '@/entities/task'
import { useOnlineFavorites } from '@/entities/online-favorite'
import { onlineCoverUrl, type OnlineMangaSummary } from '@/entities/online-source'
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
  closeWork: () => void
}
const workspace = ref<WorkspaceExpose>()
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
  const parts = [workAuthor.value, workStatus.value]
  if (downloadedCount.value) parts.push(`已下载 ${downloadedCount.value}`)
  if (!parts.some(Boolean) && workDetail.detailLoading.value) return '正在读取作品与章节…'
  return parts.filter(Boolean).join(' · ')
})

const {
  favorite,
  favoritePending,
  toggle: toggleFavorite,
} = useWorkFavorite(
  workDetail,
  () => sourceId.value,
  () => sourceName.value,
)

const startTarget = computed(() => {
  const chapter = workDetail.chapters.value[0]
  if (!chapter || !sourceId.value) return null
  return chapterReaderTarget({
    sourceId: sourceId.value,
    workKey: workKey.value,
    chapterKey: chapter.key,
    chapterId: workDetail.chapterImports.value[chapter.key],
  })
})

const undownloadedCount = computed(() => workDetail.undownloadedChapters.value.length)
const selectedCount = computed(() => workDetail.selectedChapters.value.length)
const canDownloadAll = computed(
  () => workDetail.importsLoaded.value && undownloadedCount.value > 0 && !workDetail.downloading.value,
)
const canDownloadSelected = computed(() => selectedCount.value > 0 && !workDetail.downloading.value)
function downloadAll() {
  if (canDownloadAll.value) void workDetail.downloadUndownloaded()
}
function requestDownload() {
  if (!selectedCount.value || !canDownloadSelected.value) {
    downloadAll()
    return
  }
  void workDetail.downloadSelected()
}

const workRefreshing = computed(
  () => workDetail.detailLoading.value || workDetail.importsLoading.value || workDetail.statesLoading.value,
)
const refreshing = computed(() => (workOpen.value ? workRefreshing.value : (workspace.value?.refreshing ?? false)))
const refreshable = computed(() => (workOpen.value ? true : (workspace.value?.refreshable ?? false)))

function refreshCurrent() {
  if (workOpen.value) {
    workDetail.retryDetail()
    return
  }
  void workspace.value?.refresh()
}

function closeWork() {
  workspace.value?.closeWork()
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
    :inspector="workOpen && inspectorOpen"
    :outline="false"
    :works="workOpen"
    :refreshing="refreshing"
    :refreshable="refreshable"
    @section="navigate"
    @refresh="refreshCurrent"
    @inspector-close="setInspector(false)"
  >
    <template #heading>
      <div v-if="workOpen" class="mw-appbar-works" data-testid="online-work-head">
        <ManagementImage class="mw-works-poster" :src="workCover" :alt="workTitle" />
        <div class="mw-works-copy">
          <nav class="mw-works-path" aria-label="当前位置">
            <button type="button" data-testid="work-stage-back" @click="closeWork">
              <ManagementIcon name="back" :size="12" />在线
            </button>
            <span aria-hidden="true">/</span>
            <span class="mw-works-source">{{ sourceName }}</span>
          </nav>
          <div class="mw-title-line">
            <h1 :title="workTitle">{{ workTitle }}</h1>
            <span v-if="chapterCount" class="mw-muted">{{ chapterCount }} 章</span>
          </div>
          <p class="mw-works-meta">{{ workMeta }}</p>
        </div>
      </div>
      <div v-else class="mw-appbar-copy">
        <div class="mw-title-line"><h1 title="在线">在线</h1></div>
      </div>
    </template>

    <template #actions>
      <template v-if="workOpen">
        <template v-if="!inspectorOpen">
          <RouterLink
            v-if="startTarget"
            :to="startTarget"
            class="mw-button mw-works-secondary"
            data-testid="online-start"
          >
            <ManagementIcon name="book" :size="16" />开始阅读
          </RouterLink>
          <span v-else class="mw-button mw-works-secondary online-head-disabled" aria-disabled="true">
            <ManagementIcon name="book" :size="16" />暂无章节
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
          :disabled="selectedCount ? !canDownloadSelected : !canDownloadAll"
          :aria-label="selectedCount ? `下载所选 ${selectedCount} 章` : `下载未下载章节 ${undownloadedCount} 章`"
          :data-testid="selectedCount ? 'online-download' : 'online-header-download'"
          @click="requestDownload()"
        >
          <ManagementIcon name="download" :size="15" />
          <span class="online-download-long">{{
            selectedCount ? `下载所选 (${selectedCount})` : `下载未下载章节 (${undownloadedCount})`
          }}</span>
          <span class="online-download-short">{{
            selectedCount ? `下载所选 (${selectedCount})` : `下载 (${undownloadedCount})`
          }}</span>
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

    <div class="mw-content mw-online-content">
      <OnlineWorkspace ref="workspace" surface="management" :work-detail="workDetail" />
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
.online-head-favorite.is-favorite {
  border-color: var(--atlas-accent);
  background: var(--atlas-accent-soft);
  color: var(--atlas-accent);
}
.online-head-favorite.is-favorite :deep(svg) {
  fill: currentColor;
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
.mw-online-content {
  min-width: 0;
}
</style>
