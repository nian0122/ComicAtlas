<script setup lang="ts">
import { computed, onBeforeUnmount, ref, watch } from 'vue'
import {
  onlineCoverUrl,
  onlineSourceApi,
  type OnlineChapter,
  type OnlineMangaSummary,
  type OnlinePageItem,
} from '@/entities/online-source'
import { getApiErrorMessage } from '@/shared/api/http'
import {
  ManagementActionMenu,
  ManagementCoverDensity,
  ManagementIcon,
  ManagementImage,
  ManagementMediaPreview,
  type ManagementPreviewItem,
} from '@/shared/ui/management'
import { VirtualGrid } from '@/shared/ui/virtual-grid'
import { useChapterNavigation } from '../model/chapter-navigation'
import type { WorkDetailModel } from '../model/use-work-detail'
import OnlineIcon from './OnlineIcon.vue'

const props = defineProps<{
  sourceId: string
  work: OnlineMangaSummary
  chapter: OnlineChapter
  model: WorkDetailModel
}>()

const { openInBrowser } = useChapterNavigation()
const pages = ref<OnlinePageItem[]>([])
const loading = ref(false)
const error = ref('')
const previewIndex = ref<number | null>(null)
const pageJump = ref('')
const tileSize = ref(138)
const gridWrap = ref<HTMLElement>()
const gridWidth = ref(0)
let generation = 0
let controller: AbortController | undefined
let gridObserver: ResizeObserver | undefined

const columns = computed(() => {
  if (!gridWidth.value) return 6
  return Math.max(2, Math.floor((gridWidth.value + 14) / (tileSize.value + 14)))
})

const state = computed(() => props.model.chapterStates.value[props.chapter.key])
const read = computed(() => Boolean(state.value?.read))
const bookmarked = computed(() => Boolean(state.value?.bookmarked))
const previewItems = computed<ManagementPreviewItem[]>(() =>
  pages.value.map((page, index) => {
    const url = pageUrl(page) ?? ''
    return {
      id: String(index),
      title: `第 ${index + 1} 页`,
      mediaType: 'image',
      src: url,
      thumb: url,
    }
  }),
)
const previewActive = computed(() => (previewIndex.value === null ? '' : String(previewIndex.value)))

function pageUrl(page: OnlinePageItem | null) {
  return page ? onlineCoverUrl(props.sourceId, page.url) : null
}

async function loadPages() {
  generation += 1
  controller?.abort()
  const current = generation
  controller = new AbortController()
  pages.value = []
  pageJump.value = ''
  error.value = ''
  loading.value = true
  try {
    const result = await onlineSourceApi.pages(props.sourceId, props.work.workKey, props.chapter.key, controller.signal)
    if (current !== generation) return
    pages.value = result.items
  } catch (cause) {
    if (current !== generation || controller.signal.aborted) return
    error.value = getApiErrorMessage(cause, '章节页面读取失败')
  } finally {
    if (current === generation) loading.value = false
  }
}

function openBrowser() {
  openInBrowser(props.chapter, props.sourceId, props.work.workKey)
}

function jumpToPage() {
  const page = Number.parseInt(pageJump.value, 10)
  if (!Number.isFinite(page) || page < 1 || page > pages.value.length) return
  previewIndex.value = page - 1
}

function observeGridWidth() {
  gridObserver?.disconnect()
  gridObserver = undefined
  if (!gridWrap.value || typeof ResizeObserver === 'undefined') return
  gridObserver = new ResizeObserver((entries) => {
    const width = entries[0]?.contentRect.width ?? 0
    if (width > 0) gridWidth.value = width
  })
  gridObserver.observe(gridWrap.value)
}

watch(() => props.chapter.key, loadPages, { immediate: true })
watch(gridWrap, observeGridWidth, { flush: 'post' })
onBeforeUnmount(() => {
  generation += 1
  controller?.abort()
  gridObserver?.disconnect()
})
</script>

