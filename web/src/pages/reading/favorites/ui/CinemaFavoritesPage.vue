<script setup lang="ts">
import { AppSearch } from '@/shared/ui/search'
import { AppSelect, type AppSelectOption } from '@/shared/ui/select'
import { ref, computed, watch, nextTick, onBeforeUnmount } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { FAVORITES_PAGE_SIZE, useFavoritesStore, type FavoriteItem } from '@/entities/favorite'
import { useOnlineFavorites, type OnlineFavorite } from '@/entities/online-favorite'
import { useAnimeFavoriteStore, type AnimeFavoriteView } from '@/entities/anime'
import { reactionApi } from '@/entities/reaction'
import { getApiErrorMessage } from '@/shared/api/http'
import { AppButton } from '@/shared/ui/button'
import { PagedList } from '@/shared/ui/pagination'
import { ReadingState } from '@/shared/ui/reading'
import { VirtualGrid } from '@/shared/ui/virtual-grid'
import { OnlineFavoritesView } from '@/widgets/online-workspace'
import { FAVORITES_COVER_GRID } from '@/shared/ui/work-cover-card'
import { favoritesQuery, readFavoritesScope, type FavoritesScope } from '../model/favorites-scope'
import AnimeFavoritesPanel from './AnimeFavoritesPanel.vue'
import FavoriteCoverCard from './FavoriteCoverCard.vue'

