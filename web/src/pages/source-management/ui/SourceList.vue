<script setup lang="ts">
import { computed, onBeforeUnmount, onMounted, ref } from 'vue'
import {
  contentWarningLabel,
  contentWarningOptions,
  groupBySourceGroup,
  languageLabel,
  type ContentWarning,
  type OnlineRule,
} from '@/entities/online-source'
import { ManagementActionMenu, ManagementIcon } from '@/shared/ui/management'
import { IdentityTile } from '@/shared/ui/identity-tile'
import { AppSearch } from '@/shared/ui/search'
import { AppSelect, type AppSelectOption } from '@/shared/ui/select'
import { AppSwitch } from '@/shared/ui/switch'
import {
  filterSources,
  sourceLanguageOptions,
  sourceOriginLabel,
  sourceStateCounts,
  type SourceStateFilter,
} from '../model/source-list'

const props = defineProps<{
  sources: OnlineRule[]
  loading: boolean
  loadError: string
  notice: string
  actionError: string
  pending: Record<string, boolean>
  packageName: string
  packageLabel: string
  extensionIcons: Record<string, string>
  selected: string[]
}>()
const emit = defineEmits<{
  refresh: []
  enable: [source: OnlineRule, enabled: boolean]
  enableMany: [sourceIds: string[], enabled: boolean]
  hide: [source: OnlineRule, hidden: boolean]
  toggleSelect: [sourceId: string]
  selectAll: [sourceIds: string[]]
  deselectAll: [sourceIds: string[]]
  clearSelect: []
  requestGroup: [sourceIds: string[]]
  ungroup: [sourceIds: string[]]
  open: [source: OnlineRule]
  editRule: [source: OnlineRule]
  extension: [packageName: string]
  'clear-package': []
  import: []
  'browse-extensions': []
}>()

const query = ref('')
const language = ref('')
const warning = ref<ContentWarning | ''>('')
const state = ref<SourceStateFilter>('all')
const root = ref<HTMLElement>()

/** 搜索是页面最高频入口：焦点不在字段里时按 / 直接聚焦搜索框。 */
function onShortcut(event: KeyboardEvent) {
  if (event.key !== '/' || event.metaKey || event.ctrlKey || event.altKey) return
  if ((event.target as HTMLElement | null)?.closest?.('input, textarea, select, [contenteditable="true"]')) return
  const input = root.value?.querySelector<HTMLInputElement>('[data-testid="source-search"] input')
  if (!input) return
  event.preventDefault()
  input.focus()
}

onMounted(() => document.addEventListener('keydown', onShortcut))
onBeforeUnmount(() => document.removeEventListener('keydown', onShortcut))

