<script setup lang="ts">
import { computed, nextTick, ref, watch } from 'vue'
import { RouterLink, useRouter } from 'vue-router'
import { RecycleScroller } from 'vue-virtual-scroller'
import type { OnlineChapter, OnlineMangaSummary, OnlineSource, SourceIdentity } from '@/entities/online-source'
import { languageLabel, onlineCoverUrl } from '@/entities/online-source'
import { useOnlineFavorites } from '@/entities/online-favorite'
import { AppButton } from '@/shared/ui/button'
import { AppSearch } from '@/shared/ui/search'
import { RetryImage } from '@/shared/ui/reading'
import { useWorkDetail } from '../model/use-work-detail'
import type { OnlineSurface } from '../model/surface'
import OnlineChapterRow from './OnlineChapterRow.vue'
import OnlineIcon from './OnlineIcon.vue'
import OnlineState from './OnlineState.vue'

const props = withDefaults(
  defineProps<{
    sourceId: string
    source: OnlineSource | null
    sourceName: string
    identity?: SourceIdentity
    work: OnlineMangaSummary
    surface?: OnlineSurface
  }>(),
  { surface: 'reader', identity: undefined },
)
const emit = defineEmits<{ close: [] }>()
const router = useRouter()
const favorites = useOnlineFavorites()

const {
  selectedWork,
  detail,
  chapters,
  detailLoading,
  detailError,
  chapterStates,
  statesLoading,
  statesError,
  stateNotice,
  readCount,
  bookmarkedCount,
  bindingError,
  activeBinding,
  genres,
  openWork,
  retryDetail,
  retryStates,
  toggleRead,
  toggleBookmarked,
} = useWorkDetail({ downloads: false })

const expanded = ref(false)
const descriptionEl = ref<HTMLElement>()
const descriptionLong = ref(false)
const chapterQuery = ref('')
const reverse = ref(false)
const chapterFilter = ref<'all' | 'unread'>('all')
const seenRequested = ref(false)
const topCta = ref<HTMLElement>()
const showStickyCta = ref(false)

watch(topCta, (element, _, onCleanup) => {
  if (!element || typeof IntersectionObserver === 'undefined') return
  const observer = new IntersectionObserver(([entry]) => {
    if (entry) showStickyCta.value = !entry.isIntersecting && entry.boundingClientRect.bottom < 0
  })
  observer.observe(element)
  onCleanup(() => observer.disconnect())
})

watch(
  [() => props.sourceId, () => props.work.workKey],
  ([sourceId, workKey]) => {
    if (sourceId && workKey) void openWork(sourceId, props.work)
  },
  { immediate: true },
)

const ordered = computed(() => chapters.value.map((chapter, index) => ({ ...chapter, position: index + 1 })))
const unreadCount = computed(() => chapters.value.filter((chapter) => !chapterStates.value[chapter.key]?.read).length)
const visibleChapters = computed(() => {
  const keyword = chapterQuery.value.trim().toLocaleLowerCase()
  const filtered = ordered.value.filter((chapter) => {
    if (chapterFilter.value === 'unread' && chapterStates.value[chapter.key]?.read) return false
    return keyword ? `${chapter.position} ${chapter.title}`.toLocaleLowerCase().includes(keyword) : true
  })
  return reverse.value ? [...filtered].reverse() : filtered
})
const firstChapter = computed(() => ordered.value[0] ?? null)
const title = computed(() => detail.value?.title || selectedWork.value?.title || props.work.title)
const author = computed(() => detail.value?.author || selectedWork.value?.author || props.work.author)
const status = computed(() => detail.value?.status || '')
const sourceLabel = computed(() => props.source?.name || props.sourceName)
const sourceLanguage = computed(() => (props.source?.language ? languageLabel(props.source.language) : ''))
const sourceExtension = computed(() => props.identity?.extensionName || '')
const workKey = computed(() => selectedWork.value?.workKey ?? props.work.workKey)
const stamp = computed(() => (sourceLabel.value || '来源').slice(0, 1))
const byline = computed(() =>
  [author.value, status.value, chapters.value.length ? `${chapters.value.length} 话` : ''].filter(Boolean).join(' · '),
)
const favorite = computed(() => favorites.isFavorite(props.sourceId, workKey.value))
const favoritePending = computed(() => favorites.isPending(props.sourceId, workKey.value))
const favoriteItem = computed(() =>
  favorites.items.find((item) => item.sourceId === props.sourceId && item.workKey === workKey.value),
)
const readerLink = computed(() => {
  const chapter = firstChapter.value
  if (!chapter) return null
  return {
    name: 'reader-online',
    query: { source: props.sourceId, work: workKey.value, chapter: chapter.key, from: 'reader' },
  }
})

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

