<script setup lang="ts">
import { computed, nextTick, reactive, ref, watch } from 'vue'
import { RouterLink } from 'vue-router'
import { reactionKey, type ManagedReaction, type ReactionType } from '@/entities/managed-reaction'
import { clearReaction } from '@/features/manage-reactions'
import { getApiErrorMessage } from '@/shared/api/http'
import { ManagementIcon, ManagementVideoPreview } from '@/shared/ui/management'
import { AppSelect, type AppSelectOption, type AppSelectValue } from '@/shared/ui/select'
import { AppDialog } from '@/shared/ui/dialog'
import { ManagementPagedFeed } from '@/shared/ui/pagination'
import ManagementReactionConfirm from './ManagementReactionConfirm.vue'
import ManagementRecycleConfirm from './ManagementRecycleConfirm.vue'
import ReactionMark from './ReactionMark.vue'
import { useReactionBoard, type ReactionBoardCounts } from '../model/use-reaction-board'
import { useReactionRecycle } from '../model/use-reaction-recycle'
import { canRecycleDislike, type RecycleGroup, type RecyclePreview } from '../model/recycle'

const targetTypeOptions: AppSelectOption[] = [
  { value: 'comic', label: '漫画' },
  { value: 'chapter', label: '章节' },
  { value: 'media', label: '媒体' },
]
const mediaTypeOptions: AppSelectOption[] = [
  { value: '', label: '全部媒体' },
  { value: 'image', label: '图片' },
  { value: 'video', label: '视频' },
]
const orderOptions: AppSelectOption[] = [
  { value: false, label: '最近标记优先' },
  { value: true, label: '最早标记优先' },
]

/*
 * 设计契约 · 本地标记账本
 * THESIS：本地标记是一份判断账本，不是漫画列表的附件；喜欢/不喜欢与对象类型是页面的口径，
 *   默认喜欢 + 漫画，先看“我留下了什么”，再决定修改、清除或回收不喜欢的章节/媒体。
 * OWN-WORLD：管理台近黑画布、1px 分隔线、Atlas 红单一强调、表中性控件；不喜欢只用红色文字
 *   与危险按钮表态，不用大面积红底。
 * STORY：进入本地标记 → 看喜欢的漫画（可去读、取消喜欢）→ 切换不喜欢/章节/媒体 → 勾选后修改、
 *   清除或回收；不喜欢的章节/媒体在同一工具栏回收。
 * FIRST VIEWPORT：页签；一行筛选（喜欢/不喜欢、漫画/章节/媒体、媒体类型、时间、包含回收内容、
 *   恢复默认）与右侧回收筛选结果、全选已加载、网格/列表；下方一个网格或紧凑列表。
 * FORM：收藏页内的单列表账本；独立的标记整理页与入口已删除。
 * FINISH：unreviewed and undocumented is unfinished; this build ends with the finish review, the verdict, and DESIGN.md.
 */
const props = defineProps<{ revision: number; writable: boolean }>()
const emit = defineEmits<{ counts: [payload: ReactionBoardCounts] }>()
const b = reactive(useReactionBoard(props))
const recycleFlow = reactive(
  useReactionRecycle({
    writable: () => props.writable,
    onRecycled: () => {
      b.selected = []
      b.notice = '已提交回收任务，请在任务中心查看。'
      void b.feed.load()
    },
  }),
)
const display = ref<'grid' | 'row'>('grid')
const root = ref<HTMLElement>()
const verdictOptions = [
  { value: 'like' as const, label: '喜欢' },
  { value: 'dislike' as const, label: '不喜欢' },
]
function setVerdict(value: 'like' | 'dislike') {
  if (b.query.value === value) return
  b.query.value = value
  b.applyFilters()
}
function selectAllLoaded(event: Event) {
  b.selectAllLoaded()
  ;(event.target as HTMLInputElement).checked = b.allLoadedSelected
}
const emptyTitle = computed(() => (b.hasFilters ? '没有符合当前筛选的标记' : '还没有本地标记'))
const emptyMessage = computed(() =>
  b.hasFilters
    ? '恢复默认可查看喜欢的漫画，或切换喜欢/不喜欢与对象类型。'
    : '在阅读端作品详情点击喜欢，或到漫画管理给漫画、章节或媒体标记喜欢或不喜欢。',
)
watch(
  () => [b.counts.total, b.counts.loading, b.counts.failed, b.counts.defaultScope],
  () => emit('counts', { ...b.counts }),
  { immediate: true },
)

