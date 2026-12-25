<script setup lang="ts">
import { computed, onMounted, ref, watch } from 'vue'
import { useRouter } from 'vue-router'
import { HISTORY_PAGE_SIZE, useHistoryStore, type HistoryVO } from '@/entities/history'
import { WorkCoverCard, HISTORY_COVER_GRID } from '@/shared/ui/work-cover-card'
import { onlineSourceApi } from '@/entities/online-source'
import { animeApi } from '@/entities/anime'
import { AppButton } from '@/shared/ui/button'
import { PagedList } from '@/shared/ui/pagination'
import { ReadingState, ReadingToolbar } from '@/shared/ui/reading'
import { VirtualGrid } from '@/shared/ui/virtual-grid'
import { historyCover, historyOpenLabel, groupHistory, historyMeta, historyTarget } from '../model/history-card'
const store = useHistoryStore()
const router = useRouter()
const pageSize = HISTORY_PAGE_SIZE
const pages = computed(() => Math.max(1, Math.ceil(store.total / pageSize)))
const sourceNames = ref<Record<string, string> | null>(null)
const animeSourceIds = ref<Set<string> | null>(null)
const sourceError = ref(false)
const onlineSourceError = ref(false)
const animeSourceError = ref(false)
const sourceReady = ref(false)
const animeSourceReady = ref(false)
let onlineSourceRequested = false
let animeSourceRequested = false
async function ensureOnlineSources(force = false) {
  if (!force && (onlineSourceRequested || !store.list.some((item) => item.kind === 'online'))) return
  onlineSourceRequested = true
  onlineSourceError.value = false
  sourceReady.value = false
  try {
    sourceNames.value = Object.fromEntries((await onlineSourceApi.list()).map((source) => [source.id, source.name]))
  } catch {
    sourceNames.value = null
    onlineSourceError.value = true
  } finally {
    sourceReady.value = true
  }
}
async function ensureAnimeSources(force = false) {
  if (!force && (animeSourceRequested || !store.list.some((item) => item.kind === 'anime'))) return
  animeSourceRequested = true
  animeSourceError.value = false
  animeSourceReady.value = false
  try {
    const result = await animeApi.sources()
    animeSourceIds.value = new Set(result.items.map((source) => source.id))
  } catch {
    animeSourceIds.value = null
    animeSourceError.value = true
  } finally {
    animeSourceReady.value = true
  }
}
async function ensureSourceNames(force = false) {
  await Promise.all([ensureOnlineSources(force), ensureAnimeSources(force)])
  sourceError.value = onlineSourceError.value || animeSourceError.value
}
function openLabel(item: HistoryVO) {
  return historyOpenLabel(item)
}
/** 来源已停用时不把读者送进必然失败的阅读器或作品页。 */
function sourceUnavailable(item: HistoryVO) {
  if (item.kind === 'online') {
    return (
      sourceReady.value && !onlineSourceError.value && sourceNames.value !== null && !sourceNames.value[item.sourceId]
    )
  }
  if (item.kind === 'anime') {
    return (
      animeSourceReady.value &&
      !animeSourceError.value &&
      animeSourceIds.value !== null &&
      !animeSourceIds.value.has(item.sourceId)
    )
  }
  return false
}
async function loadFirst() {
  await store.fetchPage(1)
  await ensureSourceNames()
}
async function loadNext() {
  if (store.loading || store.loadingMore || store.error || store.loadMoreError || !store.hasMore) return
  const next = store.page + 1
  if (next > pages.value) return
  await store.fetchPage(next, true)
  await ensureSourceNames()
}
async function goPage(target: number) {
  if (target < 1 || target > pages.value || target === store.basePage) return
  await store.fetchPage(target)
  await ensureSourceNames()
  window.scrollTo({ top: 0, behavior: 'auto' })
}
function retryMore() {
  store.loadMoreError = ''
  void loadNext()
}
function browseLibrary() {
  void router.push('/library')
}
onMounted(async () => {
  await store.ensureFresh()
  await ensureSourceNames()
})
// 进度保存可能晚于返回历史；失效发生时立即重读，不等下一次进入。
watch(
  () => store.stale,
  (stale) => {
    if (stale) void store.ensureFresh()
  },
)
</script>
<template>
  <section class="ca-collection" aria-label="阅读历史">
    <h1 class="ca-sr-only">阅读历史</h1>
    <ReadingToolbar>
      <template #summary>
        <p class="lib-count">
          <template v-if="store.loading">读取中…</template>
          <template v-else
            ><strong>{{ store.total.toLocaleString('zh-CN') }}</strong> 条阅读记录</template
          >
        </p>
      </template>
    </ReadingToolbar>
    <p v-if="sourceError" class="ca-inline-error" role="alert">
      阅读来源暂时无法加载<AppButton variant="text" @click="ensureSourceNames(true)">重试</AppButton>
    </p>
    <ReadingState v-if="store.loading && !store.list.length" loading :columns="6" />
    <ReadingState
      v-else-if="store.error && !store.list.length"
      error
      :title="store.error"
      action="重试"
      @action="loadFirst"
    />
    <ReadingState v-else-if="!store.list.length" title="暂无阅读记录" action="去漫画库" @action="browseLibrary" />
    <template v-else>
      <PagedList
        :items="store.list"
        :page="store.basePage"
        :page-size="pageSize"
        :total="store.total"
        :loading="store.loading"
        :loading-more="store.loadingMore"
        :append-error="store.loadMoreError"
        :disabled="store.loading"
        label="阅读历史分页"
        @page-change="goPage"
        @load-more="loadNext"
        @retry="retryMore"
      >
        <template #default="{ items }">
          <section v-for="group in groupHistory(items)" :key="group.key" class="history-group">
            <h2 class="history-group-head">
              <span>{{ group.label }}</span>
            </h2>
            <VirtualGrid :items="group.items" item-key="key" v-bind="HISTORY_COVER_GRID">
              <template #default="{ item }">
                <WorkCoverCard
                  surface="reader"
                  :open-label="sourceUnavailable(item) ? `来源不可用《${item.title}》` : openLabel(item)"
                  :item="{ title: item.title, cover: historyCover(item) }"
                  :label="item.kind === 'anime' ? item.chapterTitle : ''"
                  :metadata="[historyMeta(item)]"
                  :disabled="sourceUnavailable(item)"
                  :to="historyTarget(item)"
                />
              </template>
            </VirtualGrid>
          </section>
        </template>
      </PagedList>
    </template>
  </section>
</template>
<style scoped>
.history-group {
  margin-bottom: 10px;
}
.history-group-head {
  display: flex;
  align-items: baseline;
  justify-content: space-between;
  gap: 12px;
  margin: 18px 0 12px;
  padding-bottom: 8px;
  border-bottom: 1px solid var(--atlas-line);
  color: var(--atlas-muted);
  font-family: var(--reader-display-font);
  font-size: 14px;
  font-weight: 400;
  letter-spacing: 0.08em;
}
.history-group-head span:last-child {
  color: var(--atlas-faint);
  font-family: var(--atlas-font);
  font-size: 11px;
  letter-spacing: 0.06em;
}
.history-group:first-child .history-group-head {
  margin-top: 0;
}
</style>