/** 语言选项按「查询 + 包过滤」生成，不把自己已选的语言再筛一遍，否则无法直接切换语言。 */
const scope = computed(() =>
  filterSources(props.sources, {
    query: query.value,
    language: '',
    state: 'all',
    packageName: props.packageName,
    warning: '',
  }),
)
const base = computed(() =>
  filterSources(props.sources, {
    query: query.value,
    language: language.value,
    state: 'all',
    packageName: props.packageName,
    warning: '',
  }),
)
const counts = computed(() => sourceStateCounts(base.value))
const filtered = computed(() =>
  filterSources(props.sources, {
    query: query.value,
    language: language.value,
    state: state.value,
    packageName: props.packageName,
    warning: warning.value,
  }),
)
const groups = computed(() => groupBySourceGroup(filtered.value))
const selectedSet = computed(() => new Set(props.selected))
const selectedSources = computed(() => props.sources.filter((source) => selectedSet.value.has(source.id)))
const visibleSelectedCount = computed(() => filtered.value.filter((source) => selectedSet.value.has(source.id)).length)
const allSelected = computed(
  () => filtered.value.length > 0 && filtered.value.every((source) => selectedSet.value.has(source.id)),
)
const allEnabled = computed(
  () => selectedSources.value.length > 0 && selectedSources.value.every((source) => source.enabled),
)
const allDisabled = computed(
  () => selectedSources.value.length > 0 && selectedSources.value.every((source) => !source.enabled),
)
const pendingSelected = computed(() => selectedSources.value.some((source) => props.pending[source.id]))
const languages = computed(() => sourceLanguageOptions(scope.value))
const hasFilters = computed(() =>
  Boolean(query.value.trim() || language.value || warning.value || state.value !== 'all' || props.packageName),
)
const countLabel = computed(() =>
  hasFilters.value
    ? `筛选出 ${filtered.value.length} / 共 ${props.sources.length} 个书源`
    : `共 ${props.sources.length} 个书源`,
)
const stateOptions = computed(() => [
  { value: 'all' as const, label: '全部状态', count: counts.value.all },
  { value: 'enabled' as const, label: '已启用', count: counts.value.enabled },
  { value: 'disabled' as const, label: '已停用', count: counts.value.disabled },
  { value: 'hidden' as const, label: '已隐藏', count: counts.value.hidden },
])
const languageSelectOptions = computed<AppSelectOption[]>(() => {
  const options = languages.value.map((option) => ({
    value: option.label,
    label: `${option.label}（${option.count}）`,
  }))
  // 查询把已选语言过滤到 0 时仍保留该选项，避免触发器退回「请选择」却继续筛选。
  if (language.value && !languages.value.some((option) => option.label === language.value))
    options.push({ value: language.value, label: `${language.value}（0）` })
  return [{ value: '', label: `全部语言（${scope.value.length}）` }, ...options]
})
const warnings = computed(() => contentWarningOptions(base.value))
const hasWarnings = computed(() => props.sources.some((source) => Boolean(source.contentWarning)))
const warningSelectOptions = computed<AppSelectOption[]>(() => {
  const options = warnings.value.map((option) => ({
    value: option.value,
    label: `${option.label}（${option.count}）`,
  }))
  if (warning.value && !warnings.value.some((option) => option.value === warning.value))
    options.push({ value: warning.value, label: `${contentWarningLabel(warning.value)}（0）` })
  return [{ value: '', label: `全部分级（${base.value.length}）` }, ...options]
})
const stateSelectOptions = computed<AppSelectOption[]>(() =>
  stateOptions.value.map((option) => ({ value: option.value, label: `${option.label}（${option.count}）` })),
)
/** 读取失败时标题已说明结论，正文只给原因或下一步，避免两行相同。 */
const errorDetail = computed(() => {
  const message = props.loadError.trim()
  if (!message) return ''
  return message === '书源列表读取失败' ? '检查后端服务或网络连接后重新读取。' : message
})

function resetFilters() {
  query.value = ''
  language.value = ''
  warning.value = ''
  state.value = 'all'
  if (props.packageName) emit('clear-package')
}

function setWarning(value: unknown) {
  warning.value = (value ?? '') as ContentWarning | ''
}

/** 安全是默认分级，不额外占一个徽标；只提示混合与成人。 */
function warningBadge(source: OnlineRule) {
  return source.contentWarning === 'SAFE' ? '' : contentWarningLabel(source.contentWarning)
}

function toggleAll() {
  if (allSelected.value)
    emit(
      'deselectAll',
      filtered.value.map((source) => source.id),
    )
  else
    emit(
      'selectAll',
      filtered.value.map((source) => source.id),
    )
}

function canOpen(source: OnlineRule) {
  return source.enabled
}

function rowIcon(source: OnlineRule) {
  if (source.kind === 'extension') return 'puzzle' as const
  if (source.kind === 'builtin') return 'layers' as const
  return 'rule' as const
}

/** 扩展来源的副标题不再复述主标题；同名的扩展只在主标题出现一次。 */
function originLabel(source: OnlineRule) {
  const label = sourceOriginLabel(source)
  return source.kind === 'extension' && label === source.name ? '扩展' : label
}

function tileName(source: OnlineRule) {
  return source.extensionName || source.packageName || source.name
}
</script>

