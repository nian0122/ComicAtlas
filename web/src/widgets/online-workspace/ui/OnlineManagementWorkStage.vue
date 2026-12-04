<script setup lang="ts">
import { computed, nextTick, ref, watch } from 'vue'
import { RouterLink } from 'vue-router'
import { RecycleScroller } from 'vue-virtual-scroller'
import type { OnlineChapter, OnlineMangaSummary } from '@/entities/online-source'
import { useOnlineFavorites } from '@/entities/online-favorite'
import { ManagementPagedFeed } from '@/shared/ui/pagination'
import { AppDialog } from '@/shared/ui/dialog'
import { AppSearch } from '@/shared/ui/search'
import { AppSelect, type AppSelectOption } from '@/shared/ui/select'
import { ManagementIcon } from '@/shared/ui/management'
import ImportTargetPicker from './ImportTargetPicker.vue'
import OnlineChapterCard from './OnlineChapterCard.vue'
import { useChapterNavigation } from '../model/chapter-navigation'
import { MAX_SELECTED_CHAPTERS, type WorkDetailModel } from '../model/use-work-detail'
import type { DownloadTaskState } from '../model/use-work-downloads'

const props = defineProps<{
  sourceId: string
  work: OnlineMangaSummary
  model: WorkDetailModel
}>()

const {
  selectedWork,
  chapters,
  detailLoading,
  detailError,
  selectedChapters,
  inspectedChapterKey,
  chapterImports,
  pendingImports,
  chapterStates,
  importsLoading,
  importsError,
  statesLoading,
  statesError,
  stateNotice,
  downloadedCount,
  readCount,
  bookmarkedCount,
  downloading,
  downloadProgress,
  downloadNotice,
  downloadError,
  submittedTaskId,
  taskStates,
  downloadQueue,
  batchConfirmOpen,
  batchConfirmCount,
  batchConfirmTarget,
  targetPickerOpen,
  targetMode,
  targetKeyword,
  targetResults,
  targetSelected,
  targetSearching,
  targetError,
  openWork,
  retryDetail,
  retryImports,
  retryStates,
  toggleChapter,
  inspectChapter,
  loadChapterStatus,
  toggleRead,
  toggleBookmarked,
  pendingMarkRead,
  requestMarkPreviousRead,
  confirmMarkPreviousRead,
  cancelMarkPreviousRead,
  downloadChapter,
  confirmPendingBatch,
  cancelPendingBatch,
  pauseTask,
  resumeTask,
  chooseTargetMode,
  searchTargets,
  selectTarget,
  confirmTarget,
  closeTargetPicker,
} = props.model
const favorites = useOnlineFavorites()
const { openChapter, openInBrowser } = useChapterNavigation()

const workKey = computed(() => selectedWork.value?.workKey ?? props.work.workKey)
const favoriteItem = computed(() =>
  favorites.items.find((item) => item.sourceId === props.sourceId && item.workKey === workKey.value),
)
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

watch(
  [() => props.sourceId, () => props.work.workKey],
  ([sourceId, workKeyValue]) => {
    if (sourceId && workKeyValue) void openWork(sourceId, props.work)
  },
  { immediate: true },
)

const selectionMode = ref(false)
const choosing = computed(() => selectionMode.value || selectedChapters.value.length > 0)
const chapterQuery = ref('')
const chapterFilter = ref<'all' | 'undownloaded' | 'downloaded'>('all')
const sort = ref<'earliest' | 'latest'>('earliest')
const sortOptions: AppSelectOption[] = [
  { value: 'earliest', label: '最早在前' },
  { value: 'latest', label: '最新在前' },
]