watch(
  () => favoriteItem.value?.newChapters ?? 0,
  (count) => {
    if (count <= 0 || !favoriteItem.value || seenRequested.value) return
    seenRequested.value = true
    void favorites.seen(props.sourceId, workKey.value)
  },
  { immediate: true },
)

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

function readChapter(chapter: OnlineChapter) {
  if (!props.sourceId || !workKey.value) return
  void router.push({
    name: 'reader-online',
    query: { source: props.sourceId, work: workKey.value, chapter: chapter.key, from: 'reader' },
  })
}

function clearChapterFilters() {
  chapterQuery.value = ''
  chapterFilter.value = 'all'
}

/** 章节筛选页签遵循 tablist 约定：左右键移动焦点并切换筛选。 */
function onFilterKey(event: KeyboardEvent) {
  if (event.key !== 'ArrowLeft' && event.key !== 'ArrowRight') return
  const tabs = [...(event.currentTarget as HTMLElement).querySelectorAll<HTMLElement>('[role="tab"]')]
  const index = tabs.indexOf(document.activeElement as HTMLElement)
  if (index < 0) return
  event.preventDefault()
  const next = tabs[(index + (event.key === 'ArrowRight' ? 1 : -1) + tabs.length) % tabs.length]
  next?.focus()
  next?.click()
}
</script>