<template>
  <article class="online-chapter-stage" data-testid="online-chapter-stage">
    <div class="chapter-stage-toolbar">
      <div class="chapter-stage-summary">
        <strong>{{ loading ? '正在读取…' : `共 ${pages.length} 页` }}</strong>
        <span v-if="read" class="chapter-stage-state">已读</span>
        <span v-if="bookmarked" class="chapter-stage-state">书签</span>
      </div>
      <span class="chapter-stage-spacer" aria-hidden="true"></span>
      <form class="chapter-stage-jump" @submit.prevent="jumpToPage">
        <label for="online-chapter-page-jump">跳至</label>
        <input
          id="online-chapter-page-jump"
          v-model="pageJump"
          type="number"
          min="1"
          :max="pages.length || undefined"
          inputmode="numeric"
          aria-label="跳至页码"
          :disabled="!pages.length"
        />
        <button class="mw-button" type="submit" :disabled="!pages.length">跳转</button>
      </form>
      <div class="chapter-stage-density">
        <ManagementCoverDensity :model-value="tileSize" label="缩略图" @update:model-value="tileSize = $event" />
      </div>
      <ManagementActionMenu label="章节操作" trigger-test-id="online-chapter-actions">
        <button type="button" class="atlas-menu-item" data-testid="chapter-stage-browser" @click="openBrowser">
          <OnlineIcon name="external" :size="15" />在浏览器打开
        </button>
        <button
          type="button"
          class="atlas-menu-item"
          data-testid="chapter-stage-read"
          @click="model.toggleRead(chapter.key)"
        >
          <OnlineIcon name="check" :size="15" />{{ read ? '取消已读' : '标记为已读' }}
        </button>
        <button
          type="button"
          class="atlas-menu-item"
          data-testid="chapter-stage-bookmark"
          @click="model.toggleBookmarked(chapter.key)"
        >
          <OnlineIcon name="tag" :size="15" />{{ bookmarked ? '移除书签' : '添加书签' }}
        </button>
        <button type="button" class="atlas-menu-item" data-testid="chapter-stage-refresh" @click="loadPages()">
          <OnlineIcon name="refresh" :size="15" />刷新页面
        </button>
      </ManagementActionMenu>
    </div>

    <div v-if="loading" class="mw-loading" role="status">
      <ManagementIcon name="loading" class="mw-spin" />正在读取章节页面…
    </div>
    <p v-else-if="error" class="mw-error" role="alert">
      {{ error }}<button class="mw-button" @click="loadPages()">重试</button>
    </p>
    <div v-else-if="pages.length" ref="gridWrap" class="online-chapter-pages" data-testid="online-chapter-pages">
      <VirtualGrid
        :items="pages"
        item-key="index"
        :columns="columns"
        :compact-columns="columns"
        :phone-columns="3"
        :aspect-ratio="1.25"
        :extra-row-height="46"
        :compact-extra-row-height="44"
        :column-gap="14"
        :row-gap="24"
        :compact-column-gap="10"
        :compact-row-gap="20"
      >
        <template #default="{ item, index }">
          <button
            type="button"
            class="online-page-tile"
            :aria-label="`预览第 ${index + 1} 页`"
            :data-testid="`online-page-${index + 1}`"
            @click="previewIndex = index"
          >
            <span class="online-page-image">
              <ManagementImage :src="pageUrl(item)" :alt="`第 ${index + 1} 页`" />
            </span>
            <span class="online-page-caption">
              <span class="online-page-title">第 {{ index + 1 }} 页</span>
              <span v-if="item.width > 0 && item.height > 0" class="online-page-meta"
                >{{ item.width }} × {{ item.height }}</span
              >
            </span>
          </button>
        </template>
      </VirtualGrid>
    </div>
    <div v-else class="mw-empty" data-testid="online-chapter-pages-empty">
      <ManagementIcon name="image" :size="22" />
      <h2>来源没有返回页面</h2>
      <p>章节可能已下架，或页面读取失败。</p>
      <button class="mw-button" @click="loadPages()">重试读取</button>
    </div>

    <ManagementMediaPreview
      :items="previewItems"
      :active="previewActive"
      :title="chapter.title || '章节'"
      @close="previewIndex = null"
      @change="previewIndex = Number($event)"
    />
  </article>