const ordered = computed(() => chapters.value.map((chapter, index) => ({ ...chapter, position: index + 1 })))
const visibleChapters = computed(() => {
  const keyword = chapterQuery.value.trim().toLocaleLowerCase()
  const filtered = ordered.value.filter((chapter) => {
    if (chapterFilter.value === 'downloaded' && !chapterImports.value[chapter.key]) return false
    if (chapterFilter.value === 'undownloaded' && chapterImports.value[chapter.key]) return false
    return keyword ? `${chapter.position} ${chapter.title}`.toLocaleLowerCase().includes(keyword) : true
  })
  return sort.value === 'latest' ? [...filtered].reverse() : filtered
})
const undownloadedCount = computed(() => chapters.value.length - downloadedCount.value)
const selectedCount = computed(() => selectedChapters.value.length)
const selectionLimit = MAX_SELECTED_CHAPTERS
const selectableChapters = computed(() =>
  visibleChapters.value.filter(
    (chapter) =>
      !chapterImports.value[chapter.key] && !pendingImports.value.has(chapter.key) && !taskStates.value[chapter.key],
  ),
)
const allVisibleSelected = computed(
  () =>
    selectableChapters.value.length > 0 &&
    selectableChapters.value.every((chapter) => selectedChapters.value.includes(chapter.key)),
)
const someVisibleSelected = computed(
  () =>
    !allVisibleSelected.value &&
    selectableChapters.value.some((chapter) => selectedChapters.value.includes(chapter.key)),
)
const queueHeight = computed(() => `${Math.min(downloadQueue.value.length, 7) * 44}px`)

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

function toggleAllVisible() {
  const keys = selectableChapters.value.map((chapter) => chapter.key)
  if (!keys.length) return
  if (allVisibleSelected.value) {
    selectedChapters.value = selectedChapters.value.filter((key) => !keys.includes(key))
    return
  }
  const merged = [...new Set([...selectedChapters.value, ...keys])]
  if (merged.length > MAX_SELECTED_CHAPTERS) {
    selectedChapters.value = merged.slice(0, MAX_SELECTED_CHAPTERS)
    stateNotice.value = `一次最多选择 ${MAX_SELECTED_CHAPTERS} 章`
    return
  }
  selectedChapters.value = merged
}

function onStatusKey(event: KeyboardEvent) {
  const order = ['all', 'undownloaded', 'downloaded'] as const
  const current = order.indexOf(chapterFilter.value)
  let next = -1
  if (event.key === 'ArrowRight') next = (current + 1) % order.length
  else if (event.key === 'ArrowLeft') next = (current + order.length - 1) % order.length
  else if (event.key === 'Home') next = 0
  else if (event.key === 'End') next = order.length - 1
  if (next < 0) return
  event.preventDefault()
  chapterFilter.value = order[next]!
  void nextTick(() => document.getElementById(`chapter-filter-${order[next]}-tab`)?.focus())
}

function confirmBatch() {
  void confirmPendingBatch()
}

function clearSelection() {
  selectionMode.value = false
  selectedChapters.value = []
}

function clearChapterFilters() {
  chapterQuery.value = ''
  chapterFilter.value = 'all'
}

function openRow(chapter: OnlineChapter) {
  openChapter(chapter, props.sourceId, workKey.value, chapterImports.value)
}

function browserOpenRow(chapter: OnlineChapter) {
  openInBrowser(chapter, props.sourceId, workKey.value)
}
</script>

