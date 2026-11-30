<script setup lang="ts">
import { computed, nextTick, ref, watch } from 'vue'
import { RouterLink, useRouter } from 'vue-router'
import { RecycleScroller } from 'vue-virtual-scroller'
import type { OnlineChapter, OnlineMangaSummary, OnlineSource, SourceIdentity } from '@/entities/online-source'
import { onlineCoverUrl } from '@/entities/online-source'
import { useOnlineFavorites } from '@/entities/online-favorite'
import { AppDialog } from '@/shared/ui/dialog'
import { IdentityTile } from '@/shared/ui/identity-tile'
import { AppSearch } from '@/shared/ui/search'
import { ManagementIcon, ManagementImage } from '@/shared/ui/management'
import type { OnlineSurface } from '../model/surface'
import ImportTargetPicker from './ImportTargetPicker.vue'
import OnlineChapterRow from './OnlineChapterRow.vue'
import { useWorkDetail } from '../model/use-work-detail'
import type { DownloadTaskState } from '../model/use-work-downloads'

const props = defineProps<{
  sourceId: string
  source: OnlineSource | null
  sourceName: string
  identity?: SourceIdentity
  work: OnlineMangaSummary
  surface?: OnlineSurface
}>()
const emit = defineEmits<{ close: [] }>()
const router = useRouter()
const favorites = useOnlineFavorites()

const {
  selectedWork,
  detail,
  chapters,
  detailLoading,
  detailError,
  selectedChapters,
  chapterImports,
  pendingImports,
  chapterStates,
  importsLoading,
  importsLoaded,
  importsError,
  statesLoading,
  statesError,
  stateNotice,
  downloadedCount,
  readCount,
  bookmarkedCount,
  undownloadedChapters,
  downloading,
  downloadProgress,
  downloadNotice,
  downloadError,
  submittedTaskId,
  taskStates,
  downloadQueue,
  bindingError,
  activeBinding,
  targetPickerOpen,
  targetMode,
  targetKeyword,
  targetResults,
  targetSelected,
  targetSearching,
  targetError,
  genres,
  openWork,
  retryDetail,
  retryImports,
  retryStates,
  toggleChapter,
  loadChapterStatus,
  toggleRead,
  toggleBookmarked,
  markPreviousRead,
  downloadChapter,
  downloadSelected,
  downloadUndownloaded,
  pauseTask,
  resumeTask,
  chooseTargetMode,
  searchTargets,
  selectTarget,
  confirmTarget,
  closeTargetPicker,
} = useWorkDetail()

const expanded = ref(false)
const descriptionEl = ref<HTMLElement>()
const descriptionLong = ref(false)
const chapterQuery = ref('')
const reverse = ref(false)
const chapterFilter = ref<'all' | 'undownloaded' | 'downloaded'>('all')

function queueStateLabel(state: DownloadTaskState) {
  switch (state.status) {
    case 'queued':
      return '排队中'
    case 'running':
      return state.totalCount ? `下载中 ${state.completedCount}/${state.totalCount}` : '下载中'
    case 'cancelling':
      return '暂停中'
    case 'cancelled':
      return '已暂停'
    case 'failed':
      return state.failureMessage || '下载失败'
    default:
      return ''
  }
}

watch(
  [() => props.sourceId, () => props.work.workKey],
  ([sourceId, workKey]) => {
    if (sourceId && workKey) void openWork(sourceId, props.work)
  },
  { immediate: true },
)

watch(
  () => detail.value?.description,
  async () => {
    expanded.value = false
    await nextTick()
    descriptionLong.value = descriptionEl.value
      ? descriptionEl.value.scrollHeight > descriptionEl.value.clientHeight + 1
      : false
  },
  { immediate: true },
)

