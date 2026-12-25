<script setup lang="ts">
import { computed, onBeforeUnmount, onMounted, reactive, ref } from 'vue'
import type { AnimeManagedSource } from '@/entities/anime'
import { languageLabel } from '@/entities/online-source'
import { countedSelectOptions } from '@/shared/lib/filter-facets'
import { AppButton } from '@/shared/ui/button'
import { IdentityTile } from '@/shared/ui/identity-tile'
import {
  ManagementAppliedFilters,
  ManagementBadge,
  ManagementCallout,
  ManagementEmpty,
  ManagementIcon,
  ManagementLedgerLoading,
} from '@/shared/ui/management'
import { AppSearch } from '@/shared/ui/search'
import { AppSegmented } from '@/shared/ui/segmented'
import { AppSelect, type AppSelectOption } from '@/shared/ui/select'
import { AppSwitch } from '@/shared/ui/switch'
import {
  animeSourceGroupFilterLabel,
  animeSourceGroupOptions,
  animeSourceLanguageOptions,
  animeSourcePluginOptions,
  animeSourceStatusCounts,
  emptyAnimeSourceFilters,
  filterAnimeSources,
  type AnimeSourceFilters,
  type AnimeSourceStatusFilter,
} from '../model/source-filter'
import { useAnimeSources } from '../model/use-anime-sources'
import AnimeSourceGroupDialog from './AnimeSourceGroupDialog.vue'

const emit = defineEmits<{ plugins: [] }>()

const {
  sources,
  ordered,
  groups,
  loading,
  loaded,
  error,
  errors,
  isPending,
  load,
  refresh,
  setEnabled,
  toggleHidden,
  setGroup,
  move,
  clearError,
  dispose,
} = useAnimeSources()

const statusLabels: Record<AnimeSourceStatusFilter, string> = {
  all: '全部状态',
  enabled: '已启用',
  disabled: '已停用',
  hidden: '已隐藏',
}
const filters = reactive<AnimeSourceFilters>(emptyAnimeSourceFilters())

const pluginScope = computed(() => filterAnimeSources(ordered.value, { ...filters, plugin: '' }))
const pluginOptions = computed(() => animeSourcePluginOptions(pluginScope.value))
const pluginSelectOptions = computed<AppSelectOption[]>(() =>
  countedSelectOptions(pluginOptions.value, {
    allLabel: '全部插件',
    allCount: pluginOptions.value.length,
    selected: filters.plugin,
    selectedLabel: pluginLabel(filters.plugin),
  }),
)

const languageScope = computed(() => filterAnimeSources(ordered.value, { ...filters, language: '' }))
const languageOptions = computed(() => animeSourceLanguageOptions(languageScope.value))
const languageSelectOptions = computed<AppSelectOption[]>(() =>
  countedSelectOptions(languageOptions.value, {
    allLabel: '全部语言',
    allCount: languageScope.value.length,
    selected: filters.language,
    selectedLabel: languageLabel(filters.language),
  }),
)

const allGroupOptions = computed(() => animeSourceGroupOptions(ordered.value))
const groupScope = computed(() => filterAnimeSources(ordered.value, { ...filters, group: '' }))
const groupOptions = computed(() => animeSourceGroupOptions(groupScope.value))
const groupSelectOptions = computed<AppSelectOption[]>(() => {
  const selected = allGroupOptions.value.find((option) => option.value === filters.group)
  return countedSelectOptions(groupOptions.value, {
    allLabel: '全部分组',
    allCount: groupOptions.value.length,
    selected: filters.group,
    selectedLabel: selected?.label || animeSourceGroupFilterLabel(filters.group),
  })
})

const statusScope = computed(() => filterAnimeSources(ordered.value, { ...filters, status: 'all' }))
const statusCounts = computed(() => animeSourceStatusCounts(statusScope.value))
const statusOptions = computed(() => [
  { value: 'all', label: '全部', count: statusCounts.value.all, testId: 'anime-source-status-all' },
  { value: 'enabled', label: '已启用', count: statusCounts.value.enabled, testId: 'anime-source-status-enabled' },
  { value: 'disabled', label: '已停用', count: statusCounts.value.disabled, testId: 'anime-source-status-disabled' },
  { value: 'hidden', label: '已隐藏', count: statusCounts.value.hidden, testId: 'anime-source-status-hidden' },
])

