<script setup lang="ts">
import { computed, nextTick, onMounted, ref, watch } from 'vue'
import { RouterLink } from 'vue-router'
import { onlineCoverUrl } from '@/entities/online-source'
import { ManagementIcon, ManagementImage, formatDate } from '@/shared/ui/management'
import { useChapterNavigation } from '../model/chapter-navigation'
import type { WorkDetailModel } from '../model/use-work-detail'
import type { DownloadTaskState } from '../model/use-work-downloads'
import { useWorkFavorite } from '../model/use-work-favorite'

const props = defineProps<{
  model: WorkDetailModel
  sourceId: string
  sourceName: string
}>()
const emit = defineEmits<{ close: [] }>()

const {
  selectedWork,
  detail,
  chapters,
  detailLoading,
  detailError,
  chapterImports,
  pendingImports,
  chapterStates,
  inspectedChapterKey,
  downloadedCount,
  readCount,
  bookmarkedCount,
  genres,
  activeBinding,
  bindingError,
  stateNotice,
  retryDetail,
  toggleRead,
  toggleBookmarked,
  requestMarkPreviousRead,
  downloadChapter,
  clearInspection,
  taskStates,
} = props.model
const { openChapter, openInBrowser } = useChapterNavigation()
const { favorite, favoritePending, favoriteItem, toggle, toggleTracking, trackingSaving } = useWorkFavorite(
  props.model,
  () => props.sourceId,
  () => props.sourceName,
)

const title = computed(
  () => detail.value?.title || selectedWork.value?.title || selectedWork.value?.workKey || '在线作品',
)
const author = computed(() => detail.value?.author || selectedWork.value?.author || '')
const status = computed(() => detail.value?.status || '')
const workKey = computed(() => selectedWork.value?.workKey ?? '')
const coverUrl = computed(() =>
  selectedWork.value?.cover && props.sourceId ? onlineCoverUrl(props.sourceId, selectedWork.value.cover) : null,
)
const workMeta = computed(() => [props.sourceName, author.value, status.value].filter(Boolean).join(' · '))
const firstChapter = computed(() => chapters.value[0] ?? null)

const inspected = computed(() => chapters.value.find((chapter) => chapter.key === inspectedChapterKey.value) ?? null)
const inspectedPosition = computed(() =>
  inspected.value ? chapters.value.findIndex((chapter) => chapter.key === inspected.value?.key) + 1 : 0,
)
const inspectedImported = computed(() => (inspected.value ? chapterImports.value[inspected.value.key] : null))
const inspectedPending = computed(() => (inspected.value ? pendingImports.value.has(inspected.value.key) : false))
const inspectedRead = computed(() =>
  inspected.value ? Boolean(chapterStates.value[inspected.value.key]?.read) : false,
)
const inspectedBookmarked = computed(() =>
  inspected.value ? Boolean(chapterStates.value[inspected.value.key]?.bookmarked) : false,
)
const inspectedUploaded = computed(() => {
  const value = inspected.value?.uploadedAt
  if (!value) return ''
  return Number.isNaN(new Date(value).getTime()) ? '' : formatDate(value)
})
const inspectedTask = computed(() => (inspected.value ? taskStates.value[inspected.value.key] : undefined))
const inspectedDownloadLabel = computed(() => {
  if (inspectedImported.value) return '已下载'
  if (inspectedTask.value) return taskLabel(inspectedTask.value)
  if (inspectedPending.value) return '已提交'
  return '未下载'
})

function taskLabel(state: DownloadTaskState) {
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
      return '已提交'
  }
}

function readFirst() {
  if (firstChapter.value) openChapter(firstChapter.value, props.sourceId, workKey.value, chapterImports.value)
}

const heading = ref<HTMLElement>()
onMounted(() => heading.value?.focus())
watch(inspectedChapterKey, async () => {
  await nextTick()
  heading.value?.focus()
})

function readInspected() {
  if (inspected.value) openChapter(inspected.value, props.sourceId, workKey.value, chapterImports.value)
}

function openInspectedInBrowser() {
  if (inspected.value) openInBrowser(inspected.value, props.sourceId, workKey.value)
}
</script>

