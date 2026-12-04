<script setup lang="ts">
import { computed, onMounted, watch } from 'vue'
import type { OnlineChapter } from '@/entities/online-source'
import { chapterDisplayTitle } from '@/entities/chapter'
import { formatDate, ManagementActionMenu } from '@/shared/ui/management'
import type { OnlineSurface } from '../model/surface'
import type { DownloadTaskState } from '../model/use-work-downloads'
import OnlineIcon from './OnlineIcon.vue'

const props = withDefaults(
  defineProps<{
    chapter: OnlineChapter
    selected: boolean
    imported: string | null | undefined
    position: number
    pending?: boolean
    taskState?: DownloadTaskState
    statusPending?: boolean
    read?: boolean
    bookmarked?: boolean
    current?: boolean
    currentPage?: number
    surface?: OnlineSurface
  }>(),
  {
    pending: false,
    taskState: undefined,
    statusPending: false,
    read: false,
    bookmarked: false,
    current: false,
    currentPage: undefined,
    surface: 'management',
  },
)
const emit = defineEmits<{
  toggle: [key: string]
  open: [chapter: OnlineChapter]
  status: [key: string]
  toggleRead: [chapter: OnlineChapter]
  toggleBookmark: [chapter: OnlineChapter]
  markPreviousRead: [chapter: OnlineChapter]
  download: [chapter: OnlineChapter]
  openInBrowser: [chapter: OnlineChapter]
}>()

const reader = () => props.surface === 'reader'
const chapterAria = computed(() => {
  const title = chapterDisplayTitle(props.chapter.title)
  return title ? `第 ${props.position} 话 · ${title}` : `第 ${props.position} 话`
})
const uploaded = computed(() => {
  const value = props.chapter.uploadedAt
  if (!value) return ''
  return Number.isNaN(new Date(value).getTime()) ? '' : formatDate(value)
})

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
  return '下载到书库'
}

onMounted(requestStatus)
watch(
  () => props.statusPending,
  (pending) => {
    if (!pending) requestStatus()
  },
)
</script>

<template>
  <div
    class="online-chapter-row"
    :class="{
      'is-selected': !reader() && selected,
      'is-read': read,
      'is-current': current,
      'online-chapter-row--reader': reader(),
    }"
    :data-testid="`chapter-row-${chapter.key}`"
  >
    <input
      v-if="!reader()"
      type="checkbox"
      :checked="selected"
      :aria-label="`选择 ${chapter.title}`"
      @click.stop
      @change="emit('toggle', chapter.key)"
    />
    <span class="online-chapter-number" aria-hidden="true">{{ position }}</span>
    <button type="button" class="online-chapter-link" :aria-label="chapterAria" @click="emit('open', chapter)">
      <span class="online-chapter-title">{{ chapterDisplayTitle(chapter.title) }}</span>
      <span class="online-chapter-meta">
        <small
          v-if="!reader() && imported"
          class="online-chapter-state is-downloaded"
          :data-testid="`chapter-state-${chapter.key}`"
          >已下载</small
        >
        <small
          v-else-if="!reader() && taskLabel"
          class="online-chapter-state is-pending"
          :data-testid="`chapter-state-${chapter.key}`"
          >{{ taskLabel }}</small
        >
        <small
          v-else-if="!reader() && pending"
          class="online-chapter-state is-pending"
          :data-testid="`chapter-state-${chapter.key}`"
          >已提交</small
        >
        <small v-if="current" class="online-chapter-current">
          在读<template v-if="currentPage"> · 第 {{ currentPage }} 页</template>
        </small>
        <small v-if="bookmarked" class="online-chapter-bookmark" :data-testid="`chapter-bookmark-${chapter.key}`">
          <OnlineIcon name="tag" :size="12" />书签
        </small>
        <small v-if="!reader() && uploaded" class="online-chapter-date">{{ uploaded }}</small>
      </span>
    </button>
    <ManagementActionMenu
      v-if="!reader()"
      class="online-chapter-menu"
      icon-only
      compact
      teleport
      :scope="reader() ? 'reading' : 'management'"
      :trigger-icon="reader() ? 'moreHorizontal' : 'more'"
      :aria-label="`章节操作：${chapter.title || position}`"
      :trigger-test-id="`chapter-menu-${chapter.key}`"
    >
      <template v-if="!reader()">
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
      </template>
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
        v-if="!reader()"
        type="button"
        class="atlas-menu-item"
        :disabled="position <= 1"
        :data-testid="`chapter-action-previous-${chapter.key}`"
        @click="emit('markPreviousRead', chapter)"
      >
        <OnlineIcon name="layers" :size="15" />之前全部标记为已读
      </button>
    </ManagementActionMenu>
  </div>
