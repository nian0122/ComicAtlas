<script setup lang="ts">
import { computed, onMounted, ref } from 'vue'
import { useRouter } from 'vue-router'
import { useHistoryStore, type HistoryVO } from '@/entities/history'
import { WorkCoverCard, HISTORY_COVER_GRID } from '@/shared/ui/work-cover-card'
import { onlineSourceApi } from '@/entities/online-source'
import { AppButton } from '@/shared/ui/button'
import { PagedList } from '@/shared/ui/pagination'
import { ReadingState, ReadingToolbar } from '@/shared/ui/reading'
import { VirtualGrid } from '@/shared/ui/virtual-grid'
import { historyCover, historyMeta, historySource, historyTarget, historyWhen } from '../model/history-card'
const store = useHistoryStore()
const router = useRouter()
const pageSize = 48
const pages = computed(() => Math.max(1, Math.ceil(store.total / pageSize)))
const sourceNames = ref<Record<string, string> | null>(null)
const sourceError = ref(false)
let sourceRequested = false
async function ensureSourceNames(force = false) {
  if (!force && (sourceRequested || !store.list.some((item) => item.kind === 'online'))) return
  sourceRequested = true
  sourceError.value = false
  try {
    sourceNames.value = Object.fromEntries((await onlineSourceApi.list()).map((source) => [source.id, source.name]))
  } catch {
    sourceNames.value = null
    sourceError.value = true
  }
}
/** 时间线第二行：先时间，再来源身份；来源名不参与页码那一行，避免挤掉页码。 */
function subline(item: HistoryVO) {
  return [historyWhen(item), historySource(item, sourceNames.value)].filter(Boolean).join(' · ')
}
function openLabel(item: HistoryVO) {
  const meta = [historyMeta(item), subline(item)].filter(Boolean).join('，')
  return `${item.completed ? '查看' : '继续阅读'}《${item.title}》${meta ? `，${meta}` : ''}`
}
/** 本地条目回作品详情；在线条目回在线作品页，不再只在本地条目上给详情入口。 */
function detailsTarget(item: HistoryVO) {
  if (item.kind === 'local') return `/comic/${item.comicId}`
  return { name: 'online-catalog' as const, query: { source: item.sourceId, work: item.workKey } }
}
async function loadFirst() {
  await store.fetchPage(1)
  void ensureSourceNames()
}
async function loadNext() {
  if (store.loading || store.loadingMore || store.error || store.loadMoreError || !store.hasMore) return
  const next = store.page + 1
  if (next > pages.value) return
  await store.fetchPage(next, true)
  void ensureSourceNames()
}
async function goPage(target: number) {
  if (target < 1 || target > pages.value || target === store.basePage) return
  await store.fetchPage(target)
  void ensureSourceNames()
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
  if (!store.list.length) await loadFirst()
})
</script>
<template>
  <section class="ca-collection" aria-label="阅读历史">
    <ReadingToolbar>
      <template #summary>
        <p class="lib-count">
          <strong>{{ store.total.toLocaleString('zh-CN') }}</strong> 条阅读记录
        </p>
      </template>
    </ReadingToolbar>
    <p v-if="sourceError" class="ca-inline-error" role="alert">
      阅读来源暂时无法加载<AppButton variant="text" @click="ensureSourceNames(true)">重试</AppButton>
    </p>
    <ReadingState v-if="store.loading && !store.list.length" loading />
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
          <VirtualGrid :items="items" item-key="key" v-bind="HISTORY_COVER_GRID">
            <template #default="{ item }">
              <WorkCoverCard
                surface="reader"
                :open-label="openLabel(item)"
                :item="{ title: item.title, cover: historyCover(item) }"
                :metadata="[historyMeta(item)]"
                :subline="subline(item)"
                :details-to="detailsTarget(item)"
                :to="historyTarget(item)"
              />
            </template>
          </VirtualGrid>
        </template>
      </PagedList>
    </template>
  </section>
</template>
<style scoped></style>
