<script setup lang="ts">
import { computed, ref, watch } from 'vue'
import { groupBySourceGroup, languageLabel, type OnlineRule } from '@/entities/online-source'
import { ManagementIcon } from '@/shared/ui/management'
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
  exporting: boolean
  packageName: string
  packageLabel: string
  selected: string[]
}>()
const emit = defineEmits<{
  refresh: []
  export: []
  enable: [source: OnlineRule, enabled: boolean]
  hide: [source: OnlineRule, hidden: boolean]
  toggleSelect: [sourceId: string]
  selectAll: [sourceIds: string[]]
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
const state = ref<SourceStateFilter>('all')

const base = computed(() =>
  filterSources(props.sources, {
    query: query.value,
    language: language.value,
    state: 'all',
    packageName: props.packageName,
  }),
)
const counts = computed(() => sourceStateCounts(base.value))
const filtered = computed(() =>
  filterSources(props.sources, {
    query: query.value,
    language: language.value,
    state: state.value,
    packageName: props.packageName,
  }),
)
const groups = computed(() => groupBySourceGroup(filtered.value))
const selectedSet = computed(() => new Set(props.selected))
const allSelected = computed(
  () => filtered.value.length > 0 && filtered.value.every((source) => selectedSet.value.has(source.id)),
)
const languages = computed(() => sourceLanguageOptions(base.value))
const stateOptions = computed(() => [
  { value: 'all' as const, label: '全部', count: counts.value.all },
  { value: 'enabled' as const, label: '已启用', count: counts.value.enabled },
  { value: 'disabled' as const, label: '已停用', count: counts.value.disabled },
  { value: 'hidden' as const, label: '已隐藏', count: counts.value.hidden },
])
const languageSelectOptions = computed<AppSelectOption[]>(() => [
  { value: '', label: `全部语言（${props.sources.length}）` },
  ...languages.value.map((option) => ({ value: option.label, label: `${option.label}（${option.count}）` })),
])
const stateSelectOptions = computed<AppSelectOption[]>(() =>
  stateOptions.value.map((option) => ({ value: option.value, label: `${option.label}（${option.count}）` })),
)

function resetFilters() {
  query.value = ''
  language.value = ''
  state.value = 'all'
}

function toggleAll() {
  if (allSelected.value) emit('clearSelect')
  else
    emit(
      'selectAll',
      filtered.value.map((source) => source.id),
    )
}

function canOpen(source: OnlineRule) {
  return source.enabled && !source.hidden
}

watch([query, language, state, () => props.packageName], () => {
  emit('clearSelect')
})
</script>

<template>
  <div class="source-list">
    <div class="source-toolbar" role="toolbar" aria-label="书源筛选与导出">
      <AppSearch
        v-model="query"
        class="source-search"
        label="搜索书源"
        placeholder="搜索来源或所属扩展"
        data-testid="source-search"
      />
      <AppSelect
        :model-value="language"
        :options="languageSelectOptions"
        label="按语言筛选"
        @update:model-value="language = String($event ?? '')"
      />
      <AppSelect
        :model-value="state"
        :options="stateSelectOptions"
        label="按状态筛选"
        @update:model-value="state = $event as SourceStateFilter"
      />
      <span class="source-count" data-testid="source-count">共 {{ filtered.length }} 个来源</span>
      <button
        v-if="filtered.length"
        class="mw-button source-select-all"
        :aria-pressed="allSelected"
        data-testid="source-select-all"
        @click="toggleAll()"
      >
        {{ allSelected ? '取消全选' : `全选当前 ${filtered.length}` }}
      </button>
      <button class="mw-button source-export" :disabled="exporting" data-testid="source-export" @click="emit('export')">
        <ManagementIcon name="download" :size="15" />{{ exporting ? '正在导出…' : '导出规则' }}
      </button>
    </div>

    <div
      v-if="selected.length"
      class="source-selection"
      role="region"
      aria-label="已选书源批量操作"
      data-testid="source-selection"
    >
      <strong>已选 {{ selected.length }} 个来源</strong>
      <span class="source-selection-spacer" />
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
      <span>仅显示「{{ packageLabel || packageName }}」的来源</span>
      <button class="mw-button" @click="emit('clear-package')">清除</button>
    </p>

    <!--
      操作反馈占一条固定高度的状态栏：位置始终保留，
      启停、隐藏和分组的结果只替换文字，不会把下面的列表顶来顶去。
    -->
    <div
      v-if="sources.length"
      class="source-status"
      :class="{ 'is-error': Boolean(loadError || actionError) }"
      :aria-live="loadError || actionError ? 'assertive' : 'polite'"
      aria-atomic="true"
    >
      <template v-if="loadError">
        <ManagementIcon name="warning" :size="14" />
        <span class="source-status-text" data-testid="source-load-error" :title="loadError">{{ loadError }}</span>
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

    <div v-if="loading && !sources.length" class="source-loading" role="status">
      <span class="source-loading-text">正在读取书源…</span>
      <span v-for="index in 4" :key="index" class="source-skeleton" aria-hidden="true" />
    </div>

    <div
      v-else-if="!sources.length"
      class="mw-empty"
      :role="loadError ? 'alert' : undefined"
      data-testid="source-empty"
    >
      <template v-if="loadError">
        <ManagementIcon name="warning" :size="22" />
        <h2>书源列表读取失败</h2>
        <p>{{ loadError }}</p>
        <button class="mw-button" @click="emit('refresh')">重新读取</button>
      </template>
      <template v-else>
        <ManagementIcon name="globe" :size="22" />
        <h2>还没有书源</h2>
        <p>安装扩展即可获得它声明来源，也可以导入 JSON 书源规则。</p>
        <div class="source-empty-actions">
          <button class="mw-button mw-button-primary" @click="emit('browse-extensions')">浏览扩展仓库</button>
          <button class="mw-button" @click="emit('import')">导入书源规则</button>
        </div>
      </template>
    </div>

    <div v-else-if="!filtered.length" class="mw-empty" data-testid="source-no-match">
      <ManagementIcon name="search" :size="22" />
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
            <input
              class="source-check"
              type="checkbox"
              :checked="selectedSet.has(source.id)"
              :aria-label="`选择 ${source.name}`"
              :data-testid="`source-select-${source.id}`"
              @change="emit('toggleSelect', source.id)"
            />
            <span class="source-tile" aria-hidden="true">
              <ManagementIcon :name="source.packageName ? 'puzzle' : 'rule'" :size="15" />
            </span>
            <div class="source-main">
              <h3>
                {{ source.name }}
                <span v-if="source.hidden" class="source-badge">已隐藏</span>
                <button
                  v-if="source.hasUpdate && source.packageName"
                  class="source-badge source-badge-update"
                  :aria-label="`更新 ${source.name} 所属扩展`"
                  @click="emit('extension', source.packageName)"
                >
                  扩展可更新
                </button>
              </h3>
              <p class="source-meta">
                <span :title="source.packageName || source.id">{{ sourceOriginLabel(source) }}</span>
                <span aria-hidden="true">·</span>
                <span>{{ languageLabel(source.language) }}</span>
                <span aria-hidden="true">·</span>
                <span>v{{ source.version }}</span>
              </p>
            </div>
            <div class="source-actions">
              <button
                class="mw-icon-button"
                :aria-label="`打开书源 ${source.name}`"
                title="打开书源，在其中搜索或浏览"
                :disabled="!canOpen(source) || pending[source.id]"
                :data-testid="`source-open-${source.id}`"
                @click="emit('open', source)"
              >
                <ManagementIcon name="compass" :size="16" />
              </button>
              <button
                v-if="source.kind === 'rule'"
                class="mw-icon-button"
                :aria-label="`编辑规则 ${source.name}`"
                title="查看并编辑规则原文"
                :data-testid="`source-rule-edit-${source.id}`"
                @click="emit('editRule', source)"
              >
                <ManagementIcon name="edit" :size="16" />
              </button>
              <button
                class="mw-icon-button"
                :aria-label="`设置分组 ${source.name}`"
                title="设置分组"
                :disabled="pending[source.id]"
                @click="emit('requestGroup', [source.id])"
              >
                <ManagementIcon name="tag" :size="16" />
              </button>
              <button
                class="mw-icon-button"
                :aria-label="source.hidden ? `显示 ${source.name}` : `隐藏 ${source.name}`"
                :title="source.hidden ? '恢复在发现中显示' : '从发现、浏览与多源搜索中隐藏'"
                :disabled="pending[source.id]"
                :data-testid="`source-hidden-${source.id}`"
                @click="emit('hide', source, !source.hidden)"
              >
                <ManagementIcon :name="source.hidden ? 'hidden' : 'visible'" :size="16" />
              </button>
              <AppSwitch
                class="source-switch"
                :model-value="source.enabled"
                :label="`启用 ${source.name}`"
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
.source-toolbar {
  display: flex;
  flex-wrap: wrap;
  align-items: center;
  gap: 10px;
  margin-top: 18px;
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
  min-height: 30px;
  padding: 3px 9px;
  font-size: 11px;
}
.source-export {
  margin-left: auto;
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
.source-selection-spacer {
  flex: 1;
}
.source-selection .mw-button {
  min-height: 28px;
  padding: 3px 10px;
  font-size: 11px;
}
.source-selection-cancel {
  border: 0;
  background: none;
  color: var(--atlas-muted);
  font: inherit;
  font-size: 11px;
  cursor: pointer;
}
.source-selection-cancel:hover {
  color: var(--atlas-text);
}
.source-selection-cancel:focus-visible {
  outline: 2px solid var(--atlas-control-focus);
  outline-offset: 2px;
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
.source-empty-actions {
  display: flex;
  flex-wrap: wrap;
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
  grid-template-columns: 16px 26px minmax(0, 1fr) auto;
  align-items: center;
  gap: 12px;
  padding: 13px 0;
  border-bottom: 1px solid var(--atlas-line);
}
.source-row.is-selected {
  background: var(--atlas-selected);
}
.source-row.is-hidden .source-main,
.source-row.is-hidden .source-tile {
  opacity: 0.62;
}
.source-check {
  width: 14px;
  height: 14px;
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
  font-size: 11px;
  line-height: 1.5;
}
.source-badge {
  display: inline-flex;
  align-items: center;
  padding: 0 7px;
  border: 1px solid var(--atlas-line);
  border-radius: 999px;
  background: none;
  color: var(--atlas-muted);
  font: inherit;
  font-size: 10px;
  font-weight: 400;
  line-height: 18px;
}
.source-badge-update {
  border-color: color-mix(in srgb, var(--atlas-warning) 45%, var(--atlas-line));
  color: var(--atlas-warning);
  cursor: pointer;
}
.source-badge-update:hover {
  background: color-mix(in srgb, var(--atlas-warning) 10%, transparent);
}
.source-actions {
  display: flex;
  flex-wrap: wrap;
  align-items: center;
  justify-content: flex-end;
  gap: 4px;
}
.source-actions .mw-icon-button {
  width: 30px;
  height: 30px;
}
.source-switch {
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
  height: 22px;
  margin-top: 2px;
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
  min-height: 22px;
  padding: 0 8px;
  font-size: 11px;
}
.source-groups > .source-group:first-child .source-group-head {
  padding-top: 0;
}
@media (prefers-reduced-motion: reduce) {
  .source-skeleton {
    animation: none;
  }
}
</style>
