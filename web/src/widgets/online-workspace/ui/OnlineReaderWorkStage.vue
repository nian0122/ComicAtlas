<script setup lang="ts">
import { computed, nextTick, ref, watch, onMounted } from 'vue'
import { RouterLink, useRouter } from 'vue-router'
import { RecycleScroller } from 'vue-virtual-scroller'
import type { OnlineChapter, OnlineMangaSummary, OnlineSource, SourceIdentity } from '@/entities/online-source'
import { languageLabel, onlineCoverUrl } from '@/entities/online-source'
import { useOnlineFavorites } from '@/entities/online-favorite'
import { historyApi, type HistoryEntry } from '@/entities/history'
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
  bindingError,
  activeBinding,
  genres,
  openWork,
  retryDetail,
} = useWorkDetail({ downloads: false })

const expanded = ref(false)
const descriptionEl = ref<HTMLElement>()
const descriptionLong = ref(false)
const chapterQuery = ref('')
const reverse = ref(false)
const seenRequested = ref(false)
const topCta = ref<HTMLElement>()
const showStickyCta = ref(false)
const onlineProgress = ref<Extract<HistoryEntry, { kind: 'online' }> | null>(null)
const progressReady = ref(props.surface !== 'reader')
const progressError = ref('')
async function loadOnlineProgress() {
  progressError.value = ''
  if (props.surface !== 'reader') {
    progressReady.value = true
    return
  }
  progressReady.value = false
  onlineProgress.value = null
  let total = 0
  try {
    for (let page = 1; page <= 10; page++) {
      const data = await historyApi.page(page, 50, 'online')
      total = data.total
      const found = data.items.find(
        (item): item is Extract<HistoryEntry, { kind: 'online' }> =>
          item.kind === 'online' && item.sourceId === props.sourceId && item.workKey === props.work.workKey,
      )
      if (found) {
        onlineProgress.value = found
        break
      }
      if (data.items.length < 50 || page * 50 >= data.total) break
    }
    if (!onlineProgress.value && total > 500) {
      progressError.value = '上次位置不在最近 500 条记录中'
    }
  } catch {
    progressError.value = '上次位置读取失败'
  } finally {
    progressReady.value = true
  }
}
onMounted(() => void loadOnlineProgress())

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
const visibleChapters = computed(() => {
  const keyword = chapterQuery.value.trim().toLocaleLowerCase()
  const filtered = ordered.value.filter((chapter) =>
    keyword ? `${chapter.position} ${chapter.title}`.toLocaleLowerCase().includes(keyword) : true,
  )
  return reverse.value ? [...filtered].reverse() : filtered
})
const firstChapter = computed(() => ordered.value[0] ?? null)
const progressChapter = computed(() =>
  onlineProgress.value
    ? (ordered.value.find((chapter) => chapter.key === onlineProgress.value?.chapterKey) ?? null)
    : null,
)
const startChapter = computed(() => progressChapter.value ?? firstChapter.value)
const startLabel = computed(() => {
  if (!progressReady.value) return '读取上次阅读…'
  if (progressError.value) return '从第一话读起（位置未读取）'
  return progressChapter.value ? '继续阅读' : '从第一话读起'
})
const title = computed(() => detail.value?.title || selectedWork.value?.title || props.work.title)
const author = computed(() => detail.value?.author || selectedWork.value?.author || props.work.author)
const status = computed(() => detail.value?.status || '')
const sourceLabel = computed(() => props.source?.name || props.sourceName)
const sourceLanguage = computed(() => (props.source?.language ? languageLabel(props.source.language) : ''))
const sourceExtension = computed(() => props.identity?.extensionName || '')
const workKey = computed(() => selectedWork.value?.workKey ?? props.work.workKey)
const stamp = computed(() => (sourceLabel.value || '来源').slice(0, 1))
const byline = computed(() => [author.value, status.value].filter(Boolean).join(' · '))
const favorite = computed(() => favorites.isFavorite(props.sourceId, workKey.value))
const favoritePending = computed(() => favorites.isPending(props.sourceId, workKey.value))
const favoriteItem = computed(() =>
  favorites.items.find((item) => item.sourceId === props.sourceId && item.workKey === workKey.value),
)
const readerLink = computed(() => {
  const chapter = startChapter.value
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
        <p v-if="onlineProgress" class="reader-progress-note">
          上次读到 {{ onlineProgress.chapterTitle }} · 第 {{ onlineProgress.pageNumber }} 页
        </p>
        <p class="reader-source-line">
          <span class="reader-stamp">{{ stamp }}</span
          >{{ sourceLabel }}
          <template v-if="sourceExtension"> · {{ sourceExtension }}</template>
        </p>
        <div ref="topCta" class="reader-work-actions">
          <template v-if="progressReady">
            <RouterLink
              v-if="readerLink"
              :to="readerLink"
              class="app-button app-button--primary reader-start"
              data-testid="online-start"
            >
              {{ startLabel }}
            </RouterLink>
            <span v-else class="app-button app-button--primary reader-start is-disabled" aria-disabled="true"
              >暂无章节</span
            >
          </template>
          <span v-else class="app-button app-button--primary reader-start is-disabled" aria-disabled="true"
            >读取上次阅读…</span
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
            <OnlineIcon name="bookmark" />
          </AppButton>
        </div>
        <p v-if="progressError" class="reader-progress-note is-error" role="alert">
          {{ progressError }}<AppButton variant="text" @click="loadOnlineProgress">重试</AppButton>
        </p>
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
        </header>
        <div class="reader-chapter-tools">
          <AppSearch v-model="chapterQuery" label="搜索章节" placeholder="搜索章节" data-testid="work-chapter-search" />
          <AppButton variant="text" class="reader-chapter-sort" @click="reverse = !reverse"
            >{{ reverse ? '最新在前' : '最早在前' }}<OnlineIcon name="down" :size="13"
          /></AppButton>
        </div>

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
              :current="item.key === progressChapter?.key"
              :current-page="onlineProgress?.pageNumber"
              surface="reader"
              @open="readChapter"
            />
          </template>
        </RecycleScroller>
        <OnlineState
          v-else-if="chapters.length"
          :surface="surface"
          title="没有匹配的章节"
          message="试试其他章节名称。"
          action="清除搜索"
          @action="chapterQuery = ''"
        />
        <OnlineState v-else :surface="surface" title="作品暂无章节" message="来源没有返回章节内容。" />
      </section>
    </div>

    <div v-if="showStickyCta && progressReady && readerLink" class="reader-sticky-cta">
      <span>{{ title }}</span>
      <RouterLink class="app-button app-button--primary" :to="readerLink">{{ startLabel }}</RouterLink>
    </div>
  </article>
</template>

<style scoped>
.work-stage--reader {
  width: 100%;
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
  font-family: var(--reader-display-font);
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
  font-family: var(--reader-display-font);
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
.reader-progress-note {
  margin: 2px 0 0;
  color: var(--atlas-faint);
  font-size: 11px;
  letter-spacing: 0.04em;
}
.reader-progress-note.is-error {
  color: var(--atlas-error);
}
.reader-progress-note .app-button {
  margin-left: 4px;
  min-height: 44px;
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
  height: 44px;
  padding: 0 30px;
  font-size: 11.5px;
  letter-spacing: 0.16em;
}
.reader-start.is-disabled {
  opacity: 0.42;
  cursor: not-allowed;
}
.reader-work-actions .app-button.is-icon {
  width: 44px;
  height: 44px;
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
  font-family: var(--reader-display-font);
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
.reader-chapter-sort {
  min-height: 44px;
  margin-left: auto;
  color: var(--atlas-muted);
  font-size: 11px;
  letter-spacing: 0.08em;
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
  height: 44px;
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
}
</style>