const filtered = computed(() => filterAnimeSources(ordered.value, filters))
const hasFilters = computed(() =>
  Boolean(filters.query.trim() || filters.plugin || filters.language || filters.group || filters.status !== 'all'),
)
const appliedFilters = computed(() => {
  const applied: { key: string; label: string }[] = []
  if (filters.plugin) applied.push({ key: 'plugin', label: `插件：${pluginLabel(filters.plugin)}` })
  if (filters.language) applied.push({ key: 'language', label: `语言：${languageLabel(filters.language)}` })
  if (filters.group) {
    const label = allGroupOptions.value.find((option) => option.value === filters.group)?.label
    applied.push({ key: 'group', label: `分组：${label || animeSourceGroupFilterLabel(filters.group)}` })
  }
  if (filters.status !== 'all') applied.push({ key: 'status', label: `状态：${statusLabels[filters.status]}` })
  return applied
})

const groupDialogOpen = ref(false)
const groupTarget = ref<AnimeManagedSource | null>(null)
const groupError = computed(() => (groupTarget.value ? (errors.value[groupTarget.value.id] ?? '') : ''))
const sourceCount = computed(() => (loaded.value ? sources.value.length : null))
const refreshing = computed(() => loading.value)

function pluginLabel(id: string) {
  const source = ordered.value.find((item) => item.pluginId === id)
  return source?.pluginName || id
}

function setStatus(value: string) {
  if (value in statusLabels) filters.status = value as AnimeSourceStatusFilter
}

function removeFilter(key: string) {
  if (key === 'plugin') filters.plugin = ''
  else if (key === 'language') filters.language = ''
  else if (key === 'group') filters.group = ''
  else if (key === 'status') filters.status = 'all'
}

function clearFilters() {
  Object.assign(filters, emptyAnimeSourceFilters())
}

function sourceIndex(id: string) {
  return ordered.value.findIndex((source) => source.id === id)
}

function openGroupDialog(source: AnimeManagedSource) {
  clearError(source.id)
  groupTarget.value = source
  groupDialogOpen.value = true
}

function closeGroupDialog() {
  if (groupTarget.value && isPending(groupTarget.value.id)) return
  groupDialogOpen.value = false
  groupTarget.value = null
}

async function submitGroup(group: string) {
  const target = groupTarget.value
  if (!target) return
  if (await setGroup([target.id], group)) {
    groupDialogOpen.value = false
    groupTarget.value = null
  }
}

onMounted(() => {
  void load()
})
onBeforeUnmount(dispose)

defineExpose({ refresh, loading, loaded, error, sourceCount, refreshing })
</script>