</template>

<style scoped>
.online-chapter-row {
  display: flex;
  align-items: center;
  gap: 12px;
  height: 52px;
  padding: 0 6px 0 12px;
  border-bottom: 1px solid var(--atlas-line);
}
.online-chapter-row:hover {
  background: var(--atlas-surface);
}
.online-chapter-row.is-selected {
  background: var(--atlas-selected);
  box-shadow: inset 1px 0 0 var(--atlas-accent);
}
.online-chapter-row.is-current {
  background: var(--atlas-surface);
  box-shadow: inset 2px 0 0 var(--atlas-text);
}
.online-chapter-row input {
  flex: 0 0 auto;
  width: 16px;
  height: 16px;
  accent-color: var(--atlas-accent);
}
.online-chapter-number {
  flex: 0 0 34px;
  color: var(--atlas-faint);
  font-size: 11px;
  font-variant-numeric: tabular-nums;
  text-align: right;
}
.online-chapter-link {
  display: flex;
  flex: 1;
  align-items: center;
  gap: 14px;
  min-width: 0;
  height: 100%;
  padding: 0;
  border: 0;
  background: none;
  color: var(--atlas-text);
  font: inherit;
  font-size: 13px;
  text-align: left;
  cursor: pointer;
}
.online-chapter-link:hover .online-chapter-title {
  color: var(--atlas-accent);
}
.online-chapter-link:focus-visible {
  outline: 2px solid var(--atlas-control-focus);
  outline-offset: 2px;
  border-radius: 4px;
}
.online-chapter-title {
  flex: 1;
  min-width: 0;
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}
.online-chapter-row.is-read .online-chapter-title {
  color: var(--atlas-muted);
}
.online-chapter-meta {
  display: inline-flex;
  flex: 0 0 auto;
  align-items: center;
  gap: 10px;
  color: var(--atlas-faint);
  font-size: 11px;
}
.online-chapter-state {
  font-size: 11px;
}
.online-chapter-state.is-downloaded {
  color: var(--atlas-success);
}
.online-chapter-state.is-pending {
  color: var(--atlas-warning);
}
.online-chapter-bookmark {
  display: inline-flex;
  align-items: center;
  gap: 3px;
  color: var(--atlas-muted);
  font-size: 11px;
}
.online-chapter-current {
  color: var(--atlas-text);
  font-size: 11px;
  font-weight: 500;
}
.online-chapter-menu {
  flex: 0 0 auto;
}
.online-chapter-row--reader {
  height: 60px;
  padding: 0 0 0 0;
  gap: 14px;
}
.online-chapter-row--reader .online-chapter-number {
  flex-basis: 30px;
  font-size: 11px;
}
.online-chapter-row--reader .online-chapter-link {
  font-size: 15px;
}
.online-chapter-row--reader .online-chapter-link:hover .online-chapter-title {
  color: var(--atlas-text);
  text-decoration: underline;
  text-underline-offset: 3px;
}
.online-chapter-row--reader .online-chapter-title {
  font-family: var(--reader-display-font);
  letter-spacing: 0.08em;
}
.online-chapter-row--reader .online-chapter-meta {
  gap: 12px;
  font-size: 10.5px;
}
.online-chapter-row--reader .online-chapter-bookmark {
  font-size: 10.5px;
}
@media (max-width: 899px) {
  .online-chapter-row--reader .online-chapter-date {
    display: none;
  }
}
</style>