<template>
  <article class="work-stage" data-testid="online-detail">
    <div v-if="detailLoading" class="mw-loading" role="status">
      <ManagementIcon name="loading" class="mw-spin" />正在读取作品与章节…
    </div>
    <p v-else-if="detailError" class="mw-error" role="alert">
      {{ detailError }}<button class="mw-button" @click="retryDetail()">重试</button>
    </p>

    <div class="work-toolbar-sticky">
      <div class="work-toolbar" role="toolbar" aria-label="章节整理">
        <template v-if="choosing">
          <div class="work-selection" role="group" aria-label="选择范围">
            <label class="work-select-all">
              <input
                type="checkbox"
                :checked="allVisibleSelected"
                :indeterminate="someVisibleSelected"
                :disabled="!selectableChapters.length"
                @change="toggleAllVisible()"
              />全选
            </label>
            <strong class="work-selected-count" aria-live="polite"
              >已选 {{ selectedCount }} / {{ selectionLimit }}</strong
            >
            <button class="mw-button" @click="clearSelection()">退出选择</button>
          </div>
        </template>

        <template v-else>
          <button class="mw-button" @click="selectionMode = true">
            <ManagementIcon name="check" :size="15" />选择章节
          </button>
          <AppSearch
            v-model="chapterQuery"
            class="work-chapter-search"
            label="搜索章节"
            placeholder="搜索章节名称"
            data-testid="work-chapter-search"
          />
          <div class="work-status-filter" role="tablist" aria-label="章节下载状态" @keydown="onStatusKey">
            <button
              id="chapter-filter-all-tab"
              type="button"
              role="tab"
              :class="{ 'is-active': chapterFilter === 'all' }"
              :aria-selected="chapterFilter === 'all'"
              aria-controls="work-chapter-panel"
              :tabindex="chapterFilter === 'all' ? 0 : -1"
              data-testid="chapter-filter-all"
              @click="chapterFilter = 'all'"
            >
              全部 {{ chapters.length }}
            </button>
            <button
              id="chapter-filter-undownloaded-tab"
              type="button"
              role="tab"
              :class="{ 'is-active': chapterFilter === 'undownloaded' }"
              :aria-selected="chapterFilter === 'undownloaded'"
              aria-controls="work-chapter-panel"
              :tabindex="chapterFilter === 'undownloaded' ? 0 : -1"
              data-testid="chapter-filter-undownloaded"
              @click="chapterFilter = 'undownloaded'"
            >
              未下载 {{ undownloadedCount }}
            </button>
            <button
              id="chapter-filter-downloaded-tab"
              type="button"
              role="tab"
              :class="{ 'is-active': chapterFilter === 'downloaded' }"
              :aria-selected="chapterFilter === 'downloaded'"
              aria-controls="work-chapter-panel"
              :tabindex="chapterFilter === 'downloaded' ? 0 : -1"
              data-testid="chapter-filter-downloaded"
              @click="chapterFilter = 'downloaded'"
            >
              已下载 {{ downloadedCount }}
            </button>
          </div>
          <AppSelect
            :model-value="sort"
            :options="sortOptions"
            class="work-sort"
            label="章节排序"
            @update:model-value="sort = $event as 'earliest' | 'latest'"
          />
        </template>
      </div>

      <div class="work-toolbar-status">
        <p v-if="importsLoading" class="work-toolbar-note" role="status">正在读取章节状态…</p>
        <p v-else-if="importsError" class="mw-error" role="alert">
          {{ importsError }}<button class="mw-button" @click="retryImports()">重试状态</button>
        </p>
        <p v-if="statesLoading" class="work-toolbar-note" role="status">正在读取已读与书签…</p>
        <p v-else-if="statesError" class="mw-error" role="alert">
          {{ statesError }}<button class="mw-button" @click="retryStates()">重试已读与书签</button>
        </p>
        <p v-if="stateNotice" class="work-toolbar-note" role="status">{{ stateNotice }}</p>
        <p v-if="downloading" class="work-toolbar-note" role="status" data-testid="online-download-progress">
          正在提交 {{ downloadProgress.done }} / {{ downloadProgress.total }}
        </p>
        <p v-if="downloadNotice" class="work-toolbar-note" role="status" data-testid="online-download-notice">
          {{ downloadNotice }}
          <RouterLink v-if="submittedTaskId" class="work-task-link" to="/manage/tasks">查看任务</RouterLink>
        </p>
        <p v-if="downloadError" class="mw-error" role="alert" data-testid="online-download-error">
          {{ downloadError }}
        </p>
      </div>
    </div>

    <section v-if="downloadQueue.length" class="online-download-queue" data-testid="download-queue">
      <header class="online-download-queue-head">
        <h3>下载队列</h3>
        <span class="mw-muted">{{ downloadQueue.length }} 章</span>
      </header>
      <RecycleScroller
        class="online-download-queue-list"
        :items="downloadQueue"
        :item-size="44"
        key-field="chapterKey"
        :style="{ height: queueHeight }"
      >
        <template #default="{ item }">
          <div class="online-download-queue-row" :data-testid="`download-task-${item.chapterKey}`">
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
          </div>
        </template>
      </RecycleScroller>
    </section>

    <div id="work-chapter-panel" role="tabpanel" :aria-labelledby="`chapter-filter-${chapterFilter}-tab`">
      <ManagementPagedFeed
        v-if="visibleChapters.length"
        class="work-chapter-feed"
        :items="visibleChapters"
        :page="1"
        :total="visibleChapters.length"
        :page-size="50"
        :infinite="false"
        :pager="false"
        :loading="detailLoading"
        label="章节分页"
        data-testid="online-chapters"
      >
        <template #default="{ items }">
          <div class="mw-file-collection mw-file-grid" :class="{ 'mw-selection-mode': choosing }">
            <OnlineChapterCard
              v-for="item in items"
              :key="item.key"
              :source-id="sourceId"
              :work-key="workKey"
              :chapter="item"
              :position="item.position"
              :selected="selectedChapters.includes(item.key)"
              :inspected="inspectedChapterKey === item.key"
              :imported="chapterImports[item.key]"
              :pending="pendingImports.has(item.key)"
              :task-state="taskStates[item.key]"
              :status-pending="importsLoading"
              :read="chapterStates[item.key]?.read ?? false"
              :bookmarked="chapterStates[item.key]?.bookmarked ?? false"
              @toggle="toggleChapter"
              @inspect="inspectChapter($event.key)"
              @status="loadChapterStatus"
              @open="openRow($event)"
              @toggle-read="toggleRead($event.key)"
              @toggle-bookmark="toggleBookmarked($event.key)"
              @mark-previous-read="requestMarkPreviousRead($event.key)"
              @download="downloadChapter($event.key)"
              @open-in-browser="browserOpenRow($event)"
            />
          </div>
        </template>
      </ManagementPagedFeed>

      <div v-else-if="!detailLoading" class="mw-empty work-chapter-empty">
        <ManagementIcon name="search" :size="22" />
        <h2>{{ chapters.length ? '没有匹配的章节' : '作品暂无章节' }}</h2>
        <p>{{ chapters.length ? '试试其他章节名称，或切换下载状态。' : '来源没有返回章节内容。' }}</p>
        <button v-if="chapters.length" class="mw-button" @click="clearChapterFilters()">清除筛选</button>
      </div>

      <footer v-if="!detailLoading && !detailError && chapters.length" class="mw-pagination work-footer">
        <span
          >共 {{ chapters.length }} 章 · 已下载 {{ downloadedCount }} · 已读 {{ readCount }} · 书签
          {{ bookmarkedCount }} · 单击阅读，勾选后下载</span
        >
      </footer>
    </div>

    <AppDialog :open="batchConfirmOpen" title="保存到本地作品" @close="cancelPendingBatch()">
      <div class="work-batch-confirm" data-testid="online-batch-confirm">
        <p>
          将 <strong>{{ batchConfirmCount }}</strong> 章保存到《{{ batchConfirmTarget }}》。
        </p>
        <p class="mw-muted">任务可以暂停或取消；完成后章节会出现在本地作品。</p>
        <div class="work-batch-actions">
          <button class="mw-button" data-testid="online-batch-cancel" @click="cancelPendingBatch()">取消</button>
          <button
            class="mw-button mw-button-primary"
            data-testid="online-batch-submit"
            :disabled="downloading"
            @click="confirmBatch()"
          >
            开始下载
          </button>
        </div>
      </div>
    </AppDialog>

    <AppDialog :open="Boolean(pendingMarkRead)" title="标记为已读" @close="cancelMarkPreviousRead()">
      <div class="work-batch-confirm" data-testid="mark-read-confirm">
        <p>
          将把之前的 <strong>{{ pendingMarkRead?.count }}</strong> 章标记为已读。
        </p>
        <p class="mw-muted">已读状态会同步到来源，操作后可以逐章取消。</p>
        <div class="work-batch-actions">
          <button class="mw-button" data-testid="mark-read-cancel" @click="cancelMarkPreviousRead()">取消</button>
          <button class="mw-button mw-button-primary" data-testid="mark-read-submit" @click="confirmMarkPreviousRead()">
            标记为已读
          </button>
        </div>
      </div>
    </AppDialog>

    <AppDialog :open="targetPickerOpen" title="保存到本地作品" @close="closeTargetPicker()">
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
  min-width: 0;
  padding-bottom: 40px;
}
.work-toolbar-sticky {
  position: sticky;
  top: var(--mw-appbar-height);
  z-index: 6;
  padding: 10px 0 8px;
  border-bottom: 1px solid var(--atlas-line);
  background: var(--mw-canvas);
}
.work-toolbar {
  display: flex;
  flex-wrap: wrap;
  align-items: center;
  gap: 8px;
  min-height: var(--atlas-control-height);
}
.work-toolbar :deep(.work-chapter-search) {
  flex: 1 1 220px;
  max-width: 340px;
}
.work-status-filter {
  display: inline-flex;
  gap: 2px;
  padding: 3px;
  border: 1px solid var(--atlas-control-border);
  border-radius: var(--atlas-radius-control);
  background: var(--atlas-control-fill);
}
.work-status-filter button {
  min-height: 30px;
  padding: 0 10px;
  border: 1px solid transparent;
  border-radius: 4px;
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
.work-sort {
  max-width: 140px;
}
.work-toolbar-spacer {
  flex: 1;
}
.work-selection {
  display: flex;
  align-items: center;
  flex-wrap: wrap;
  gap: 12px;
  padding-right: 16px;
  border-right: 1px solid var(--atlas-line);
}
.work-select-all {
  display: inline-flex;
  align-items: center;
  gap: 7px;
  color: var(--atlas-muted);
  font-size: 12px;
  white-space: nowrap;
  cursor: pointer;
}
.work-select-all input {
  width: 16px;
  height: 16px;
  margin: 0;
  accent-color: var(--atlas-accent);
}
.work-selected-count {
  color: var(--atlas-text);
  font-size: 12px;
  font-weight: 500;
  font-variant-numeric: tabular-nums;
  white-space: nowrap;
}
.work-selection-actions {
  display: flex;
  align-items: center;
  flex-wrap: wrap;
  gap: 8px;
  margin-left: auto;
}
.work-toolbar-status {
  display: grid;
  gap: 4px;
  margin-top: 4px;
}
.work-toolbar-status > p {
  margin: 0;
  font-size: 11px;
}
.work-toolbar-status .mw-error {
  display: flex;
  align-items: center;
  gap: 8px;
  margin: 0;
}
.work-toolbar-note {
  color: var(--atlas-muted);
  line-height: 1.6;
}
.work-task-link {
  margin-left: 6px;
  color: var(--atlas-accent);
}
.work-chapter-feed {
  margin-top: 4px;
}
.work-chapter-empty {
  margin-top: 24px;
}
.work-footer {
  border-top: 1px solid var(--atlas-line);
  margin-top: 0;
}
.work-footer > span {
  color: var(--atlas-faint);
  font-size: 11px;
  font-variant-numeric: tabular-nums;
}
.online-download-queue {
  margin: 12px 0 4px;
  padding: 10px 14px;
  border: 1px solid var(--atlas-line);
  border-radius: var(--atlas-radius-control);
  background: var(--atlas-raised);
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
  font-size: 12px;
  font-weight: 600;
}
.online-download-queue-list {
  overflow-y: auto;
}
.online-download-queue-row {
  display: flex;
  align-items: center;
  gap: 10px;
  height: 44px;
  flex-wrap: nowrap;
}
.online-download-queue-title {
  min-width: 120px;
  flex: 1;
  overflow: hidden;
  font-size: 12px;
  text-overflow: ellipsis;
  white-space: nowrap;
}
.online-download-queue-state {
  color: var(--atlas-muted);
  font-size: 11px;
}
.online-download-queue-progress {
  width: 120px;
  height: 6px;
  accent-color: var(--atlas-accent);
}
@media (max-width: 900px) {
  .work-toolbar-sticky {
    position: static;
  }
  .work-selection {
    border-right: 0;
    padding-right: 0;
  }
  .work-status-filter {
    gap: 4px;
  }
  .work-status-filter button {
    min-height: 44px;
  }
}
@media (hover: none) {
  .work-status-filter {
    gap: 4px;
  }
  .work-status-filter button {
    min-height: 44px;
  }
}
.work-batch-confirm {
  display: grid;
  gap: 10px;
}
.work-batch-confirm p {
  margin: 0;
  color: var(--atlas-text);
  font-size: 13px;
  line-height: 1.6;
}
.work-batch-actions {
  display: flex;
  justify-content: flex-end;
  gap: 10px;
  margin-top: 8px;
}
</style>