<template>
  <div ref="root" class="source-list">
    <div v-if="sources.length" class="source-sticky">
      <div class="source-toolbar" role="toolbar" aria-label="书源筛选与批量操作">
        <AppSearch
          v-model="query"
          class="source-search"
          label="搜索书源"
          placeholder="搜索书源或所属扩展（按 /）"
          aria-keyshortcuts="/"
          data-testid="source-search"
        />
        <AppSelect
          :model-value="language"
          :options="languageSelectOptions"
          label="按语言筛选"
          test-id="source-language"
          @update:model-value="language = String($event ?? '')"
        />
        <AppSelect
          v-if="hasWarnings"
          :model-value="warning"
          :options="warningSelectOptions"
          label="按内容分级筛选"
          test-id="source-warning"
          @update:model-value="setWarning"
        />
        <AppSelect
          :model-value="state"
          :options="stateSelectOptions"
          label="按状态筛选"
          test-id="source-state"
          @update:model-value="state = $event as SourceStateFilter"
        />
        <span class="source-count" data-testid="source-count">{{ countLabel }}</span>
        <button
          v-if="hasFilters"
          class="source-clear-filters"
          data-testid="source-clear-filters"
          @click="resetFilters()"
        >
          清除筛选
        </button>
        <button
          v-if="filtered.length"
          class="mw-button source-select-all"
          :aria-pressed="allSelected"
          data-testid="source-select-all"
          @click="toggleAll()"
        >
          {{ allSelected ? '取消全选' : `全选当前 ${filtered.length}` }}
        </button>
      </div>

      <div
        v-if="selected.length"
        class="source-selection"
        role="region"
        aria-label="已选书源批量操作"
        aria-live="polite"
        data-testid="source-selection"
      >
        <strong>已选 {{ selected.length }} 个书源</strong>
        <span v-if="visibleSelectedCount < selected.length" class="source-selection-note">
          当前筛选显示 {{ visibleSelectedCount }} 个
        </span>
        <span class="source-selection-spacer" />
        <button
          v-if="!allEnabled"
          class="mw-button"
          :disabled="pendingSelected"
          data-testid="source-selection-enable"
          @click="emit('enableMany', selected, true)"
        >
          启用所选
        </button>
        <button
          v-if="!allDisabled"
          class="mw-button"
          :disabled="pendingSelected"
          data-testid="source-selection-disable"
          @click="emit('enableMany', selected, false)"
        >
          停用所选
        </button>
        <button class="mw-button" data-testid="source-selection-ungroup" @click="emit('ungroup', selected)">
          移到未分组
        </button>
        <button
          class="mw-button mw-button-primary"
          data-testid="source-selection-group"
          @click="emit('requestGroup', selected)"
        >
          设置分组
        </button>
        <button class="source-selection-cancel" @click="emit('clearSelect')">取消选择</button>
      </div>

      <p v-if="packageName" class="source-package-filter">
        <span>仅显示「{{ packageLabel || packageName }}」的书源</span>
        <button class="mw-button" @click="emit('clear-package')">清除</button>
      </p>

      <!--
        操作反馈占一条固定高度的状态栏：位置始终保留，
        启停、隐藏和分组的结果只替换文字，不会把下面的列表顶来顶去。
      -->
      <div
        class="source-status"
        :class="{ 'is-error': Boolean(loadError || actionError) }"
        :aria-live="loadError || actionError ? 'assertive' : 'polite'"
        aria-atomic="true"
      >
        <template v-if="loadError">
          <ManagementIcon name="warning" :size="14" />
          <span class="source-status-text" data-testid="source-load-error" :title="loadError">
            读取失败：{{ loadError }} · 显示上次结果
          </span>
          <button class="mw-button source-status-action" @click="emit('refresh')">重新读取</button>
        </template>
        <template v-else-if="actionError">
          <ManagementIcon name="warning" :size="14" />
          <span class="source-status-text" data-testid="source-error" :title="actionError">{{ actionError }}</span>
        </template>
        <template v-else-if="notice">
          <ManagementIcon name="success" :size="14" />
          <span class="source-status-text" data-testid="source-notice" :title="notice">{{ notice }}</span>
        </template>
      </div>
    </div>

    <div v-if="loading && !sources.length" class="source-loading" role="status">
      <span class="source-loading-text">正在读取书源…</span>
      <span v-for="index in 4" :key="index" class="source-skeleton" aria-hidden="true" />
    </div>

    <div
      v-else-if="!sources.length"
      class="mw-empty source-empty"
      :class="{ 'is-error': Boolean(loadError) }"
      :role="loadError ? 'alert' : undefined"
      data-testid="source-empty"
    >
      <template v-if="loadError">
        <ManagementIcon name="warning" :size="24" />
        <h2>书源列表读取失败</h2>
        <p>{{ errorDetail }}</p>
        <button class="mw-button" @click="emit('refresh')">重新读取</button>
      </template>
      <template v-else>
        <ManagementIcon name="globe" :size="24" />
        <h2>还没有书源</h2>
        <p>安装扩展即可获得它声明的来源，也可以导入 JSON 书源规则。</p>
        <div class="source-empty-actions">
          <button class="mw-button mw-button-primary" @click="emit('browse-extensions')">浏览扩展仓库</button>
          <button class="mw-button" @click="emit('import')">导入书源规则</button>
        </div>
      </template>
    </div>

    <div v-else-if="!filtered.length" class="mw-empty source-empty" data-testid="source-no-match">
      <ManagementIcon name="search" :size="24" />
      <h2>没有匹配的书源</h2>
      <p>换个关键词、语言或状态，或者清除筛选。</p>
      <button class="mw-button" @click="resetFilters()">清除筛选</button>
    </div>

    <div v-else class="source-groups">
      <section v-for="group in groups" :key="group.name" class="source-group">
        <header class="source-group-head">
          <h2>{{ group.name }}</h2>
          <span>{{ group.items.length }}</span>
        </header>
        <ul class="source-rows">
          <li
            v-for="source in group.items"
            :key="source.id"
            class="source-row"
            :class="{
              'is-hidden': source.hidden,
              'is-disabled': !source.enabled,
              'is-selected': selectedSet.has(source.id),
            }"
            :data-testid="`source-rule-${source.id}`"
          >
            <label class="source-check-hit">
              <input
                class="source-check"
                type="checkbox"
                :checked="selectedSet.has(source.id)"
                :aria-label="`选择 ${source.name}`"
                :data-testid="`source-select-${source.id}`"
                @change="emit('toggleSelect', source.id)"
              />
            </label>
            <IdentityTile
              v-if="source.kind === 'extension'"
              :name="tileName(source)"
              :url="source.packageName ? extensionIcons[source.packageName] || '' : ''"
              :size="26"
              class="source-tile-extension"
            />
            <span v-else class="source-tile" aria-hidden="true">
              <ManagementIcon :name="rowIcon(source)" :size="15" />
            </span>
            <div class="source-main">
              <h3>
                {{ source.name }}
                <span v-if="source.hidden" class="source-badge">已隐藏</span>
                <span
                  v-if="warningBadge(source)"
                  class="source-badge source-badge-warning"
                  :class="{ 'is-nsfw': source.contentWarning === 'NSFW' }"
                  :data-testid="`source-warning-${source.id}`"
                >
                  {{ warningBadge(source) }}
                </span>
                <button
                  v-if="source.hasUpdate && source.packageName"
                  class="source-badge source-badge-update"
                  :aria-label="`更新 ${source.name} 所属扩展`"
                  @click="emit('extension', source.packageName)"
                >
                  扩展可更新<ManagementIcon name="right" :size="12" />
                </button>
              </h3>
              <p class="source-meta">
                <span :title="source.packageName || source.id">{{ originLabel(source) }}</span>
                <span aria-hidden="true">·</span>
                <span>{{ languageLabel(source.language) }}</span>
                <span aria-hidden="true">·</span>
                <span>v{{ source.version }}</span>
              </p>
            </div>
            <div class="source-actions">
              <button
                class="mw-icon-button source-open"
                :aria-label="`打开书源 ${source.name}`"
                title="打开书源，在其中搜索或浏览"
                :disabled="!canOpen(source) || pending[source.id]"
                :data-testid="`source-open-${source.id}`"
                @click="emit('open', source)"
              >
                <ManagementIcon name="compass" :size="16" />
              </button>
              <ManagementActionMenu
                class="source-more"
                :aria-label="`更多操作 ${source.name}`"
                icon-only
                compact
                teleport
                trigger-icon="more"
                :trigger-test-id="`source-more-${source.id}`"
              >
                <button
                  v-if="source.kind === 'rule'"
                  class="atlas-menu-item"
                  type="button"
                  :data-testid="`source-rule-edit-${source.id}`"
                  @click="emit('editRule', source)"
                >
                  <ManagementIcon name="edit" :size="15" />编辑规则
                </button>
                <button
                  class="atlas-menu-item"
                  type="button"
                  :disabled="pending[source.id]"
                  :data-testid="`source-group-${source.id}`"
                  @click="emit('requestGroup', [source.id])"
                >
                  <ManagementIcon name="tag" :size="15" />设置分组
                </button>
                <button
                  class="atlas-menu-item"
                  type="button"
                  :disabled="pending[source.id]"
                  :data-testid="`source-hidden-${source.id}`"
                  @click="emit('hide', source, !source.hidden)"
                >
                  <ManagementIcon :name="source.hidden ? 'visible' : 'hidden'" :size="15" />{{
                    source.hidden ? '恢复显示' : '从发现中隐藏'
                  }}
                </button>
              </ManagementActionMenu>
              <AppSwitch
                class="source-switch"
                variant="quiet"
                :model-value="source.enabled"
                :label="`${source.enabled ? '已启用' : '已停用'} ${source.name}`"
                :disabled="pending[source.id]"
                :data-testid="`source-enable-${source.id}`"
                @update:model-value="emit('enable', source, $event)"
                >{{ source.enabled ? '已启用' : '已停用' }}</AppSwitch
              >
            </div>
          </li>
        </ul>
      </section>
    </div>
  </div>
