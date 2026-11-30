<script setup lang="ts">
import { computed, nextTick, onBeforeUnmount, reactive, ref, watch } from 'vue'
import { DynamicScroller, DynamicScrollerItem } from 'vue-virtual-scroller'
import { AppSearch } from '@/shared/ui/search'
import { AppSelect, type AppSelectOption } from '@/shared/ui/select'
import type { Task } from '@/entities/task'
import { ManagementIcon, ManagementImage, formatDate, taskStatusLabels } from '@/shared/ui/management'
import type { MetadataTarget } from '../model/types'
import { useMetadataBatch } from '../model/use-metadata-batch'
import MetadataFieldsStage from './MetadataFieldsStage.vue'
import MetadataReviewStage from './MetadataReviewStage.vue'
const props = defineProps<{ targets: MetadataTarget[]; previewId: string; writable: boolean }>()
const emit = defineEmits<{
  state: [value: { busy: boolean; dirty: boolean }]
  accepted: [task: Task]
  task: [id: string]
}>()
const w = reactive(useMetadataBatch(props, (task) => emit('accepted', task)))
const categoryFilterOptions = computed<AppSelectOption[]>(() => [
  { value: '', label: '不限分类' },
  ...w.categories.map((term) => ({ value: term.id, label: term.name })),
])
const tagFilterOptions = computed<AppSelectOption[]>(() => [
  { value: '', label: '不限标签' },
  ...w.tags.map((term) => ({ value: term.id, label: term.name })),
])
const readStatusOptions: AppSelectOption[] = [
  { value: '', label: '不限阅读状态' },
  { value: 'unread', label: '未读' },
  { value: 'read', label: '已有阅读位置' },
  { value: 'reading', label: '阅读中' },
  { value: 'completed', label: '已读完' },
]
const reactionFilterOptions: AppSelectOption[] = [
  { value: '', label: '不限标记' },
  { value: 'any', label: '有标记' },
  { value: 'like', label: '喜欢' },
  { value: 'dislike', label: '不喜欢' },
]
const steps = [
  { key: 'scope', label: '选择范围' },
  { key: 'fields', label: '修改字段' },
  { key: 'review', label: '核对' },
] as const
const step = ref<'scope' | 'fields' | 'review'>(props.previewId ? 'review' : 'scope')
const stepIndex = computed(() => steps.findIndex((item) => item.key === step.value))
const root = ref<HTMLElement>()
const stage = ref<HTMLElement>()
const selectedBox = ref<HTMLElement>()
const selectedWidth = ref(0)
let selectedObserver: ResizeObserver | undefined
const selectedColumns = computed(() => Math.max(1, Math.floor((selectedWidth.value + 10) / 190)))
const selectedRows = computed(() => {
  const size = selectedColumns.value,
    rows: { key: string; targets: MetadataTarget[] }[] = []
  for (let index = 0; index < props.targets.length; index += size) {
    const targets = props.targets.slice(index, index + size)
    rows.push({ key: targets[0]!.id, targets })
  }
  return rows
})
function measureSelected() {
  const width = selectedBox.value?.clientWidth ?? 0
  if (width > 0) selectedWidth.value = width
}
watch(
  selectedBox,
  (element) => {
    selectedObserver?.disconnect()
    if (!element) return
    measureSelected()
    if (typeof ResizeObserver === 'undefined') return
    selectedObserver = new ResizeObserver(measureSelected)
    selectedObserver.observe(element)
  },
  { flush: 'post' },
)
onBeforeUnmount(() => selectedObserver?.disconnect())
watch(
  () => [w.selectionMode, props.targets.length],
  async () => {
    await nextTick()
    measureSelected()
  },
)
const allActive = computed(() => w.selectionMode === 'filter' && !Object.values(w.filter).some(Boolean))
const hasFilter = computed(() => Object.values(w.filter).some(Boolean))
const scopeLabel = computed(() =>
  w.selectionMode === 'ids'
    ? w.chosen.length
      ? `当前勾选中的 ${w.chosen.length} 部作品`
      : '尚未选择任何作品'
    : allActive.value
      ? `全部活动漫画${w.excluded.length ? `，已排除 ${w.excluded.length} 部` : ''}`
      : `符合筛选条件的活动漫画${w.excluded.length ? `，已排除 ${w.excluded.length} 部` : ''}`,
)
const scopeConditions = computed<string[]>(() => {
  if (w.selectionMode !== 'filter') return []
  const filter = w.filter
  const readStatuses: Record<string, string> = {
    unread: '未读',
    read: '已有阅读位置',
    reading: '阅读中',
    completed: '已读完',
  }
  const reactions: Record<string, string> = { any: '有标记', like: '喜欢', dislike: '不喜欢' }
  return [
    filter.keyword && `搜索：${filter.keyword}`,
    filter.categoryId &&
      `分类：${w.categories.find((term) => term.id === filter.categoryId)?.name ?? filter.categoryId}`,
    filter.tagId && `标签：${w.tags.find((term) => term.id === filter.tagId)?.name ?? filter.tagId}`,
    filter.readStatus && `阅读：${readStatuses[filter.readStatus]}`,
    filter.reaction && `标记：${reactions[filter.reaction]}`,
  ].filter((condition): condition is string => !!condition)
})
const enabledFields = computed(() => {
  const field = w.field,
    labels: string[] = []
  if (field.titleOn) labels.push('标题')
  if (field.authorOn) labels.push('作者')
  if (field.descriptionOn) labels.push('简介')
  if (field.categoryMode === 'set') labels.push('分类')
  if (field.categoryMode === 'clear') labels.push('清空分类')
  if (field.addTags.length) labels.push('新增标签')
  if (field.removeTags.length) labels.push('移除标签')
  return labels
})
const hasPatch = computed(() => enabledFields.value.length > 0)
const fieldIssues = computed(() => {
  const field = w.field,
    issues: { title?: string; category?: string } = {}
  if (field.titleOn && !field.title.trim()) issues.title = '标题不能为空'
  if (field.categoryMode === 'set' && !field.category) issues.category = '请选择分类'
  return issues
})
const canPreview = computed(() => hasPatch.value && !fieldIssues.value.title && !fieldIssues.value.category)
const tagsOpen = ref(false)
watch(
  () => [w.field.addTags.length, w.field.removeTags.length],
  ([add, remove]) => {
    if (add || remove) tagsOpen.value = true
  },
)
function onTagsToggle(event: Event) {
  tagsOpen.value = (event.target as HTMLDetailsElement).open
}
const scopeBlocked = computed(
  () => w.busy || w.loading || w.locked || !props.writable || (w.selectionMode === 'ids' && !w.chosen.length),
)
const footerNote = computed(() => {
  if (w.busy) return '正在处理，请勿关闭'
  if (w.loading) return '正在读取预览…'
  if (step.value === 'scope')
    return w.selectionMode === 'ids'
      ? w.chosen.length
        ? '仅处理勾选作品，可执行性在预览时逐本核定'
        : '请至少勾选一部作品'
      : '作品数量与可执行项在生成预览时核定'
  if (step.value === 'fields') {
    const issue = fieldIssues.value.title || fieldIssues.value.category
    if (issue) return issue
    return enabledFields.value.length ? `已启用：${enabledFields.value.join('、')}` : '至少启用一项修改'
  }
  if (w.stale) return '范围或修改已变化，需重新预览'
  if (w.expired && w.preview && !w.preview.taskId && !w.receipt) return '预览已过期，需重新生成'
  if (w.preview)
    return w.preview.taskId
      ? `任务${taskStatusLabels[w.task?.status ?? 'queued']} · 本批不会被再次提交`
      : `${w.history ? '已恢复冻结预览' : '范围已冻结'} · 有效期至 ${formatDate(w.preview.expiresAt)}`
  return ''
})
function chooseMode(mode: 'ids' | 'filter') {
  if (w.busy || w.loading || w.locked || !props.writable || w.selectionMode === mode) return
  w.selectionMode = mode
}
function clearFilter() {
  w.filter.keyword = ''
  w.filter.categoryId = ''
  w.filter.tagId = ''
  w.filter.readStatus = ''
  w.filter.reaction = ''
}
const scopeSourceNote = computed(() =>
  w.selectionMode === 'ids'
    ? '只处理勾选的作品；版本与可执行性在生成预览时逐本核定。'
    : '按条件跨页选择，不沿用漫画库的副本与排序筛选；回收站内容不在范围内。',
)
watch(
  () => w.preview,
  (value, previous) => {
    if (value && !previous) step.value = 'review'
    if (!value && previous) step.value = 'scope'
  },
)
watch(step, async (value) => {
  await nextTick()
  if (stage.value) stage.value.scrollTop = 0
  root.value?.querySelector<HTMLElement>(`[data-step="${value}"]`)?.focus({ preventScroll: true })
})
watch(
  () => w.error,
  async (value) => {
    if (!value) return
    await nextTick()
    if (stage.value) stage.value.scrollTop = 0
  },
)
async function createPreview() {
  await w.create()
  if (w.preview && w.fresh && !w.stale) step.value = 'review'
}
watch(
  () => [w.busy, w.dirty],
  () => emit('state', { busy: w.busy, dirty: w.dirty }),
  { immediate: true },
)
</script>
<template>
  <section ref="root" class="metadata-batch">
    <div class="metadata-flow">
      <ol v-if="!w.history" class="metadata-steps" aria-label="统一修改步骤">
        <li
          v-for="(item, index) in steps"
          :key="item.key"
          :class="{ 'is-current': step === item.key, 'is-done': stepIndex > index }"
          :aria-current="step === item.key ? 'step' : undefined"
        >
          <span class="metadata-step-mark" aria-hidden="true"
            ><ManagementIcon v-if="stepIndex > index" name="check" :size="12" /><template v-else>{{
              index + 1
            }}</template></span
          ><span class="metadata-step-label">{{ item.label }}</span>
        </li>
      </ol>
      <section class="metadata-scope-summary" aria-label="本次修改范围" :class="{ 'is-history': w.history }">
        <p class="metadata-scope-line">
          <span class="metadata-scope-label">{{
            w.history
              ? w.preview?.taskId
                ? '历史预览'
                : '已恢复预览'
              : w.stale
                ? '待重新预览'
                : w.preview
                  ? '预览范围'
                  : '本次范围'
          }}</span>
          <strong v-if="!w.history" :title="scopeLabel">{{ scopeLabel }}</strong>
          <strong v-else>{{ w.preview ? `本次作品 ${w.preview.selectedCount} 部` : '正在读取冻结预览' }}</strong>
          <span v-if="allActive && !w.history" class="metadata-scope-flag">未设置条件</span>
        </p>
        <ul v-if="!w.history && scopeConditions.length" class="metadata-scope-conditions" aria-label="本次筛选条件">
          <li v-for="condition in scopeConditions" :key="condition">{{ condition }}</li>
        </ul>
        <p v-if="!w.history && w.excluded.length" class="metadata-scope-exclusion">
          已排除 {{ w.excluded.length }} 部
          <button type="button" class="metadata-text-button" @click="w.excluded = []">清除排除</button>
        </p>
        <p v-if="w.history && !w.preview?.taskId" class="metadata-scope-history">
          预览编号 {{ w.preview?.id ?? '—' }} · 冻结范围与补丁由服务端返回
        </p>
      </section>
    </div>
    <div ref="stage" class="metadata-stage-scroll">
      <p v-if="w.error" class="mw-error" role="alert">{{ w.error }}</p>
      <p v-if="w.notice" class="mw-notice" role="status">{{ w.notice }}</p>
      <p v-if="w.termsError" class="mw-error" role="alert">{{ w.termsError }}</p>
      <fieldset
        v-if="!w.history && step === 'scope'"
        data-step="scope"
        tabindex="-1"
        :disabled="w.busy || w.loading || w.locked || !writable"
      >
        <legend>选择要修改的漫画</legend>
        <p class="metadata-stage-note">{{ scopeSourceNote }}</p>
        <div v-if="targets.length" class="metadata-range-mode" role="group" aria-label="资料编辑选择范围">
          <button
            type="button"
            class="metadata-range-option"
            :aria-label="'当前勾选 ' + targets.length + ' 部'"
            :aria-pressed="w.selectionMode === 'ids'"
            :disabled="w.busy || w.loading || w.locked || !writable"
            @click="chooseMode('ids')"
          >
            <strong>当前勾选 {{ targets.length }} 部</strong><small>只处理勾选的作品</small>
          </button>
          <button
            type="button"
            class="metadata-range-option"
            aria-label="按条件跨页选择"
            :aria-pressed="w.selectionMode === 'filter'"
            :disabled="w.busy || w.loading || w.locked || !writable"
            @click="chooseMode('filter')"
          >
            <strong>按条件跨页选择</strong><small>可跨页匹配并逐部排除</small>
          </button>
        </div>
        <div v-if="w.selectionMode === 'ids'" ref="selectedBox" class="metadata-selected">
          <DynamicScroller :items="selectedRows" key-field="key" :min-item-size="80" page-mode>
            <template #default="{ item, index, active }">
              <DynamicScrollerItem :item="item" :active="active" :index="index">
                <div
                  class="metadata-selected-row"
                  :style="{ gridTemplateColumns: `repeat(${selectedColumns}, minmax(0, 1fr))` }"
                >
                  <label
                    v-for="target in item.targets"
                    :key="target.id"
                    class="metadata-target"
                    :class="{ 'is-chosen': w.chosen.includes(target.id) }"
                    ><input
                      v-model="w.chosen"
                      type="checkbox"
                      :value="target.id"
                      :aria-label="'纳入' + target.title"
                    /><ManagementImage :src="target.cover" :alt="target.title" /><span class="metadata-target-title">{{
                      target.title
                    }}</span></label
                  >
                </div>
              </DynamicScrollerItem>
            </template>
          </DynamicScroller>
        </div>
        <div v-else class="metadata-filter-panel">
          <div class="metadata-filter-toolbar">
            <span>筛选条件</span>
            <button v-if="hasFilter" type="button" class="metadata-text-button" @click="clearFilter">清除条件</button>
          </div>
          <div class="metadata-filter">
            <label class="mw-field metadata-wide"
              >标题、原题或作者<AppSearch
                v-model="w.filter.keyword"
                label="标题、原题或作者，批量资料搜索条件"
                placeholder="输入标题、原题或作者"
                :disabled="w.busy || w.loading || w.locked || !writable"
            /></label>
            <label class="mw-field"
              >范围分类<AppSelect
                :model-value="w.filter.categoryId"
                :options="categoryFilterOptions"
                label="范围分类"
                @update:model-value="w.filter.categoryId = String($event ?? '')"
            /></label>
            <label class="mw-field"
              >范围标签<AppSelect
                :model-value="w.filter.tagId"
                :options="tagFilterOptions"
                label="范围标签"
                @update:model-value="w.filter.tagId = String($event ?? '')"
            /></label>
            <label class="mw-field"
              >范围阅读状态<AppSelect
                :model-value="w.filter.readStatus"
                :options="readStatusOptions"
                label="范围阅读状态"
                @update:model-value="w.filter.readStatus = $event as typeof w.filter.readStatus"
            /></label>
            <label class="mw-field"
              >范围标记<AppSelect
                :model-value="w.filter.reaction"
                :options="reactionFilterOptions"
                label="范围标记"
                @update:model-value="w.filter.reaction = $event as typeof w.filter.reaction"
            /></label>
          </div>
        </div>
        <p v-if="!targets.length" class="metadata-entry-hint">
          需要为每部作品分别填写？先在漫画库勾选 1—100 部作品，再点工具栏的“编辑资料”。
        </p>
        <details v-if="!w.receipt" class="metadata-restore">
          <summary>恢复已生成的批量预览</summary>
          <p class="mw-muted">
            这里填写的是批量预览编号（在预览页「版本保护与预览详情」中复制，形如 preview_…），不是漫画
            ID。查看或编辑单本作品，请先在漫画库勾选后点工具栏的“编辑资料”。
          </p>
          <label class="mw-field">批量预览编号<input v-model="w.restoreId" placeholder="preview_…" /></label
          ><button class="mw-button" :disabled="w.busy || w.loading" @click="w.restore()">读取资料预览</button>
          <button v-if="w.dirty" class="mw-button" :disabled="w.busy || w.loading" @click="w.restore(true)">
            放弃当前编辑并读取预览
          </button>
        </details>
      </fieldset>
      <MetadataFieldsStage
        v-if="!w.history && step === 'fields'"
        :model="w"
        :field="w.field"
        :field-issues="fieldIssues"
        :tags-open="tagsOpen"
        :writable="writable"
        @toggle-tags="onTagsToggle"
      />
      <MetadataReviewStage v-if="w.preview && step === 'review'" :model="w" :writable="writable" />
    </div>
    <footer class="metadata-footer">
      <label
        v-if="step === 'review' && w.preview && !w.preview.taskId && !w.receipt"
        class="metadata-check metadata-check-footer"
        ><input
          v-model="w.acknowledged"
          type="checkbox"
          :disabled="w.busy || w.loading || w.stale || w.expired || !w.fresh || !writable"
        />{{
          w.history
            ? '我已核对预览编号、冻结的作品数量与修改内容，接受逐本版本校验及部分失败'
            : '我已核对冻结范围和修改内容，接受逐本版本校验及部分失败'
        }}</label
      >
      <div class="metadata-footer-bar">
        <p class="metadata-footer-note" aria-live="polite">{{ footerNote }}</p>
        <div class="metadata-footer-actions">
          <template v-if="!w.history && step === 'scope'">
            <button class="mw-button mw-button-primary" :disabled="scopeBlocked" @click="step = 'fields'">
              继续：选择修改字段
            </button>
          </template>
          <template v-else-if="!w.history && step === 'fields'">
            <button class="mw-button" :disabled="w.busy || w.loading" @click="step = 'scope'">返回选择范围</button>
            <button
              class="mw-button mw-button-primary"
              :disabled="!canPreview || w.busy || w.loading || !writable"
              @click="createPreview"
            >
              {{ w.preview ? '按新范围重新预览' : '生成资料修改预览' }}
            </button>
          </template>
          <template v-else>
            <button
              v-if="!w.history && !w.locked"
              class="mw-button"
              :disabled="w.busy || w.loading"
              @click="step = 'fields'"
            >
              修改范围或字段</button
            ><button
              v-if="!w.history && !w.locked"
              class="mw-button"
              :disabled="w.busy || w.loading"
              @click="createPreview"
            >
              按新范围重新预览</button
            ><button
              v-if="w.preview && (!w.preview.taskId || w.receipt)"
              class="mw-button mw-button-primary"
              :disabled="!w.canConfirm"
              @click="w.confirm"
            >
              {{ w.receipt ? '重试原批次确认' : '确认执行资料修改' }}</button
            ><button v-if="w.task" class="mw-button" @click="emit('task', w.task.id)">查看资料批量任务</button>
          </template>
        </div>
      </div>
    </footer>
  </section>
</template>
