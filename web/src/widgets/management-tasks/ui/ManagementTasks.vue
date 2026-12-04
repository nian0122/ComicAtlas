<script setup lang="ts">
import { AppSearch } from '@/shared/ui/search'
import { AppSelect, type AppSelectOption } from '@/shared/ui/select'
import { computed, nextTick, ref, watch } from 'vue'
import {
  taskTypes,
  type Task,
  type TaskSummary,
  type TaskEvent,
  type TaskItem,
  type TaskArtifacts,
  type TaskType,
} from '@/entities/task'
import ManagementImportBatch from './ManagementImportBatch.vue'
import ManagementTaskArtifacts from './ManagementTaskArtifacts.vue'
import ManagementCommandResults from './ManagementCommandResults.vue'
import ManagementBatchOutcome from './ManagementBatchOutcome.vue'
import ManagementTaskResults from './ManagementTaskResults.vue'
import { ManagementIcon, taskStatusLabels, taskStageLabel, taskTypeLabel, formatDate } from '@/shared/ui/management'
import { ManagementPagedFeed } from '@/shared/ui/pagination'
const props = defineProps<{
  tasks: Task[]
  groups: {
    status: string
    tasks: Task[]
    basePage: number
    total: number
    loadingMore: boolean
    appendError: string
  }[]
  nextEvent: number | null
  summary: TaskSummary | null
  selected: Task | null
  events: TaskEvent[]
  items: TaskItem[]
  itemTotal: number
  loading: boolean
  busy: boolean
  total: number
  listLoaded: boolean
  listFailed: boolean
  error: string
  status: string
  type: TaskType | ''
  keyword: string
  oldest: boolean
  artifacts: TaskArtifacts | null
  artifactsLoading: boolean
  parentTask: string
  returnTaskId: string
  importPage: number
}>()
const emit = defineEmits<{
  related: [id: string, position: number, relation: 'child' | 'covered']
  back: []
  importPage: [page: number]
  resultsReady: []
  storage: []
  imported: [id: string]
  metadata: [id: string]
  sidecar: [id: string]
  analysis: [id: string]
  recovery: [id: string]
  repair: [comic: string, id: string]
  directory: [id: string]
  audit: [id: string]
  inspect: [task: Task]
  scan: [id: string]
  upload: [id: string]
  inspectImport: [id: string, reference: string]
  action: [id: string, action: 'cancel' | 'retry']
  filters: [filters: { type: TaskType | ''; keyword: string; oldest: boolean; status: string }]
  groupPage: [status: string, page: number]
  groupLoadMore: [status: string]
  groupRetry: [status: string]
  moreEvents: []
  moreItems: []
  close: []
}>()
const typeOptions = computed<AppSelectOption[]>(() => [
  { value: '', label: '全部类型' },
  ...taskTypes.map((value) => ({ value, label: taskTypeLabel(value) })),
])
const statusOptions = computed<AppSelectOption[]>(() => [
  { value: '', label: '全部状态' },
  ...Object.entries(taskStatusLabels).map(([value, label]) => ({ value, label })),
])
const orderOptions: AppSelectOption[] = [
  { value: 'newest', label: '最近优先' },
  { value: 'oldest', label: '最早优先' },
]
const search = ref(props.keyword)
watch(
  () => props.keyword,
  (value) => {
    search.value = value
  },
)
function filter(change: Partial<{ type: TaskType | ''; oldest: boolean; status: string }> = {}) {
  emit('filters', {
    type: props.type,
    keyword: search.value.trim(),
    oldest: props.oldest,
    status: props.status,
    ...change,
  })
}
async function closeTask() {
  const id = props.returnTaskId || props.selected?.id
  emit('close')
  await nextTick()
  if (id) document.querySelector<HTMLButtonElement>(`[data-task-id="${CSS.escape(id)}"]`)?.focus()
}
/** 详情内可能打开图片预览等原生对话框；Esc 必须先交给对话框，不能顺手关掉整个任务详情。 */
function onTaskDetailEsc(event: KeyboardEvent) {
  if (event.defaultPrevented) return
  if (document.querySelector('dialog[open]') || (event.target as Element | null)?.closest?.('dialog')) return
  event.preventDefault()
  void closeTask()
}
function clearFilters() {
  search.value = ''
  emit('filters', { type: '', keyword: '', status: '', oldest: false })
}
function taskMeta(task: Task) {
  const type = taskTypeLabel(task.type)
  const title = task.title || type
  return title.startsWith(type) ? formatDate(task.createdAt) : `${type} · ${formatDate(task.createdAt)}`
}
function progressPercent(task: Task) {
  if (!task.totalCount) return 0
  return Math.round((task.completedCount / task.totalCount) * 100)
}
</script>
<template>
  <div class="mw-task-summary" role="group" aria-label="当前类型与搜索范围的任务统计">
    <div
      v-for="item in [
        { label: '执行中', value: summary ? summary.running + summary.cancelling : null },
        { label: '等待执行', value: summary?.queued },
        { label: '执行完成', value: summary?.succeeded },
        { label: '失败任务', value: summary?.failed },
      ]"
      :key="item.label"
      :class="{ failed: item.label === '失败任务' && item.value }"
    >
      <span>{{ item.label }}</span
      ><strong class="mw-mono">{{ item.value ?? '—' }}</strong>
    </div>
  </div>
  <div class="mw-section-tools task-filters" role="search" aria-label="搜索任务列表">
    <AppSearch v-model="search" label="搜索任务" placeholder="搜索任务名称或编号" :disabled="busy" @search="filter()" />
    <AppSelect
      :model-value="type"
      :options="typeOptions"
      label="任务类型筛选"
      :disabled="busy || loading"
      @update:model-value="filter({ type: $event as TaskType | '' })"
    />
    <AppSelect
      :model-value="oldest ? 'oldest' : 'newest'"
      :options="orderOptions"
      label="任务时间排序"
      :disabled="busy || loading"
      @update:model-value="filter({ oldest: $event === 'oldest' })"
    />
    <span class="mw-muted">{{
      loading
        ? '读取中…'
        : listFailed && !listLoaded
          ? '数量暂不可用'
          : total + ' 条任务记录' + (listFailed ? '（上次结果）' : '')
    }}</span
    ><AppSelect
      :model-value="status"
      :options="statusOptions"
      label="任务状态筛选"
      :disabled="busy || loading"
      @update:model-value="filter({ status: String($event ?? '') })"
    /><button
      v-if="type || keyword || status || oldest"
      class="mw-button"
      type="button"
      :disabled="busy || loading"
      @click="clearFilters"
    >
      清除任务筛选
    </button>
  </div>
  <p v-if="tasks.length || selected" class="mw-footnote">
    批次执行结束不代表每项内容成功；{{
      selected ? '逐项结果请在任务详情核对。' : '选择任一任务查看执行详情与逐项结果。'
    }}
  </p>
  <p v-if="error" class="mw-error" role="alert">{{ error }}</p>
  <div v-if="loading && !tasks.length" class="mw-loading" role="status">正在读取任务…</div>
  <div v-else-if="listFailed && !tasks.length && !selected" class="mw-empty">
    <ManagementIcon name="warning" :size="40" />
    <h2>暂时无法读取任务</h2>
    <p>请使用上方“重试读取”重试，读取失败不代表没有任务。</p>
  </div>
  <div v-else-if="!tasks.length && !selected" class="mw-empty">
    <ManagementIcon name="task" :size="40" />
    <h2>没有匹配的任务</h2>
    <p>导入和维护任务会在这里留下实际执行记录。</p>
  </div>
  <div v-else class="mw-task-layout" :class="{ 'mw-task-layout-single': !selected }">
    <div class="mw-task-list">
      <template v-for="group in groups.filter((item) => item.total > 0)" :key="group.status">
        <h2 class="mw-task-group-title">
          {{
            group.status === 'succeeded' ? '执行完成' : taskStatusLabels[group.status as keyof typeof taskStatusLabels]
          }}
          <small>{{ group.total }}</small>
        </h2>
        <ManagementPagedFeed
          :items="group.tasks"
          :page="group.basePage"
          :total="group.total"
          :loading="loading"
          :loading-more="group.loadingMore"
          :append-error="group.appendError"
          :disabled="loading"
          label="任务分组分页"
          @page-change="emit('groupPage', group.status, $event)"
          @load-more="emit('groupLoadMore', group.status)"
          @retry="emit('groupRetry', group.status)"
        >
          <template #default="{ items: pageTasks }">
            <button
              v-for="task in pageTasks"
              :key="task.id"
              :data-task-id="task.id"
              :class="{ active: selected?.id === task.id }"
              @click="$emit('inspect', task)"
            >
              <span class="mw-task-symbol" :class="task.status"
                ><ManagementIcon
                  :name="
                    task.status === 'failed'
                      ? 'warning'
                      : task.status === 'succeeded'
                        ? 'check'
                        : task.status === 'running'
                          ? 'loading'
                          : 'clock'
                  "
                  :class="{ 'mw-spin': task.status === 'running' }" /></span
              ><span class="mw-task-copy"
                ><strong>{{ task.title || taskTypeLabel(task.type) }}</strong
                ><small>{{ taskMeta(task) }}</small
                ><progress
                  v-if="task.totalCount !== null && task.totalCount > 0"
                  :aria-label="`${task.title || taskTypeLabel(task.type)}处理进度`"
                  :value="task.completedCount"
                  :max="task.totalCount"
                /><small v-if="task.totalCount !== null"
                  >已处理 {{ task.completedCount }} / {{ task.totalCount }} 项 · {{ progressPercent(task) }}%</small
                ><small v-else>已处理 {{ task.completedCount }} 项</small></span
              ><span class="mw-task-status" :class="task.status">{{
                task.status === 'succeeded' && ['command_batch', 'metadata_batch', 'import_batch'].includes(task.type)
                  ? '已结束'
                  : taskStatusLabels[task.status]
              }}</span>
            </button>
          </template>
        </ManagementPagedFeed>
      </template>
    </div>
    <section v-if="selected" class="mw-task-detail" @keydown.esc="onTaskDetailEsc">
      <div class="mw-detail-heading">
        <ManagementIcon name="info" />
        <p>执行详情</p>
        <button class="mw-icon-button" aria-label="关闭任务详情" @click="closeTask">
          <ManagementIcon name="close" />
        </button>
        <span class="mw-task-status" :class="selected.status">{{
          selected.status === 'succeeded' && ['command_batch', 'metadata_batch', 'import_batch'].includes(selected.type)
            ? '已结束'
            : taskStatusLabels[selected.status]
        }}</span>
      </div>
      <h2 tabindex="-1">{{ selected.title || taskTypeLabel(selected.type) }}</h2>
      <ManagementBatchOutcome
        v-if="['metadata_batch', 'command_batch'].includes(selected.type)"
        :key="selected.id"
        :task="selected"
      />
      <button v-if="parentTask" class="mw-button" :disabled="busy" @click="emit('back')">
        返回批次：{{ parentTask }}
      </button>
      <dl class="mw-properties">
        <dt>任务类型</dt>
        <dd>{{ taskTypeLabel(selected.type) }}</dd>
        <dt>当前阶段</dt>
        <dd>{{ taskStageLabel(selected.stage) }}</dd>
        <dt>尝试次数</dt>
        <dd>{{ selected.attempt }}</dd>
        <dt>开始时间</dt>
        <dd>{{ formatDate(selected.startedAt) }}</dd>
        <dt>结束时间</dt>
        <dd>{{ formatDate(selected.finishedAt) }}</dd>
      </dl>
      <details>
        <summary>任务标识</summary>
        <p class="mw-id">{{ selected.id }}</p>
      </details>
      <div v-if="selected.failure" class="mw-error">
        <strong>{{ selected.failure.message }}</strong>
        <p>{{ selected.failure.action }}</p>
        <details v-if="selected.errorCode">
          <summary>诊断代码</summary>
          <code>{{ selected.errorCode }}</code>
        </details>
      </div>
      <button v-if="selected.type === 'storage_refresh'" class="mw-button" :disabled="busy" @click="emit('storage')">
        查看当前存储观测
      </button>
      <section v-if="['directory_import', 'archive_import'].includes(selected.type)" aria-label="单次导入结果">
        <button
          v-if="selected.status === 'succeeded' && selected.comicId"
          class="mw-button"
          :disabled="busy"
          @click="emit('imported', selected.id)"
        >
          查看导入作品
        </button>
        <p v-else-if="selected.status === 'succeeded'" class="mw-error" role="alert">
          已完成任务未返回作品标识，请刷新任务后核对。
        </p>
        <p v-else class="mw-muted">导入成功后可从这里打开作品；受理或处理中不代表作品已发布。</p>
      </section>
      <div class="mw-inline-actions">
        <button
          v-if="selected.canCancel"
          class="mw-button"
          :disabled="busy"
          @click="$emit('action', selected.id, 'cancel')"
        >
          取消任务</button
        ><button
          v-if="selected.canRetry"
          class="mw-button mw-button-primary"
          :disabled="busy"
          @click="$emit('action', selected.id, 'retry')"
        >
          <ManagementIcon name="refresh" />重试此任务
        </button>
      </div>
      <button
        v-if="selected.type === 'metadata_batch' && selected.targetType === 'batch_preview' && selected.targetId"
        class="mw-button"
        :disabled="busy"
        @click="emit('metadata', selected.targetId)"
      >
        查看资料修改批次
      </button>
      <button
        v-if="selected.type === 'metadata_sync'"
        class="mw-button"
        :disabled="busy"
        @click="emit('sidecar', selected.id)"
      >
        查看侧车同步与发布结果
      </button>
      <button
        v-if="selected.type === 'ai_analysis'"
        class="mw-button"
        :disabled="busy"
        @click="emit('analysis', selected.id)"
      >
        查看 AI 候选与分析
      </button>
      <button
        v-if="selected.type === 'directory_scan'"
        class="mw-button mw-button-primary"
        :disabled="busy"
        @click="emit('scan', selected.id)"
      >
        查看扫描候选
      </button>
      <button
        v-if="selected.type === 'media_upload' && selected.targetId"
        class="mw-button"
        :disabled="busy"
        @click="emit('upload', selected.targetId)"
      >
        查看上传会话
      </button>
      <button
        v-if="selected.type === 'lifecycle_audit' && selected.targetType === 'trash_entry' && selected.targetId"
        class="mw-button"
        :disabled="busy"
        @click="emit('audit', selected.targetId)"
      >
        查看回收核对报告
      </button>
      <div v-if="selected.type === 'lifecycle'" class="mw-inline-actions">
        <button
          v-for="id in [
            ...new Set(items.map((item) => item.entryId).filter((id): id is string => typeof id === 'string' && !!id)),
          ]"
          :key="id"
          class="mw-button"
          :disabled="busy"
          @click="emit('audit', id)"
        >
          核对历史 {{ id }}
        </button>
      </div>
      <button
        v-if="selected.type === 'directory_move' && selected.targetType === 'directory_preview' && selected.targetId"
        class="mw-button"
        :disabled="busy"
        @click="emit('directory', selected.id)"
      >
        查看文件夹移出流程
      </button>
      <button
        v-if="selected.type === 'disk_recovery'"
        class="mw-button"
        :disabled="busy"
        @click="emit('recovery', selected.id)"
      >
        查看扫盘恢复结果
      </button>
      <button
        v-if="selected.type === 'recovery_repair' && selected.targetId"
        class="mw-button"
        :disabled="busy"
        @click="emit('repair', selected.targetId, selected.id)"
      >
        查看占位补全结果
      </button>
      <ManagementImportBatch
        v-if="selected.type === 'import_batch' && selected.targetId"
        :key="selected.id"
        :batch-id="selected.targetId"
        :initial-page="importPage"
        @page="emit('importPage', $event)"
        @ready="emit('resultsReady')"
        @inspect="(id, reference) => emit('inspectImport', id, reference)"
      />
      <ManagementTaskArtifacts
        v-if="selected.type === 'archive_export'"
        :key="selected.id"
        :view="artifacts"
        :loading="artifactsLoading"
        @refresh="emit('inspect', selected)"
      />
      <h3 v-if="items.length" class="mw-task-results-heading">
        逐项结果 <span class="mw-muted">{{ items.length }} / {{ itemTotal }}</span>
      </h3>
      <button v-if="itemTotal > items.length" class="mw-button" @click="$emit('moreItems')">
        加载更多结果（{{ items.length }} / {{ itemTotal }}）
      </button>
      <ManagementCommandResults
        v-if="selected.type === 'command_batch' && items.length"
        :items="items"
        :operation="selected.targetType"
        :busy="busy"
        @related="(id, position, relation) => emit('related', id, position, relation)"
      />
      <ManagementTaskResults v-else-if="items.length" :key="selected.id" :task="selected" :items="items" />
      <details v-if="events.length">
        <summary>执行时间线</summary>
        <ol class="mw-event-list">
          <li v-for="event in events" :key="event.id">
            <span>{{ formatDate(event.occurredAt) }}</span
            ><strong>{{ event.stage ? taskStageLabel(event.stage) : event.type }}</strong
            ><small>{{ taskStatusLabels[event.status as keyof typeof taskStatusLabels] ?? event.status }}</small>
          </li>
        </ol>
        <button v-if="nextEvent !== null" class="mw-button" @click="$emit('moreEvents')">加载更多事件</button>
      </details>
    </section>
  </div>