const store = useFavoritesStore()
const online = useOnlineFavorites()
const anime = useAnimeFavoriteStore()
const busy = computed(() => store.loading || store.loadingMore)
const route = useRoute()
const router = useRouter()
const query = ref('')
const orderOptions: AppSelectOption[] = [
  { value: false, label: '最近喜欢' },
  { value: true, label: '最早喜欢' },
]
const removing = ref<string[]>([])
const actionError = ref('')
type UndoAction = { kind: 'local'; item: FavoriteItem } | { kind: 'online'; item: OnlineFavorite }
const undo = ref<UndoAction | null>(null)
const undoKey = ref(0)
const undoLabel = computed(() =>
  undo.value
    ? undo.value.kind === 'local'
      ? `已取消喜欢《${undo.value.item.comicTitle}》`
      : `已取消收藏《${undo.value.item.title}》`
    : '',
)
let undoTimer: ReturnType<typeof setTimeout> | undefined
const scope = computed<FavoritesScope>(() => readFavoritesScope(route.query))
const localCount = computed(() => (store.loaded && !store.error ? store.total : null))
const onlineCount = computed(() => (online.loaded && !online.error ? online.count : null))
const animeCount = computed(() => (anime.loaded && !anime.error ? anime.count : null))
const searchActive = computed(() => !!query.value.trim())
const visible = computed(() =>
  store.items.filter((item) => item.comicTitle.toLowerCase().includes(query.value.trim().toLowerCase())),
)
const pages = computed(() => Math.max(1, Math.ceil(store.total / FAVORITES_PAGE_SIZE)))
let searchRun = 0
/** 搜索必须覆盖全部收藏，而不是只筛当前已加载页；按页拉完后用同一张网格展示。 */
async function searchAll() {
  const run = ++searchRun
  if (busy.value) {
    await new Promise<void>((resolve) => {
      const stop = watch(busy, (loading) => {
        if (loading) return
        stop()
        resolve()
      })
      if (!busy.value) {
        stop()
        resolve()
      }
    })
  }
  while (run === searchRun && searchActive.value && store.hasMore && !busy.value && !store.error) {
    const next = store.page + 1
    if (next > pages.value) return
    await store.fetchPage(next, true)
  }
}
watch(searchActive, (active) => {
  if (active) void searchAll()
  else searchRun++
})
async function loadNext() {
  if (busy.value || store.error || store.loadMoreError || !store.hasMore) return
  const next = store.page + 1
  if (next > pages.value) return
  await store.fetchPage(next, true)
}
function retryMore() {
  store.loadMoreError = ''
  void loadNext()
}
async function goPage(target: number) {
  if (target < 1 || target > pages.value || target === store.basePage) return
  await store.fetchPage(target)
  window.scrollTo({ top: 0, behavior: 'auto' })
}
function setScope(next: FavoritesScope) {
  if (next === scope.value) return
  void router.replace({ query: favoritesQuery(next) })
}
/** 收藏页签遵循 tablist 键盘约定：左右键切换范围并把焦点带到新页签。 */
function onTabKey(event: KeyboardEvent, current: FavoritesScope) {
  if (event.key !== 'ArrowLeft' && event.key !== 'ArrowRight') return
  event.preventDefault()
  const order: FavoritesScope[] = ['local', 'online', 'anime']
  const index = order.indexOf(current)
  const next = order[(index + (event.key === 'ArrowRight' ? 1 : -1) + order.length) % order.length]!
  setScope(next)
  void nextTick(() => document.getElementById(`favorites-tab-${next}`)?.focus())
}
function openOnlineFavorite(favorite: OnlineFavorite) {
  void router.push({
    name: 'online-catalog',
    query: { source: favorite.sourceId, work: favorite.workKey },
  })
}
function browseOnline() {
  void router.push({ name: 'online-catalog', query: { tab: 'sources' } })
}
function openAnimeFavorite(favorite: AnimeFavoriteView) {
  void router.push({
    name: 'online-catalog',
    query: { medium: 'anime', animeSource: favorite.sourceId, animeWork: favorite.url },
  })
}
function browseAnime() {
  void router.push({ name: 'online-catalog', query: { medium: 'anime' } })
}
function browseLibrary() {
  void router.push('/library')
}
function removeOnlineFavorite(favorite: OnlineFavorite) {
  const snapshot = { ...favorite }
  clearUndo()
  void online.remove(favorite.sourceId, favorite.workKey).then(() => {
    if (online.messageError) return
    undo.value = { kind: 'online', item: snapshot }
    undoKey.value++
    undoTimer = setTimeout(clearUndo, 8000)
  })
}
function clearUndo() {
  clearTimeout(undoTimer)
  undoTimer = undefined
  undo.value = null
}
/** 悬停或键盘焦点落在撤销带上时暂停计时，慢速用户不会在读屏/瞄准时错过。 */
function pauseUndo() {
  clearTimeout(undoTimer)
  undoTimer = undefined
}
function resumeUndo() {
  if (!undo.value || undoTimer) return
  // 横线与计时器共用同一个 8 秒窗口；恢复时同时从满格重新开始。
  undoKey.value++
  undoTimer = setTimeout(clearUndo, 8000)
}
/** 本地喜欢在列表内直接取消；取消后重读已加载窗口，后续页面前移不会留下空位。 */
async function unlike(item: FavoriteItem) {
  if (removing.value.includes(item.targetId) || busy.value) return
  removing.value = [...removing.value, item.targetId]
  actionError.value = ''
  try {
    await reactionApi.set('comic', item.comicId, 'none')
    await store.reloadLoaded()
    clearUndo()
    undo.value = { kind: 'local', item }
    undoKey.value++
    undoTimer = setTimeout(clearUndo, 8000)
  } catch (reason) {
    actionError.value = getApiErrorMessage(reason, '取消喜欢失败，请重试')
  } finally {
    removing.value = removing.value.filter((id) => id !== item.targetId)
  }
}
/** 本地喜欢与在线收藏共用一条撤销带，误触后的恢复规则一致。 */
async function runUndo() {
  const action = undo.value
  if (!action) return
  actionError.value = ''
  try {
    if (action.kind === 'local') {
      await reactionApi.set('comic', action.item.comicId, 'like')
      await store.reloadLoaded()
    } else {
      await online.toggle({
        sourceId: action.item.sourceId,
        workKey: action.item.workKey,
        title: action.item.title,
        author: action.item.author,
        cover: action.item.cover,
        sourceName: action.item.sourceName,
      })
      if (online.messageError) throw new Error(online.message || '撤销失败')
    }
    clearUndo()
  } catch (reason) {
    actionError.value = getApiErrorMessage(reason, '撤销失败，请重试')
  }
}
onBeforeUnmount(clearUndo)
function retryOnline() {
  void online.load()
}
watch(
  scope,
  () => {
    // 三个页签的计数并行读取、互不阻塞；进入页面时同时取三侧，避免页签先空一格。
    void store.ensureFresh()
    if (!online.loaded && !online.loading) void online.load()
    void anime.ensureFresh()
  },
  { immediate: true },
)
</script>
<template>
  <section class="ca-collection favorites-hub" aria-label="收藏">
    <h1 class="ca-sr-only">收藏</h1>
    <header class="favorites-head">
      <nav class="favorites-tabs" role="tablist" aria-label="收藏范围">
        <button
          id="favorites-tab-local"
          type="button"
          role="tab"
          :aria-selected="scope === 'local'"
          :tabindex="scope === 'local' ? 0 : -1"
          aria-controls="favorites-panel-local"
          @click="setScope('local')"
          @keydown="onTabKey($event, 'local')"
        >
          本地喜欢<span v-if="localCount !== null" class="favorites-tab-count">{{ localCount }}</span>
        </button>
        <button
          id="favorites-tab-online"
          type="button"
          role="tab"
          :aria-selected="scope === 'online'"
          :tabindex="scope === 'online' ? 0 : -1"
          aria-controls="favorites-panel-online"
          @click="setScope('online')"
          @keydown="onTabKey($event, 'online')"
        >
          在线收藏<span v-if="onlineCount !== null" class="favorites-tab-count">{{ onlineCount }}</span>
        </button>
        <button
          id="favorites-tab-anime"
          type="button"
          role="tab"
          :aria-selected="scope === 'anime'"
          :tabindex="scope === 'anime' ? 0 : -1"
          aria-controls="favorites-panel-anime"
          @click="setScope('anime')"
          @keydown="onTabKey($event, 'anime')"
        >
          动漫收藏<span v-if="animeCount !== null" class="favorites-tab-count">{{ animeCount }}</span>
        </button>
      </nav>
    </header>

    <div v-if="scope === 'local'" class="favorites-tools">
      <AppSearch v-model="query" label="搜索喜欢的作品" placeholder="搜索喜欢的作品" />
      <AppSelect
        :model-value="store.oldest"
        :options="orderOptions"
        class="favorites-order"
        label="收藏排序"
        variant="inline"
        @update:model-value="
          (value) => {
            store.oldest = Boolean(value)
            void store.fetchPage(1)
          }
        "
      />
    </div>

    <div v-if="scope === 'local'" id="favorites-panel-local" role="tabpanel" aria-labelledby="favorites-tab-local">
      <ReadingState v-if="store.loading && !store.items.length" loading :columns="5" />
      <div v-if="store.error" class="ca-inline-error" role="alert">
        {{ store.error }}<AppButton variant="text" @click="store.fetchPage(1)">重试</AppButton>
      </div>
      <div v-if="actionError" class="ca-inline-error" role="alert">
        {{ actionError }}<AppButton variant="text" @click="actionError = ''">知道了</AppButton>
      </div>
      <template v-if="searchActive">
        <p v-if="busy || store.hasMore" class="ca-muted favorites-search-state" role="status">
          {{ busy ? '正在搜索全部收藏…' : `还有 ${store.total - store.items.length} 项待加载…` }}
        </p>
        <VirtualGrid v-if="visible.length" :items="visible" item-key="targetId" v-bind="FAVORITES_COVER_GRID">
          <template #default="{ item }">
            <FavoriteCoverCard :item="item" :pending="removing.includes(item.targetId)" @toggle-favorite="unlike" />
          </template>
        </VirtualGrid>
        <ReadingState
          v-else-if="!store.loading && !store.hasMore"
          title="没有找到相关作品"
          action="清除搜索"
          @action="query = ''"
        />
      </template>
      <template v-else-if="store.items.length">
        <PagedList
          :items="store.items"
          :page="store.basePage"
          :page-size="FAVORITES_PAGE_SIZE"
          :total="store.total"
          :loading="store.loading"
          :loading-more="store.loadingMore"
          :append-error="store.loadMoreError"
          :disabled="busy"
          label="喜欢分页"
          @page-change="goPage"
          @load-more="loadNext"
          @retry="retryMore"
        >
          <template #default="{ items }">
            <VirtualGrid :items="items" item-key="targetId" v-bind="FAVORITES_COVER_GRID">
              <template #default="{ item }">
                <FavoriteCoverCard :item="item" :pending="removing.includes(item.targetId)" @toggle-favorite="unlike" />
              </template>
            </VirtualGrid>
          </template>
        </PagedList>
      </template>
      <ReadingState
        v-else-if="!store.loading && !store.error"
        title="暂无喜欢的作品"
        action="去漫画库"
        @action="browseLibrary"
      />
    </div>

    <div
      v-else-if="scope === 'online'"
      id="favorites-panel-online"
      role="tabpanel"
      aria-labelledby="favorites-tab-online"
    >
      <OnlineFavoritesView
        surface="reader"
        :items="online.items"
        :loading="online.loading"
        :loaded="online.loaded"
        :error="online.error"
        @open="openOnlineFavorite"
        @remove="removeOnlineFavorite"
        @retry="retryOnline"
        @browse="browseOnline"
        @reload-favorites="retryOnline"
      />
    </div>
    <div v-else id="favorites-panel-anime" role="tabpanel" aria-labelledby="favorites-tab-anime">
      <AnimeFavoritesPanel @open="openAnimeFavorite" @browse="browseAnime" />
    </div>

    <div
      v-if="undo"
      class="favorites-undo"
      role="status"
      @pointerenter="pauseUndo"
      @pointerleave="resumeUndo"
      @focusin="pauseUndo"
      @focusout="resumeUndo"
    >
      <span>{{ undoLabel }}</span>
      <span class="favorites-undo-actions">
        <AppButton variant="text" @click="runUndo">撤销</AppButton>
        <button type="button" class="favorites-undo-close" aria-label="关闭撤销提示" @click="clearUndo">×</button>
      </span>
      <span :key="undoKey" class="favorites-undo-timer" aria-hidden="true"></span>
    </div>
  </section>