const ordered = computed(() => chapters.value.map((chapter, index) => ({ ...chapter, position: index + 1 })))
const visibleChapters = computed(() => {
  const keyword = chapterQuery.value.trim().toLocaleLowerCase()
  const filtered = ordered.value.filter((chapter) => {
    if (chapterFilter.value === 'downloaded' && !chapterImports.value[chapter.key]) return false
    if (chapterFilter.value === 'undownloaded' && chapterImports.value[chapter.key]) return false
    return keyword ? `${chapter.position} ${chapter.title}`.toLocaleLowerCase().includes(keyword) : true
  })
  return reverse.value ? [...filtered].reverse() : filtered
})
const undownloadedCount = computed(() => chapters.value.length - downloadedCount.value)
const selectedCount = computed(() => selectedChapters.value.length)
const allVisibleSelected = computed(
  () =>
    visibleChapters.value.length > 0 &&
    visibleChapters.value.every((chapter) => selectedChapters.value.includes(chapter.key)),
)
const firstChapter = computed(() => ordered.value[0] ?? null)
const title = computed(() => detail.value?.title || selectedWork.value?.title || props.work.title)
const author = computed(() => detail.value?.author || selectedWork.value?.author || props.work.author)
const status = computed(() => detail.value?.status || '')
const sourceLabel = computed(() => props.source?.name || props.sourceName)
const sourceLanguage = computed(() => props.source?.language || '')
const sourceExtension = computed(() => props.identity?.extensionName || '')
const workKey = computed(() => selectedWork.value?.workKey ?? props.work.workKey)
const favorite = computed(() => favorites.isFavorite(props.sourceId, workKey.value))
const favoritePending = computed(() => favorites.isPending(props.sourceId, workKey.value))
const favoriteItem = computed(() =>
  favorites.items.find((item) => item.sourceId === props.sourceId && item.workKey === workKey.value),
)
const trackingSaving = ref(false)
const seenRequested = ref(false)

watch(
  () => favoriteItem.value?.newChapters ?? 0,
  (count) => {
    if (count <= 0 || !favoriteItem.value || seenRequested.value) return
    seenRequested.value = true
    void favorites.seen(props.sourceId, workKey.value)
  },
  { immediate: true },
)

async function toggleTracking() {
  if (!favoriteItem.value || trackingSaving.value) return
  trackingSaving.value = true
  await favorites.saveTracking(props.sourceId, workKey.value, !favoriteItem.value.autoDownload)
  trackingSaving.value = false
}
const readerLink = computed(() => {
  const chapter = firstChapter.value
  if (!chapter) return null
  return {
    name: 'reader-online',
    query: { source: props.sourceId, work: workKey.value, chapter: chapter.key },
  }
})

function toggleFavorite() {
  void favorites.toggle({
    sourceId: props.sourceId,
    workKey: workKey.value,
    title: title.value || workKey.value,
    author: author.value,
    cover: props.work.cover || '',
    sourceName: sourceLabel.value,
  })
}

function toggleAllVisible() {
  const keys = visibleChapters.value.map((chapter) => chapter.key)
  if (!keys.length) return
  if (allVisibleSelected.value) {
    selectedChapters.value = selectedChapters.value.filter((key) => !keys.includes(key))
    return
  }
  selectedChapters.value = [...new Set([...selectedChapters.value, ...keys])]
}

function clearSelection() {
  selectedChapters.value = []
}

function clearChapterFilters() {
  chapterQuery.value = ''
  chapterFilter.value = 'all'
}

function readChapter(chapter: OnlineChapter) {
  if (!props.sourceId || !workKey.value) return
  void router.push({
    name: 'reader-online',
    query: { source: props.sourceId, work: workKey.value, chapter: chapter.key },
  })
}

function openChapter(chapter: OnlineChapter) {
  const chapterID = chapterImports.value[chapter.key]
  if (chapterID) {
    void router.push(`/reader/${encodeURIComponent(chapterID)}`)
    return
  }
  readChapter(chapter)
}

function openInBrowser(chapter: OnlineChapter) {
  const target = router.resolve({
    name: 'reader-online',
    query: { source: props.sourceId, work: workKey.value, chapter: chapter.key },
  })
  window.open(target.href, '_blank', 'noopener,noreferrer')
}
</script>