</template>
<style scoped>
.task-filters {
  flex-wrap: wrap;
}
.task-filters .atlas-search {
  flex: 1 1 250px;
  min-width: 0;
}
.task-filters .app-select-trigger {
  min-width: 0;
  max-width: 100%;
}
@media (max-width: 700px) {
  .task-filters .atlas-search {
    flex-basis: 100%;
  }
}
</style>

<style scoped>
.mw-task-summary {
  display: grid;
  grid-template-columns: repeat(4, 1fr);
  border: 1px solid var(--atlas-line);
  border-radius: 6px;
  background: var(--atlas-surface);
  margin-bottom: 20px;
}
.mw-task-summary > div {
  padding: var(--atlas-space-4) var(--atlas-space-5);
  border-right: 1px solid var(--atlas-line);
  display: flex;
  align-items: center;
  justify-content: space-between;
}
.mw-task-summary > div.failed,
.mw-task-summary > div.failed strong {
  color: var(--atlas-warning);
}
.mw-task-summary > div:last-child {
  border: 0;
}
.mw-task-summary span {
  font-size: 12px;
  color: var(--atlas-muted);
}
.mw-task-summary strong {
  font-size: 23px;
  font-weight: 400;
  color: var(--atlas-text);
}
.mw-task-layout {
  display: grid;
  grid-template-columns: minmax(260px, 1fr) minmax(280px, 1fr);
  background: var(--atlas-surface);
  border: 1px solid var(--atlas-line);
  border-radius: 6px;
  overflow: hidden;
  min-height: 470px;
}
.mw-task-list {
  min-width: 0;
}
.mw-task-list button[data-task-id] {
  display: flex;
  gap: 12px;
  text-align: left;
  border: 0;
  border-bottom: 1px solid var(--atlas-line);
  width: 100%;
  padding: 18px;
  background: transparent;
}
.mw-task-list button[data-task-id].active {
  background: var(--atlas-raised);
}
.mw-task-symbol {
  width: 30px;
  height: 30px;
  flex-shrink: 0;
  background: var(--atlas-raised);
  border-radius: 50%;
  display: grid;
  place-items: center;
  color: var(--atlas-muted);
}
.mw-task-symbol.failed {
  background: var(--atlas-error-surface);
  color: var(--atlas-warning);
}
.mw-task-symbol.succeeded {
  color: var(--atlas-muted);
}
.mw-task-copy {
  flex: 1;
  min-width: 0;
}
.mw-task-copy > strong {
  font-size: 14px;
  display: block;
  font-weight: 500;
  overflow-wrap: anywhere;
}
.mw-task-copy small {
  display: block;
  font-size: 12px;
  color: var(--atlas-muted);
  margin-top: 4px;
}
.mw-task-copy progress {
  display: block;
  margin-top: 10px;
  height: 6px;
  width: 100%;
  appearance: none;
  border: 0;
  border-radius: 3px;
  background: var(--atlas-line);
  overflow: hidden;
}
.mw-task-copy progress::-webkit-progress-bar {
  background: var(--atlas-line);
  border-radius: 3px;
}
.mw-task-copy progress::-webkit-progress-value {
  background: var(--atlas-muted);
  border-radius: 3px;
}
.mw-task-copy progress::-moz-progress-bar {
  background: var(--atlas-muted);
  border-radius: 3px;
}
.mw-task-status {
  font-size: 12px;
  color: var(--atlas-muted);
  white-space: nowrap;
  align-self: flex-start;
}
.mw-task-status.succeeded {
  color: var(--atlas-muted);
}
.mw-task-status.running {
  color: var(--atlas-text);
}
.mw-task-status.failed {
  color: var(--atlas-warning);
}
.mw-event-list > li {
  position: relative;
  padding: 0 0 15px 15px;
  border-left: 1px solid var(--atlas-line);
}
.mw-event-list > li::before {
  content: '';
  width: 5px;
  height: 5px;
  border: 2px solid var(--atlas-line);
  border-radius: 50%;
  background: var(--atlas-surface);
  position: absolute;
  left: -5px;
  top: 4px;
}
.mw-event-list span {
  font-size: 12px;
  color: var(--atlas-muted);
}
.mw-event-list strong {
  display: block;
  font-size: 12px;
  font-weight: 400;
  margin-top: 3px;
  overflow-wrap: anywhere;
}
.mw-event-list small {
  font-size: 12px;
  color: var(--atlas-muted);
}
@media (max-width: 760px) {
  .mw-task-summary > div {
    padding: 12px 10px;
    flex-direction: column;
    gap: var(--atlas-space-2);
    align-items: flex-start;
  }
  .mw-task-layout {
    grid-template-columns: 1fr;
  }
  .mw-task-list {
    max-height: 380px;
    overflow-y: auto;
    border-right: 0;
    border-bottom: 1px solid var(--atlas-line);
  }
}
.mw-task-group-title {
  font-size: 14px;
  padding: 14px 18px;
  margin: 0;
  background: var(--atlas-bg);
  font-weight: 500;
}
.mw-task-group-title small {
  font-size: 12px;
  margin-left: 8px;
  color: var(--atlas-muted);
}
.mw-task-layout {
  grid-template-columns: minmax(250px, 0.85fr) minmax(320px, 1.15fr);
  height: clamp(420px, calc(100dvh - 360px), 760px);
  min-height: 0;
}
.mw-task-layout.mw-task-layout-single {
  grid-template-columns: minmax(0, 1fr);
}
.mw-task-layout:not(.mw-task-layout-single) .mw-task-list {
  border-right: 1px solid var(--atlas-line);
}
@media (max-width: 760px) {
  .mw-task-layout {
    grid-template-columns: minmax(0, 1fr);
    height: auto;
  }
  .mw-task-layout > .mw-task-list {
    max-height: 480px;
  }
}
</style>
