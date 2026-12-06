<script setup lang="ts">
import { computed, nextTick, onBeforeUnmount, onMounted, ref } from 'vue'
import { AppSearch } from '@/shared/ui/search'
import { AppSelect, type AppSelectOption, type AppSelectValue } from '@/shared/ui/select'
import {
  ManagementIcon,
  ManagementActionMenu,
  ManagementCoverDensity,
  ManagementViewSwitch,
} from '@/shared/ui/management'
import type { Term } from '@/entities/comic'
import type { LibraryFilters, LibrarySort } from '../model/library-filters'
import type { NodeSort } from '../model/workspace-selectors'

type LibraryFilterKey = 'category' | 'tag' | 'hq' | 'lq' | 'attention'

const props = defineProps<{
  root: boolean
  chapterId: string
  scopeTotal: number
  keyword: string
  sort: LibrarySort
  sortOrder: 'asc' | 'desc'
  nodeSort: NodeSort
  mode: 'grid' | 'list'
  tileSize: number
  selectionMode: boolean
  selected: string[]
  rowIds: string[]
  focused: string
  filter: LibraryFilters
  categories: Term[]
  tags: Term[]
  canOrder: boolean
  orderMode: boolean
  canBatchTrash: boolean
  canBatchDeleteCatalogs: boolean
  canRateSelected: boolean
  canMoveDirectory: boolean
  writable: boolean
  busy: boolean
}>()
const emit = defineEmits<{
  'update:keyword': [value: string]
  'update:sort': [value: LibrarySort]
  'update:sortOrder': [value: 'asc' | 'desc']
  'update:node-sort': [value: NodeSort]
  'update:mode': [value: 'grid' | 'list']
  'update:tileSize': [value: number]
  'update:selectionMode': [value: boolean]
  'apply-filter': [value: LibraryFilters]
  apply: []
  'clear-selection': []
  'select-all': []
  'begin-order': []
  'cancel-order': []
  'save-order': []
  move: [direction: -1 | 1]
  'move-to': []
  metadata: []
  rate: []
  'refresh-metadata': []
  transcode: []
  'generate-lq': []
  'release-hq': []
  'move-directory': []
  trash: []
  'trash-selected': []
  'delete-catalogs': []
}>()

const UNCATEGORIZED = '__uncategorized__'
const tagModeLabels = { any: '任一', all: '全部', not: '排除' } as const
const sortOptions: AppSelectOption[] = [
  { value: 'title', label: '名称' },
  { value: 'createdAt', label: '创建时间' },
  { value: 'pages', label: '页数' },
  { value: 'totalBytes', label: '总体积' },
  { value: 'hqBytes', label: '原件体积' },
  { value: 'lqBytes', label: '轻量副本体积' },
]
const nodeSortOptions: AppSelectOption[] = [
  { value: 'manual', label: '手动顺序' },
  { value: 'title', label: '名称' },
]
const tagModeOptions: AppSelectOption[] = [
  { value: 'any', label: '任一' },
  { value: 'all', label: '全部' },
  { value: 'not', label: '排除' },
]
const libraryControls = ref<HTMLElement>(),
  selectionTrigger = ref<HTMLButtonElement>()
const librarySearchRegion = ref<HTMLElement>(),
  appliedFilterBar = ref<HTMLElement>()