<template>
  <article class="work-stage work-stage--reader" data-testid="online-detail">
    <div class="reader-work-back">
      <button type="button" class="reader-back" data-testid="work-stage-back" @click="emit('close')">
        <OnlineIcon name="back" :size="15" />返回
      </button>
      <span class="reader-crumb">
        / <span class="reader-stamp">{{ stamp }}</span>
        <b>{{ sourceLabel }}</b>
        <template v-if="sourceLanguage"> · {{ sourceLanguage }}</template>
      </span>
    </div>

    <OnlineState v-if="detailLoading" :surface="surface" loading>正在读取作品与章节…</OnlineState>
    <OnlineState
      v-else-if="detailError"
      :surface="surface"
      error
      :title="detailError"
      action="重试"
      @action="retryDetail"
    />
    <div v-else class="reader-work-layout">
      <aside class="reader-work-side">
        <RetryImage
          class="reader-work-cover"
          :src="onlineCoverUrl(sourceId, work.cover)"
          :alt="title"
          :width="2"
          :height="3"
          eager
        />
        <h1>{{ title }}</h1>
        <p v-if="byline" class="reader-byline">{{ byline }}</p>
        <p class="reader-source-line">
          <span class="reader-stamp">{{ stamp }}</span
          >{{ sourceLabel }}
          <template v-if="sourceExtension"> · {{ sourceExtension }}</template>
        </p>
        <div ref="topCta" class="reader-work-actions">
          <RouterLink
            v-if="readerLink"
            :to="readerLink"
            class="app-button app-button--primary reader-start"
            data-testid="online-start"
          >
            开始阅读
          </RouterLink>
          <span v-else class="app-button app-button--primary reader-start is-disabled" aria-disabled="true"
            >暂无章节</span
          >
          <AppButton
            variant="secondary"
            icon-only
            :class="{ 'is-active': favorite }"
            :aria-label="favorite ? '取消收藏' : '收藏'"
            :aria-pressed="favorite"
            :disabled="favoritePending"
            data-testid="online-work-favorite"
            @click="toggleFavorite"
          >
            <OnlineIcon name="heart" />
          </AppButton>
        </div>
        <p
          v-if="favorites.message"
          class="reader-favorite-status"
          :class="{ 'is-error': favorites.messageError }"
          :role="favorites.messageError ? 'alert' : 'status'"
        >
          {{ favorites.message }}
        </p>
        <p v-if="activeBinding" class="reader-binding">
          已在本地书库 · <RouterLink :to="`/comic/${encodeURIComponent(activeBinding.comicId)}`">去本地阅读</RouterLink>
        </p>
        <p v-else-if="bindingError" class="reader-binding" style="color: var(--atlas-error)">{{ bindingError }}</p>
        <template v-if="detail?.description">
          <p ref="descriptionEl" class="reader-description" :class="{ collapsed: !expanded }">
            {{ detail.description }}
          </p>
          <AppButton v-if="descriptionLong" variant="text" :aria-expanded="expanded" @click="expanded = !expanded">
            {{ expanded ? '收起简介' : '展开简介' }}
          </AppButton>
        </template>
        <div v-if="genres.length" class="reader-tags">
          <span v-for="genre in genres" :key="genre">{{ genre }}</span>
        </div>
      </aside>

      <section class="reader-chapters" aria-label="在线章节目录">
        <header class="reader-chapters-head">
          <h2>
            章节目录 <span>{{ chapters.length }}</span>
          </h2>
          <span class="reader-chapter-summary">已读 {{ readCount }} · 书签 {{ bookmarkedCount }}</span>
        </header>
        <div class="reader-chapter-tools">
          <AppSearch v-model="chapterQuery" label="搜索章节" placeholder="搜索章节" data-testid="work-chapter-search" />
          <div class="reader-chapter-filter" role="tablist" aria-label="章节筛选" @keydown="onFilterKey">
            <button
              type="button"
              role="tab"
              :aria-selected="chapterFilter === 'all'"
              :tabindex="chapterFilter === 'all' ? 0 : -1"
              @click="chapterFilter = 'all'"
            >
              全部 {{ chapters.length }}
            </button>
            <button
              type="button"
              role="tab"
              :aria-selected="chapterFilter === 'unread'"
              :tabindex="chapterFilter === 'unread' ? 0 : -1"
              @click="chapterFilter = 'unread'"
            >
              未读 {{ unreadCount }}
            </button>
          </div>
          <AppButton variant="text" class="reader-chapter-sort" @click="reverse = !reverse"
            >{{ reverse ? '最新在前' : '最早在前' }}<OnlineIcon name="down" :size="13"
          /></AppButton>
        </div>
        <p v-if="statesLoading" class="reader-state-note" role="status">正在读取已读与书签…</p>
        <p v-else-if="statesError" class="reader-inline-error" role="alert">
          {{ statesError }}<AppButton variant="text" @click="retryStates">重试</AppButton>
        </p>
        <p v-if="stateNotice" class="reader-state-note" role="status">{{ stateNotice }}</p>

        <RecycleScroller
          v-if="visibleChapters.length"
          class="reader-chapter-list"
          :items="visibleChapters"
          :item-size="60"
          key-field="key"
          page-mode
        >
          <template #default="{ item }">
            <OnlineChapterRow
              :chapter="item"
              :position="item.position"
              :selected="false"
              :imported="undefined"
              :read="chapterStates[item.key]?.read ?? false"
              :bookmarked="chapterStates[item.key]?.bookmarked ?? false"
              :status-pending="statesLoading"
              surface="reader"
              @open="readChapter"
              @toggle-read="toggleRead($event.key)"
              @toggle-bookmark="toggleBookmarked($event.key)"
            />
          </template>
        </RecycleScroller>
        <OnlineState
          v-else-if="chapters.length"
          :surface="surface"
          title="没有匹配的章节"
          message="试试其他章节名称，或切换筛选。"
          action="清除章节筛选"
          @action="clearChapterFilters"
        />
        <OnlineState v-else :surface="surface" title="作品暂无章节" message="来源没有返回章节内容。" />
      </section>
    </div>

    <div v-if="showStickyCta && readerLink" class="reader-sticky-cta">
      <span>{{ title }} · {{ chapters.length }} 话</span>
      <RouterLink class="app-button app-button--primary" :to="readerLink">开始阅读</RouterLink>
    </div>
  </article>
</template>