<template>
  <div class="anime-sources-panel" data-testid="anime-sources-panel">
    <ManagementLedgerLoading
      v-if="loading && !loaded"
      label="正在读取本地来源与设置…"
      :rows="3"
      data-testid="anime-sources-loading"
    />

    <ManagementCallout
      v-else-if="error && !sources.length"
      class="anime-sources-error"
      tone="error"
      role="alert"
      data-testid="anime-sources-error"
    >
      <span>{{ error }}</span>
      <template #actions>
        <AppButton size="sm" :loading="loading" data-testid="anime-sources-retry" @click="load()">
          重新读取来源
        </AppButton>
      </template>
    </ManagementCallout>

    <ManagementEmpty
      v-else-if="loaded && !sources.length"
      title="还没有可管理的动漫来源"
      description="请先安装动漫插件；插件提供来源后，可在这里管理启用、隐藏、分组与排序。"
      icon="puzzle"
      data-testid="anime-sources-empty"
    >
      <AppButton variant="primary" data-testid="anime-sources-go-plugins" @click="emit('plugins')">
        去插件页签
      </AppButton>
    </ManagementEmpty>

    <template v-else-if="sources.length">
      <div class="mw-ledger-toolbar anime-toolbar" role="toolbar" aria-label="动漫来源筛选与列表工具">
        <AppSearch
          v-model="filters.query"
          class="mw-ledger-search anime-source-search"
          label="搜索动漫来源"
          placeholder="搜索来源、插件、ID 或分组"
          test-id="anime-source-search"
        />
        <AppSelect
          :model-value="filters.plugin"
          :options="pluginSelectOptions"
          label="按所属插件筛选"
          test-id="anime-source-plugin"
          @update:model-value="filters.plugin = String($event ?? '')"
        />
        <AppSelect
          :model-value="filters.language"
          :options="languageSelectOptions"
          label="按语言筛选"
          test-id="anime-source-language"
          @update:model-value="filters.language = String($event ?? '')"
        />
        <AppSelect
          :model-value="filters.group"
          :options="groupSelectOptions"
          label="按分组筛选"
          test-id="anime-source-grouping"
          @update:model-value="filters.group = String($event ?? '')"
        />
        <div class="mw-ledger-tail anime-toolbar-tail">
          <AppSegmented
            class="mw-ledger-status"
            :model-value="filters.status"
            :options="statusOptions"
            label="动漫来源状态"
            data-testid="anime-source-status"
            :data-value="filters.status"
            @update:model-value="setStatus"
          />
          <span class="mw-ledger-total anime-total"
            ><b>{{ filtered.length }}</b> / {{ sources.length }} 个来源</span
          >
          <AppButton
            v-if="hasFilters"
            variant="text"
            class="mw-ledger-clear"
            data-testid="anime-source-filter-reset"
            @click="clearFilters"
          >
            清除筛选
          </AppButton>
        </div>
      </div>

      <ManagementAppliedFilters
        :filters="appliedFilters"
        test-id-prefix="anime-source-filter"
        focus-fallback="[data-testid='anime-source-search'] input"
        @remove="removeFilter"
      />

      <ManagementCallout
        v-if="error"
        class="anime-sources-error"
        tone="error"
        role="alert"
        data-testid="anime-sources-error"
      >
        <span>{{ error }}</span>
        <template #actions>
          <AppButton size="sm" :loading="loading" data-testid="anime-sources-retry" @click="refresh()">
            重新读取来源
          </AppButton>
        </template>
      </ManagementCallout>

      <div v-if="filtered.length" class="mw-ledger-table-wrap anime-table-wrap">
        <table class="mw-ledger-table anime-table" aria-label="动漫来源列表">
          <thead>
            <tr>
              <th scope="col" class="anime-col-source">来源</th>
              <th scope="col">所属插件</th>
              <th scope="col">语言</th>
              <th scope="col">分组</th>
              <th scope="col">状态</th>
              <th scope="col" class="mw-ledger-action-col">操作</th>
            </tr>
          </thead>
          <tbody>
            <tr v-for="source in filtered" :key="source.id" :data-testid="`anime-source-row-${source.id}`">
              <td class="anime-col-source">
                <div class="mw-ledger-identity anime-source-cell">
                  <IdentityTile :name="source.name" :url="source.iconUrl" :size="36" />
                  <span class="mw-ledger-copy anime-source-copy">
                    <span class="mw-ledger-name anime-source-name">{{ source.name }}</span>
                    <span class="mw-ledger-code anime-source-id">{{ source.id }}</span>
                  </span>
                </div>
              </td>
              <td>
                <span class="mw-ledger-data">{{ source.pluginName || source.pluginId }}</span>
              </td>
              <td class="anime-nowrap">
                <span class="mw-ledger-data">{{ languageLabel(source.language) }}</span>
              </td>
              <td class="anime-nowrap">
                <span class="mw-ledger-data anime-source-group">{{ source.group.trim() || '未分组' }}</span>
              </td>
              <td class="anime-state-cell">
                <div class="anime-source-state">
                  <AppSwitch
                    :model-value="source.enabled"
                    :label="`启用 ${source.name}`"
                    :disabled="isPending(source.id)"
                    variant="quiet"
                    @update:model-value="setEnabled(source, $event)"
                    >{{ source.enabled ? '已启用' : '已停用' }}</AppSwitch
                  >
                  <ManagementBadge v-if="source.hidden" tone="warning">已隐藏</ManagementBadge>
                  <span v-if="isPending(source.id)" class="mw-ledger-pending" role="status">
                    <ManagementIcon name="loading" :size="13" class="mw-ledger-spin" />
                    保存中…
                  </span>
                </div>
                <p v-if="source.error" class="anime-source-native">{{ source.error }}</p>
                <p
                  v-if="errors[source.id]"
                  class="mw-ledger-error anime-source-error"
                  role="alert"
                  :data-testid="`anime-source-error-${source.id}`"
                >
                  {{ errors[source.id] }}
                </p>
              </td>
              <td class="mw-ledger-action-col anime-source-action-col">
                <div class="mw-ledger-actions anime-source-actions">
                  <AppButton
                    size="sm"
                    :disabled="isPending(source.id)"
                    :aria-label="`${source.hidden ? '恢复' : '隐藏'} ${source.name}`"
                    :data-testid="`anime-source-hidden-${source.id}`"
                    @click="toggleHidden(source)"
                  >
                    {{ source.hidden ? '恢复' : '隐藏' }}
                  </AppButton>
                  <AppButton
                    size="sm"
                    :disabled="isPending(source.id)"
                    :aria-label="`设置分组 ${source.name}`"
                    :data-testid="`anime-source-group-${source.id}`"
                    @click="openGroupDialog(source)"
                  >
                    设置分组
                  </AppButton>
                  <AppButton
                    size="sm"
                    :disabled="isPending(source.id) || sourceIndex(source.id) <= 0"
                    :aria-label="`上移 ${source.name}`"
                    :data-testid="`anime-source-up-${source.id}`"
                    @click="move(source, -1)"
                  >
                    上移
                  </AppButton>
                  <AppButton
                    size="sm"
                    :disabled="isPending(source.id) || sourceIndex(source.id) === ordered.length - 1"
                    :aria-label="`下移 ${source.name}`"
                    :data-testid="`anime-source-down-${source.id}`"
                    @click="move(source, 1)"
                  >
                    下移
                  </AppButton>
                </div>
              </td>
            </tr>
          </tbody>
        </table>
      </div>
      <ManagementEmpty
        v-else
        title="没有符合筛选条件的来源"
        description="调整关键词、状态、所属插件、语言或分组后重试。"
        icon="search"
        data-testid="anime-source-filter-empty"
      >
        <AppButton data-testid="anime-source-filter-clear" @click="clearFilters">清除筛选</AppButton>
      </ManagementEmpty>
    </template>

    <AnimeSourceGroupDialog
      :open="groupDialogOpen"
      :source-name="groupTarget?.name ?? ''"
      :groups="groups"
      :current-group="groupTarget?.group ?? ''"
      :busy="Boolean(groupTarget && isPending(groupTarget.id))"
      :error="groupError"
      @close="closeGroupDialog"
      @submit="submitGroup"
    />
  </div>