<template>
  <div id="online-work-inspector" class="online-inspector">
    <div class="online-inspector-head">
      <span>详细信息</span>
      <button
        type="button"
        class="mw-icon-button"
        aria-label="关闭详情面板"
        data-testid="online-inspector-close"
        @click="emit('close')"
      >
        <ManagementIcon name="close" :size="16" />
      </button>
    </div>

    <div class="online-inspector-body">
      <template v-if="inspected">
        <button type="button" class="online-inspector-back" @click="clearInspection()">
          <ManagementIcon name="back" :size="13" />作品资料
        </button>

        <header class="online-inspector-intro">
          <span class="online-inspector-kind">章节</span>
          <h2 ref="heading" tabindex="-1">{{ inspected.title || '未命名章节' }}</h2>
          <p class="online-inspector-meta">{{ title }} · 第 {{ inspectedPosition }} 章</p>
        </header>

        <div class="online-inspector-primary">
          <button class="mw-button mw-button-primary" data-testid="inspector-read" @click="readInspected()">
            <ManagementIcon name="book" :size="15" />从这里阅读
          </button>
          <button
            class="mw-button"
            :disabled="Boolean(inspectedImported) || inspectedPending"
            data-testid="inspector-download"
            @click="downloadChapter(inspected.key)"
          >
            <ManagementIcon name="download" :size="14" />{{
              inspectedImported ? '已下载' : inspectedPending ? '已提交' : '保存到本地作品'
            }}
          </button>
        </div>

        <section class="online-inspector-section" aria-label="章节状态">
          <h3>状态</h3>
          <dl class="online-inspector-facts">
            <div>
              <dt>下载</dt>
              <dd :class="{ 'is-success': inspectedImported, 'is-warning': inspectedTask && !inspectedImported }">
                {{ inspectedDownloadLabel }}
              </dd>
            </div>
            <div>
              <dt>已读</dt>
              <dd>{{ inspectedRead ? '是' : '否' }}</dd>
            </div>
            <div>
              <dt>书签</dt>
              <dd>{{ inspectedBookmarked ? '是' : '否' }}</dd>
            </div>
            <div v-if="inspectedUploaded">
              <dt>更新</dt>
              <dd>{{ inspectedUploaded }}</dd>
            </div>
          </dl>
        </section>

        <div class="online-inspector-actions">
          <button class="mw-button" @click="openInspectedInBrowser()">
            <ManagementIcon name="external" :size="14" />在浏览器打开
          </button>
          <button class="mw-button" @click="toggleBookmarked(inspected.key)">
            <ManagementIcon name="bookmark" :size="14" />{{ inspectedBookmarked ? '移除书签' : '添加书签' }}
          </button>
          <button class="mw-button" @click="toggleRead(inspected.key)">
            <ManagementIcon name="check" :size="14" />{{ inspectedRead ? '取消已读' : '标记为已读' }}
          </button>
          <button class="mw-button" :disabled="inspectedPosition <= 1" @click="requestMarkPreviousRead(inspected.key)">
            <ManagementIcon name="layers" :size="14" />之前全部标记为已读
          </button>
        </div>

        <p v-if="stateNotice" class="online-inspector-note" role="status">{{ stateNotice }}</p>
      </template>

      <template v-else>
        <div class="online-inspector-preview">
          <ManagementImage :src="coverUrl" :alt="title" />
        </div>

        <header class="online-inspector-intro">
          <span class="online-inspector-kind">在线作品</span>
          <h2 ref="heading" tabindex="-1">{{ title }}</h2>
          <p v-if="workMeta" class="online-inspector-meta">{{ workMeta }}</p>
        </header>

        <div class="online-inspector-primary">
          <button
            class="mw-button mw-button-primary"
            :disabled="!firstChapter"
            data-testid="inspector-start"
            @click="readFirst()"
          >
            <ManagementIcon name="book" :size="15" />{{ firstChapter ? '开始阅读' : '暂无章节' }}
          </button>
          <button
            class="mw-button"
            :class="{ 'is-favorite': favorite }"
            :aria-pressed="favorite"
            :disabled="favoritePending"
            data-testid="inspector-favorite"
            @click="toggle()"
          >
            <ManagementIcon name="heart" :size="15" />{{ favorite ? '已收藏' : '收藏' }}
          </button>
        </div>

        <p v-if="detailLoading" class="online-inspector-note" role="status">正在读取作品与章节…</p>
        <p v-else-if="detailError" class="online-inspector-error" role="alert">
          {{ detailError }}<button class="mw-button" @click="retryDetail()">重试</button>
        </p>

        <section class="online-inspector-section" aria-label="章节状态">
          <h3>章节状态</h3>
          <dl class="online-inspector-facts">
            <div>
              <dt>章节</dt>
              <dd>{{ chapters.length }}</dd>
            </div>
            <div>
              <dt>已下载</dt>
              <dd>{{ downloadedCount }}</dd>
            </div>
            <div>
              <dt>已读</dt>
              <dd>{{ readCount }}</dd>
            </div>
            <div>
              <dt>书签</dt>
              <dd>{{ bookmarkedCount }}</dd>
            </div>
          </dl>
        </section>

        <section v-if="favoriteItem" class="online-inspector-section" aria-label="追更">
          <h3>追更</h3>
          <label class="online-inspector-tracking">
            <input
              type="checkbox"
              :checked="favoriteItem.autoDownload"
              :disabled="trackingSaving"
              data-testid="online-favorite-auto-download"
              @change="toggleTracking()"
            />
            自动下载新章节
          </label>
          <p v-if="favoriteItem.lastError" class="online-inspector-error" role="alert">
            {{ favoriteItem.lastError }}
          </p>
          <p v-else-if="favoriteItem.lastCheckedAt" class="online-inspector-note">
            <template v-if="favoriteItem.newChapters">新章节 {{ favoriteItem.newChapters }} · </template>
            上次检查 {{ favoriteItem.lastCheckedAt }}
          </p>
          <RouterLink v-if="favoriteItem.autoDownload" to="/manage/timers" class="online-inspector-note">
            定时器设置
          </RouterLink>
        </section>

        <p v-if="activeBinding" class="online-inspector-binding" data-testid="online-binding">
          <RouterLink :to="`/comic/${encodeURIComponent(activeBinding.comicId)}`">
            已保存到《{{ activeBinding.title }}》
          </RouterLink>
        </p>
        <p v-else-if="bindingError" class="online-inspector-note" data-testid="online-binding-error">
          {{ bindingError }}
        </p>

        <section class="online-inspector-section" aria-label="作品简介">
          <h3>简介</h3>
          <p class="online-inspector-description">{{ detail?.description || '来源没有提供简介。' }}</p>
          <div v-if="genres.length" class="online-inspector-genres">
            <span v-for="genre in genres" :key="genre">{{ genre }}</span>
          </div>
        </section>
      </template>
    </div>
  </div>