const tagQuery = ref('')
const choosing = computed(() => props.selectionMode || props.selected.length > 0)
const activeLibraryFilters = computed(
  () =>
    Number(!!props.filter.category || props.filter.uncategorized) +
    Number(!!props.filter.tagIds.length || props.filter.untagged) +
    Number(!!props.filter.hq) +
    Number(!!props.filter.lq) +
    Number(!!props.filter.attention),
)
const categorySelection = computed(() => (props.filter.uncategorized ? UNCATEGORIZED : props.filter.category))
const categoryOptions = computed<AppSelectOption[]>(() => [
  { value: '', label: '全部分类' },
  { value: UNCATEGORIZED, label: '未分类' },
  ...props.categories.map((term) => ({ value: term.id, label: term.name })),
])
const visibleTags = computed(() => {
  const query = tagQuery.value.trim().toLocaleLowerCase()
  return query ? props.tags.filter((term) => term.name.toLocaleLowerCase().includes(query)) : props.tags
})
const tagSummary = computed(() => {
  if (props.filter.untagged) return '无标签'
  if (!props.filter.tagIds.length) return '全部标签'
  return `${props.filter.tagIds.length} 个标签 · ${tagModeLabels[props.filter.tagMode]}`
})
const appliedLibraryFilters = computed(() => {
  const filters: { key: LibraryFilterKey; label: string }[] = []
  if (props.filter.uncategorized) filters.push({ key: 'category', label: '分类：未分类' })
  else if (props.filter.category)
    filters.push({
      key: 'category',
      label: `分类：${props.categories.find((term) => term.id === props.filter.category)?.name ?? '所选分类'}`,
    })
  if (props.filter.untagged) filters.push({ key: 'tag', label: '无标签' })
  else if (props.filter.tagIds.length) {
    const names = props.filter.tagIds.map((id) => props.tags.find((term) => term.id === id)?.name ?? '所选标签')
    const prefix = props.filter.tagIds.length > 1 ? `标签（${tagModeLabels[props.filter.tagMode]}）` : '标签'
    filters.push({ key: 'tag', label: `${prefix}：${names.join('、')}` })
  }
  if (props.filter.hq) filters.push({ key: 'hq', label: props.filter.hq === 'has_hq' ? '有原件' : '无原件' })
  if (props.filter.lq)
    filters.push({ key: 'lq', label: props.filter.lq === 'ready' ? '轻量副本已就绪' : '轻量副本未就绪' })
  if (props.filter.attention)
    filters.push({
      key: 'attention',
      label: { missing_lq: '缺少副本', can_release: '可释放原件' }[props.filter.attention],
    })
  return filters
})
const orderSelection = computed(() => (props.selected.length ? props.selected : props.focused ? [props.focused] : []))
const orderBounds = computed(() => {
  const indices = props.rowIds.flatMap((id, index) => (orderSelection.value.includes(id) ? [index] : []))
  return indices.length ? { first: Math.min(...indices), last: Math.max(...indices) } : null
})

function applyFilter(patch: Partial<LibraryFilters>) {
  emit('apply-filter', { ...props.filter, ...patch })
}
function setCategory(value: string) {
  const uncategorized = value === UNCATEGORIZED
  applyFilter({ uncategorized, category: uncategorized ? '' : value })
}
function toggleTag(id: string, checked: boolean) {
  const tagIds = checked
    ? [...new Set([...props.filter.tagIds, id])]
    : props.filter.tagIds.filter((value) => value !== id)
  applyFilter({ untagged: false, tagIds, tagMode: tagIds.length ? props.filter.tagMode : 'any' })
}
function toggleUntagged(checked: boolean) {
  applyFilter({
    untagged: checked,
    tagIds: checked ? [] : props.filter.tagIds,
    tagMode: checked ? 'any' : props.filter.tagMode,
  })
}
function setTagMode(value: string) {
  applyFilter({ tagMode: value as LibraryFilters['tagMode'] })
}
function changeSort(value: AppSelectValue) {
  const sort = value as LibrarySort
  emit('update:sort', sort)
  emit('update:sortOrder', sort === 'title' ? 'asc' : 'desc')
  emit('apply')
}
function toggleSortOrder() {
  emit('update:sortOrder', props.sortOrder === 'asc' ? 'desc' : 'asc')
  emit('apply')
}
function focusFilterTrigger() {
  librarySearchRegion.value
    ?.querySelector<HTMLElement>('.mw-library-filter-menu > summary')
    ?.focus({ preventScroll: true })
}
async function clearLibraryFilters() {
  emit('apply-filter', {
    ...props.filter,
    category: '',
    uncategorized: false,
    tagIds: [],
    tagMode: 'any',
    untagged: false,
    hq: '',
    lq: '',
    attention: '',
  })
  tagQuery.value = ''
  await nextTick()
  focusFilterTrigger()
}
async function removeLibraryFilter(key: LibraryFilterKey) {
  const position = appliedLibraryFilters.value.findIndex((filter) => filter.key === key)
  if (key === 'category') applyFilter({ category: '', uncategorized: false })
  else if (key === 'tag') {
    tagQuery.value = ''
    applyFilter({ tagIds: [], tagMode: 'any', untagged: false })
  } else if (key === 'hq') applyFilter({ hq: '' })
  else if (key === 'lq') applyFilter({ lq: '' })
  else applyFilter({ attention: '' })
  await nextTick()
  const chips = appliedFilterBar.value?.querySelectorAll<HTMLButtonElement>('.mw-filter-chip') ?? []
  const next = chips[Math.min(position, chips.length - 1)]
  if (next) next.focus({ preventScroll: true })
  else focusFilterTrigger()
}
async function enterSelection() {
  emit('update:selectionMode', true)
  await nextTick()
  libraryControls.value
    ?.querySelector<HTMLInputElement>('.mw-selection-controls input[type="checkbox"]')
    ?.focus({ preventScroll: true })
}
async function exitSelection() {
  emit('clear-selection')
  emit('update:selectionMode', false)
  await nextTick()
  selectionTrigger.value?.focus({ preventScroll: true })
}
async function selectPage() {
  emit('select-all')
  await nextTick()
  const checkbox = libraryControls.value?.querySelector<HTMLInputElement>(
    '.mw-toolbar-panel:not(.mw-toolbar-inactive) input[type="checkbox"]',
  )
  if (checkbox) checkbox.focus({ preventScroll: true })
  else selectionTrigger.value?.focus({ preventScroll: true })
}
function focusChoosing() {
  libraryControls.value
    ?.querySelector<HTMLInputElement>('.mw-toolbar-selection input[type="checkbox"]')
    ?.focus({ preventScroll: true })
}
function focusTrigger() {
  selectionTrigger.value?.focus({ preventScroll: true })
}
/** 选择模式是页面级临时状态：Esc 是它与浏览态之间唯一不打乱选集的退路。 */
function onSelectionKeydown(event: KeyboardEvent) {
  if (event.key !== 'Escape' || !props.selectionMode || event.defaultPrevented) return
  // Esc 分层：详情面板打开时先只关面板，保留选择模式与已选内容。
  if (document.querySelector('#mw-inspector')) return
  if (document.querySelector('dialog[open]') || (event.target as Element | null)?.closest?.('dialog')) return
  event.preventDefault()
  void exitSelection()
}
onMounted(() => window.addEventListener('keydown', onSelectionKeydown, true))
onBeforeUnmount(() => window.removeEventListener('keydown', onSelectionKeydown, true))
defineExpose({ focusChoosing, focusTrigger })
</script>