<template>
  <article class="work-stage" data-testid="online-detail">
    <div class="work-back-row">
      <button class="work-back" data-testid="work-stage-back" @click="emit('close')">
        <ManagementIcon name="back" :size="15" />返回
      </button>
      <span class="work-crumb">
        {{ sourceLabel }}<template v-if="sourceLanguage"> · {{ sourceLanguage }}</template>
      </span>
    </div>

    <div class="work-layout">
      <aside class="work-side">
        <div class="work-cover">
          <ManagementImage :src="onlineCoverUrl(sourceId, work.cover)" :alt="title" />
        </div>

        <div class="work-source-line">
          <IdentityTile :name="sourceLabel" :url="identity?.iconUrl" :size="24" />
          <span>{{ sourceLabel }}</span>
          <span v-if="sourceExtension && sourceExtension !== sourceLabel" class="work-faint">{{
            sourceExtension
          }}</span>
        </div>

        <div class="work-actions">
          <button
            type="button"
            class="mw-button work-action"
            :class="{ 'is-favorite': favorite }"
            :aria-pressed="favorite"
            :disabled="favoritePending"
            data-testid="online-work-favorite"
            @click="toggleFavorite()"
          >
            <ManagementIcon name="heart" :size="15" />{{ favorite ? '已收藏' : '收藏' }}
          </button>
          <RouterLink
            v-if="readerLink"
            :to="readerLink"
            class="mw-button mw-button-primary work-action"
            data-testid="online-start"
          >
            <ManagementIcon name="book" :size="16" />开始阅读
          </RouterLink>
          <span v-else class="mw-button work-action is-disabled" aria-disabled="true">
            <ManagementIcon name="book" :size="16" />暂无章节
          </span>
        </div>

        <label v-if="favoriteItem" class="work-tracking">
          <input
            type="checkbox"
            :checked="favoriteItem.autoDownload"
            :disabled="trackingSaving"
            data-testid="online-favorite-auto-download"
            @change="toggleTracking()"
          />
          自动下载新章节
        </label>
        <p v-if="favoriteItem?.lastError" class="work-tracking-note is-error" role="alert">
          {{ favoriteItem.lastError }}
        </p>
        <p v-else-if="favoriteItem?.lastCheckedAt" class="work-tracking-note">
          <template v-if="favoriteItem.newChapters">新章节 {{ favoriteItem.newChapters }} · </template>
          上次检查 {{ favoriteItem.lastCheckedAt }}
        </p>
        <RouterLink v-if="favoriteItem?.autoDownload" to="/manage/timers" class="work-tracking-note">
          定时器设置
        </RouterLink>

        <p v-if="activeBinding" class="work-binding" data-testid="online-binding">
          <RouterLink :to="`/comic/${encodeURIComponent(activeBinding.comicId)}`">
            已绑定到本地作品：{{ activeBinding.title }}
          </RouterLink>
        </p>
        <p v-else-if="bindingError" class="work-muted" data-testid="online-binding-error">{{ bindingError }}</p>

        <template v-if="detail?.description">
          <p ref="descriptionEl" class="work-description" :class="{ collapsed: !expanded }">
            {{ detail.description }}
          </p>
          <button
            v-if="descriptionLong"
            type="button"
            class="work-expand"
            :aria-expanded="expanded"
            @click="expanded = !expanded"
          >
            {{ expanded ? '收起简介' : '展开简介' }}<ManagementIcon name="down" :size="13" />
          </button>
        </template>

        <div v-if="genres.length" class="work-genres">
          <span v-for="genre in genres" :key="genre">{{ genre }}</span>
        </div>
      </aside>

      <div class="work-main">
        <header class="work-title">
          <h2>{{ title }}</h2>
          <p class="work-byline">
            <template v-if="author">{{ author }}</template>
            <template v-if="author && status"> · </template>
            <template v-if="status">{{ status }}</template>
            <template v-if="(author || status) && chapters.length"> · </template>
            <template v-if="chapters.length">{{ chapters.length }} 章</template>
            <template v-if="chapters.length"> · 已下载 {{ downloadedCount }}</template>
          </p>
        </header>

        <p v-if="detailLoading" class="mw-loading" role="status">正在读取作品与章节…</p>
        <p v-else-if="detailError" class="mw-error" role="alert">
          {{ detailError }}<button class="mw-button" @click="retryDetail()">重试</button>
        </p>

        <section class="work-chapters" aria-label="在线章节目录">
          <header class="work-chapters-head">
            <h2>
              章节目录 <span>{{ chapters.length }}</span>
            </h2>
            <span class="work-chapter-summary"
              >已下载 {{ downloadedCount }} · 未下载 {{ undownloadedCount }} · 已读 {{ readCount }} · 书签
              {{ bookmarkedCount }}</span
            >
          </header>

          <div class="work-toolbar-sticky">
            <div class="work-toolbar">
              <div class="work-toolbar-row">
                <AppSearch
                  v-model="chapterQuery"
                  label="搜索章节"
                  placeholder="搜索章节名称"
                  data-testid="work-chapter-search"
                />
                <div class="work-status-filter" role="tablist" aria-label="章节下载状态">
                  <button
                    type="button"
                    :class="{ 'is-active': chapterFilter === 'all' }"
                    :aria-selected="chapterFilter === 'all'"
                    data-testid="chapter-filter-all"
                    @click="chapterFilter = 'all'"
                  >
                    全部 {{ chapters.length }}
                  </button>
                  <button
                    type="button"
                    :class="{ 'is-active': chapterFilter === 'undownloaded' }"
                    :aria-selected="chapterFilter === 'undownloaded'"
                    data-testid="chapter-filter-undownloaded"
                    @click="chapterFilter = 'undownloaded'"
                  >
                    未下载 {{ undownloadedCount }}
                  </button>
                  <button
                    type="button"
                    :class="{ 'is-active': chapterFilter === 'downloaded' }"
                    :aria-selected="chapterFilter === 'downloaded'"
                    data-testid="chapter-filter-downloaded"
                    @click="chapterFilter = 'downloaded'"
                  >
                    已下载 {{ downloadedCount }}
                  </button>
                </div>
                <button class="mw-button" data-testid="work-chapter-sort" @click="reverse = !reverse">
                  <ManagementIcon name="down" :size="14" />{{ reverse ? '最新在前' : '最早在前' }}
                </button>
              </div>
              <div class="work-toolbar-row work-toolbar-actions">
                <button class="mw-button" :disabled="!visibleChapters.length" @click="toggleAllVisible()">
                  {{ allVisibleSelected ? '取消全选' : '全选' }}
                </button>
                <button v-if="selectedCount" class="mw-button" @click="clearSelection()">清空选择</button>
                <span class="work-toolbar-count">{{ visibleChapters.length }} 章</span>
                <span class="work-toolbar-selected">已选 {{ selectedCount }}</span>
                <button
                  class="mw-button work-download"
                  :disabled="!selectedCount || downloading"
                  data-testid="online-download"
                  @click="downloadSelected()"
                >
                  {{ downloading ? '正在保存…' : '下载到书库' }}
                </button>
                <button
                  class="mw-button work-download-all"
                  :disabled="!importsLoaded || !undownloadedChapters.length || downloading"
                  data-testid="online-download-undownloaded"
                  @click="downloadUndownloaded()"
                >
                  下载全部未下载 ({{ undownloadedChapters.length }})
                </button>
              </div>
            </div>
            <p v-if="importsLoading" class="work-muted" role="status">正在读取章节状态…</p>
            <p v-else-if="importsError" class="mw-error" role="alert">
              {{ importsError }}
              <button class="mw-button" @click="retryImports()">重试状态</button>
            </p>
            <p v-if="statesLoading" class="work-muted" role="status">正在读取已读与书签…</p>
            <p v-else-if="statesError" class="mw-error" role="alert">
              {{ statesError }}
              <button class="mw-button" @click="retryStates()">重试已读与书签</button>
            </p>
            <p v-if="stateNotice" class="work-muted" role="status">{{ stateNotice }}</p>
            <p v-if="downloading" class="mw-muted" role="status" data-testid="online-download-progress">
              正在提交 {{ downloadProgress.done }} / {{ downloadProgress.total }}
            </p>
            <p v-if="downloadNotice" class="mw-muted" role="status" data-testid="online-download-notice">
              {{ downloadNotice }}
              <RouterLink v-if="submittedTaskId" class="work-task-link" to="/manage/tasks">查看任务</RouterLink>
            </p>
            <p v-if="downloadError" class="mw-error" role="alert" data-testid="online-download-error">
              {{ downloadError }}
            </p>
          </div>

          <section v-if="downloadQueue.length" class="online-download-queue" data-testid="download-queue">
            <header class="online-download-queue-head">
              <h3>下载队列</h3>
              <span class="mw-muted">{{ downloadQueue.length }} 章</span>
            </header>
            <ul class="online-download-queue-list">
              <li
                v-for="item in downloadQueue"
                :key="item.chapterKey"
                :data-testid="`download-task-${item.chapterKey}`"
              >
                <span class="online-download-queue-title">{{ item.title || item.chapterKey }}</span>
                <span class="online-download-queue-state">{{ queueStateLabel(item.state) }}</span>
                <progress
                  v-if="item.state.totalCount"
                  class="online-download-queue-progress"
                  :value="item.state.completedCount"
                  :max="item.state.totalCount"
                />
                <button
                  v-if="item.state.status === 'queued' || item.state.status === 'running'"
                  type="button"
                  class="mw-button"
                  :data-testid="`pause-task-${item.chapterKey}`"
                  @click="pauseTask(item.chapterKey)"
                >
                  暂停
                </button>
                <button
                  v-if="item.state.status === 'cancelled' || item.state.status === 'failed'"
                  type="button"
                  class="mw-button"
                  :data-testid="`resume-task-${item.chapterKey}`"
                  @click="resumeTask(item.chapterKey)"
                >
                  继续
                </button>
              </li>
            </ul>
          </section>

          <RecycleScroller
            v-if="visibleChapters.length"
            class="work-chapter-list"
            :items="visibleChapters"
            :item-size="52"
            key-field="key"
            page-mode
            data-testid="online-chapters"
          >
            <template #default="{ item }">
              <OnlineChapterRow
                :chapter="item"
                :position="item.position"
                :selected="selectedChapters.includes(item.key)"
                :imported="chapterImports[item.key]"
                :pending="pendingImports.has(item.key)"
                :task-state="taskStates[item.key]"
                :status-pending="importsLoading"
                :read="chapterStates[item.key]?.read ?? false"
                :bookmarked="chapterStates[item.key]?.bookmarked ?? false"
                @toggle="toggleChapter"
                @status="loadChapterStatus"
                @open="openChapter"
                @toggle-read="toggleRead($event.key)"
                @toggle-bookmark="toggleBookmarked($event.key)"
                @mark-previous-read="markPreviousRead($event.key)"
                @download="downloadChapter($event.key)"
                @open-in-browser="openInBrowser"
              />
            </template>
          </RecycleScroller>

          <div v-else-if="!detailLoading" class="mw-empty work-chapter-empty">
            <ManagementIcon name="search" :size="22" />
            <h2>{{ chapters.length ? '没有匹配的章节' : '作品暂无章节' }}</h2>
            <p>{{ chapters.length ? '试试其他章节名称，或切换下载状态。' : '来源没有返回章节内容。' }}</p>
            <button v-if="chapters.length" class="mw-button" @click="clearChapterFilters()">清除筛选</button>
          </div>
        </section>
      </div>
    </div>

    <AppDialog :open="targetPickerOpen" title="保存到书库" @close="closeTargetPicker()">
      <ImportTargetPicker
        :mode="targetMode"
        :keyword="targetKeyword"
        :results="targetResults"
        :selected="targetSelected"
        :searching="targetSearching"
        :error="targetError"
        @update:mode="chooseTargetMode"
        @update:keyword="targetKeyword = $event"
        @search="searchTargets()"
        @select="selectTarget($event)"
        @confirm="confirmTarget()"
        @cancel="closeTargetPicker()"
      />
    </AppDialog>
  </article>