</template>

<style scoped>
.anime-sources-panel {
  margin-top: 16px;
  min-width: 0;
}
.anime-sources-error {
  margin-top: 12px;
}
.anime-toolbar + .anime-sources-error {
  margin-top: 12px;
  margin-bottom: 0;
}
.anime-source-search {
  flex: 1 1 200px;
  max-width: 250px;
}
.anime-table {
  min-width: 980px;
}
.anime-col-source {
  min-width: 230px;
}
.anime-source-cell {
  min-width: 210px;
}
.anime-source-name {
  overflow-wrap: anywhere;
}
.anime-source-id {
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}
.anime-source-group {
  overflow-wrap: anywhere;
}
.anime-nowrap {
  white-space: nowrap;
}
.anime-state-cell {
  min-width: 170px;
}
.anime-source-action-col {
  min-width: 252px;
}
.anime-source-actions {
  flex-wrap: nowrap;
}
.anime-source-state {
  display: flex;
  flex-wrap: wrap;
  align-items: center;
  gap: 6px 8px;
}
.anime-source-native {
  margin: 4px 0 0;
  color: var(--atlas-warning);
  font-size: 11px;
  line-height: 1.5;
  overflow-wrap: anywhere;
}
.anime-source-error {
  margin-bottom: 0;
}
</style>