<template>
  <div class="mw-library-workbench">
    <div
      v-if="root"
      ref="librarySearchRegion"
      class="mw-library-search"
      :class="{ 'is-selection-locked': selectionMode }"
      :inert="selectionMode"
      role="search"
      aria-label="搜索漫画库"
    >
      <div class="mw-workbench-field mw-workbench-query">
        <AppSearch
          :model-value="keyword"
          label="搜索漫画名称"
          placeholder="搜索名称、原名或作者"
          clear-label="清空漫画搜索"
          @update:model-value="emit('update:keyword', $event)"
          @submit="emit('apply')"
        />
      </div>
      <div class="mw-workbench-field mw-workbench-sort">
        <div class="mw-sort-controls">
          <AppSelect :model-value="sort" :options="sortOptions" label="漫画排序" @update:model-value="changeSort" />
          <button
            type="button"
            class="mw-icon-button"
            :aria-label="sortOrder === 'asc' ? '切换为降序排列' : '切换为升序排列'"
            :title="sortOrder === 'asc' ? '当前升序，切换为降序' : '当前降序，切换为升序'"
            @click="toggleSortOrder"
          >
            <ManagementIcon :name="sortOrder === 'asc' ? 'up' : 'moveDown'" :size="15" />
          </button>
        </div>
      </div>
      <ManagementActionMenu
        class="mw-library-filter-menu"
        :label="activeLibraryFilters ? `筛选 · ${activeLibraryFilters}` : '筛选'"
        :aria-label="activeLibraryFilters ? `筛选，已应用 ${activeLibraryFilters} 项条件` : undefined"
      >
        <div class="mw-filter-panel" role="group" aria-label="漫画筛选条件">
          <p class="mw-filter-heading">资料</p>
          <label class="mw-workbench-field" :class="{ 'is-filtered': filter.category || filter.uncategorized }">
            <span>分类</span>
            <AppSelect
              :model-value="categorySelection"
              :options="categoryOptions"
              label="分类筛选"
              @update:model-value="setCategory(String($event ?? ''))"
            />
          </label>
          <div
            class="mw-workbench-field mw-filter-tags"
            :class="{ 'is-filtered': filter.tagIds.length || filter.untagged }"
          >
            <span>标签</span>
            <details class="mw-tag-picker">
              <summary class="mw-tag-picker-trigger">
                <span :title="tagSummary">{{ tagSummary }}</span>
                <ManagementIcon name="down" :size="14" />
              </summary>
              <div class="mw-tag-picker-body" role="group" aria-label="标签筛选" data-menu-keep-open>
                <AppSearch
                  v-if="tags.length > 8"
                  v-model="tagQuery"
                  label="搜索标签"
                  placeholder="搜索标签名称"
                  clear-label="清空标签搜索"
                />
                <label class="mw-filter-option mw-tag-none">
                  <input
                    type="checkbox"
                    :checked="filter.untagged"
                    @change="toggleUntagged(($event.target as HTMLInputElement).checked)"
                  />无标签
                </label>
                <div class="mw-tag-options">
                  <label v-for="term in visibleTags" :key="term.id" class="mw-tag-option" :title="term.name">
                    <input
                      type="checkbox"
                      :checked="filter.tagIds.includes(term.id)"
                      @change="toggleTag(term.id, ($event.target as HTMLInputElement).checked)"
                    /><span>{{ term.name }}</span>
                  </label>
                </div>
                <p v-if="!visibleTags.length" class="mw-muted">没有匹配的标签。</p>
                <label class="mw-tag-mode">
                  <span>匹配方式</span>
                  <AppSelect
                    :model-value="filter.tagMode"
                    :options="tagModeOptions"
                    label="标签匹配方式"
                    :disabled="filter.untagged || !filter.tagIds.length"
                    @update:model-value="setTagMode(String($event ?? ''))"
                  />
                </label>
              </div>
            </details>
          </div>
          <p class="mw-filter-heading">存储与维护</p>
          <fieldset class="mw-filter-group">
            <legend>原件</legend>
            <div class="mw-filter-options">
              <label class="mw-filter-option"
                ><input
                  type="radio"
                  name="library-hq"
                  value=""
                  :checked="filter.hq === ''"
                  @change="applyFilter({ hq: '' })"
                />不限</label
              >
              <label class="mw-filter-option"
                ><input
                  type="radio"
                  name="library-hq"
                  value="has_hq"
                  :checked="filter.hq === 'has_hq'"
                  @change="applyFilter({ hq: 'has_hq' })"
                />有原件</label
              >
              <label class="mw-filter-option"
                ><input
                  type="radio"
                  name="library-hq"
                  value="no_hq"
                  :checked="filter.hq === 'no_hq'"
                  @change="applyFilter({ hq: 'no_hq' })"
                />无原件</label
              >
            </div>
          </fieldset>
          <fieldset class="mw-filter-group">
            <legend>轻量副本</legend>
            <div class="mw-filter-options">
              <label class="mw-filter-option"
                ><input
                  type="radio"
                  name="library-lq"
                  value=""
                  :checked="filter.lq === ''"
                  @change="applyFilter({ lq: '' })"
                />不限</label
              >
              <label class="mw-filter-option"
                ><input
                  type="radio"
                  name="library-lq"
                  value="ready"
                  :checked="filter.lq === 'ready'"
                  @change="applyFilter({ lq: 'ready' })"
                />已就绪</label
              >
              <label class="mw-filter-option"
                ><input
                  type="radio"
                  name="library-lq"
                  value="needs_lq"
                  :checked="filter.lq === 'needs_lq'"
                  @change="applyFilter({ lq: 'needs_lq' })"
                />未就绪</label
              >
            </div>
          </fieldset>
          <fieldset class="mw-filter-group">
            <legend>维护关注</legend>
            <div class="mw-filter-options">
              <label class="mw-filter-option"
                ><input
                  type="radio"
                  name="library-attention"
                  value=""
                  :checked="filter.attention === ''"
                  @change="applyFilter({ attention: '' })"
                />不限</label
              >
              <label class="mw-filter-option"
                ><input
                  type="radio"
                  name="library-attention"
                  value="missing_lq"
                  :checked="filter.attention === 'missing_lq'"
                  @change="applyFilter({ attention: 'missing_lq' })"
                />缺少副本</label
              >
              <label class="mw-filter-option"
                ><input
                  type="radio"
                  name="library-attention"
                  value="can_release"
                  :checked="filter.attention === 'can_release'"
                  @change="applyFilter({ attention: 'can_release' })"
                />可释放原件</label
              >
            </div>
          </fieldset>
          <button v-if="activeLibraryFilters" type="button" class="mw-filter-reset" @click="clearLibraryFilters">
            清除全部筛选
          </button>
        </div>
      </ManagementActionMenu>
    </div>
    <div
      v-if="root && activeLibraryFilters"
      ref="appliedFilterBar"
      class="mw-applied-filters"
      :class="{ 'is-selection-locked': selectionMode }"
      :inert="selectionMode"
      role="group"
      aria-label="已应用筛选"
    >
      <button
        v-for="applied in appliedLibraryFilters"
        :key="applied.key"
        class="mw-button mw-filter-chip"
        :title="applied.label"
        :aria-label="`移除筛选：${applied.label}`"
        @click="removeLibraryFilter(applied.key)"
      >
        <span>{{ applied.label }}</span
        ><ManagementIcon name="close" :size="13" />
      </button>
      <button class="mw-button mw-filter-clear" @click="clearLibraryFilters">清除筛选</button>
    </div>
    <div v-if="rowIds.length || orderMode" ref="libraryControls" class="mw-library-controls">
      <div
        class="mw-toolbar-panel mw-toolbar-normal"
        :class="{ 'mw-toolbar-inactive': choosing || orderMode }"
        :inert="choosing || orderMode"
        :aria-hidden="choosing || orderMode"
        role="toolbar"
        aria-label="漫画整理工具"
      >
        <button ref="selectionTrigger" class="mw-button" @click="enterSelection">
          <ManagementIcon name="check" />{{ root ? '选择漫画' : '选择内容' }}
        </button>
        <div v-if="!root && !chapterId" class="mw-node-sort-field">
          <span aria-hidden="true">排序</span>
          <AppSelect
            class="mw-node-sort"
            :model-value="nodeSort"
            :options="nodeSortOptions"
            label="章节排序"
            @update:model-value="emit('update:node-sort', $event as NodeSort)"
          />
        </div>
        <span v-if="chapterId" class="mw-library-summary">共 {{ scopeTotal }} 个媒体</span>
        <div class="mw-workbench-display" role="group" aria-label="内容显示">
          <ManagementCoverDensity
            :model-value="tileSize"
            :label="chapterId ? '缩略图' : '封面'"
            @update:model-value="emit('update:tileSize', $event)"
          />
          <ManagementViewSwitch :model-value="mode" @update:model-value="emit('update:mode', $event)" />
        </div>
        <button v-if="!root" class="mw-button" :disabled="!writable || !canOrder" @click="emit('begin-order')">
          调整顺序
        </button>
      </div>
      <div
        class="mw-toolbar-panel mw-toolbar-selection"
        :class="{ 'mw-toolbar-inactive': !choosing || orderMode }"
        :inert="!choosing || orderMode"
        :aria-hidden="!choosing || orderMode"
        role="toolbar"
        aria-label="所选内容操作"
      >
        <div class="mw-selection-controls" role="group" aria-label="选择范围">
          <label class="mw-select-page"
            ><input
              type="checkbox"
              :aria-label="root ? '选择已加载全部' : '选择本页全部'"
              aria-keyshortcuts="A"
              :checked="rowIds.length > 0 && rowIds.every((id) => selected.includes(id))"
              @change="selectPage"
            />{{ root ? '已加载全选' : '本页全选' }}</label
          >
          <strong class="mw-selection" aria-live="polite"
            >已选 {{ selected.length }} {{ root ? '部漫画' : '项' }}</strong
          >
          <button class="mw-button" @click="exitSelection">退出选择</button>
        </div>
        <div
          class="mw-selection-actions"
          role="group"
          aria-label="批量操作"
          :class="{ 'mw-toolbar-inactive': !selected.length }"
          :inert="!selected.length"
          :aria-hidden="!selected.length"
        >
          <button
            v-if="root"
            class="mw-button"
            aria-label="编辑所选资料"
            :disabled="!writable"
            @click="emit('metadata')"
          >
            <ManagementIcon name="edit" :size="14" />编辑资料
          </button>
          <button
            class="mw-button"
            aria-label="标记所选内容"
            :disabled="!writable || !canRateSelected"
            title="只标记漫画、章节和媒体；目录不支持标记"
            @click="emit('rate')"
          >
            <ManagementIcon name="heart" :size="14" />标记
          </button>
          <template v-if="root"
            ><ManagementActionMenu label="更多处理">
              <button class="mw-button" :disabled="!writable" @click="emit('refresh-metadata')">核对媒体</button>
              <button class="mw-button" :disabled="!writable" @click="emit('transcode')">批量视频转码</button>
              <button class="mw-button" :disabled="!writable" @click="emit('generate-lq')">生成轻量副本</button>
              <hr />
              <button class="mw-button" :disabled="!writable || !canMoveDirectory" @click="emit('move-directory')">
                移出到文件夹
              </button>
              <button class="mw-button mw-button-danger" :disabled="!writable" @click="emit('release-hq')">
                释放图片原件
              </button>
            </ManagementActionMenu>
            <button class="mw-button mw-workbench-trash" :disabled="!writable" @click="emit('trash')">
              <ManagementIcon name="trash" :size="14" />回收
            </button></template
          >
          <template v-else
            ><button v-if="!chapterId" class="mw-button" :disabled="!writable" @click="emit('move-to')">移动到</button
            ><button class="mw-button" :disabled="!writable || !canOrder" @click="emit('begin-order')">调整顺序</button
            ><button
              v-if="canBatchDeleteCatalogs"
              class="mw-button mw-selection-danger"
              :disabled="!writable"
              @click="emit('delete-catalogs')"
            >
              删除目录
            </button></template
          >
          <button
            v-if="canBatchTrash"
            class="mw-button mw-workbench-trash"
            :disabled="!writable"
            @click="emit('trash-selected')"
          >
            <ManagementIcon name="trash" :size="14" />回收所选
          </button>
        </div>
      </div>
      <div v-if="orderMode" class="mw-toolbar-panel mw-toolbar-order" role="toolbar" aria-label="调整顺序">
        <span class="mw-selection">整组排序</span>
        <span v-if="selected.length" class="mw-muted">已选 {{ selected.length }} 项，按整组移动</span>
        <button v-if="selected.length" class="mw-button" @click="emit('clear-selection')">清除选择</button>
        <span class="mw-actionbar-spacer" />
        <button
          class="mw-icon-button"
          aria-label="将当前项上移"
          :disabled="!writable || !orderBounds || orderBounds.first === 0"
          @click="emit('move', -1)"
        >
          <ManagementIcon name="up" :size="15" />
        </button>
        <button
          class="mw-icon-button"
          aria-label="将当前项下移"
          :disabled="!writable || !orderBounds || orderBounds.last === rowIds.length - 1"
          @click="emit('move', 1)"
        >
          <ManagementIcon name="moveDown" :size="15" />
        </button>
        <button class="mw-button" :disabled="busy" @click="emit('cancel-order')">取消调整</button
        ><button class="mw-button mw-button-primary" :disabled="!writable" @click="emit('save-order')">保存顺序</button>
      </div>
    </div>
  </div>