</template>

<style scoped>
.work-stage {
  width: min(1120px, 100%);
  margin-inline: auto;
  padding: 2px 0 72px;
}
.work-back-row {
  display: flex;
  align-items: baseline;
  gap: 14px;
  margin-bottom: 14px;
}
.work-back {
  display: inline-flex;
  align-items: center;
  gap: 6px;
  padding: 0;
  border: 0;
  background: none;
  color: var(--atlas-muted);
  font: inherit;
  font-size: 12px;
  cursor: pointer;
}
.work-back:hover {
  color: var(--atlas-text);
}
.work-back:focus-visible {
  outline: 2px solid var(--atlas-control-focus);
  outline-offset: 2px;
  border-radius: 4px;
}
.work-crumb {
  color: var(--atlas-faint);
  font-size: 11px;
}
.work-layout {
  display: grid;
  grid-template-columns: 300px minmax(0, 1fr);
  align-items: start;
  column-gap: clamp(32px, 4vw, 58px);
}
.work-side {
  position: sticky;
  top: calc(var(--mw-appbar-height) + 16px);
  display: flex;
  flex-direction: column;
  max-height: calc(100dvh - var(--mw-appbar-height) - 32px);
  overflow-y: auto;
  padding-right: 4px;
  scrollbar-width: thin;
}
.work-cover {
  width: 100%;
  aspect-ratio: 2 / 3;
  overflow: hidden;
  border: 1px solid var(--atlas-line);
  border-radius: var(--atlas-radius-cover);
  background: var(--atlas-surface);
}
.work-cover :deep(img),
.work-cover :deep(.mw-image-empty) {
  display: block;
  width: 100%;
  height: 100%;
  object-fit: cover;
}
.work-source-line {
  display: flex;
  flex-wrap: wrap;
  align-items: center;
  gap: 8px;
  margin-top: 14px;
  color: var(--atlas-muted);
  font-size: 12px;
}
.work-faint {
  color: var(--atlas-faint);
  font-size: 11px;
}
.work-actions {
  display: grid;
  gap: 8px;
  margin-top: 14px;
}
.work-action {
  width: 100%;
  min-height: 42px;
}
.work-action.is-favorite {
  border-color: var(--atlas-accent);
  background: var(--atlas-accent-soft);
  color: var(--atlas-accent);
}
.work-action.is-favorite :deep(svg) {
  fill: currentColor;
}
.work-action.is-disabled {
  border: 1px solid var(--atlas-line);
  background: var(--atlas-surface);
  color: var(--atlas-faint);
  cursor: default;
}
.work-binding {
  margin: 12px 0 0;
  color: var(--atlas-accent);
  font-size: 12px;
}
.work-binding a {
  color: var(--atlas-accent);
}
.work-description {
  margin: 16px 0 0;
  color: var(--atlas-muted);
  font-size: 12px;
  line-height: 1.8;
  white-space: pre-line;
}
.work-description.collapsed {
  display: -webkit-box;
  -webkit-line-clamp: 5;
  -webkit-box-orient: vertical;
  overflow: hidden;
}
.work-expand {
  display: inline-flex;
  align-items: center;
  gap: 4px;
  align-self: flex-start;
  margin-top: 3px;
  padding: 0;
  border: 0;
  background: none;
  color: var(--atlas-faint);
  font: inherit;
  font-size: 11px;
  cursor: pointer;
}
.work-expand:hover {
  color: var(--atlas-text);
}
.work-genres {
  display: flex;
  flex-wrap: wrap;
  gap: 6px;
  margin-top: 14px;
}
.work-genres span {
  padding: 2px 8px;
  border: 1px solid var(--atlas-line);
  border-radius: 4px;
  color: var(--atlas-muted);
  font-size: 11px;
}
.work-main {
  min-width: 0;
}
.work-title h2 {
  margin: 0;
  font-size: clamp(28px, 3vw, 34px);
  font-weight: 700;
  letter-spacing: -0.025em;
  line-height: 1.25;
  overflow-wrap: anywhere;
}
.work-byline {
  margin: 9px 0 0;
  color: var(--atlas-muted);
  font-size: 12px;
}
.work-muted {
  color: var(--atlas-muted);
  font-size: 12px;
}
.work-chapters {
  margin-top: 22px;
}
.work-chapters-head {
  display: flex;
  flex-wrap: wrap;
  align-items: baseline;
  justify-content: space-between;
  gap: 8px 14px;
  margin-bottom: 10px;
}
.work-chapters-head h2 {
  margin: 0;
  font-size: 18px;
  font-weight: 600;
}
.work-chapters-head h2 span {
  margin-left: 7px;
  color: var(--atlas-faint);
  font-size: 12px;
  font-weight: 400;
  font-variant-numeric: tabular-nums;
}
.work-chapter-summary {
  color: var(--atlas-faint);
  font-size: 11px;
  font-variant-numeric: tabular-nums;
}
.work-toolbar-sticky {
  position: sticky;
  top: var(--mw-appbar-height);
  z-index: 6;
  padding-top: 2px;
  background: var(--mw-canvas);
}
.work-toolbar-sticky > p {
  margin: 0;
  padding: 4px 0 6px;
  font-size: 11px;
}
.work-toolbar {
  display: flex;
  flex-direction: column;
  gap: 8px;
  padding: 8px 0;
  border-top: 1px solid var(--atlas-line);
  border-bottom: 1px solid var(--atlas-line);
}
.work-toolbar-row {
  display: flex;
  flex-wrap: wrap;
  align-items: center;
  gap: 8px;
}
.work-toolbar :deep(.atlas-search) {
  flex: 1 1 200px;
  max-width: 300px;
}
.work-toolbar .mw-button {
  min-height: 32px;
  padding: 5px 10px;
  font-size: 12px;
}
.work-status-filter {
  display: inline-flex;
  gap: 2px;
  padding: 3px;
  border: 1px solid var(--atlas-control-border);
  border-radius: 8px;
  background: var(--atlas-control-fill);
}
.work-status-filter button {
  min-height: 26px;
  padding: 0 9px;
  border: 1px solid transparent;
  border-radius: 6px;
  background: transparent;
  color: var(--atlas-muted);
  font: inherit;
  font-size: 11px;
  font-variant-numeric: tabular-nums;
}
.work-status-filter button:hover {
  color: var(--atlas-text);
}
.work-status-filter button.is-active {
  border-color: var(--atlas-control-border-hover);
  background: var(--atlas-selected);
  color: var(--atlas-text);
  font-weight: 600;
}
.work-status-filter button:focus-visible {
  outline: 2px solid var(--atlas-control-focus);
  outline-offset: 2px;
}
.work-toolbar-count,
.work-toolbar-selected {
  color: var(--atlas-faint);
  font-size: 11px;
  font-variant-numeric: tabular-nums;
}
.work-toolbar-actions .work-download {
  margin-left: auto;
}
.work-download-all {
  color: var(--atlas-muted);
}
.work-download-all:disabled {
  border-color: var(--atlas-line);
  background: var(--atlas-surface);
  color: var(--atlas-faint);
}
.work-task-link {
  margin-left: 6px;
  color: var(--atlas-accent);
}
.work-chapter-list {
  margin-top: 4px;
}
.work-chapter-empty {
  margin-top: 24px;
}
@media (max-width: 899px) {
  .work-layout {
    grid-template-columns: 1fr;
    row-gap: 26px;
  }
  .work-side {
    position: static;
    max-height: none;
    overflow: visible;
    padding-right: 0;
  }
  .work-cover {
    width: min(160px, 46vw);
  }
  .work-title h2 {
    font-size: 26px;
  }
  .work-toolbar-sticky {
    position: static;
  }
  .work-toolbar-actions .work-download {
    margin-left: 0;
  }
}
.work-tracking {
  display: flex;
  align-items: center;
  gap: 8px;
  margin-top: 10px;
  color: var(--atlas-muted);
  font-size: 12px;
  cursor: pointer;
}
.work-tracking input {
  width: 15px;
  height: 15px;
  accent-color: var(--atlas-accent);
}
.work-tracking-note {
  margin: 8px 0 0;
  color: var(--atlas-faint);
  font-size: 11px;
}
.work-tracking-note.is-error {
  color: var(--atlas-warning);
}
@media (max-width: 760px) {
  .work-tracking {
    margin-top: 8px;
  }
}
.online-download-queue {
  margin: 14px 0 4px;
  padding: 12px 14px;
  border: 1px solid rgba(127, 127, 127, 0.25);
  border-radius: 12px;
  background: rgba(127, 127, 127, 0.06);
}
.online-download-queue-head {
  display: flex;
  align-items: baseline;
  justify-content: space-between;
  gap: 10px;
  margin-bottom: 8px;
}
.online-download-queue-head h3 {
  margin: 0;
  font-size: 14px;
}
.online-download-queue-list {
  display: grid;
  gap: 8px;
  margin: 0;
  padding: 0;
  list-style: none;
}
.online-download-queue-list li {
  display: flex;
  align-items: center;
  gap: 10px;
  flex-wrap: wrap;
}
.online-download-queue-title {
  min-width: 120px;
  flex: 1;
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}
.online-download-queue-state {
  color: var(--atlas-muted);
  font-size: 12px;
}
.online-download-queue-progress {
  width: 120px;
  height: 6px;
  accent-color: var(--atlas-accent);
}
</style>