async function clearOne(item: ManagedReaction) {
  if (item.targetType !== 'comic' || item.value !== 'like' || !props.writable) return
  const index = b.feed.rows.findIndex((row) => reactionKey(row) === reactionKey(item))
  b.error = ''
  b.notice = ''
  try {
    await clearReaction('comic', item.targetId)
    b.notice = `已取消喜欢《${item.title}》`
    b.selected = []
    await b.feed.load()
    await nextTick()
    const cards = root.value?.querySelectorAll<HTMLElement>('[data-reaction-target]') ?? []
    if (!cards.length) {
      root.value?.querySelector<HTMLElement>('.mw-empty .mw-button')?.focus()
      return
    }
    const target = cards[Math.min(Math.max(index, 0), cards.length - 1)]
    target?.querySelector<HTMLElement>('a, button')?.focus()
  } catch (reason) {
    b.error = getApiErrorMessage(reason, '取消喜欢失败，请重试')
  }
}

interface RecycleItem {
  targetId: string
  targetType: ReactionType
  previewUrl?: string | null
}
function previews(items: RecycleItem[]): RecyclePreview[] {
  return items.map((item) => ({ id: item.targetId, url: item.previewUrl ?? null }))
}
function canRecycle() {
  return props.writable && !b.feed.loading && !b.feed.listFailed && !recycleFlow.busy
}
function recycle(groups: RecycleGroup[]) {
  if (!canRecycle() || !groups.length) return
  void recycleFlow.recycle({ groups })
}
function recycleOne(item: ManagedReaction) {
  if (!canRecycleDislike(item)) return
  recycle([
    { targetType: item.targetType, scope: 'ids', ids: [item.targetId], mediaType: '', previews: previews([item]) },
  ])
}
function recycleSelected() {
  const grouped = new Map<ReactionType, RecycleItem[]>()
  for (const item of b.selectedDislikes) {
    const items = grouped.get(item.targetType) ?? []
    items.push(item)
    grouped.set(item.targetType, items)
  }
  recycle(
    [...grouped].map(([targetType, items]) => ({
      targetType,
      scope: 'ids',
      ids: items.map((item) => item.targetId),
      mediaType: '',
      previews: previews(items),
    })),
  )
}
/** 整批回收只提交当前筛选范围（不喜欢 + 章节或媒体），数量取服务端总数。 */
function recycleFiltered() {
  const targetType = b.query.targetType
  if (!b.filterRecycle.available || (targetType !== 'chapter' && targetType !== 'media')) return
  recycle([
    {
      targetType,
      scope: 'filter',
      ids: [],
      mediaType: b.query.mediaType,
      previews: previews(b.feed.rows.filter((item) => item.targetType === targetType && !item.hidden)),
    },
  ])
}

const preview = ref<string | null>(null),
  failed = ref(false),
  previewVersion = ref(0)
