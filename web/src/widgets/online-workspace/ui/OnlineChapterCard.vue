<script setup lang="ts">
import { computed, onBeforeUnmount, onMounted, ref, watch } from 'vue'
import type { OnlineChapter } from '@/entities/online-source'
import { formatDate, ManagementActionMenu, ManagementIcon } from '@/shared/ui/management'
import { loadChapterPreview } from '../model/chapter-preview'
import type { DownloadTaskState } from '../model/use-work-downloads'
import OnlineIcon from './OnlineIcon.vue'

const props = withDefaults(
  defineProps<{
    sourceId: string
    workKey: string
    chapter: OnlineChapter
    selected: boolean
    imported: string | null | undefined
    position: number
    pending?: boolean
    taskState?: DownloadTaskState
    statusPending?: boolean
    read?: boolean
    bookmarked?: boolean
    /** 右侧检查器正在查看这一章；只弱高亮卡片，不改变选择。 */
    inspected?: boolean
  }>(),
  {
    pending: false,
    taskState: undefined,
    statusPending: false,
    read: false,
    bookmarked: false,
    inspected: false,
  },
)
const emit = defineEmits<{
  toggle: [key: string]
  inspect: [chapter: OnlineChapter]
  open: [chapter: OnlineChapter]
  status: [key: string]
  toggleRead: [chapter: OnlineChapter]
  toggleBookmark: [chapter: OnlineChapter]
  markPreviousRead: [chapter: OnlineChapter]
  download: [chapter: OnlineChapter]
  openInBrowser: [chapter: OnlineChapter]
}>()

const uploaded = computed(() => {
  const value = props.chapter.uploadedAt
  if (!value) return ''
  return Number.isNaN(new Date(value).getTime()) ? '' : formatDate(value)
})
const positionLabel = computed(() => String(props.position).padStart(2, '0'))

function requestStatus() {
  if (props.imported === undefined && !props.statusPending) emit('status', props.chapter.key)
}

const taskLabel = computed(() => {
  const state = props.taskState
  if (!state) return ''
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
      return '下载失败'
    default:
      return ''
  }
})

function downloadLabel() {
  if (props.imported) return '已下载'
  if (taskLabel.value) return taskLabel.value
  if (props.pending) return '已提交'
  return '保存到本地作品'
}

/** 卡片始终给出下载状态，和漫画管理的“数量/状态”副标题同构。 */
const stateLabel = computed(() => {
  if (props.imported) return '已下载'
  if (taskLabel.value) return taskLabel.value
  if (props.pending) return '已提交'
  return '未下载'
})
const stateTone = computed(() => {
  if (props.imported) return 'is-downloaded'
  if (taskLabel.value || props.pending) return 'is-pending'
  return 'is-none'
})

const root = ref<HTMLElement>()
const previews = ref<string[]>([])
const previewLoading = ref(false)
const previewReady = ref(false)
const previewClass = computed(() => ({
  'is-single': previews.value.length === 1,
  'is-double': previews.value.length === 2,
  'is-ready': previewReady.value,
}))
let observer: IntersectionObserver | undefined
let controller: AbortController | undefined
let revealTimer: ReturnType<typeof setTimeout> | undefined
let previewRequested = false
let disposed = false

function clearRevealTimer() {
  clearTimeout(revealTimer)
  revealTimer = undefined
}

/** 预览只在卡片接近视口时取一次；离开后不把书源瞬时失败固化为空。 */
function loadPreview() {
  if (previewRequested || !props.sourceId || !props.workKey) return
  previewRequested = true
  previewLoading.value = true
  controller = new AbortController()
  void loadChapterPreview(props.sourceId, props.workKey, props.chapter.key, controller.signal).then((urls) => {
    if (disposed || controller?.signal.aborted) return
    previews.value = urls
    if (!urls.length) {
      previewLoading.value = false
      return
    }
    // 页面图可能很慢：首张到达后再一次性显示完整拼图，超时则保留序号占位。
    revealTimer = setTimeout(() => {
      if (previewReady.value) return
      previews.value = []
      previewLoading.value = false
    }, 8000)
  })
}

function markPreviewLoaded() {
  if (previewReady.value) return
  clearRevealTimer()
  previewReady.value = true
  previewLoading.value = false
}

function dropPreview(url: string) {
  previews.value = previews.value.filter((current) => current !== url)
  if (previews.value.length) return
  clearRevealTimer()
  previewLoading.value = false
}

onMounted(() => {
  if (!root.value || typeof IntersectionObserver === 'undefined') {
    loadPreview()
    return
  }
  observer = new IntersectionObserver(
    (entries) => {
      if (!entries.some((entry) => entry.isIntersecting)) return
      observer?.disconnect()
      observer = undefined
      loadPreview()
    },
    { rootMargin: '320px 0px' },
  )
  observer.observe(root.value)
})

onBeforeUnmount(() => {
  disposed = true
  controller?.abort()
  clearRevealTimer()
  observer?.disconnect()
})