</template>

<style scoped>
.online-inspector-head {
  position: sticky;
  top: 0;
  z-index: 1;
  display: flex;
  align-items: center;
  gap: var(--atlas-space-2);
  height: var(--mw-appbar-height);
  padding: 0 21px;
  border-bottom: 1px solid var(--atlas-line);
  background: var(--mw-panel);
  color: var(--atlas-muted);
  font-size: 12px;
}
.online-inspector-head .mw-icon-button {
  margin-left: auto;
}
.online-inspector-body {
  padding: 22px;
}
.online-inspector-preview {
  display: flex;
  align-items: center;
  justify-content: center;
  min-height: 150px;
  max-height: 240px;
  padding: 12px;
  border-radius: 6px;
  background: var(--mw-navigation-surface);
}
.online-inspector-preview :deep(img) {
  max-width: 100%;
  max-height: 210px;
  width: auto;
  border-radius: 4px;
  box-shadow: 3px 6px 12px var(--atlas-shadow);
}
.online-inspector-preview :deep(.mw-image-empty) {
  color: var(--atlas-faint);
}
.online-inspector-intro {
  margin-top: 16px;
}
.online-inspector-kind {
  display: block;
  color: var(--atlas-faint);
  font-size: 10px;
  letter-spacing: 0.1em;
}
.online-inspector-intro h2 {
  margin: 4px 0 6px;
  font-size: 16px;
  font-weight: 600;
  line-height: 1.5;
  overflow-wrap: anywhere;
}
.online-inspector-meta {
  margin: 0;
  color: var(--atlas-muted);
  font-size: 12px;
  line-height: 1.55;
  overflow-wrap: anywhere;
}
.online-inspector-primary {
  display: grid;
  gap: 8px;
  margin: 14px 0 4px;
}
.online-inspector-primary .mw-button {
  width: 100%;
  justify-content: center;
}
.online-inspector-primary .mw-button.is-favorite {
  border-color: var(--atlas-accent);
  background: var(--atlas-accent-soft);
  color: var(--atlas-accent);
}
.online-inspector-primary .mw-button.is-favorite :deep(svg) {
  fill: currentColor;
}
.online-inspector-back {
  display: inline-flex;
  align-items: center;
  gap: 4px;
  min-height: 30px;
  margin: -6px 0 6px;
  padding: 0;
  border: 0;
  background: none;
  color: var(--atlas-muted);
  font: inherit;
  font-size: 11px;
  cursor: pointer;
}
.online-inspector-back:hover {
  color: var(--atlas-text);
}
.online-inspector-back:focus-visible {
  outline: 2px solid var(--atlas-control-focus);
  outline-offset: 2px;
  border-radius: 4px;
}
.online-inspector-section {
  padding: 16px 0;
  border-top: 1px solid var(--atlas-line);
}
.online-inspector-section h3 {
  margin: 0 0 12px;
  color: var(--atlas-text);
  font-size: 12px;
  font-weight: 600;
}
.online-inspector-facts {
  display: grid;
  gap: 8px;
  margin: 0;
}
.online-inspector-facts > div {
  display: flex;
  align-items: baseline;
  justify-content: space-between;
  gap: 12px;
  font-size: 12px;
}
.online-inspector-facts dt {
  color: var(--atlas-muted);
}
.online-inspector-facts dd {
  margin: 0;
  color: var(--atlas-text);
  font-variant-numeric: tabular-nums;
  overflow-wrap: anywhere;
}
.online-inspector-facts dd.is-success {
  color: var(--atlas-success);
}
.online-inspector-facts dd.is-warning {
  color: var(--atlas-warning);
}
.online-inspector-actions {
  display: grid;
  gap: 8px;
  padding-top: 14px;
  border-top: 1px solid var(--atlas-line);
}
.online-inspector-actions .mw-button {
  justify-content: flex-start;
}
.online-inspector-tracking {
  display: flex;
  align-items: center;
  gap: 8px;
  color: var(--atlas-muted);
  font-size: 12px;
  cursor: pointer;
}
.online-inspector-tracking input {
  width: 15px;
  height: 15px;
  accent-color: var(--atlas-accent);
}
.online-inspector-note {
  margin: 8px 0 0;
  color: var(--atlas-faint);
  font-size: 11px;
  line-height: 1.6;
}
.online-inspector-error {
  display: flex;
  align-items: center;
  gap: 8px;
  margin: 8px 0 0;
  color: var(--atlas-warning);
  font-size: 11px;
}
.online-inspector-binding {
  margin: 10px 0 0;
  color: var(--atlas-text);
  font-size: 12px;
}
.online-inspector-binding a {
  color: var(--atlas-text);
  text-decoration: underline;
  text-decoration-color: var(--atlas-accent);
  text-underline-offset: 2px;
}
.online-inspector-description {
  margin: 0;
  color: var(--atlas-muted);
  font-size: 12px;
  line-height: 1.8;
  white-space: pre-wrap;
  overflow-wrap: anywhere;
}
.online-inspector-genres {
  display: flex;
  flex-wrap: wrap;
  gap: 6px;
  margin-top: 12px;
}
.online-inspector-genres span {
  padding: 2px 8px;
  border: 1px solid var(--atlas-line);
  border-radius: 4px;
  color: var(--atlas-muted);
  font-size: 11px;
}
@media (max-width: 900px) {
  .online-inspector-body {
    padding: 18px;
  }
}
</style>