</template>

<style scoped>
.source-sticky {
  position: sticky;
  top: var(--mw-appbar-height);
  z-index: 4;
  margin-top: 18px;
  background: var(--mw-canvas);
}
.source-toolbar {
  display: flex;
  flex-wrap: wrap;
  align-items: center;
  gap: 10px;
  padding-bottom: 14px;
  border-bottom: 1px solid var(--atlas-line);
}
.source-search {
  flex: 1 1 240px;
  max-width: 360px;
}
.source-count {
  color: var(--atlas-muted);
  font-size: 12px;
  font-variant-numeric: tabular-nums;
}
.source-select-all {
  min-height: 34px;
  padding: 3px 10px;
  font-size: 12px;
}
.source-clear-filters {
  min-height: 34px;
  padding: 0 4px;
  border: 0;
  background: none;
  color: var(--atlas-muted);
  font: inherit;
  font-size: 12px;
  text-decoration: underline;
  text-underline-offset: 3px;
  cursor: pointer;
}
.source-clear-filters:hover {
  color: var(--atlas-text);
}
.source-clear-filters:focus-visible {
  outline: 2px solid var(--atlas-control-focus);
  outline-offset: 2px;
  border-radius: 4px;
}
.source-selection {
  display: flex;
  flex-wrap: wrap;
  align-items: center;
  gap: 8px;
  margin-top: 12px;
  padding: 9px 12px;
  border: 1px solid color-mix(in srgb, var(--atlas-accent) 32%, var(--atlas-line));
  border-radius: var(--atlas-radius-control);
  background: var(--atlas-selected);
  font-size: 12px;
}
.source-selection strong {
  font-weight: 600;
  font-variant-numeric: tabular-nums;
}
.source-selection-note {
  color: var(--atlas-faint);
  font-variant-numeric: tabular-nums;
}
.source-selection-spacer {
  flex: 1;
}
.source-selection .mw-button {
  min-height: 34px;
  padding: 3px 10px;
  font-size: 12px;
}
.source-selection-cancel {
  min-height: 34px;
  padding: 0 8px;
  border: 0;
  background: none;
  color: var(--atlas-muted);
  font: inherit;
  font-size: 12px;
  cursor: pointer;
}
.source-selection-cancel:hover {
  color: var(--atlas-text);
}
.source-selection-cancel:focus-visible {
  outline: 2px solid var(--atlas-control-focus);
  outline-offset: 2px;
  border-radius: var(--atlas-radius-control);
}
.source-package-filter {
  display: flex;
  align-items: center;
  gap: 10px;
  margin: 12px 0 0;
  color: var(--atlas-muted);
  font-size: 12px;
}
.source-loading {
  display: grid;
  gap: 10px;
  margin-top: 18px;
}
.source-loading-text {
  color: var(--atlas-muted);
  font-size: 12px;
}
.source-skeleton {
  display: block;
  height: 58px;
  border: 1px solid var(--atlas-line);
  border-radius: var(--atlas-radius-control);
  background: linear-gradient(90deg, var(--atlas-surface), var(--atlas-raised), var(--atlas-surface));
  background-size: 200% 100%;
  animation: source-shimmer 1.6s ease-in-out infinite;
}
@keyframes source-shimmer {
  from {
    background-position: 200% 0;
  }
  to {
    background-position: -200% 0;
  }
}
.source-empty {
  display: grid;
  justify-items: center;
}
.source-empty :deep(h2) {
  color: var(--atlas-text);
  font-size: 15px;
  font-weight: 500;
}
.source-empty :deep(p) {
  max-width: 420px;
  line-height: 1.7;
}
.source-empty.is-error :deep(svg),
.source-empty.is-error :deep(h2) {
  color: var(--atlas-error);
}
.source-empty-actions {
  display: flex;
  flex-wrap: wrap;
  justify-content: center;
  gap: 8px;
  margin-top: 12px;
}
.source-groups {
  margin-top: 6px;
}
.source-group-head {
  display: flex;
  align-items: baseline;
  justify-content: space-between;
  gap: 12px;
  padding: 20px 0 8px;
  border-bottom: 1px solid var(--atlas-line);
}
.source-group-head h2 {
  margin: 0;
  color: var(--atlas-muted);
  font-size: 11px;
  font-weight: 600;
  letter-spacing: 0.08em;
}
.source-group-head span {
  color: var(--atlas-faint);
  font-size: 11px;
  font-variant-numeric: tabular-nums;
}
.source-rows {
  margin: 0;
  padding: 0;
  list-style: none;
}
.source-row {
  display: grid;
  grid-template-columns: 34px 26px minmax(0, 1fr) auto;
  align-items: center;
  gap: 12px;
  padding: 13px 0;
  border-bottom: 1px solid var(--atlas-line);
}
.source-row:hover:not(.is-selected) {
  background: color-mix(in srgb, var(--atlas-raised) 42%, transparent);
}
.source-row.is-selected {
  background: var(--atlas-selected);
  box-shadow: inset 0 0 0 1px color-mix(in srgb, var(--atlas-accent) 45%, transparent);
}
.source-row.is-hidden .source-tile {
  opacity: 0.55;
}
.source-row.is-hidden .source-main h3,
.source-row.is-disabled .source-main h3 {
  color: var(--atlas-muted);
}
.source-check-hit {
  display: inline-flex;
  align-items: center;
  justify-content: center;
  width: 34px;
  height: 34px;
  cursor: pointer;
}
.source-check {
  width: 18px;
  height: 18px;
  margin: 0;
  accent-color: var(--atlas-accent);
}
.source-tile {
  display: inline-flex;
  align-items: center;
  justify-content: center;
  width: 26px;
  height: 26px;
  border: 1px solid var(--atlas-line);
  border-radius: var(--atlas-radius-cover);
  background: var(--atlas-surface);
  color: var(--atlas-muted);
}
.source-main {
  min-width: 0;
}
.source-main h3 {
  display: flex;
  flex-wrap: wrap;
  align-items: center;
  gap: 8px;
  margin: 0 0 3px;
  font-size: 14px;
  font-weight: 600;
  line-height: 1.4;
}
.source-meta {
  display: flex;
  flex-wrap: wrap;
  align-items: center;
  gap: 6px;
  margin: 0;
  color: var(--atlas-faint);
  font-size: 12px;
  line-height: 1.5;
}
.source-badge {
  display: inline-flex;
  align-items: center;
  gap: 4px;
  padding: 0 7px;
  border: 1px solid var(--atlas-line);
  border-radius: 999px;
  background: none;
  color: var(--atlas-muted);
  font: inherit;
  font-size: 11px;
  font-weight: 400;
  line-height: 20px;
}
.source-badge-update {
  min-height: 24px;
  border-color: color-mix(in srgb, var(--atlas-warning) 45%, var(--atlas-line));
  color: var(--atlas-warning);
  cursor: pointer;
}
.source-badge-warning {
  border-color: color-mix(in srgb, var(--atlas-warning) 45%, var(--atlas-line));
  color: var(--atlas-warning);
}
.source-badge-warning.is-nsfw {
  border-color: color-mix(in srgb, var(--atlas-error) 45%, var(--atlas-line));
  color: var(--atlas-error);
}
.source-badge-update:hover {
  background: color-mix(in srgb, var(--atlas-warning) 10%, transparent);
}
.source-actions {
  display: flex;
  flex-wrap: nowrap;
  align-items: center;
  justify-content: flex-end;
  gap: 4px;
}
.source-actions .mw-icon-button {
  width: 34px;
  height: 34px;
}
.source-more :deep(summary) {
  width: 34px;
  height: 34px;
}
.source-switch {
  min-height: 34px;
  margin-left: 6px;
}
/*
 * 固定高度的状态栏始终留在文档流里：文字出现、替换或被清空都不改变高度，
 * 列表在这条栏下方保持原位。第一组的顶部留白由状态栏接管。
 */