onMounted(requestStatus)
watch(
  () => props.statusPending,
  (pending) => {
    if (!pending) requestStatus()
  },
)
</script>

<template>
  <article
    ref="root"
    class="online-chapter-card"
    :class="{ selected, 'is-read': read, 'is-inspected': inspected }"
    :data-testid="`chapter-row-${chapter.key}`"
  >
    <label class="mw-file-check">
      <input
        type="checkbox"
        :aria-label="`选择 ${chapter.title || position}`"
        :checked="selected"
        :disabled="Boolean(imported) || pending || Boolean(taskState)"
        @click.stop
        @change="emit('toggle', chapter.key)"
      />
    </label>

    <button
      type="button"
      class="mw-tile-cover mw-kind-chapter online-chapter-card-tile"
      :aria-label="`阅读${chapter.title || position}`"
      @click="emit('open', chapter)"
    >
      <span v-if="previews.length" class="online-chapter-card-preview" :class="previewClass">
        <img
          v-for="(url, index) in previews"
          :key="`${url}:${index}`"
          :src="url"
          alt=""
          loading="lazy"
          decoding="async"
          @load="markPreviewLoaded()"
          @error="dropPreview(url)"
        />
        <span class="online-chapter-card-index" aria-hidden="true">{{ positionLabel }}</span>
      </span>
      <span class="online-chapter-card-plate">
        <span class="online-chapter-card-kind">章节</span>
        <span class="online-chapter-card-number" aria-hidden="true">{{ positionLabel }}</span>
        <span v-if="previewLoading" class="online-chapter-card-loading" aria-hidden="true">
          <ManagementIcon name="loading" :size="12" class="mw-spin" />
        </span>
      </span>
    </button>

    <ManagementActionMenu
      class="online-chapter-card-menu"
      icon-only
      compact
      teleport
      scope="management"
      trigger-icon="more"
      :aria-label="`章节操作：${chapter.title || position}`"
      :trigger-test-id="`chapter-menu-${chapter.key}`"
    >
      <button
        type="button"
        class="atlas-menu-item"
        :data-testid="`chapter-action-select-${chapter.key}`"
        @click="emit('toggle', chapter.key)"
      >
        <OnlineIcon name="check" :size="15" />{{ selected ? '取消选择' : '选择' }}
      </button>
      <button
        type="button"
        class="atlas-menu-item"
        :data-testid="`chapter-action-browser-${chapter.key}`"
        @click="emit('openInBrowser', chapter)"
      >
        <OnlineIcon name="external" :size="15" />在浏览器打开
      </button>
      <button
        type="button"
        class="atlas-menu-item"
        :disabled="Boolean(imported) || pending || Boolean(taskState)"
        :data-testid="`chapter-action-download-${chapter.key}`"
        @click="emit('download', chapter)"
      >
        <OnlineIcon name="download" :size="15" />{{ downloadLabel() }}
      </button>
      <button
        type="button"
        class="atlas-menu-item"
        :data-testid="`chapter-action-bookmark-${chapter.key}`"
        @click="emit('toggleBookmark', chapter)"
      >
        <OnlineIcon name="tag" :size="15" />{{ bookmarked ? '移除书签' : '添加书签' }}
      </button>
      <button
        type="button"
        class="atlas-menu-item"
        :data-testid="`chapter-action-read-${chapter.key}`"
        @click="emit('toggleRead', chapter)"
      >
        <OnlineIcon name="success" :size="15" />{{ read ? '取消已读' : '标记为已读' }}
      </button>
      <button
        type="button"
        class="atlas-menu-item"
        :disabled="position <= 1"
        :data-testid="`chapter-action-previous-${chapter.key}`"
        @click="emit('markPreviousRead', chapter)"
      >
        <OnlineIcon name="layers" :size="15" />之前全部标记为已读
      </button>
    </ManagementActionMenu>

    <div class="mw-file-caption">
      <div class="mw-file-copy">
        <button
          type="button"
          class="mw-file-title online-chapter-card-title"
          :title="chapter.title"
          @click="emit('open', chapter)"
        >
          {{ chapter.title || '未命名章节' }}
        </button>
        <span class="online-chapter-card-meta">
          <span class="online-chapter-state" :class="stateTone" :data-testid="`chapter-state-${chapter.key}`">{{
            stateLabel
          }}</span>
          <span v-if="read" class="online-chapter-read">已读</span>
          <span v-if="bookmarked" class="online-chapter-bookmark" :data-testid="`chapter-bookmark-${chapter.key}`">
            <OnlineIcon name="tag" :size="11" />书签
          </span>
          <span v-if="uploaded" class="online-chapter-card-date">{{ uploaded }}</span>
        </span>
      </div>
      <button
        type="button"
        class="mw-file-details"
        :aria-label="`查看${chapter.title || position}详情`"
        :data-testid="`chapter-inspect-${chapter.key}`"
        @click.stop="emit('inspect', chapter)"
      >
        <ManagementIcon name="info" :size="17" />
      </button>
    </div>
  </article>
