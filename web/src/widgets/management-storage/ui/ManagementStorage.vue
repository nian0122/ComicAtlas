<script setup lang="ts">
import { AppSearch } from '@/shared/ui/search'
import { AppSelect, type AppSelectOption } from '@/shared/ui/select'
import { computed, nextTick, ref, watch } from 'vue'
import { AppPagination, ManagementPagedFeed } from '@/shared/ui/pagination'
import { operationBlockers, StorageUsageSummary, type Statistics, type StorageObject } from '@/entities/storage'
import { comicCoverUrl } from '@/entities/comic'
import { ManagementIcon, ManagementActionMenu, ManagementImage, formatBytes, formatDate } from '@/shared/ui/management'
import {
  actualBarLabel as describeBar,
  actualPercent as percentOf,
  actualSegments as buildActualSegments,
  attentionItems as buildAttentionItems,
  attentionLabel as findAttentionLabel,
  deltaClass as resolveDeltaClass,
  deltaHint as resolveDeltaHint,
  freePercent as computeFreePercent,
  listCountLabel as describeListCount,
  nonRegisteredUsage,
  observedMediaBytes,
  observedTotal as sumObserved,
  observedUsage,
  refreshStatusLabel as describeRefreshStatus,
  registeredBytes,
  signedBytes as formatSigned,
  sortLabel as describeSort,
  visibleAttention as filterVisibleAttention,
  type StorageAttention,
  type StorageSort,
} from '../model/storage-derive'
import { useStorageRanking } from '../model/use-storage-ranking'
import { useStorageDetail } from '../model/use-storage-detail'

const props = defineProps<{ statistics: Statistics; writable: boolean; busy: boolean }>()
const emit = defineEmits<{
  recover: []
  audit: []
  refresh: []
  generate: [objects: StorageObject[]]
  'generate-single': [object: StorageObject]
  release: [kind: 'comics' | 'chapters', id: string, title: string]
  releaseBatch: [ids: string[]]
}>()

const ranking = useStorageRanking(() => props.statistics)
const detail = useStorageDetail(() => props.statistics)
const {
  records,
  selection,
  selected,
  allSelected,
  partial,
  page,
  total,
  keyword,
  sort,
  attention,
  loading,
  loadingMore,
  hasLoaded,
  listError,
  appendError,
  load,
  searchStorage,
  changeSort,
  setAttention,
  clearAttention,
  changePage,
  loadMore,
} = ranking
const { current, chapters, chapterPage, chapterTotal, detailLoading, error, inspect, close } = detail
const inspectorEl = ref<HTMLElement>()
watch(current, async (value) => {
  if (!value || !window.matchMedia('(max-width: 1050px)').matches) return
  await nextTick()
  inspectorEl.value?.scrollIntoView({ block: 'nearest' })
  inspectorEl.value?.focus({ preventScroll: true })
})

const inventory = computed(() => props.statistics.inventory)
const observation = computed(() => props.statistics.observation)
const scanning = computed(() => ['queued', 'running', 'cancelling'].includes(props.statistics.refresh?.status ?? ''))
const bytes = computed(() => registeredBytes(inventory.value))
const observed = computed(() => observedUsage(observation.value))
const observedTotal = computed(() => sumObserved(observed.value))
const observedMedia = computed(() => observedMediaBytes(observation.value))
const nonRegistered = computed(() => nonRegisteredUsage(observed.value))
const nonRegisteredBytes = computed(() => nonRegistered.value.reduce((sum, item) => sum + item.usage.bytes, 0))
const actualSegments = computed(() => buildActualSegments(observation.value, nonRegisteredBytes.value))
const actualBarLabel = computed(() => describeBar(actualSegments.value, formatBytes))
const delta = computed(() => observedMedia.value - bytes.value)
const deltaClass = computed(() => resolveDeltaClass(delta.value))
const deltaHint = computed(() => resolveDeltaHint(delta.value))
const refreshStatusLabel = computed(() => describeRefreshStatus(props.statistics.refresh?.status ?? ''))
const freePercent = computed(() => computeFreePercent(props.statistics.device))
const attentionItems = computed(() => buildAttentionItems(inventory.value, formatBytes))
const visibleAttention = computed(() => filterVisibleAttention(attentionItems.value))
const hasAttention = computed(() => visibleAttention.value.length > 0)
const attentionLabel = computed(() => findAttentionLabel(attentionItems.value, attention.value))
const sortOptions: AppSelectOption[] = [
  { value: 'totalBytes', label: '登记大小' },
  { value: 'hqBytes', label: '原件大小' },
  { value: 'lqBytes', label: '轻量副本大小' },
  { value: 'title', label: '标题' },
]
const sortLabel = computed(() => describeSort(sort.value as StorageSort))
const listCountLabel = computed(() =>
  describeListCount({
    hasLoaded: hasLoaded.value,
    total: total.value,
    listError: listError.value,
    attention: attention.value as StorageAttention | '',
    attentionLabel: attentionLabel.value,
    sortLabel: sortLabel.value,
  }),
)
function actualPercent(value: number) {
  return percentOf(value, observedTotal.value)
}
function signedBytes(value: number) {
  return formatSigned(value, formatBytes)
}
</script>