.source-status {
  display: flex;
  align-items: center;
  gap: 6px;
  height: 28px;
  margin-top: -2px;
  color: var(--atlas-muted);
  font-size: 12px;
}
.source-status :deep(svg) {
  flex: 0 0 auto;
  color: var(--atlas-success);
}
.source-status.is-error {
  color: var(--atlas-error);
}
.source-status.is-error :deep(svg) {
  color: var(--atlas-error);
}
.source-status-text {
  min-width: 0;
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}
.source-status-action {
  flex: 0 0 auto;
  height: 24px;
  min-height: 24px;
  padding: 0 8px;
  font-size: 12px;
}
.source-groups > .source-group:first-child .source-group-head {
  padding-top: 0;
}
@media (max-width: 760px) {
  .source-sticky {
    position: static;
  }
}
@media (pointer: coarse) {
  .source-actions .mw-icon-button,
  .source-more :deep(summary) {
    width: 44px;
    height: 44px;
  }
  .source-check-hit {
    width: 44px;
    height: 44px;
  }
  .source-row {
    grid-template-columns: 44px 26px minmax(0, 1fr) auto;
  }
  .source-check {
    width: 24px;
    height: 24px;
  }
  .source-select-all,
  .source-selection .mw-button,
  .source-selection-cancel,
  .source-clear-filters {
    min-height: 44px;
  }
  .source-switch {
    min-height: 44px;
  }
}
@media (prefers-reduced-motion: reduce) {
  .source-skeleton {
    animation: none;
  }
}
</style>
