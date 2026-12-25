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
import { AppButton } from '@/shared/ui/button'
import {
  ManagementActionMenu,
  ManagementAppliedFilters,
  ManagementBadge,
  ManagementEmpty,
  ManagementIcon,
  ManagementLedgerLoading,
} from '@/shared/ui/management'
import { IdentityTile } from '@/shared/ui/identity-tile'
import { AppSearch } from '@/shared/ui/search'
import { AppSegmented } from '@/shared/ui/segmented'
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
const stateLabels: Record<SourceStateFilter, string> = {
  all: '全部状态',
  enabled: '已启用',
  disabled: '已停用',
  hidden: '已隐藏',
}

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

/** 每个维度的选项与计数都在“其余条件生效、自身清空”的范围里统计，选中项收窄到 0 时仍保留。 */
const languageScope = computed(() =>
  filterSources(props.sources, {
    query: query.value,
    language: '',
    state: state.value,
    packageName: props.packageName,
    warning: warning.value,
  }),
)
const warningScope = computed(() =>
  filterSources(props.sources, {
    query: query.value,
    language: language.value,
    state: state.value,
    packageName: props.packageName,
    warning: '',
  }),
)
const stateScope = computed(() =>
  filterSources(props.sources, {
    query: query.value,
    language: language.value,
    state: 'all',
    packageName: props.packageName,
    warning: warning.value,
  }),
)
const counts = computed(() => sourceStateCounts(stateScope.value))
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
const languages = computed(() => sourceLanguageOptions(languageScope.value))
const hasFilters = computed(() =>
  Boolean(query.value.trim() || language.value || warning.value || state.value !== 'all' || props.packageName),
)
const stateOptions = computed(() => [
  { value: 'all', label: '全部', count: counts.value.all, testId: 'source-status-all' },
  { value: 'enabled', label: '已启用', count: counts.value.enabled, testId: 'source-status-enabled' },
  { value: 'disabled', label: '已停用', count: counts.value.disabled, testId: 'source-status-disabled' },
  { value: 'hidden', label: '已隐藏', count: counts.value.hidden, testId: 'source-status-hidden' },
])
const languageSelectOptions = computed<AppSelectOption[]>(() => {
  const options = languages.value.map((option) => ({
    value: option.label,
    label: `${option.label}（${option.count}）`,
  }))
  // 查询把已选语言过滤到 0 时仍保留该选项，避免触发器退回「请选择」却继续筛选。
  if (language.value && !languages.value.some((option) => option.label === language.value))
    options.push({ value: language.value, label: `${language.value}（0）` })
  return [{ value: '', label: `全部语言（${languageScope.value.length}）` }, ...options]
})
const warnings = computed(() => contentWarningOptions(warningScope.value))
const hasWarnings = computed(() => props.sources.some((source) => Boolean(source.contentWarning)))
const warningSelectOptions = computed<AppSelectOption[]>(() => {
  const options = warnings.value.map((option) => ({
    value: option.value,
    label: `${option.label}（${option.count}）`,
  }))
  if (warning.value && !warnings.value.some((option) => option.value === warning.value))
    options.push({ value: warning.value, label: `${contentWarningLabel(warning.value)}（0）` })
  return [{ value: '', label: `全部分级（${warningScope.value.length}）` }, ...options]
})
const appliedFilters = computed(() => {
  const applied: { key: string; label: string }[] = []
  if (language.value) applied.push({ key: 'language', label: `语言：${language.value}` })
  if (warning.value) applied.push({ key: 'warning', label: `分级：${contentWarningLabel(warning.value)}` })
  if (state.value !== 'all') applied.push({ key: 'state', label: `状态：${stateLabels[state.value]}` })
  if (props.packageName) applied.push({ key: 'package', label: `扩展：${props.packageLabel || props.packageName}` })
  return applied
})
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

function removeFilter(key: string) {
  if (key === 'language') language.value = ''
  else if (key === 'warning') warning.value = ''
  else if (key === 'state') state.value = 'all'
  else if (key === 'package') emit('clear-package')
}

function setWarning(value: unknown) {
  warning.value = (value ?? '') as ContentWarning | ''
}