<template>
  <section class="mw-storage-hero" aria-label="媒体卷占用">
    <div class="mw-storage-hero-main">
      <div class="mw-storage-hero-head">
        <div>
          <p class="mw-storage-label">媒体卷实际占用</p>
          <strong v-if="observation" class="mw-storage-figure">{{ formatBytes(observedTotal) }}</strong>
          <strong v-else class="mw-storage-figure is-unscanned">尚未扫描</strong>
          <p v-if="observation" class="mw-muted">上次扫描 {{ formatDate(observation.finishedAt) }}</p>
          <p v-if="scanning" class="mw-storage-hint">扫描进行中，完成后更新实际占用；进度与结果见任务中心。</p>
          <p v-else-if="!observation" class="mw-storage-hint">扫描后显示盘上实际占用、临时文件与回收空间。</p>
        </div>
        <button class="mw-button" :disabled="!writable || scanning" :aria-busy="scanning" @click="emit('refresh')">
          <ManagementIcon name="scan" />{{ scanning ? '正在扫描' : '扫描媒体卷' }}
        </button>
      </div>
      <template v-if="observation">
        <div class="mw-storage-bar" role="img" :aria-label="actualBarLabel">
          <span
            v-for="segment in actualSegments"
            :key="segment.key"
            :class="`mw-seg-${segment.key}`"
            :style="{ width: actualPercent(segment.bytes) }"
          />
        </div>
        <div class="mw-storage-bar-legend mw-storage-legend">
          <span v-for="segment in actualSegments" :key="segment.key"
            ><i :class="`mw-seg-${segment.key}`" />{{ segment.name }} {{ formatBytes(segment.bytes) }}</span
          >
          <span v-if="!actualSegments.length" class="mw-muted">媒体卷为空</span>
        </div>
        <p v-if="nonRegisteredBytes" class="mw-storage-note">
          非登记占用 {{ formatBytes(nonRegisteredBytes) }}：{{
            nonRegistered.map((item) => `${item.name} ${formatBytes(item.usage.bytes)}`).join(' · ')
          }}
        </p>
        <p v-else class="mw-storage-note is-muted">没有临时、暂存、回收、导出或保留旧版本文件。</p>
      </template>
    </div>
    <div class="mw-storage-hero-side">
      <div class="mw-storage-side">
        <span>登记占用</span>
        <strong>{{ formatBytes(bytes) }}</strong>
        <small
          >原件 {{ formatBytes(inventory.hq.bytes) }} · 副本 {{ formatBytes(inventory.lq.bytes) }} · 封面
          {{ formatBytes(inventory.covers.bytes) }}</small
        >
      </div>
      <div v-if="observation" class="mw-storage-side">
        <span>实际与登记差额</span>
        <strong :class="deltaClass">{{ signedBytes(delta) }}</strong>
        <small>{{ deltaHint }}</small>
      </div>
      <div v-if="statistics.device" class="mw-storage-side">
        <span>磁盘可用</span>
        <strong>{{ formatBytes(statistics.device.availableBytes) }}</strong>
        <div class="mw-storage-free" role="img" :aria-label="`磁盘可用 ${freePercent}%`">
          <span :style="{ width: `${freePercent}%` }" />
        </div>
        <small>{{ freePercent }}% 可用</small>
      </div>
    </div>
  </section>

  <details class="mw-observation">
    <summary>上次完整扫描</summary>
    <p v-if="!observation" class="mw-muted">尚未扫描媒体卷。</p>
    <template v-else>
      <div class="mw-storage-scan-meta">
        <span>开始 {{ formatDate(observation.startedAt) }}</span>
        <span>完成 {{ formatDate(observation.finishedAt) }}</span>
      </div>
      <p class="mw-muted">
        观测所属任务：<code>{{ observation.taskId }}</code>
      </p>
      <dl class="mw-storage-scan-grid">
        <div v-for="entry in observed" :key="entry.key">
          <dt>{{ entry.name }}</dt>
          <dd>{{ formatBytes(entry.usage.bytes) }} · {{ entry.usage.files }} 个文件</dd>
        </div>
      </dl>
    </template>
    <p v-if="statistics.refresh">
      最近扫描：{{ refreshStatusLabel }}
      {{ scanning ? '· 进度与结果见任务中心' : `· 已处理 ${statistics.refresh.completedCount} 项` }}
    </p>
    <p class="mw-muted">占用扫描只计量文件，不检查媒体完整性；失败或取消时保留上次完整结果。</p>
  </details>

  <section class="mw-storage-attention" aria-label="可优化项">
    <div class="mw-storage-attention-head">
      <h2>可优化</h2>
      <span v-if="hasAttention" class="mw-muted">按登记指标筛选作品</span>
    </div>
    <div v-if="hasAttention" class="mw-storage-attention-list">
      <button
        v-for="item in visibleAttention"
        :key="item.key"
        type="button"
        class="mw-attention"
        :class="{ active: attention === item.key }"
        :aria-pressed="attention === item.key"
        @click="setAttention(item.key)"
      >
        <span>{{ item.label }}</span>
        <strong>{{ item.value }}</strong>
        <small>{{ item.hint }}</small>
      </button>
    </div>
    <p v-else class="mw-muted">当前没有待优化的存储项目。</p>
  </section>

  <div class="mw-section-tools">
    <div class="mw-storage-section-title">
      <h2>作品占用</h2>
      <span class="mw-muted">{{ listCountLabel }}</span>
    </div>
    <ManagementActionMenu label="恢复与维护"
      ><button class="mw-button" :disabled="!writable" @click="emit('recover')">扫盘恢复</button>
      <p>从媒体卷恢复缺失的作品登记。</p>
      <button class="mw-button" :disabled="busy" @click="emit('audit')">回收文件核对</button>
      <p>核对回收历史中的文件，与空间扫描分开。</p></ManagementActionMenu
    >
  </div>
  <div class="mw-toolbar mw-storage-toolbar" role="search" aria-label="搜索与筛选作品">
    <AppSearch v-model="keyword" label="搜索存储作品" placeholder="搜索作品" :disabled="busy" @search="searchStorage" />
    <AppSelect
      class="mw-storage-sort"
      :model-value="sort"
      :options="sortOptions"
      label="作品排序"
      :disabled="busy"
      @update:model-value="changeSort"
    />
    <span v-if="attention" class="mw-storage-filter">
      {{ attentionLabel }}
      <button type="button" aria-label="清除可优化筛选" @click="clearAttention">
        <ManagementIcon name="close" :size="12" />
      </button>
    </span>
  </div>
  <p v-if="error" class="mw-error" role="alert">{{ error }}</p>
  <p v-if="listError" class="mw-error" role="alert">{{ listError }}</p>
  <p v-if="listError" class="mw-muted">
    {{ hasLoaded ? '以下为上次成功读取的作品占用，请重新读取后再处理。' : '数量暂不可用，读取失败不代表没有作品。' }}
  </p>
  <div class="mw-storage-workspace" :class="{ 'mw-storage-detail-open': current || detailLoading }">
    <div>
      <div v-if="loading" class="mw-loading" role="status">正在读取占用排行…</div>
      <div v-else-if="listError && !records.length" class="mw-empty">
        <p>暂时无法读取作品占用</p>
        <button class="mw-button" @click="load()">重试读取作品占用</button>
      </div>
      <div v-else-if="!records.length" class="mw-empty">
        <ManagementIcon name="storage" :size="40" />
        <h2>{{ attention ? '当前筛选下没有作品' : total ? '本页没有作品' : '还没有可统计的作品' }}</h2>
        <p>
          {{
            attention
              ? '清除筛选后查看全部作品。'
              : total
                ? '请刷新列表后重试。'
                : '导入漫画后，这里会按登记占用显示排行。'
          }}
        </p>
        <button v-if="attention" class="mw-button" @click="clearAttention">清除筛选</button>
      </div>
      <template v-else>
        <div class="mw-storage-list-head">
          <label class="mw-storage-select-all">
            <input
              type="checkbox"
              aria-label="选择已加载全部作品"
              :checked="allSelected"
              :indeterminate.prop="partial"
              :disabled="busy || loading || !!listError"
              @change="selection.selectAll"
            />
            <span>全选已加载</span>
          </label>
          <div v-if="selected.length" class="mw-storage-selection">
            <span class="mw-selection">已选 {{ selected.length }} 部</span>
            <button
              type="button"
              class="mw-button"
              :disabled="!writable || loading || !!listError"
              @click="
                emit(
                  'generate',
                  records.filter((item) => selected.includes(item.id)),
                )
              "
            >
              生成轻量副本
            </button>
            <button
              type="button"
              class="mw-button mw-button-danger"
              :disabled="!writable || loading || !!listError"
              @click="emit('releaseBatch', selected)"
            >
              预览释放图片原件
            </button>
          </div>
        </div>
        <ManagementPagedFeed
          :items="records"
          :page="page"
          :total="total"
          :loading="loading"
          :loading-more="loadingMore"
          :append-error="appendError"
          :disabled="!!listError || !hasLoaded"
          label="作品占用分页"
          @page-change="changePage"
          @load-more="loadMore"
          @retry="loadMore"
        >
          <template #default="{ items }">
            <article
              v-for="item in items"
              :key="item.id"
              class="mw-storage-row"
              :class="{ active: current?.id === item.id }"
            >
              <input
                type="checkbox"
                :aria-label="`选择存储作品${item.title}`"
                :checked="selected.includes(item.id)"
                :disabled="busy || !!listError"
                @change="selection.toggle(item.id)"
              /><button class="mw-storage-cover" :aria-label="`查看存储明细${item.title}`" @click="inspect(item.id)">
                <ManagementImage :src="comicCoverUrl(item.id)" :alt="item.title" />
              </button>
              <div class="mw-storage-row-copy">
                <button class="mw-file-title" @click="inspect(item.id)">{{ item.title }}</button>
                <div class="mw-storage-meta">
                  <span>{{ item.inventory.chapters }} 章 · {{ item.inventory.images }} 图</span>
                  <span v-if="(item.inventory.missingLq ?? 0) > 0" class="mw-storage-flag">
                    缺 {{ item.inventory.missingLq }} 张副本
                  </span>
                </div>
                <div class="mw-storage-components">
                  <span>原件 {{ formatBytes(item.inventory.hq.bytes) }}</span
                  ><span>副本 {{ formatBytes(item.inventory.lq.bytes) }}</span
                  ><span>封面 {{ formatBytes(item.inventory.covers.bytes) }}</span>
                </div>
              </div>
              <strong>{{ formatBytes(item.totalBytes) }}</strong>
            </article>
          </template>
        </ManagementPagedFeed>
      </template>
    </div>
    <aside
      v-if="current || detailLoading"
      ref="inspectorEl"
      class="mw-storage-inspector"
      tabindex="-1"
      aria-label="作品占用详情"
    >
      <div class="mw-storage-inspector-head">
        <h3>作品占用</h3>
        <button class="mw-icon-button" aria-label="关闭作品占用详情" @click="close">
          <ManagementIcon name="close" />
        </button>
      </div>
      <p v-if="detailLoading" role="status">正在读取明细…</p>
      <template v-else-if="current"
        ><h2>{{ current.title }}</h2>
        <StorageUsageSummary :object="current" />
        <div class="mw-storage-inspector-actions">
          <button
            class="mw-button"
            :disabled="!writable || !current.operations.generateLq.canSubmit"
            @click="current && emit('generate-single', current)"
          >
            生成轻量副本
          </button>
          <p v-if="!current.operations.generateLq.canSubmit" class="mw-muted">
            {{ operationBlockers(current.operations.generateLq.blockers) }}
          </p>
          <button
            class="mw-button mw-button-danger"
            :disabled="!writable"
            @click="emit('release', 'comics', current.id, current.title)"
          >
            预览释放整部图片原件
          </button>
          <p v-if="!current.operations.releaseHq.canSubmit" class="mw-muted">
            {{ operationBlockers(current.operations.releaseHq.blockers) }}
          </p>
        </div>
        <h3>章节占用</h3>
        <div v-for="chapter in chapters" :key="chapter.id" class="mw-chapter-usage">
          <div class="mw-chapter-copy">
            <span>{{ chapter.title }}</span>
            <small v-if="(chapter.inventory.missingLq ?? 0) > 0">缺 {{ chapter.inventory.missingLq }} 张副本</small>
          </div>
          <strong>{{ formatBytes(chapter.totalBytes) }}</strong
          ><button
            class="mw-button"
            :disabled="!writable"
            :aria-label="'预览释放' + chapter.title + '图片原件'"
            @click="emit('release', 'chapters', chapter.id, chapter.title)"
          >
            释放原件
          </button>
        </div>
        <div class="mw-inline-actions">
          <AppPagination
            :page="chapterPage"
            :pages="Math.max(1, Math.ceil(chapterTotal / 20))"
            :disabled="detailLoading"
            label="作品章节分页"
            @change="inspect(current.id, $event)"
          /></div
      ></template>
    </aside>
  </div>