</template>

<style scoped>
.online-chapter-stage {
  min-width: 0;
  padding-bottom: 40px;
}
.chapter-stage-toolbar {
  position: sticky;
  top: var(--mw-appbar-height);
  z-index: 4;
  display: flex;
  flex-wrap: wrap;
  align-items: center;
  gap: 10px 16px;
  padding: 12px 0;
  border-bottom: 1px solid var(--atlas-line);
  background: var(--mw-canvas);
}
.chapter-stage-summary {
  display: flex;
  flex-wrap: wrap;
  align-items: center;
  gap: 10px;
  color: var(--atlas-muted);
  font-size: 12px;
  font-variant-numeric: tabular-nums;
}
.chapter-stage-summary strong {
  color: var(--atlas-text);
  font-weight: 600;
}
.chapter-stage-state {
  color: var(--atlas-faint);
  font-size: 11px;
}
.chapter-stage-spacer {
  flex: 1 1 auto;
}
.chapter-stage-jump {
  display: inline-flex;
  align-items: center;
  gap: 6px;
  color: var(--atlas-muted);
  font-size: 11px;
  white-space: nowrap;
}
.chapter-stage-jump input {
  width: 64px;
  height: 34px;
  padding: 0 8px;
  border: 1px solid var(--atlas-control-border);
  border-radius: var(--atlas-radius-control);
  background: var(--atlas-control-fill);
  color: var(--atlas-text);
  font: inherit;
  font-size: 12px;
  font-variant-numeric: tabular-nums;
}
.chapter-stage-jump input:focus-visible {
  outline: 2px solid var(--atlas-control-focus);
  outline-offset: 2px;
}
.chapter-stage-jump .mw-button {
  height: 34px;
  min-height: 34px;
  padding: 0 10px;
}
.chapter-stage-toolbar :deep(.mw-action-menu) {
  margin-left: 8px;
}
.online-chapter-pages {
  margin-top: 16px;
}
.online-page-tile {
  position: relative;
  display: flex;
  flex-direction: column;
  width: 100%;
  padding: 0;
  border: 0;
  background: none;
  color: var(--atlas-text);
  font: inherit;
  text-align: left;
  cursor: pointer;
}
.online-page-image {
  display: grid;
  place-items: center;
  width: 100%;
  aspect-ratio: 4 / 5;
  overflow: hidden;
  border: 1px solid var(--atlas-line);
  border-radius: var(--atlas-radius-inner);
  background: var(--atlas-surface);
  transition: border-color var(--atlas-control-transition);
}
.online-page-tile:hover .online-page-image {
  border-color: var(--atlas-control-border-hover);
}
.online-page-image :deep(img) {
  display: block;
  width: 100%;
  height: 100%;
  object-fit: contain;
}
.online-page-caption {
  display: flex;
  flex-direction: column;
  gap: 2px;
  min-width: 0;
  padding-top: 7px;
}
.online-page-title {
  overflow: hidden;
  color: var(--atlas-text);
  font-size: 13px;
  line-height: 1.4;
  text-overflow: ellipsis;
  white-space: nowrap;
}
.online-page-meta {
  overflow: hidden;
  color: var(--atlas-faint);
  font-size: 11px;
  line-height: 1.5;
  font-variant-numeric: tabular-nums;
  text-overflow: ellipsis;
  white-space: nowrap;
}
.online-page-tile:focus-visible {
  outline: 2px solid var(--atlas-control-focus);
  outline-offset: 2px;
  border-radius: var(--atlas-radius-inner);
}
@media (max-width: 760px) {
  .chapter-stage-toolbar {
    position: static;
  }
  .chapter-stage-density {
    margin-left: 0;
  }
  .chapter-stage-toolbar :deep(.mw-action-menu) {
    margin-left: 0;
  }
}
</style>