const previewItems = computed(() =>
  b.feed.rows.filter((item) => item.targetType === 'media' && !item.hidden && Boolean(item.contentUrl)),
)
const previewIndex = computed(() =>
  preview.value ? previewItems.value.findIndex((item) => reactionKey(item) === preview.value) : -1,
)
const previewItem = computed(() => previewItems.value[previewIndex.value] ?? null)
function openPreview(item: ManagedReaction) {
  if (item.hidden || !item.contentUrl) return
  failed.value = false
  previewVersion.value++
  preview.value = reactionKey(item)
}
async function closePreview() {
  const key = preview.value ?? ''
  preview.value = null
  await nextTick()
  document
    .querySelector<HTMLButtonElement>(`[data-reaction-preview="${CSS.escape(key)}"]`)
    ?.focus({ preventScroll: true })
}
function stepPreview(delta: number) {
  const next = previewItems.value[previewIndex.value + delta]
  if (!next) return
  failed.value = false
  previewVersion.value++
  preview.value = reactionKey(next)
}
function retryPreview() {
  failed.value = false
  previewVersion.value++
}
/** 管理端预览图片优先读取轻量副本；视频没有质量变体，仍使用内容地址。 */
function previewSource(item: ManagedReaction): string | undefined {
  return item.mediaType === 'video' ? item.contentUrl : (item.previewUrl ?? item.contentUrl)
}
</script>
<template>
  <div ref="root" class="rating" :class="{ 'rating-is-command': b.commandOpen }">
    <div class="rating-bar">
      <div v-if="!b.commandOpen" class="rating-filters" role="search" aria-label="筛选标记">
        <div class="rating-scope" role="group" aria-label="标记值">
          <button
            v-for="option in verdictOptions"
            :key="option.value"
            type="button"
            class="rating-scope-button"
            :class="{ active: b.query.value === option.value }"
            :aria-pressed="b.query.value === option.value"
            :disabled="b.feed.loading"
            @click="setVerdict(option.value)"
          >
            {{ option.label }}
          </button>
        </div>
        <AppSelect
          :model-value="b.query.targetType"
          :options="targetTypeOptions"
          label="标记对象类型"
          :disabled="b.feed.loading"
          @update:model-value="
            (value: AppSelectValue) => {
              b.query.targetType = value as ReactionType
              b.applyFilters()
            }
          "
        />
        <AppSelect
          v-if="b.query.targetType === 'media'"
          :model-value="b.query.mediaType"
          :options="mediaTypeOptions"
          label="标记媒体类型"
          :disabled="b.feed.loading"
          @update:model-value="
            (value: AppSelectValue) => {
              b.query.mediaType = value as '' | 'image' | 'video'
              b.applyFilters()
            }
          "
        />
        <AppSelect
          :model-value="b.query.oldest"
          :options="orderOptions"
          label="标记时间排序"
          :disabled="b.feed.loading"
          @update:model-value="
            (value: AppSelectValue) => {
              b.query.oldest = Boolean(value)
              b.applyFilters()
            }
          "
        />
        <label class="rating-toggle"
          ><input
            v-model="b.query.includeTrashed"
            type="checkbox"
            :disabled="b.feed.loading"
            @change="b.applyFilters()"
          />包含回收内容</label
        >
        <button v-if="b.hasFilters" class="mw-button rating-clear" :disabled="b.feed.loading" @click="b.clearFilters()">
          恢复默认
        </button>
      </div>
      <div v-if="!b.commandOpen" class="rating-actions">
        <button
          v-if="b.filterRecycle.available"
          class="mw-button mw-button-danger rating-bulk"
          :title="`移入回收站：当前筛选下全部 ${b.feed.total} 项不喜欢${b.filterRecycle.unit}，不限本页`"
          :disabled="!writable || b.feed.loading || b.feed.listFailed || recycleFlow.busy"
          @click="recycleFiltered"
        >
          <ManagementIcon name="trash" :size="14" />回收筛选中的 {{ b.feed.total }} 项{{ b.filterRecycle.unit }}
        </button>
        <label v-if="b.feed.rows.length" class="rating-select-all"
          ><input
            type="checkbox"
            :checked="b.allLoadedSelected"
            :disabled="b.feed.loading || b.feed.listFailed || !writable"
            :aria-label="`全选已加载的标记（已加载 ${b.feed.rows.length} / 共 ${b.feed.total} 项）`"
            :title="`只选择已加载的 ${b.feed.rows.length} 项，共 ${b.feed.total} 项`"
            @change="selectAllLoaded"
          />全选已加载</label
        >
        <div class="mw-view-switch rating-views" role="group" aria-label="标记显示">
          <button
            type="button"
            class="mw-icon-button"
            aria-label="网格视图"
            :aria-pressed="display === 'grid'"
            :class="{ active: display === 'grid' }"
            @click="display = 'grid'"
          >
            <ManagementIcon name="grid" /></button
          ><button
            type="button"
            class="mw-icon-button"
            aria-label="列表视图"
            :aria-pressed="display === 'row'"
            :class="{ active: display === 'row' }"
            @click="display = 'row'"
          >
            <ManagementIcon name="list" />
          </button>
        </div>
      </div>
      <div v-if="b.commandOpen" class="rating-selection" role="toolbar" aria-label="所选标记操作">
        <span class="rating-selection-count">已选 {{ b.selected.length }} / 100 项</span>
        <button class="mw-button" @click="b.selected = []">清除选择</button>
        <span class="rating-selection-spacer" />
        <button
          v-if="b.selectedDislikes.length"
          class="mw-button rating-selection-recycle"
          :disabled="b.feed.loading || b.feed.listFailed || recycleFlow.busy"
          @click="recycleSelected"
        >
          <ManagementIcon name="trash" :size="14" />回收所选 {{ b.selectedDislikes.length }} 项
        </button>
        <button class="mw-button" :disabled="!writable || !b.canEdit" @click="b.clear()">清除标记</button>
        <button class="mw-button mw-button-primary" :disabled="!writable || !b.canEdit" @click="b.edit()">
          修改标记
        </button>
      </div>
    </div>
    <p v-if="b.error" class="mw-error" role="alert">{{ b.error }}</p>
    <p v-if="b.notice" class="mw-notice" role="status">{{ b.notice }}</p>
    <p v-if="recycleFlow.error && !recycleFlow.open" class="mw-error" role="alert">{{ recycleFlow.error }}</p>
    <p v-if="b.feed.listFailed && b.feed.rows.length" class="mw-muted">以下为上次成功结果，重新读取后才能继续。</p>

    <p v-if="b.feed.loading && !b.feed.rows.length" class="mw-loading">正在读取本地标记…</p>
    <div v-else-if="b.feed.listFailed && !b.feed.rows.length" class="mw-empty" role="alert">
      <ManagementIcon name="warning" :size="32" />
      <h2>暂时无法读取本地标记</h2>
      <p>{{ b.feed.error || '请检查本机管理服务后重试。' }}</p>
      <button class="mw-button" @click="b.feed.load()">重试读取</button>
    </div>
    <div v-else-if="!b.feed.rows.length" class="mw-empty">
      <ManagementIcon name="heart" :size="32" />
      <h2>{{ emptyTitle }}</h2>
      <p>{{ emptyMessage }}</p>
      <button v-if="b.hasFilters" class="mw-button" @click="b.clearFilters()">恢复默认</button>
      <RouterLink v-else class="mw-button" to="/manage">去漫画库</RouterLink>
    </div>
    <ManagementPagedFeed
      v-else
      :items="b.feed.rows"
      :page="b.feed.page"
      :total="b.feed.total"
      :loading="b.feed.loading"
      :loading-more="b.feed.loadingMore"
      :append-error="b.feed.appendError"
      :disabled="b.feed.listFailed || !b.feed.hasLoaded"
      label="本地标记分页"
      @page-change="b.feed.changePage"
      @load-more="b.feed.loadMore"
      @retry="b.feed.retryLoadMore"
    >
      <template #default="{ items }">
        <div
          :class="[
            display === 'grid' ? 'mw-file-collection mw-file-grid' : 'rating-rows',
            { 'is-selecting': b.commandOpen, 'mw-selection-mode': b.commandOpen },
          ]"
        >
          <ReactionMark
            v-for="item in items"
            :key="reactionKey(item)"
            :item="item"
            :mode="display === 'grid' ? 'grid' : 'row'"
            :selected="b.selectedKeys.has(reactionKey(item))"
            :selectable="writable && !b.feed.listFailed && item.canChange"
            :writable="writable"
            :busy="b.feed.loading || b.feed.listFailed"
            @toggle="b.toggle(item)"
            @preview="openPreview(item)"
            @recycle="recycleOne(item)"
            @clear="clearOne(item)"
          />
        </div>
      </template>
    </ManagementPagedFeed>
    <ManagementReactionConfirm
      :open="b.confirmOpen"
      :items="b.confirmItems"
      :mode="b.confirmMode"
      scope="management"
      @close="b.confirmOpen = false"
      @saved="b.saved($event.length)"
    />
    <ManagementRecycleConfirm
      :open="recycleFlow.open"
      :busy="recycleFlow.busy"
      :error="recycleFlow.error"
      :summary="recycleFlow.summary"
      :items="recycleFlow.items"
      :previews="recycleFlow.previews"
      :group-count="recycleFlow.groups.length"
      :pending-count="recycleFlow.pendingCount"
      :expires-at="recycleFlow.expiresAt"
      :can-submit="recycleFlow.canSubmit"
      :target-types="recycleFlow.groups.map((group) => group.targetType)"
      @close="recycleFlow.close"
      @submit="recycleFlow.submit"
    />
    <AppDialog
      :open="!!previewItem"
      :title="previewItem?.title || '媒体预览'"
      class="rating-media-dialog"
      @close="closePreview"
    >
      <template v-if="previewItem"
        ><div v-if="failed" class="mw-empty">
          <p>当前媒体无法预览，可从所属章节检查格式和文件。</p>
          <button class="mw-button" @click="retryPreview">重试预览</button>
        </div>
        <ManagementVideoPreview
          v-else-if="previewItem.mediaType === 'video'"
          :key="previewVersion"
          :src="previewSource(previewItem) ?? ''"
          :label="previewItem.title"
          @failed="failed = true"
        /><img
          v-else
          :key="previewVersion"
          :src="previewSource(previewItem)"
          :alt="previewItem.title"
          @error="failed = true"
        />
        <footer class="rating-preview-bar">
          <button
            class="mw-button"
            type="button"
            aria-label="上一项媒体"
            :disabled="previewIndex <= 0"
            @click="stepPreview(-1)"
          >
            上一项
          </button>
          <span class="rating-preview-index">{{ previewIndex + 1 }} / {{ previewItems.length }}</span>
          <button
            class="mw-button"
            type="button"
            aria-label="下一项媒体"
            :disabled="previewIndex >= previewItems.length - 1"
            @click="stepPreview(1)"
          >
            下一项
          </button>
        </footer>
      </template>
    </AppDialog>
  </div>