/** 安全是默认分级，不额外占一个徽标；只提示混合与成人。 */
function warningBadge(source: OnlineRule) {
  return source.contentWarning === 'SAFE' ? '' : contentWarningLabel(source.contentWarning)
}

function warningTone(source: OnlineRule) {
  return source.contentWarning === 'NSFW' ? 'danger' : 'warning'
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
      <div class="mw-ledger-toolbar source-toolbar" role="toolbar" aria-label="书源筛选与批量操作">
        <AppSearch
          v-model="query"
          class="mw-ledger-search source-search"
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
        <div class="mw-ledger-tail source-toolbar-tail">
          <AppSegmented
            class="mw-ledger-status"
            :model-value="state"
            :options="stateOptions"
            label="书源状态"
            data-testid="source-state"
            :data-value="state"
            @update:model-value="state = $event as SourceStateFilter"
          />
          <span class="mw-ledger-total source-count" data-testid="source-count">
            <template v-if="hasFilters"
              >筛选出 <b>{{ filtered.length }}</b> / 共 <b>{{ sources.length }}</b> 个书源</template
            >
            <template v-else
              >共 <b>{{ sources.length }}</b> 个书源</template
            >
          </span>
          <AppButton
            v-if="hasFilters"
            variant="text"
            class="mw-ledger-clear"
            data-testid="source-clear-filters"
            @click="resetFilters()"
          >
            清除筛选
          </AppButton>
          <AppButton
            v-if="filtered.length"
            variant="secondary"
            class="source-select-all"
            :aria-pressed="allSelected"
            data-testid="source-select-all"
            @click="toggleAll()"
          >
            {{ allSelected ? '取消全选' : `全选当前 ${filtered.length}` }}
          </AppButton>
        </div>
      </div>

      <ManagementAppliedFilters
        :filters="appliedFilters"
        test-id-prefix="source-filter"
        focus-fallback="[data-testid='source-search'] input"
        @remove="removeFilter"
      />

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
        <AppButton
          v-if="!allEnabled"
          size="sm"
          :disabled="pendingSelected"
          data-testid="source-selection-enable"
          @click="emit('enableMany', selected, true)"
        >
          启用所选
        </AppButton>
        <AppButton
          v-if="!allDisabled"
          size="sm"
          :disabled="pendingSelected"
          data-testid="source-selection-disable"
          @click="emit('enableMany', selected, false)"
        >
          停用所选
        </AppButton>
        <AppButton size="sm" data-testid="source-selection-ungroup" @click="emit('ungroup', selected)">
          移到未分组
        </AppButton>
        <AppButton
          size="sm"
          variant="primary"
          data-testid="source-selection-group"
          @click="emit('requestGroup', selected)"
        >
          设置分组
        </AppButton>
        <AppButton size="sm" variant="text" class="source-selection-cancel" @click="emit('clearSelect')">
          取消选择
        </AppButton>
      </div>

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
          <AppButton size="sm" variant="text" class="source-status-action" @click="emit('refresh')">
            重新读取
          </AppButton>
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

    <ManagementLedgerLoading v-if="loading && !sources.length" label="正在读取书源…" :rows="4" />

    <ManagementEmpty
      v-else-if="!sources.length"
      :title="loadError ? '书源列表读取失败' : '还没有书源'"
      :description="loadError ? errorDetail : '安装扩展即可获得它声明的来源，也可以导入 JSON 书源规则。'"
      :icon="loadError ? 'warning' : 'globe'"
      :tone="loadError ? 'error' : 'neutral'"
      :role="loadError ? 'alert' : undefined"
      data-testid="source-empty"
    >
      <AppButton v-if="loadError" @click="emit('refresh')">重新读取</AppButton>
      <template v-else>
        <AppButton variant="primary" @click="emit('browse-extensions')">浏览扩展仓库</AppButton>
        <AppButton @click="emit('import')">导入书源规则</AppButton>
      </template>
    </ManagementEmpty>

    <ManagementEmpty
      v-else-if="!filtered.length"
      title="没有匹配的书源"
      description="换个关键词、语言或状态，或者清除筛选。"
      icon="search"
      data-testid="source-no-match"
    >
      <AppButton @click="resetFilters()">清除筛选</AppButton>
    </ManagementEmpty>

    <div v-else class="source-groups">
      <section v-for="group in groups" :key="group.name" class="source-group mw-ledger-group">
        <header class="source-group-head mw-ledger-group-head">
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
              :size="36"
              class="source-tile-extension"
            />
            <span v-else class="source-tile" aria-hidden="true">
              <ManagementIcon :name="rowIcon(source)" :size="16" />
            </span>
            <div class="source-main">
              <h3>
                {{ source.name }}
                <ManagementBadge v-if="source.hidden" tone="warning">已隐藏</ManagementBadge>
                <ManagementBadge
                  v-if="warningBadge(source)"
                  :tone="warningTone(source)"
                  :data-testid="`source-warning-${source.id}`"
                >
                  {{ warningBadge(source) }}
                </ManagementBadge>
                <ManagementBadge
                  v-if="source.hasUpdate && source.packageName"
                  as="button"
                  type="button"
                  tone="warning"
                  :aria-label="`更新 ${source.name} 所属扩展`"
                  @click="emit('extension', source.packageName)"
                >
                  扩展可更新<ManagementIcon name="right" :size="12" />
                </ManagementBadge>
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
              <AppButton
                variant="text"
                icon-only
                size="sm"
                class="source-open"
                :aria-label="`打开书源 ${source.name}`"
                title="打开书源，在其中搜索或浏览"
                :disabled="!canOpen(source) || pending[source.id]"
                :data-testid="`source-open-${source.id}`"
                @click="emit('open', source)"
              >
                <ManagementIcon name="compass" :size="16" />
              </AppButton>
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
  margin-top: 16px;
  background: var(--mw-canvas);
}
.source-search {
  flex: 1 1 220px;
  max-width: 300px;
}
.source-select-all {
  white-space: nowrap;
}
.source-selection {
  display: flex;
  flex-wrap: wrap;
  align-items: center;
  gap: 8px;
  margin-top: 12px;
  padding: 8px 12px;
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
.source-selection-cancel {
  color: var(--atlas-muted);
}
.source-selection-cancel:hover:not(:disabled) {
  color: var(--atlas-text);
}
.source-groups {
  margin-top: 10px;
}
.source-rows {
  margin: 0;
  padding: 0;
  list-style: none;
}
.source-row {
  display: grid;
  grid-template-columns: 34px 36px minmax(0, 1fr) auto;
  align-items: center;
  gap: 12px;
  padding: 11px 12px;
  border-bottom: 1px solid var(--atlas-line);
  transition: background-color 140ms ease;
}
.source-row:last-child {
  border-bottom: 0;
}
.source-row:hover:not(.is-selected) {
  background: color-mix(in srgb, var(--atlas-raised) 72%, transparent);
}
.source-row.is-selected {
  background: var(--atlas-selected);
  box-shadow: inset 2px 0 0 var(--atlas-accent);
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
  width: 36px;
  height: 36px;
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
  gap: 7px;
  margin: 0 0 3px;
  color: var(--atlas-text);
  font-size: 13px;
  font-weight: 600;
  line-height: 1.4;
  overflow-wrap: anywhere;
}
.source-meta {
  display: flex;
  flex-wrap: wrap;
  align-items: center;
  gap: 6px;
  margin: 0;
  color: var(--atlas-faint);
  font-size: 11.5px;
  line-height: 1.5;
}
.source-actions {
  display: flex;
  flex-wrap: nowrap;
  align-items: center;
  justify-content: flex-end;
  gap: 4px;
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
  height: 34px;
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
  color: var(--atlas-muted);
}
@media (max-width: 760px) {
  .source-sticky {
    position: static;
  }
}
@media (pointer: coarse) {
  .source-check-hit {
    width: 44px;
    height: 44px;
  }
  .source-row {
    grid-template-columns: 44px 36px minmax(0, 1fr) auto;
  }
  .source-check {
    width: 24px;
    height: 24px;
  }
  .source-switch {
    min-height: 44px;
  }
}
@media (prefers-reduced-motion: reduce) {
  .source-row {
    transition: none;
  }
}
</style>