<style scoped>
.work-stage--reader {
  width: min(1120px, 100%);
  margin-inline: auto;
  padding: 32px 0 72px;
}
.reader-work-back {
  display: flex;
  align-items: center;
  gap: 10px;
  margin-bottom: 18px;
  color: var(--atlas-muted);
  font-size: 11.5px;
  letter-spacing: 0.08em;
}
.reader-back {
  display: inline-flex;
  align-items: center;
  gap: 5px;
  min-width: 44px;
  min-height: 44px;
  padding: 0 2px;
  border: 0;
  background: none;
  color: var(--atlas-muted);
  font: inherit;
  cursor: pointer;
}
.reader-crumb {
  display: inline-flex;
  align-items: center;
  gap: 6px;
  color: var(--atlas-faint);
}
.reader-crumb b {
  font-weight: 400;
  color: var(--atlas-muted);
}
.reader-stamp {
  display: inline-grid;
  place-items: center;
  width: 16px;
  height: 16px;
  border: 1px solid var(--atlas-text);
  color: var(--atlas-text);
  font-family: 'Noto Serif SC', 'Songti SC', serif;
  font-size: 9px;
  line-height: 1;
}
.reader-work-layout {
  display: grid;
  grid-template-columns: 300px minmax(0, 1fr);
  gap: 64px;
}
.reader-work-side {
  position: sticky;
  top: 40px;
  align-self: start;
}
.reader-work-cover {
  width: 238px;
  aspect-ratio: 2 / 3;
  overflow: hidden;
  border: 1px solid var(--atlas-line);
  background: var(--atlas-surface);
}
.reader-work-cover :deep(img) {
  display: block;
  width: 100%;
  height: 100%;
  object-fit: cover;
}
.reader-work-side h1 {
  margin: 22px 0 10px;
  color: var(--atlas-text);
  font-family: 'Noto Serif SC', 'Songti SC', serif;
  font-size: 32px;
  font-weight: 400;
  line-height: 1.3;
  letter-spacing: 0.04em;
}
.reader-byline {
  margin: 0;
  color: var(--atlas-muted);
  font-size: 12px;
  letter-spacing: 0.08em;
}
.reader-source-line {
  display: flex;
  align-items: center;
  gap: 8px;
  margin: 12px 0 0;
  color: var(--atlas-muted);
  font-size: 11px;
  letter-spacing: 0.08em;
}
.reader-work-actions {
  display: flex;
  align-items: center;
  gap: 10px;
  margin: 20px 0 12px;
}
.reader-start {
  height: 46px;
  padding: 0 30px;
  font-size: 11.5px;
  letter-spacing: 0.16em;
}
.reader-start.is-disabled {
  opacity: 0.42;
  cursor: not-allowed;
}
.reader-work-actions .app-button.is-icon {
  width: 46px;
  height: 46px;
}
/* 已收藏用实心心形，不引入第二个强调色；描边按钮保持纸白表面。 */
.reader-work-actions .app-button.is-active :deep(svg) {
  fill: currentColor;
}
.reader-favorite-status {
  margin: 8px 0 0;
  color: var(--atlas-muted);
  font-size: 10.5px;
  letter-spacing: 0.06em;
}
.reader-favorite-status.is-error {
  color: var(--atlas-error);
}
.reader-binding {
  margin: 8px 0 0;
  color: var(--atlas-faint);
  font-size: 10.5px;
  letter-spacing: 0.06em;
}
.reader-binding a {
  color: var(--atlas-muted);
  text-underline-offset: 3px;
}
.reader-description {
  margin: 22px 0 0;
  color: var(--atlas-muted);
  font-size: 12.5px;
  line-height: 1.9;
  letter-spacing: 0.04em;
  white-space: pre-line;
}
.reader-description.collapsed {
  display: -webkit-box;
  overflow: hidden;
  -webkit-box-orient: vertical;
  -webkit-line-clamp: 5;
}
.reader-tags {
  display: flex;
  flex-wrap: wrap;
  gap: 7px;
  margin-top: 14px;
}
.reader-tags span {
  padding: 4px 9px;
  border: 1px solid var(--atlas-line);
  color: var(--atlas-muted);
  font-size: 10px;
  letter-spacing: 0.1em;
}
.reader-chapters {
  min-width: 0;
}
.reader-chapters-head {
  display: flex;
  align-items: baseline;
  justify-content: space-between;
  gap: 16px;
  padding-bottom: 12px;
  border-bottom: 1px solid var(--atlas-line);
}
.reader-chapters-head h2 {
  margin: 0;
  color: var(--atlas-text);
  font-family: 'Noto Serif SC', 'Songti SC', serif;
  font-size: 20px;
  font-weight: 400;
  letter-spacing: 0.06em;
}
.reader-chapters-head h2 span {
  margin-left: 6px;
  color: var(--atlas-faint);
  font-family: 'Noto Sans SC', sans-serif;
  font-size: 11px;
  letter-spacing: 0.06em;
  font-variant-numeric: tabular-nums;
}
.reader-chapter-summary {
  color: var(--atlas-faint);
  font-size: 10.5px;
  letter-spacing: 0.08em;
  font-variant-numeric: tabular-nums;
}
.reader-chapter-tools {
  display: flex;
  align-items: center;
  gap: 16px;
  margin: 14px 0 0;
  padding-bottom: 8px;
  border-bottom: 1px solid var(--atlas-line);
}
.reader-chapter-tools :deep(.atlas-search) {
  flex: 0 1 300px;
}
.reader-chapter-filter {
  display: flex;
  gap: 18px;
  height: 44px;
  align-items: stretch;
}
.reader-chapter-filter button {
  min-width: 44px;
  height: 44px;
  padding: 0 8px;
  border: 0;
  border-bottom: 1.5px solid transparent;
  background: none;
  color: var(--atlas-muted);
  font: inherit;
  font-size: 11px;
  letter-spacing: 0.08em;
  cursor: pointer;
}
.reader-chapter-sort {
  color: var(--atlas-muted);
  font-size: 11px;
  letter-spacing: 0.08em;
}
.reader-chapter-filter button[aria-selected='true'] {
  color: var(--atlas-text);
  border-bottom-color: var(--atlas-text);
}
.reader-state-note {
  margin: 10px 0 0;
  color: var(--atlas-faint);
  font-size: 10.5px;
}
.reader-inline-error {
  display: flex;
  align-items: center;
  flex-wrap: wrap;
  gap: 0 8px;
  margin: 10px 0 0;
  color: var(--atlas-error);
  font-size: 11px;
}
.reader-chapter-list {
  margin-top: 4px;
}
.reader-chapter-list :deep(.vue-recycle-scroller__item-wrapper) {
  overflow: visible;
}
.reader-sticky-cta {
  position: fixed;
  right: 0;
  bottom: calc(68px + env(safe-area-inset-bottom));
  left: 0;
  z-index: 15;
  display: none;
  align-items: center;
  justify-content: space-between;
  gap: 12px;
  height: 58px;
  padding: 0 16px;
  border-top: 1px solid var(--atlas-line);
  background: var(--atlas-bg);
}
.reader-sticky-cta span {
  overflow: hidden;
  color: var(--atlas-muted);
  font-size: 11px;
  letter-spacing: 0.08em;
  text-overflow: ellipsis;
  white-space: nowrap;
}
.reader-sticky-cta .app-button {
  flex: none;
  height: 40px;
  padding: 0 20px;
  font-size: 11px;
}
@media (max-width: 899px) {
  .reader-sticky-cta {
    display: flex;
  }
}
@media (max-width: 899px) {
  .work-stage--reader {
    padding: 16px 0 150px;
  }
  .reader-work-layout {
    display: block;
  }
  .reader-work-side {
    position: static;
    display: grid;
    grid-template-columns: 96px minmax(0, 1fr);
    column-gap: 14px;
    align-items: start;
  }
  .reader-work-cover {
    width: 96px;
    grid-row: 1 / span 4;
  }
  .reader-work-side h1 {
    grid-column: 2;
    margin: 0 0 6px;
    font-size: 25px;
  }
  .reader-byline {
    grid-column: 2;
    font-size: 11px;
  }
  .reader-source-line {
    grid-column: 2;
    margin-top: 6px;
  }
  .reader-work-actions {
    grid-column: 1 / -1;
    margin-top: 16px;
  }
  .reader-work-actions .reader-start {
    flex: 1;
  }
  .reader-binding,
  .reader-description,
  .reader-tags {
    grid-column: 1 / -1;
  }
  .reader-description {
    margin-top: 14px;
    font-size: 11.5px;
    -webkit-line-clamp: 3;
  }
  .reader-tags {
    margin-top: 10px;
  }
  .reader-chapters {
    margin-top: 24px;
  }
  .reader-chapter-tools {
    flex-wrap: wrap;
  }
  .reader-chapter-tools :deep(.atlas-search) {
    flex: 1 1 100%;
    max-width: none;
  }
  .reader-chapter-summary {
    display: none;
  }
}
</style>