</template>

<style scoped>
.mw-storage-hero {
  display: grid;
  grid-template-columns: minmax(0, 1fr) 300px;
  gap: var(--atlas-space-6);
  padding: var(--atlas-space-2) 0 var(--atlas-space-6);
  border-bottom: 1px solid var(--atlas-line);
}
.mw-storage-hero-main {
  min-width: 0;
}
.mw-storage-hero-head {
  display: flex;
  justify-content: space-between;
  gap: var(--atlas-space-4);
  align-items: flex-start;
}
.mw-storage-label {
  margin: 0 0 var(--atlas-space-2);
  color: var(--atlas-muted);
  font-size: 12px;
}
.mw-storage-figure {
  display: block;
  font-size: 30px;
  font-weight: 500;
  line-height: 1.15;
  font-variant-numeric: tabular-nums;
}
.mw-storage-figure.is-unscanned {
  color: var(--atlas-faint);
  font-size: 22px;
}
.mw-storage-figure + p {
  margin: var(--atlas-space-2) 0 0;
}
.mw-storage-hint {
  margin: var(--atlas-space-2) 0 0;
  max-width: 58ch;
  color: var(--atlas-faint);
  font-size: 11px;
  line-height: 1.5;
}
.mw-storage-bar {
  display: flex;
  height: 8px;
  border-radius: 4px;
  overflow: hidden;
  background: var(--atlas-raised);
  margin-top: var(--atlas-space-4);
}
.mw-seg-hq {
  background: var(--atlas-muted);
}
.mw-seg-lq {
  background: var(--atlas-text);
}
.mw-seg-covers {
  background: var(--atlas-faint);
}
.mw-seg-other {
  background: var(--atlas-warning);
}
.mw-storage-bar-legend {
  display: flex;
  flex-wrap: wrap;
  gap: var(--atlas-space-2) var(--atlas-space-4);
  margin-top: var(--atlas-space-3);
  color: var(--atlas-muted);
  font-size: 12px;
}
.mw-storage-bar-legend span {
  display: inline-flex;
  align-items: center;
  gap: var(--atlas-space-2);
}
.mw-storage-bar-legend i {
  width: 8px;
  height: 8px;
  border-radius: 2px;
}
.mw-storage-note {
  margin: 12px 0 0;
  color: var(--atlas-muted);
  font-size: 12px;
  overflow-wrap: anywhere;
}
.mw-storage-note.is-muted {
  color: var(--atlas-faint);
}
.mw-storage-hero-side {
  display: grid;
  align-content: start;
  gap: var(--atlas-space-4);
  border-left: 1px solid var(--atlas-line);
  padding-left: var(--atlas-space-6);
}
.mw-storage-side {
  display: grid;
  gap: var(--atlas-space-1);
}
.mw-storage-side > span {
  color: var(--atlas-muted);
  font-size: 12px;
}
.mw-storage-side > strong {
  font-size: 18px;
  font-weight: 500;
  font-variant-numeric: tabular-nums;
}
.mw-storage-side > strong.is-positive {
  color: var(--atlas-warning);
}
.mw-storage-side > strong.is-negative {
  color: var(--atlas-error);
}
.mw-storage-side > small {
  color: var(--atlas-faint);
  font-size: 11px;
  overflow-wrap: anywhere;
}
.mw-storage-free {
  height: 4px;
  margin-top: 2px;
  border-radius: 2px;
  overflow: hidden;
  background: var(--atlas-line);
}
.mw-storage-free > span {
  display: block;
  height: 100%;
  border-radius: 2px;
  background: var(--atlas-text);
}
.mw-observation {
  margin-top: var(--atlas-space-4);
}
.mw-storage-scan-meta {
  display: flex;
  flex-wrap: wrap;
  gap: var(--atlas-space-2) var(--atlas-space-4);
  color: var(--atlas-muted);
  font-size: 12px;
}
.mw-storage-scan-grid {
  display: grid;
  grid-template-columns: repeat(auto-fit, minmax(168px, 1fr));
  gap: var(--atlas-space-3) var(--atlas-space-5);
  margin: var(--atlas-space-4) 0;
}
.mw-storage-scan-grid dt {
  color: var(--atlas-muted);
  font-size: 12px;
}
.mw-storage-scan-grid dd {
  margin: 4px 0 0;
  font-size: 12px;
  font-variant-numeric: tabular-nums;
}
.mw-storage-attention {
  padding: var(--atlas-space-5) 0 0;
}
.mw-storage-attention-head {
  display: flex;
  align-items: baseline;
  justify-content: space-between;
  gap: var(--atlas-space-3);
  margin-bottom: var(--atlas-space-2);
}
.mw-storage-attention-head h2 {
  margin: 0;
  font-size: 14px;
  font-weight: 600;
}
.mw-storage-attention-list {
  display: flex;
  flex-wrap: wrap;
  gap: var(--atlas-space-2);
}
.mw-attention {
  display: grid;
  gap: var(--atlas-space-1);
  padding: var(--atlas-space-2) var(--atlas-space-3);
  border: 1px solid var(--atlas-line);
  border-radius: 8px;
  background: var(--atlas-surface);
  color: var(--atlas-text);
  text-align: left;
  cursor: pointer;
  transition:
    border-color 160ms ease,
    background 160ms ease;
}
.mw-attention > span {
  color: var(--atlas-muted);
  font-size: 11px;
}
.mw-attention > strong {
  font-size: 14px;
  font-weight: 500;
  font-variant-numeric: tabular-nums;
}
.mw-attention > small {
  color: var(--atlas-faint);
  font-size: 11px;
}
.mw-attention:hover {
  border-color: var(--atlas-control-border-hover);
}
.mw-attention.active {
  border-color: var(--atlas-accent);
  background: var(--atlas-accent-soft);
}
.mw-attention.active > span {
  color: var(--atlas-text);
}
.mw-storage-section-title {
  display: flex;
  align-items: baseline;
  gap: var(--atlas-space-3);
  min-width: 0;
  flex: 1;
}
.mw-storage-section-title h2 {
  margin: 0;
}
.mw-storage-toolbar {
  display: flex;
  align-items: center;
  gap: var(--atlas-space-2);
  flex-wrap: wrap;
}
.mw-storage-toolbar .atlas-search {
  flex: 1 1 260px;
  min-width: 220px;
  max-width: 380px;
}
.mw-storage-sort {
  flex: 0 0 auto;
  max-width: 160px;
}
.mw-storage-list-head {
  display: flex;
  align-items: center;
  flex-wrap: wrap;
  gap: var(--atlas-space-2) var(--atlas-space-3);
  min-height: 40px;
  padding: 0 0 var(--atlas-space-2);
  border-bottom: 1px solid var(--atlas-line);
  font-size: 12px;
}
.mw-storage-select-all {
  display: inline-flex;
  align-items: center;
  gap: var(--atlas-space-2);
  color: var(--atlas-text);
  white-space: nowrap;
}
.mw-storage-select-all input {
  width: 16px;
  height: 16px;
  margin: 0;
}
.mw-storage-selection {
  display: flex;
  align-items: center;
  flex-wrap: wrap;
  flex: 0 0 auto;
  gap: var(--atlas-space-2);
  max-width: 100%;
  margin-left: auto;
}
.mw-storage-selection .mw-selection {
  flex: 0 0 auto;
  white-space: nowrap;
  font-size: 12px;
  font-variant-numeric: tabular-nums;
}
.mw-storage-selection .mw-button {
  flex: 0 0 auto;
}
.mw-storage-filter {
  display: inline-flex;
  align-items: center;
  gap: 6px;
  padding: 4px 9px;
  border: 1px solid var(--atlas-line);
  border-radius: 3px;
  color: var(--atlas-muted);
  font-size: 11px;
}
.mw-storage-filter button {
  display: inline-flex;
  border: 0;
  padding: 0;
  background: transparent;
  color: inherit;
  cursor: pointer;
}
.mw-storage-workspace.mw-storage-detail-open {
  grid-template-columns: minmax(0, 1fr) 320px;
}
.mw-storage-row {
  display: grid;
  grid-template-columns: 18px 44px minmax(0, 1fr) auto;
  gap: var(--atlas-space-3);
  align-items: center;
  padding: var(--atlas-space-3);
  margin: 0 calc(var(--atlas-space-3) * -1);
  border-radius: 8px;
  border-bottom: 1px solid var(--atlas-line);
}
.mw-storage-row:hover {
  background: var(--atlas-raised);
}
.mw-storage-row.active {
  background: var(--atlas-selected);
}
.mw-storage-row > strong {
  white-space: nowrap;
  font-size: 13px;
  font-weight: 500;
  font-variant-numeric: tabular-nums;
}
.mw-storage-cover {
  width: 44px;
}
.mw-storage-components {
  margin-top: var(--atlas-space-1);
  font-size: 11px;
}
.mw-storage-meta {
  display: flex;
  flex-wrap: wrap;
  align-items: center;
  gap: var(--atlas-space-1) var(--atlas-space-3);
  margin-top: var(--atlas-space-1);
  color: var(--atlas-muted);
  font-size: 11px;
}
.mw-storage-flag {
  color: var(--atlas-warning);
}
.mw-storage-flag.is-warn {
  color: var(--atlas-error);
}
.mw-storage-inspector {
  width: 100%;
  min-width: 0;
}
.mw-storage-inspector-head {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: var(--atlas-space-2);
  margin-bottom: var(--atlas-space-4);
}
.mw-storage-inspector-head h3 {
  margin: 0;
  font-size: 13px;
  font-weight: 600;
}
.mw-storage-inspector h2 {
  font-size: 18px;
  line-height: 1.35;
}
.mw-storage-inspector-actions {
  display: grid;
  gap: 8px;
  margin: var(--atlas-space-4) 0;
}
.mw-chapter-copy {
  display: grid;
  gap: var(--atlas-space-1);
  min-width: 0;
}
.mw-chapter-copy small {
  color: var(--atlas-warning);
  font-size: 11px;
}
@media (min-width: 1051px) {
  .mw-storage-inspector {
    position: sticky;
    top: 16px;
    align-self: start;
    max-height: calc(100dvh - 32px);
    overflow-y: auto;
  }
}
@media (max-width: 1180px) {
  .mw-storage-hero {
    grid-template-columns: minmax(0, 1fr) 260px;
  }
  .mw-storage-workspace.mw-storage-detail-open {
    grid-template-columns: minmax(0, 1fr) 300px;
  }
}
@media (max-width: 760px) {
  .mw-storage-hero {
    grid-template-columns: 1fr;
    gap: 18px;
  }
  .mw-storage-hero-head {
    flex-direction: column;
  }
  .mw-storage-hero-side {
    grid-template-columns: 1fr;
    border-left: 0;
    border-top: 1px solid var(--atlas-line);
    padding: 16px 0 0;
  }
  .mw-storage-row {
    grid-template-columns: 18px 40px minmax(0, 1fr) auto;
    gap: 10px;
    padding: 12px 8px;
    margin: 0 -8px;
  }
  .mw-storage-row > strong {
    margin-left: 0;
  }
  .mw-storage-toolbar .atlas-search {
    flex-basis: 100%;
    max-width: none;
  }
}
</style>