</template>

<style scoped>
.mw-library-workbench {
  position: sticky;
  top: var(--mw-appbar-height);
  z-index: 3;
  background: var(--mw-canvas);
  padding-top: 12px;
  margin-bottom: 16px;
}
.mw-library-search {
  display: grid;
  grid-template-columns: minmax(0, 1fr) 200px auto;
  align-items: end;
  gap: 12px;
  padding: 0 0 16px;
  border-bottom: 1px solid var(--atlas-line);
}
/* 选集期间查询条件锁住：避免改筛选时静默清空已选范围。 */
.mw-library-search.is-selection-locked,
.mw-applied-filters.is-selection-locked {
  opacity: 0.55;
}
.mw-workbench-field {
  display: grid;
  min-width: 0;
  gap: 8px;
}
.mw-workbench-field > span {
  color: var(--atlas-muted);
  font-size: 12px;
  font-weight: 500;
}
.mw-workbench-field .app-select-trigger {
  width: 100%;
  min-width: 0;
}
.mw-sort-controls {
  display: grid;
  grid-template-columns: minmax(0, 1fr) auto;
  gap: 6px;
}
.mw-workbench-sort .mw-icon-button {
  width: var(--atlas-control-height);
  height: var(--atlas-control-height);
}
.mw-filter-panel {
  display: grid;
  gap: 12px;
  padding: 8px 8px 6px;
}
.mw-filter-heading {
  margin: 2px 2px 0;
  color: var(--atlas-faint);
  font-size: 11px;
  font-weight: 600;
  letter-spacing: 0.08em;
}
.mw-filter-heading:not(:first-child) {
  margin-top: 6px;
  padding-top: 14px;
  border-top: 1px solid var(--atlas-line);
}
.mw-filter-tags {
  min-width: 0;
}
.mw-tag-picker {
  min-width: 0;
}
.mw-tag-picker-trigger {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 8px;
  width: 100%;
  min-height: var(--atlas-control-height);
  padding: 10px 12px;
  border: 1px solid var(--atlas-control-border);
  border-radius: var(--atlas-radius-control);
  background: var(--atlas-control-fill);
  color: var(--atlas-text);
  font-size: 13px;
  cursor: pointer;
  list-style: none;
}
.mw-tag-picker-trigger::-webkit-details-marker {
  display: none;
}
.mw-tag-picker-trigger > span {
  min-width: 0;
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}
.mw-tag-picker-trigger > svg {
  flex-shrink: 0;
  color: var(--atlas-muted);
  transition: transform 160ms ease;
}
.mw-tag-picker[open] .mw-tag-picker-trigger > svg {
  transform: rotate(180deg);
}
.mw-tag-picker-trigger:hover {
  border-color: var(--atlas-control-border-hover);
}
.mw-tag-picker-body {
  display: grid;
  gap: 10px;
  max-height: 260px;
  margin-top: 6px;
  padding: 10px;
  overflow-y: auto;
  border: 1px solid var(--atlas-line);
  border-radius: var(--atlas-radius-control);
  background: var(--atlas-surface);
}
.mw-tag-options {
  display: grid;
  grid-template-columns: repeat(2, minmax(0, 1fr));
  gap: 6px 10px;
}
.mw-tag-option {
  display: flex;
  align-items: center;
  gap: 7px;
  min-width: 0;
  min-height: 24px;
  overflow: hidden;
  color: var(--atlas-muted);
  font-size: 12px;
  text-overflow: ellipsis;
  white-space: nowrap;
  cursor: pointer;
}
.mw-tag-option:hover,
.mw-tag-option:has(input:checked) {
  color: var(--atlas-text);
}
.mw-tag-option input,
.mw-tag-none input {
  margin: 0;
  flex-shrink: 0;
}
.mw-tag-option > span {
  min-width: 0;
  overflow: hidden;
  text-overflow: ellipsis;
}
.mw-tag-none {
  justify-self: start;
}
.mw-tag-mode {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 10px;
  color: var(--atlas-muted);
  font-size: 12px;
}
.mw-tag-mode .app-select-trigger {
  width: 120px;
}
.mw-filter-group {
  display: grid;
  gap: 8px;
  min-width: 0;
  margin: 0;
  padding: 0;
  border: 0;
}
.mw-filter-group legend {
  padding: 0;
  color: var(--atlas-muted);
  font-size: 12px;
  font-weight: 500;
}
.mw-filter-options {
  display: flex;
  flex-wrap: wrap;
  gap: 8px 16px;
}
.mw-filter-option {
  display: inline-flex;
  align-items: center;
  gap: var(--atlas-space-2);
  min-height: 24px;
  color: var(--atlas-muted);
  font-size: 12px;
  cursor: pointer;
}
.mw-filter-option:hover,
.mw-filter-option:has(input:checked) {
  color: var(--atlas-text);
}
.mw-filter-option input {
  margin: 0;
}
.mw-filter-reset {
  justify-self: start;
  min-height: var(--atlas-control-compact);
  margin-top: 2px;
  padding: 6px 10px;
  border: 1px solid transparent;
  border-radius: var(--atlas-radius-control);
  background: transparent;
  color: var(--atlas-muted);
  font: inherit;
  font-size: 12px;
  cursor: pointer;
}
.mw-filter-reset:hover {
  background: var(--atlas-control-fill-hover);
  color: var(--atlas-text);
}
.mw-applied-filters {
  --atlas-control-size: var(--atlas-control-compact);
  display: flex;
  align-items: center;
  flex-wrap: wrap;
  gap: 8px;
  max-height: 240px;
  padding-bottom: 12px;
  overflow: hidden;
  transition:
    max-height 160ms ease,
    padding 160ms ease,
    opacity 160ms ease;
}
.mw-applied-filters .mw-button {
  padding: 6px 10px;
  font-size: 12px;
}
.mw-filter-chip {
  max-width: min(100%, 280px);
}
.mw-filter-chip > span {
  min-width: 0;
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}
.mw-filter-chip > svg {
  flex-shrink: 0;
}
.mw-applied-filters .mw-filter-clear {
  border-color: transparent;
  background: transparent;
  color: var(--atlas-muted);
}
.mw-workbench-field.is-filtered > span {
  color: var(--atlas-text);
}
.mw-workbench-field.is-filtered > span::before {
  content: '';
  display: inline-block;
  width: 5px;
  height: 5px;
  border-radius: 50%;
  background: var(--atlas-accent);
  margin-right: 6px;
  vertical-align: 2px;
}
.mw-library-controls {
  display: grid;
  padding: 12px 0;
}
.mw-toolbar-panel {
  grid-area: 1 / 1;
  display: flex;
  align-items: center;
  align-content: center;
  flex-wrap: wrap;
  gap: 8px;
  min-width: 0;
  min-height: 38px;
  font-size: 12px;
}
.mw-toolbar-inactive {
  visibility: hidden;
  pointer-events: none;
}
.mw-workbench-display {
  display: flex;
  align-items: center;
  gap: 14px;
  margin-left: auto;
  padding-left: 14px;
  border-left: 1px solid var(--atlas-line);
}
.mw-library-controls .mw-density {
  margin-left: 0;
}
.mw-node-sort-field {
  display: flex;
  align-items: center;
  gap: 8px;
  color: var(--atlas-muted);
  font-size: 12px;
  white-space: nowrap;
}
.mw-library-controls .mw-node-sort {
  width: 132px;
}
.mw-library-summary {
  color: var(--atlas-muted);
  font-size: 12px;
  font-variant-numeric: tabular-nums;
  white-space: nowrap;
}
.mw-library-controls .mw-actionbar-spacer {
  flex: 1;
}
.mw-library-controls .mw-select-page {
  padding-right: 10px;
  color: var(--atlas-muted);
  white-space: nowrap;
}
.mw-library-controls .mw-selection {
  display: inline-flex;
  align-items: center;
  gap: var(--atlas-space-2);
  white-space: nowrap;
  font-size: 12px;
  font-weight: 500;
}
.mw-selection-controls {
  display: flex;
  align-items: center;
  flex-wrap: nowrap;
  gap: 12px;
  padding-right: 16px;
  border-right: 1px solid var(--atlas-line);
}
.mw-selection-controls .mw-selection {
  width: 112px;
  font-variant-numeric: tabular-nums;
  flex-shrink: 0;
}
.mw-selection-actions {
  display: flex;
  align-items: center;
  flex-wrap: wrap;
  gap: 8px;
  margin-left: auto;
}
.mw-selection-actions > .mw-workbench-trash {
  margin-left: 8px;
  padding-left: 16px;
  border-left: 1px solid var(--atlas-line);
  border-radius: 0;
}
.mw-selection-actions > .mw-selection-danger {
  color: var(--atlas-error);
}
.mw-library-controls .mw-workbench-trash {
  color: var(--atlas-error);
  border-color: transparent;
  border-left-color: var(--atlas-line);
  background: transparent;
}
@media (max-width: 600px) {
  .mw-library-search {
    grid-template-columns: minmax(0, 1fr) auto;
    padding: 0 0 12px;
    gap: 12px 8px;
  }
  .mw-workbench-query {
    grid-column: 1 / -1;
  }
  .mw-library-controls {
    padding: 10px 12px;
  }
  .mw-workbench-display {
    justify-content: space-between;
    width: 100%;
    padding: 8px 0 0;
    border-left: 0;
    border-top: 1px solid var(--atlas-line);
    margin-top: 2px;
  }
  .mw-toolbar-selection .mw-actionbar-spacer {
    flex-basis: 100%;
  }
}
.mw-density {
  margin-left: auto;
  display: flex;
  align-items: center;
  gap: 8px;
  color: var(--atlas-muted);
  font-size: 11px;
}
.mw-density input {
  width: 80px;
  accent-color: var(--atlas-accent);
}
@media (max-width: 760px) {
  .mw-library-workbench {
    position: static;
  }
}
</style>