</template>
<style scoped>
.favorites-head {
  display: flex;
  align-items: center;
}
.favorites-tabs {
  display: flex;
  align-items: stretch;
  gap: 20px;
}
.favorites-tabs button {
  display: inline-flex;
  align-items: center;
  gap: 6px;
  min-height: 44px;
  padding: 0;
  border: 0;
  border-bottom: 2px solid transparent;
  background: none;
  color: var(--atlas-muted);
  font: inherit;
  font-size: 14px;
  white-space: nowrap;
  cursor: pointer;
}
.favorites-tabs button[aria-selected='true'] {
  color: var(--atlas-text);
  border-bottom-color: var(--atlas-text);
  font-weight: 500;
}
.favorites-tab-count {
  color: var(--atlas-muted);
  font-size: 12px;
  font-variant-numeric: tabular-nums;
}
.favorites-tools {
  position: sticky;
  top: 0;
  z-index: 6;
  display: flex;
  align-items: center;
  gap: 12px;
  margin: 0 0 20px;
  padding: 14px 0 10px;
  background: var(--atlas-bg);
}
.favorites-tools .atlas-search {
  flex: 1;
  min-width: 0;
}
.favorites-tools :deep(.favorites-order) {
  flex: none;
  max-width: 140px;
  min-height: 44px;
  letter-spacing: 0.12em;
}
.favorites-undo {
  position: fixed;
  right: 20px;
  bottom: calc(76px + env(safe-area-inset-bottom));
  left: 20px;
  z-index: 25;
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 12px;
  min-height: 48px;
  padding: 0 6px 0 14px;
  overflow: hidden;
  background: var(--atlas-raised);
  border: 1px solid var(--atlas-control-border);
  font-size: 12px;
}
.favorites-undo-timer {
  position: absolute;
  right: 0;
  bottom: 0;
  left: 0;
  height: 2px;
  background: var(--atlas-text);
  transform-origin: left center;
  animation: favorites-undo-timer 8s linear forwards;
}
@keyframes favorites-undo-timer {
  from {
    transform: scaleX(1);
  }
  to {
    transform: scaleX(0);
  }
}
@media (prefers-reduced-motion: reduce) {
  .favorites-undo-timer {
    animation: none;
    opacity: 0.35;
    transform: none;
  }
}
.favorites-undo:hover .favorites-undo-timer,
.favorites-undo:focus-within .favorites-undo-timer {
  animation-play-state: paused;
}
.favorites-undo-actions {
  display: flex;
  align-items: center;
  gap: 2px;
}
.favorites-undo-close {
  display: inline-grid;
  place-items: center;
  width: 44px;
  height: 44px;
  padding: 0;
  border: 0;
  background: none;
  color: var(--atlas-muted);
  font-size: 18px;
  line-height: 1;
  cursor: pointer;
}
@media (min-width: 900px) {
  .favorites-undo {
    right: 32px;
    bottom: 24px;
    left: auto;
    width: 360px;
  }
}
.favorites-search-state {
  margin: 12px 0 0;
}
@media (max-width: 599px) {
  .favorites-tabs {
    gap: 16px;
  }
  .favorites-tabs button {
    font-size: 13px;
  }
  .favorites-tools :deep(.favorites-order) {
    max-width: 112px;
  }
}
</style>