</template>
<style scoped>
.rating {
  min-width: 0;
}
.rating-bar {
  display: grid;
  grid-template-columns: minmax(0, 1fr) auto;
  align-items: center;
  gap: 10px 16px;
  padding: 4px 0 14px;
}
.rating-filters {
  display: flex;
  align-items: center;
  flex-wrap: wrap;
  gap: 10px;
  min-width: 0;
}
.rating-filters .app-select-trigger {
  max-width: 190px;
}
/* 标记值是页面的第一层口径：三档点选，选中项压一条 2px 朱砂刻度。 */
.rating-scope {
  display: inline-flex;
  padding: 2px;
  border: 1px solid var(--atlas-control-border);
  border-radius: var(--atlas-radius-control);
  background: var(--atlas-control-fill);
}
.rating-scope-button {
  position: relative;
  min-height: var(--atlas-control-compact);
  padding: 0 14px;
  border: 0;
  border-radius: max(0px, calc(var(--atlas-radius-control) - 2px));
  background: transparent;
  color: var(--atlas-muted);
  font: inherit;
  font-size: 13px;
  white-space: nowrap;
  transition:
    background-color var(--atlas-control-transition),
    color var(--atlas-control-transition);
}
.rating-scope-button:hover:not(:disabled, .active) {
  background: var(--atlas-control-fill-hover);
  color: var(--atlas-text);
}
.rating-scope-button.active {
  background: var(--atlas-raised);
  color: var(--atlas-text);
  font-weight: 500;
}
.rating-scope-button.active::after {
  position: absolute;
  right: 10px;
  bottom: 0;
  left: 10px;
  height: 2px;
  background: var(--atlas-accent);
  content: '';
}
.rating-toggle {
  display: inline-flex;
  align-items: center;
  gap: 7px;
  color: var(--atlas-muted);
  font-size: 12px;
  white-space: nowrap;
  cursor: pointer;
}
.rating-actions {
  display: flex;
  align-items: center;
  justify-content: flex-end;
  flex-wrap: wrap;
  gap: 12px;
  justify-self: end;
}
.rating-bulk {
  min-height: var(--atlas-control-compact);
  padding: 6px 12px;
  font-size: 12px;
}
.rating-select-all {
  display: inline-flex;
  align-items: center;
  gap: 7px;
  color: var(--atlas-muted);
  font-size: 12px;
  white-space: nowrap;
  cursor: pointer;
}
.rating-views {
  justify-self: end;
}
.rating-selection {
  grid-column: 1 / -1;
  position: relative;
  display: flex;
  align-items: center;
  flex-wrap: wrap;
  gap: 10px;
  width: 100%;
  min-height: 42px;
  font-size: 12px;
}
/* 进入整理时一条强调线自左展开，是页面唯一一处编排动作。 */
.rating-selection::after {
  content: '';
  position: absolute;
  inset: auto 0 -1px;
  height: 1px;
  background: var(--atlas-accent);
  transform-origin: left;
  animation: rating-command-in 180ms cubic-bezier(0.16, 1, 0.3, 1) both;
}
@keyframes rating-command-in {
  from {
    transform: scaleX(0);
  }
  to {
    transform: scaleX(1);
  }
}
.rating-selection-count {
  color: var(--atlas-text);
  font-weight: 500;
  font-variant-numeric: tabular-nums;
  white-space: nowrap;
}
.rating-selection-spacer {
  flex: 1;
  min-width: 8px;
}
.rating-selection-recycle {
  color: var(--atlas-error);
}
.rating-rows {
  display: flex;
  flex-direction: column;
  padding-bottom: 4px;
}
.rating-media-dialog {
  width: min(1040px, calc(100vw - 32px));
  max-width: calc(100vw - 32px);
}
.rating-media-dialog img {
  display: block;
  width: 100%;
  max-height: 74vh;
  object-fit: contain;
}
.rating-media-dialog .mw-video-preview {
  --mw-video-preview-max-height: 74vh;
}
.rating-preview-bar {
  display: flex;
  align-items: center;
  justify-content: flex-end;
  gap: 12px;
  padding-top: 12px;
}
.rating-preview-index {
  color: var(--atlas-muted);
  font-size: 12px;
  font-variant-numeric: tabular-nums;
}
@media (min-width: 761px) {
  /* 整理期间把整理行吸在应用栏下，勾选后不必滚回顶部才能提交。 */
  .rating-is-command .rating-bar {
    position: sticky;
    top: var(--mw-appbar-height);
    z-index: 4;
    background: var(--mw-canvas);
  }
}
@media (max-width: 760px) {
  .rating-bar {
    grid-template-columns: minmax(0, 1fr);
  }
  .rating-actions {
    justify-self: stretch;
    justify-content: space-between;
  }
  .rating-views {
    margin-left: auto;
  }
}
@media (max-width: 600px) {
  .rating-filters {
    display: grid;
    grid-template-columns: repeat(2, minmax(0, 1fr));
  }
  .rating-scope {
    grid-column: 1 / -1;
    display: grid;
    grid-template-columns: repeat(2, minmax(0, 1fr));
  }
  .rating-scope-button {
    padding: 0 6px;
  }
  .rating-filters .app-select-trigger {
    max-width: none;
    width: 100%;
  }
  .rating-toggle {
    align-self: center;
    min-height: 30px;
  }
}
@media (prefers-reduced-motion: reduce) {
  .rating-selection::after {
    animation: none;
  }
}
</style>