</template>

<style scoped>
.online-chapter-card {
  min-width: 0;
}
.online-chapter-card.selected {
  outline: 1px solid var(--atlas-accent);
  outline-offset: -1px;
  background: var(--atlas-raised);
}
.online-chapter-card-title {
  min-height: 24px;
}
.mw-tile-cover.online-chapter-card-tile {
  display: block;
  padding: 0;
  text-align: left;
}
.online-chapter-card-tile:hover {
  background: var(--atlas-surface);
}
.online-chapter-card-plate {
  display: flex;
  flex-direction: column;
  align-items: flex-start;
  justify-content: space-between;
  width: 100%;
  height: 100%;
  padding: 10px 12px;
}
.online-chapter-card-preview {
  position: absolute;
  inset: 0;
  display: grid;
  grid-template-columns: 2fr 1fr;
  grid-template-rows: 1fr 1fr;
  gap: 2px;
  overflow: hidden;
  background: var(--atlas-surface);
  opacity: 0;
  transition: opacity 160ms ease;
}
.online-chapter-card-preview.is-ready {
  opacity: 1;
}
.online-chapter-card-preview > :first-child {
  grid-row: 1 / 3;
}
.online-chapter-card-preview.is-single {
  grid-template-columns: 1fr;
  grid-template-rows: 1fr;
}
.online-chapter-card-preview.is-single > :first-child {
  grid-row: auto;
}
.online-chapter-card-preview.is-double {
  grid-template-columns: 1fr 1fr;
  grid-template-rows: 1fr;
}
.online-chapter-card-preview.is-double > :first-child {
  grid-row: auto;
}
.online-chapter-card-preview img {
  display: block;
  width: 100%;
  height: 100%;
  min-width: 0;
  min-height: 0;
  object-fit: cover;
}
.online-chapter-card-loading {
  position: absolute;
  right: 8px;
  bottom: 8px;
  display: inline-grid;
  place-items: center;
  color: var(--atlas-faint);
}
.online-chapter-card-index {
  position: absolute;
  left: 8px;
  bottom: 6px;
  z-index: 1;
  padding: 1px 6px;
  border-radius: 4px;
  background: #080808cc;
  color: var(--atlas-text);
  font-family: 'Cascadia Code', 'Consolas', monospace;
  font-size: 11px;
  line-height: 1.5;
  letter-spacing: -0.02em;
  font-variant-numeric: tabular-nums;
}
.online-chapter-card-kind {
  color: var(--atlas-faint);
  font-size: 11px;
  letter-spacing: 0.12em;
}
.online-chapter-card-number {
  color: var(--atlas-text);
  font-family: 'Cascadia Code', 'Consolas', monospace;
  font-size: 30px;
  line-height: 1;
  letter-spacing: -0.02em;
  font-variant-numeric: tabular-nums;
}
.online-chapter-card.is-read .online-chapter-card-number,
.online-chapter-card.is-read .mw-file-title {
  color: var(--atlas-faint);
}
.online-chapter-card.is-inspected:not(.selected) .mw-tile-cover {
  outline: 1px solid var(--atlas-control-border-hover);
  outline-offset: 2px;
}
.online-chapter-card-menu {
  position: absolute;
  top: 6px;
  right: 6px;
  z-index: 2;
}
.online-chapter-card-menu :deep(summary) {
  width: 28px;
  height: 28px;
  border: 1px solid #ffffff26;
  border-radius: 4px;
  background: #080808cc;
  color: var(--atlas-text);
}
.online-chapter-card-menu :deep(summary):hover {
  border-color: var(--atlas-control-border-hover);
}
@media (prefers-reduced-motion: reduce) {
  .online-chapter-card-preview {
    transition: none;
  }
}
@media (hover: hover) and (pointer: fine) {
  .online-chapter-card-menu {
    opacity: 0;
    transition: opacity 140ms ease;
  }
  .online-chapter-card:is(:hover, :focus-within, .selected, .is-inspected) .online-chapter-card-menu {
    opacity: 1;
  }
}
.online-chapter-card-meta {
  display: flex;
  flex-wrap: wrap;
  align-items: center;
  gap: 6px;
  margin-top: 3px;
  color: var(--atlas-muted);
  font-size: 12px;
}
.online-chapter-state.is-downloaded {
  color: var(--atlas-success);
}
.online-chapter-state.is-pending {
  color: var(--atlas-warning);
}
.online-chapter-state.is-none {
  color: var(--atlas-faint);
}
.online-chapter-read {
  color: var(--atlas-faint);
  font-size: 12px;
}
.online-chapter-bookmark {
  display: inline-flex;
  align-items: center;
  gap: 3px;
  color: var(--atlas-muted);
  font-size: 12px;
}
.online-chapter-card-date {
  color: var(--atlas-faint);
  font-size: 11px;
  font-variant-numeric: tabular-nums;
}
@media (prefers-reduced-motion: reduce) {
  .online-chapter-card-menu {
    transition: none;
  }
}
</style>