<style scoped>
.mw-storage-legend {
  display: flex;
  flex-wrap: wrap;
  gap: 12px 22px;
  color: var(--atlas-muted);
  font-size: 12px;
  margin-top: 14px;
}
.mw-storage-legend span {
  display: flex;
  gap: var(--atlas-space-2);
  align-items: center;
}
.mw-storage-legend i {
  width: 8px;
  height: 8px;
  border-radius: 2px;
}
.mw-storage-workspace {
  display: grid;
  grid-template-columns: minmax(0, 1fr);
  gap: 24px;
}
.mw-storage-detail-open {
  grid-template-columns: minmax(0, 1fr) 280px;
}
.mw-storage-row {
  display: flex;
  gap: 13px;
  align-items: center;
  border-bottom: 1px solid var(--atlas-line);
  padding: 16px 0;
}
.mw-storage-row input {
  accent-color: var(--atlas-accent);
}
.mw-storage-cover {
  width: 55px;
  flex-shrink: 0;
  aspect-ratio: 2/3;
  border: 0;
  padding: 0;
  background: var(--atlas-surface);
  overflow: hidden;
  border-radius: 5px;
}
.mw-storage-cover img {
  width: 100%;
  height: 100%;
  object-fit: cover;
}
.mw-storage-row-copy {
  flex: 1;
  min-width: 0;
}
.mw-storage-row > strong {
  white-space: nowrap;
  font-size: 13px;
  font-weight: 500;
}
.mw-storage-components {
  display: flex;
  gap: 5px 14px;
  flex-wrap: wrap;
  color: var(--atlas-muted);
  font-size: 11px;
  margin-top: 8px;
}
.mw-storage-inspector {
  background: var(--atlas-surface);
  border: 1px solid var(--atlas-line);
  padding: 20px;
  border-radius: 9px;
  align-self: start;
  min-width: 0;
}
.mw-chapter-usage {
  display: flex;
  justify-content: space-between;
  gap: 12px;
  padding: 13px 0;
  border-bottom: 1px solid var(--atlas-line);
  font-size: 12px;
}
.mw-chapter-usage strong {
  white-space: nowrap;
  font-weight: 500;
}
.mw-observation {
  margin-top: 26px;
}
@media (max-width: 1050px) {
  .mw-storage-detail-open {
    grid-template-columns: 1fr;
  }
  /* 窄窗把详情放回文档流，避免一个没有 role、遮罩和焦点管理的假浮层。 */
  .mw-storage-inspector {
    position: static;
    width: auto;
    max-height: none;
    overflow: visible;
  }
}
@media (max-width: 760px) {
  .mw-storage-row {
    flex-wrap: wrap;
  }
  .mw-storage-row > strong {
    margin-left: 83px;
  }
}
</style>
